package app

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"orq/internal/gitx"
	"orq/internal/limits"
	"orq/internal/orqdir"
	"orq/internal/sysinfo"
	"orq/internal/vida"
)

// RunSpec is the command and the front supplied by the orchestrator.
type RunSpec struct {
	Resolve                                       ResolveContext
	drive                                         *driveGuard
	encargo                                       *ordenEncargo
	Heavy                                         string
	Critical                                      bool
	Ticket, Role, Provider, Branch, Worktree, Log string
	Attempt                                       int
	Box                                           bool
	Command                                       []string
	gitDir                                        string
	prepared                                      bool
}

type runStore struct {
	signals        <-chan os.Signal
	root           string
	life           vida.Entorno
	limits         limits.Limits
	machine        func() (sysinfo.Maquina, error)
	scopeAvailable func() bool
}

func refused(guard, why string) error {
	return fmt.Errorf("refused %s: %s", guard, why)
}

// sinCupo marks a refusal that waiting can resolve, unlike a rejected command or checkout.
type sinCupo struct{ error }

func openRunStore() (runStore, error) {
	root, err := orqdir.Root()
	if err != nil {
		return runStore{}, refused("checkout", err.Error())
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return runStore{}, refused("checkout", err.Error())
	}
	return runStore{
		root: root, life: vida.Entorno{Raiz: RaizVida(), Ahora: time.Now},
		machine: sysinfo.LeerMaquina, scopeAvailable: systemdScopeAvailable,
	}, nil
}

func (s runStore) prepare(ctx context.Context, spec RunSpec) (RunSpec, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return spec, err
	}
	here, err := gitx.Principal(ctx, cwd, "rev-parse", "--show-toplevel")
	if err != nil || here != s.root {
		return spec, refused("checkout", "run from the Orchestrator checkout")
	}
	wt, err := filepath.Abs(spec.Worktree)
	if err == nil {
		wt, err = filepath.EvalSymlinks(wt)
	}
	if err != nil {
		return spec, refused("worktree", err.Error())
	}
	top, err := gitx.Principal(ctx, wt, "rev-parse", "--show-toplevel")
	if err != nil || wt != top || wt == s.root {
		return spec, refused("worktree", "expected a Git worktree or clone outside the Orchestrator checkout itself")
	}
	ref, err := gitx.Principal(ctx, wt, "symbolic-ref", "HEAD")
	branch, named := strings.CutPrefix(ref, "refs/heads/")
	if err != nil || !named {
		return spec, refused("worktree", "HEAD must name a branch")
	}
	spec.Worktree, spec.Branch = wt, branch
	if spec.Role == "build" || spec.drive != nil || spec.encargo != nil {
		spec.gitDir, err = runGitDir(ctx, wt)
		if err != nil {
			return spec, refused("worktree", err.Error())
		}
	}
	spec.prepared = true
	spec.Log, err = filepath.Abs(spec.Log)
	if err != nil {
		return spec, refused("log", err.Error())
	}
	return spec, nil
}

func runGitDir(ctx context.Context, worktree string) (string, error) {
	dir, err := gitx.Principal(ctx, worktree, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(dir)
}

// RunAgent admits and supervises one headless command.
func RunAgent(spec RunSpec, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	s, err := openRunStore()
	if err != nil {
		return 1, err
	}
	return s.runAgent(context.Background(), spec, stdin, stdout, stderr)
}

func (s runStore) runAgent(ctx context.Context, spec RunSpec, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	signals := make(chan os.Signal, 2)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(signals)

	var err error
	s.limits, err = limits.Load(limits.DefaultPath())
	if err != nil {
		return 1, refused("capacity", err.Error())
	}
	spec, err = s.prepare(ctx, spec)
	if err != nil {
		return 1, err
	}
	if err := subreaper(); err != nil {
		return 1, refused("supervisor", err.Error())
	}

	s.signals = signals
	a, err := s.admit(ctx, spec, stdin)
	if err != nil {
		return 1, err
	}
	defer a.close()
	if spec.encargo != nil {
		defer spec.encargo.arrancar(signals)()
	}
	fmt.Fprintf(stdout, "run %s pid %d\n", a.start.Op, a.agent.PID)
	if a.scope == "" {
		fmt.Fprintf(stderr, "warning: no systemd scope, this run may be outside %s\n", a.slice)
	}
	if a.start.Datos["log_ephemeral"] == true {
		fmt.Fprintf(stderr, "warning: temporary log %s may be removed\n", spec.Log)
	}
	return s.supervise(a, signals)
}

type RunRow struct {
	Op, Ticket, Role, Provider, Branch, State, Result, Code string
	Attempt                                                 int
}

func ListRuns() ([]RunRow, error) {
	s, err := openRunStore()
	if err != nil {
		return nil, err
	}
	return s.list()
}

func (s runStore) list() ([]RunRow, error) {
	runs, err := s.readRuns()
	if err != nil {
		return nil, err
	}
	var rows []RunRow
	for _, r := range runs {
		row := RunRow{Op: r.start.Op, Ticket: dataString(r.start, "ticket"), Attempt: r.start.Intento, Role: dataString(r.start, "role"),
			Provider: r.start.Actor, Branch: dataString(r.start, "branch"), State: "unknown"}
		switch {
		case r.end != nil:
			row.State, row.Result = "ended", r.end.Resultado
			if code, ok := r.end.Datos["exit_code"].(float64); ok {
				row.Code = strconv.Itoa(int(code))
			} else if num := dataInt(r.end.Datos, "signal"); num > 0 {
				row.Code = strconv.Itoa(128 + num)
			}
		case sysinfo.Vivo(r.agent()) && (r.supervisor().PID == 0 || sysinfo.Vivo(r.supervisor())):
			row.State = "alive"
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func namedRun(runs []recordedRun, op string) (recordedRun, error) {
	for _, r := range runs {
		if r.start.Op == op {
			return r, nil
		}
	}
	return recordedRun{}, refused("run", "unknown operation "+op)
}

func relativeTo(path, root string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
