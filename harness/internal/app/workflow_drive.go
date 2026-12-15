package app

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"orq/internal/slice"
	"orq/internal/state"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"orq/internal/gitx"
	"orq/internal/ticket"
)

// DriveJob is supplied by the operator, never discovered in worker files.
// A check without a build is an explicit independent exam of Base.
type DriveJob struct {
	Resolve                                                       ResolveContext `json:"-"`
	Business                                                      string         `json:"business,omitempty"`
	Ticket, Task, Revision, Base, Worktree, Branch, Provider, Log string
	Attempt                                                       int
	Build, Check                                                  []string
	Box, Critical                                                 bool
	Heavy                                                         string
}

type driveGuard struct {
	id, head string
	job      DriveJob
	capture  *businessCapture
}

func driveHead(ctx context.Context, spec RunSpec) (string, error) {
	git := func(args ...string) (string, error) { return gitx.Principal(ctx, spec.Worktree, args...) }
	ref, err := git("symbolic-ref", "HEAD")
	if err != nil || ref != "refs/heads/"+spec.Branch {
		return "", refused("candidate", "branch changed")
	}
	status, err := git("status", "--porcelain", "--untracked-files=normal")
	if err != nil || status != "" {
		return "", refused("candidate", "expected clean worktree")
	}
	head, err := git("rev-parse", "HEAD")
	if err != nil || !deliverySHA.MatchString(head) {
		return "", refused("candidate", "invalid HEAD")
	}
	if spec.Role == "exam" && head != spec.drive.head {
		return "", refused("candidate", "exam changed HEAD")
	}
	if spec.Role == "build" {
		if head == spec.drive.head {
			return "", refused("candidate", "no new commit")
		}
		if _, err := git("merge-base", "--is-ancestor", spec.drive.head, head); err != nil {
			return "", refused("candidate", "unrelated commit")
		}
	}
	return head, nil
}

// Called under the supervisor launch lock, after any wait for resources.
func (s runStore) guardDrive(ctx context.Context, spec RunSpec, runs []recordedRun, contract string) error {
	if err := s.drivePolicy(spec.Ticket, spec.Role == "build"); err != nil {
		return err
	}
	d := spec.drive
	j := d.job
	common, err := runGitDir(ctx, s.root)
	if err != nil || common != spec.gitDir || spec.Branch != j.Branch {
		return refused("checkout", "expected linked project branch")
	}
	probe := spec
	probe.Role = "exam"
	if _, err := driveHead(ctx, probe); err != nil {
		return err
	}
	exam := spec
	exam.Attempt++
	for _, r := range runs {
		if spec.Role == "build" && r.sameAttempt(exam) {
			return refused("attempt", "exam slot already used")
		}
		if r.end == nil && r.sameWriterFront(ctx, spec) {
			return refused("active", "unresolved operation "+r.start.Op)
		}
		if dataString(r.start, "workflow_id") == d.id && dataString(r.start, "role") == spec.Role {
			return refused("duplicate", "already recorded")
		}
	}
	if j.Business != "" {
		return s.guardBusiness(ctx, spec)
	}
	if len(j.Build) == 0 {
		return nil
	}
	if spec.Role == "exam" {
		contract, err = s.ready(j.Ticket)
		if err != nil {
			return err
		}
		if nextBuildState(j.Ticket, runs) != "review" {
			return refused("review", "builder unresolved")
		}
	} else {
		report, err := s.selectWork(func() error { return nil }, j.Ticket)
		if err != nil {
			return err
		}
		if report.Next == nil || report.Next.Task != j.Task {
			return refused("selection", "ticket or task unavailable")
		}
	}
	if err := checkDriveContract(spec.Worktree, j.Ticket, contract); err != nil {
		return err
	}
	if ticket.Revision(contract) != j.Revision {
		return refused("revision", "ticket changed")
	}
	return nil
}

func drivePrior(runs []recordedRun, id, role string) (string, error) {
	for _, r := range runs {
		if dataString(r.start, "workflow_id") != id || dataString(r.start, "role") != role {
			continue
		}
		if r.end == nil || r.end.Resultado != "ok" || !deliverySHA.MatchString(dataString(*r.end, "candidate")) {
			return "", refused("prior", "inspect "+r.start.Op)
		}
		return dataString(*r.end, "candidate"), nil
	}
	return "", nil
}

