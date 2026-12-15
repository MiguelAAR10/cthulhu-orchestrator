package app

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"orq/internal/business"
	"orq/internal/gitx"
	"orq/internal/orqdir"
	"orq/internal/ticket"
)

// Only this opt-in, check-only drive job captures stdout. Ordinary exams,
// command logs and imported result files do not establish provenance.
type businessCapture struct {
	base           string
	cases, results []byte
}

func (c *businessCapture) Write(p []byte) (int, error) {
	if len(p) > business.MaxBytes-len(c.results) {
		return 0, fmt.Errorf("business results exceed capture limit")
	}
	c.results = append(c.results, p...)
	return len(p), nil
}

func (s runStore) guardBusiness(ctx context.Context, spec RunSpec) error {
	j := spec.drive.job
	dir := "docs/deliveries/" + j.Ticket + "/"
	if spec.Role != "exam" || j.Build != nil || j.Box || len(j.Ticket) != 2 || ticketNumber.FindString(j.Ticket) != j.Ticket || j.Task != "business" || !slices.Equal(spec.Command, []string{"/bin/bash", "-p", dir + "business.sh"}) {
		return refused("business", "expected independent /bin/bash -p "+dir+"business.sh")
	}
	dest, err := filepath.EvalSymlinks(filepath.Dir(j.Business))
	if err != nil || !filepath.IsAbs(j.Business) || relativeTo(dest, s.root) || relativeTo(dest, spec.Worktree) {
		return refused("business", "use a private evidence directory outside both checkouts")
	}
	if _, err := os.Lstat(j.Business); !os.IsNotExist(err) {
		return refused("business", "expected unused output path")
	}
	if err := regularDriveTicket(s.root, j.Ticket); err != nil {
		return err
	}
	contract, err := s.ready(j.Ticket)
	if err != nil {
		return err
	}
	if ticket.Revision(contract) != j.Revision {
		return refused("revision", "ticket changed")
	}
	if err := checkDriveContract(spec.Worktree, j.Ticket, contract); err != nil {
		return err
	}
	base, err := gitx.Principal(ctx, s.root, "rev-parse", "HEAD")
	if err != nil || !deliverySHA.MatchString(base) {
		return refused("business", "invalid authority HEAD")
	}
	if _, err = gitx.Principal(ctx, s.root, "merge-base", "--is-ancestor", base, j.Base); err != nil {
		return refused("business", "unrelated base")
	}
	// Verify actual bytes against regular files in the operator's pinned HEAD.
	// Do not follow a substituted symlink or trust a path chosen by the builder.
	capture := &businessCapture{base: base}
	for _, file := range []string{"business.sh", "business.json"} {
		name := dir + file
		entry, err := gitx.Principal(ctx, s.root, "ls-tree", base, "--", name)
		parts := strings.Fields(entry)
		if err != nil || len(parts) != 4 || parts[0] != "100644" || parts[1] != "blob" || parts[3] != name {
			return refused("business", "expected trusted regular "+name)
		}
		path := filepath.Join(spec.Worktree, name)
		real, err := filepath.EvalSymlinks(path)
		info, statErr := os.Lstat(path)
		if err != nil || real != path || statErr != nil || !info.Mode().IsRegular() || info.Size() > business.MaxBytes {
			return refused("business", "invalid "+name)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		blob, err := gitx.ConEntrada(ctx, s.root, data, "hash-object", "--stdin")
		if err != nil || blob != parts[2] {
			return refused("business", "changed "+name)
		}
		if file == "business.json" {
			capture.cases = data
		}
	}
	spec.drive.capture = capture
	return nil
}

// The record is inert until the existing supervisor commits a successful
// terminal event. A cancellation or uncertain close never grants credit.
func (c *businessCapture) save(op string, j DriveJob, end map[string]any) error {
	report, err := business.Evaluate(c.cases, c.results)
	if err != nil {
		return refused("business", "invalid cases or verifier output")
	}
	raw, err := json.Marshal(map[string]string{"operation": op, "sha": j.Base, "revision": j.Revision, "cases_sha256": report.SHA256["casos"], "results_json": string(c.results)})
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	f, err := os.OpenFile(j.Business, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(raw)
	if closeErr := f.Close(); err != nil {
		return err
	} else if closeErr != nil {
		return closeErr
	}
	end["business_record"] = fmt.Sprintf("%x", sha256.Sum256(raw))
	return nil
}

func ReplayBusiness(cases, raw []byte, sha, revision string) (business.Report, error) {
	root, err := orqdir.Root()
	if err != nil {
		return business.Report{}, err
	}
	return replayBusiness(root, cases, raw, sha, revision, "", "", "")
}

func replayBusiness(root string, cases, raw []byte, sha, revision, nn, base, branch string) (business.Report, error) {
	r, err := business.Replay(cases, raw, sha, revision)
	if err != nil {
		return r, err
	}
	if r.Operation == "" {
		return r, nil
	}
	store := runStore{root: root}
	runs, err := store.readRuns()
	if err != nil {
		return business.Report{}, err
	}
	run, err := namedRun(runs, r.Operation)
	if err != nil {
		return business.Report{}, err
	}
	a, b := run.start, run.end
	// A newer attempt supersedes an older one, even when it failed or
	// stopped before recording its result. Do not cherry-pick an older pass.
	for i := len(runs) - 1; i >= 0; i-- {
		next := runs[i].start
		if next.Op == a.Op {
			break
		}
		if dataString(next, "task") == "business" && dataString(next, "candidate") == sha && dataString(next, "ticket") == dataString(a, "ticket") && dataString(next, "revision") == revision && dataString(next, "branch") == dataString(a, "branch") {
			return business.Report{}, business.ErrStale
		}
	}
	common, err := runGitDir(context.Background(), root)
	if err != nil || dataString(a, "git_dir") != common || dataString(a, "role") != "exam" || dataString(a, "task") != "business" ||
		dataString(a, "candidate") != sha || dataString(a, "revision") != revision || dataString(a, "business_base") == "" ||
		(base != "" && (len(nn) != 2 || dataString(a, "ticket") != nn || dataString(a, "business_base") != base || dataString(a, "branch") != branch)) ||
		run.cancelled || b == nil || b.Resultado != "ok" || b.Datos["released"] != true || b.Datos["exit_code"] != float64(0) || b.Datos["interrupted"] == true ||
		b.Actor != a.Actor || b.Intento != a.Intento || dataString(*b, "ticket") != dataString(a, "ticket") || dataString(*b, "candidate") != sha ||
		dataString(*b, "business_record") != fmt.Sprintf("%x", sha256.Sum256(raw)) {
		return business.Report{}, refused("business", "record does not match a completed supervisor capture")
	}
	r.Origin = "supervisada"
	r.Credited = true
	return r, nil
}

func missingCoverage(report business.Report) bool {
	seen := map[string]bool{}
	for _, c := range report.Casos {
		seen[c.Obligacion] = true
	}
	for _, o := range report.Obligaciones {
		if !seen[o.ID] {
			return true
		}
	}
	return false
}