func regularDriveTicket(root, nn string) error {
	dir := filepath.Join(root, "tickets")
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		return refused("contract", "missing ticket directory")
	}
	files, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, f := range files {
		if m := nextTicketFile.FindStringSubmatch(f.Name()); m != nil && m[1] == nn {
			if err := nextFile(filepath.Join(dir, f.Name()), 1<<20); err != nil {
				return err
			}
		}
	}
	return nil
}
func checkDriveContract(root, nn, contract string) error {
	if err := regularDriveTicket(root, nn); err != nil {
		return err
	}
	text, err := (runStore{root: root}).ticketText(nn)
	if err != nil || text != contract {
		return refused("contract", "worker ticket differs from approved ticket")
	}
	return nil
}

type driveStep struct {
	job   DriveJob
	guard driveGuard
}

func (step *driveStep) run(ctx context.Context, s runStore, role string, out, errs io.Writer) error {
	j, d := step.job, &step.guard
	spec := RunSpec{Ticket: j.Ticket, Attempt: j.Attempt, Provider: j.Provider, Worktree: j.Worktree, Log: j.Log, drive: d, Role: role}
	runs, err := s.readRuns()
	if err != nil {
		return err
	}
	prior, err := drivePrior(runs, d.id, role)
	if err != nil {
		return err
	}
	if prior != "" {
		fmt.Fprintf(out, "%s %s historical result %s (not rechecked)\n", j.Ticket, role, prior)
		if role == "build" {
			d.head = prior
		}
		return nil
	}
	if role == "build" {
		spec.Resolve = j.Resolve
		spec.Command = j.Build
		spec.Box = j.Box
	} else {
		spec.Command = j.Check
		spec.Heavy = j.Heavy
		spec.Critical = j.Critical
		if len(j.Build) > 0 {
			spec.Attempt++
		}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	code, err := RunAgent(spec, nil, out, errs)
	if err != nil {
		return err
	}
	if code != 0 {
		return fmt.Errorf("%s exit %d", role, code)
	}
	runs, err = s.readRuns()
	if err != nil {
		return err
	}
	candidate, err := drivePrior(runs, d.id, role)
	if err != nil {
		return err
	}
	if candidate == "" {
		return refused("evidence", "missing result")
	}
	if role == "exam" {
		if candidate != d.head {
			return refused("candidate", "exam mismatch")
		}
		if j.Business != "" {
			fmt.Fprintf(out, "%s supervised business capture %s (acceptance pending)\n", j.Ticket, candidate)
			return nil
		}
		fmt.Fprintf(out, "%s verified %s (command only, acceptance pending)\n", j.Ticket, candidate)
	}
	d.head = candidate
	return nil
}

// Each supervisor owns cleanup of its whole process tree. Finish light
// builds before waiting for shared heavy slots, critical exams first.
func WorkflowDrive(jobs []DriveJob, out, errs io.Writer) error {
	s, err := openRunStore()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	blocked := 0
	run := func(step *driveStep, role string) bool {
		if err := step.run(ctx, s, role, out, errs); err != nil {
			if errors.Is(err, errRunInterrupted) {
				stop()
			}
			fmt.Fprintf(errs, "%s pending: %v\n", step.job.Ticket, err)
			blocked++
			return false
		}
		return true
	}
	var exams []driveStep
	for _, j := range jobs {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		raw, err := json.Marshal(j)
		if err != nil {
			return err
		}
		step := driveStep{job: j, guard: driveGuard{id: fmt.Sprintf("%x", sha256.Sum256(raw)), head: j.Base, job: j}}
		if len(j.Build) == 0 || run(&step, "build") {
			exams = append(exams, step)
		}
	}
	for _, critical := range []bool{true, false} {
		for i := range exams {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if exams[i].job.Critical == critical {
				run(&exams[i], "exam")
			}
		}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if blocked > 0 {
		return fmt.Errorf("%d pending", blocked)
	}
	return nil
}

// Keep projection read-only, including in a checkout with a legacy slice.
func (s runStore) drivePolicy(nn string, build bool) error {
	if _, halt := state.ReadHalt(state.Dir()); halt {
		return refused("halt", "execution paused")
	}
	r := slice.Repo{OrqDir: filepath.Join(s.root, ".orq")}
	if _, err := os.Lstat(filepath.Join(r.OrqDir, "slice.json")); !os.IsNotExist(err) {
		return refused("slice", "reconcile legacy state first")
	}
	path := filepath.Join(r.OrqDir, "slices", nn+".json")
	if err := nextFile(path, 4<<20); os.IsNotExist(err) {
		return r.Pausado(&slice.Estado{})
	} else if err != nil {
		return err
	}
	e, err := r.Load(nn)
	if err != nil {
		return err
	}
	if e.NN != nn {
		return refused("slice", "inconsistent id")
	}
	if err := r.Pausado(e); err != nil {
		return err
	}
	if build {
		return e.PuedeLanzar()
	}
	return nil
}
