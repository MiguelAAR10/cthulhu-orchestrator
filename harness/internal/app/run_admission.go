package app

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"math"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"orq/internal/config"
	"orq/internal/diario"
	"orq/internal/sysinfo"
	"orq/internal/vida"
)

type activeRun struct {
	contextDigest, contextText string
	heavyLock                  *os.File
	heavyWait                  time.Duration
	heavyPending               *diario.Evento
	spec                       RunSpec
	start                      diario.Evento
	agent, supervisor          sysinfo.ProcesoID
	question                   questionSnapshot
	scope, contract, slice     string
	sinScope                   string // por qué corre sin el límite de la VM
	cmd                        *exec.Cmd
	log                        *os.File
	logOffset                  int64
	branchLock                 *os.File
}

func (a *activeRun) close() {
	_ = a.log.Close()
	if a.heavyLock != nil {
		_ = a.heavyLock.Close()
	}
	if a.branchLock != nil {
		_ = a.branchLock.Close()
	}
}

func (s runStore) admit(ctx context.Context, spec RunSpec, stdin io.Reader) (active *activeRun, err error) {
	a := &activeRun{spec: spec, start: diario.Evento{Op: diario.NuevaOp()}}
	if spec.Heavy != "" {
		waitErr := s.waitHeavy(ctx, a)
		defer func() {
			if err == nil {
				return
			}
			if a.heavyLock != nil {
				_ = a.heavyLock.Close()
			}
			if a.heavyPending != nil {
				err = errors.Join(err, s.closeHeavyWait(a, waitErr))
			}
		}()
		if waitErr != nil {
			err := fmt.Errorf("refused heavy: %w", waitErr)
			if errors.Is(waitErr, context.DeadlineExceeded) {
				err = sinCupo{err}
			}
			return nil, err
		}
	}
	unlock, err := s.life.Bloquear()
	if err != nil {
		return nil, err
	}
	defer unlock()

	// Recheck after the queue wait, before taking a writer lock for a
	// branch that might no longer be checked out.
	if (spec.Heavy != "" || spec.drive != nil || spec.encargo != nil) && spec.prepared {
		now, checkErr := s.prepare(ctx, spec)
		if checkErr != nil {
			return nil, checkErr
		}
		if now.Worktree != spec.Worktree || now.Branch != spec.Branch || now.gitDir != spec.gitDir {
			return nil, refused("worktree", "checkout changed while waiting for the heavy slot")
		}
	}
	runs, err := s.readRuns()
	if err != nil {
		return nil, err
	}
	if spec.drive != nil && len(spec.drive.job.Build) > 0 {
		if err := regularDriveTicket(s.root, spec.Ticket); err != nil {
			return nil, err
		}
	}
	if spec.encargo != nil {
		if err := spec.encargo.validar(ctx, s, spec, runs); err != nil {
			return nil, err
		}
		a.contract = spec.encargo.estado.Huella
	} else if spec.Role == "build" {
		a.contract, err = s.ready(spec.Ticket)
		if err != nil {
			return nil, err
		}
	}
	if spec.drive != nil {
		if err := s.guardDrive(ctx, spec, runs, a.contract); err != nil {
			return nil, err
		}
	}
	if spec.Role == "build" || spec.drive != nil || spec.encargo != nil {
		a.branchLock, err = s.lockBranch(spec, a.start.Op)
		if err != nil {
			return nil, err
		}
	}
	if err := s.admitLocked(ctx, a, runs, stdin); err != nil {
		if a.branchLock != nil {
			_ = a.branchLock.Close()
		}
		return nil, err
	}
	return a, nil
}

func (s runStore) admitLocked(ctx context.Context, a *activeRun, runs []recordedRun, stdin io.Reader) error {
	for _, r := range runs {
		if r.sameAttempt(a.spec) {
			return refused("attempt", fmt.Sprintf("attempt %d already recorded as %s", a.spec.Attempt, r.start.Op))
		}
	}
	if a.spec.Role == "build" {
		if a.spec.encargo == nil {
			if err := s.bindContext(ctx, a); err != nil {
				return err
			}
		}
		if err := s.reconcile(ctx, a.spec, runs); err != nil {
			return err
		}
	}
	cfg, err := config.Cargar(s.root)
	if err != nil {
		return refused("capacity", err.Error())
	}
	a.slice = cfg.Encargo.Slice
	if a.spec.encargo != nil {
		a.slice = a.spec.encargo.estado.Propuesta.Config.Slice
	}
	if err := s.capacity(a.spec); err != nil {
		return err
	}

	cmd, err := s.command(ctx, a.spec)
	if err != nil {
		return refused("command", err.Error())
	}
	if a.spec.encargo != nil {
		// Solo el motor elige estos nombres privados. Nunca anexar a un archivo de estado.
		a.log, err = os.OpenFile(a.spec.Log, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	} else {
		a.log, a.logOffset, err = s.openRunLog(a.spec.Log)
	}
	if err != nil {
		return refused("log", err.Error())
	}
	if err := s.startLocked(a, cmd, cfg.Recursos.RAMPorAgenteGB, stdin); err != nil {
		_ = a.log.Close()
		return err
	}
	return nil
}

func (s runStore) openRunLog(path string) (*os.File, int64, error) {
	state := filepath.Dir(s.journal())
	protected := fmt.Errorf("log must be outside %s and must not be the run journal", state)
	if relativeTo(path, state) {
		return nil, 0, protected
	}
	resolved, err := filepath.EvalSymlinks(path)
	if errors.Is(err, os.ErrNotExist) {
		dir, dirErr := filepath.EvalSymlinks(filepath.Dir(path))
		if dirErr != nil {
			return nil, 0, dirErr
		}
		resolved, err = filepath.Join(dir, filepath.Base(path)), nil
	}
	if err != nil {
		return nil, 0, err
	}
	stateDir, err := filepath.EvalSymlinks(state)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, 0, err
	}
	if relativeTo(resolved, state) || (stateDir != "" && relativeTo(resolved, stateDir)) {
		return nil, 0, protected
	}

	f, err := os.OpenFile(resolved, os.O_CREATE|os.O_RDWR|os.O_APPEND|syscall.O_NONBLOCK|syscall.O_NOFOLLOW, 0o600)
	if err != nil {
		return nil, 0, err
	}
	fi, err := f.Stat()
	if err == nil && !fi.Mode().IsRegular() {
		err = fmt.Errorf("expected a regular log file")
	}
	if err == nil {
		journal, statErr := os.Stat(s.journal())
		switch {
		case statErr == nil && os.SameFile(fi, journal):
			err = protected
		case statErr != nil && !errors.Is(statErr, os.ErrNotExist):
			err = statErr
		}
	}
	if err != nil {
		_ = f.Close()
		return nil, 0, err
	}
	return f, fi.Size(), nil
}

func (s runStore) lockBranch(spec RunSpec, op string) (*os.File, error) {
	dir := filepath.Join(s.root, ".orq", "runs")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	slug := url.PathEscape(spec.Branch)
	if len(slug) > 180 {
		slug = fmt.Sprintf("%.100s-%x", slug, sha256.Sum256([]byte(spec.Branch)))
	}
	repo := spec.gitDir
	if repo == "" {
		repo = spec.Worktree
	}
	path := filepath.Join(dir, fmt.Sprintf("%s-%x.lock", slug, sha256.Sum256([]byte(repo))))
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		if !errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, err
		}
		raw, readErr := os.ReadFile(path)
		if readErr != nil {
			return nil, readErr
		}
		return nil, refused("branch-locked", "held by "+strings.TrimSpace(string(raw)))
	}
	if err := f.Truncate(0); err != nil {
		_ = f.Close()
		return nil, err
	}
	if _, err := f.WriteString(op + "\n"); err != nil {
		_ = f.Close()
		return nil, err
	}
	return f, nil
}

func (s runStore) capacity(spec RunSpec) error {
	regs, err := vida.Leer(s.life)
	if err != nil {
		return refused("capacity", err.Error())
	}
	ps, err := sysinfo.ListProcs()
	if err != nil {
		return refused("capacity", err.Error())
	}
	var total, builders, readers, orquestadores int
	var reserved float64
	for _, rec := range regs {
		if !strings.HasPrefix(rec.Nombre, "run-") || rec.PID <= 0 {
			continue
		}
		agent := sysinfo.ProcesoID{PID: rec.PID, Starttime: rec.Starttime}
		var supervisor sysinfo.ProcesoID
		if rec.Supervisor != nil {
			supervisor = *rec.Supervisor
		}
		// A supervisor may die and release its slot while the agent survives.
		liveAgent := sysinfo.Vivo(agent)
		if spec.Heavy != "" && rec.Heavy != "" && liveAgent {
			return sinCupo{refused("heavy", "agent still alive: "+rec.Nombre)}
		}
		if !liveAgent && !sysinfo.Vivo(supervisor) {
			continue
		}
		total++
		switch rec.Role {
		case "build":
			builders++
		case rolOrquestador:
			orquestadores++
		default:
			readers++
		}
		reserved += remainingRAM(rec.RAMGB, ps, agent, supervisor, rec.Scope)
	}
	motivo, err := CapacidadPara(s.root, s.limits, total, Medir{Maquina: func() (sysinfo.Maquina, error) {
		m, err := s.machine()
		m.MemDisponibleGB = math.Max(0, m.MemDisponibleGB-reserved)
		return m, err
	}})
	if err != nil {
		return refused("capacity", err.Error())
	}
	if motivo != "" {
		return sinCupo{refused("capacity", motivo)}
	}
	if spec.Role == rolOrquestador {
		// No ocupa sitio de lector: si lo hiciera, dos misiones dejarían sin sitio a sus revisores.
		if orquestadores >= 2 {
			return sinCupo{refused("budget", "2 orchestrators are already live")}
		}
		return nil
	}
	return runBudget(spec.Role, builders, readers)
}

func runBudget(role string, builders, readers int) error {
	if role == "build" {
		if builders >= 3 {
			return sinCupo{refused("budget", "3 builders are already live")}
		}
		return nil
	}
	if readers >= 2 {
		return sinCupo{refused("budget", "2 readers are already live")}
	}
	return nil
}

func remainingRAM(budget float64, ps []sysinfo.Proc, agent, supervisor sysinfo.ProcesoID, scope string) float64 {
	tree, _ := runTree(ps, supervisor, scope, map[sysinfo.ProcesoID]struct{}{agent: {}})
	for _, id := range tree {
		if id != supervisor {
			budget -= sysinfo.ResidenteGB(id.PID)
		}
	}
	return math.Max(0, budget)
}

func (s runStore) reconcile(ctx context.Context, spec RunSpec, runs []recordedRun) error {
	var ps []sysinfo.Proc
	for _, r := range runs {
		if dataString(r.start, "role") != "build" || (r.end != nil && r.end.Resultado != "desconocido") ||
			!r.sameWriterFront(ctx, spec) {
			continue
		}
		if r.end == nil && sysinfo.Vivo(r.supervisor()) {
			return refused("branch-locked", "held by "+r.start.Op)
		}
		agent := r.agent()
		liveAgent := sysinfo.Vivo(agent)
		if r.end != nil && !liveAgent {
			continue
		}
		if ps == nil {
			var err error
			ps, err = sysinfo.ListProcs()
			if err != nil {
				return refused("front-unknown", r.start.Op+": "+err.Error())
			}
		}
		holders, err := runHolders(ps, dataString(r.start, "worktree"), r.scope())
		if err != nil {
			return refused("front-unknown", r.start.Op+": "+err.Error())
		}
		if liveAgent {
			holders = includeRecordedAgent(holders, ps, agent)
		}
		if len(holders) > 0 {
			return refused("front-unknown", r.start.Op+": "+describeHolders(holders))
		}
		event := runEvent(r.start, "fin", "desconocido")
		event.Detalle = "reconciled"
		event.Datos = map[string]any{"ticket": dataString(r.start, "ticket")}
		if err := s.noteUnlessRecorded(event); err != nil {
			return err
		}
		if err := s.closeRunLife(r.start.Op); err != nil {
			return err
		}
	}
	return nil
}

func includeRecordedAgent(holders, ps []sysinfo.Proc, agent sysinfo.ProcesoID) []sysinfo.Proc {
	for _, p := range holders {
		if p.PID == agent.PID && p.Starttime == agent.Starttime {
			return holders
		}
	}
	for _, p := range ps {
		if p.PID == agent.PID && p.Starttime == agent.Starttime {
			return append(holders, p)
		}
	}
	return append(holders, sysinfo.Proc{PID: agent.PID, Starttime: agent.Starttime, Comm: "recorded agent"})
}

func (s runStore) closeRunLife(op string) error {
	regs, err := vida.Leer(s.life)
	if err != nil {
		return err
	}
	for _, r := range regs {
		if r.Nombre == "run-"+op {
			return vida.CerrarConCandado(s.life, r.Nombre)
		}
	}
	return nil
}

func (s runStore) startLocked(a *activeRun, target *exec.Cmd, ram float64, stdin io.Reader) error {
	if a.spec.Role == "build" {
		a.question = snapshotQuestion(a.spec.Worktree)
	}
	var err error
	a.supervisor, err = sysinfo.Identidad(os.Getpid())
	if err != nil {
		return err
	}
	var gate *os.File
	if s.sinSlice {
		gate, err = a.startShell(target, stdin, "")
	} else {
		gate, err = a.startInSlice(target, stdin)
	}
	if err != nil {
		return refused("command", err.Error())
	}
	released := false
	defer func() {
		_ = gate.Close()
		if !released {
			_ = a.cmd.Process.Kill()
			_ = a.cmd.Wait()
		}
	}()

	spec := a.spec
	op := a.start.Op
	mode := declaredMode(spec)
	a.start = diario.Evento{
		Op: op, Tipo: "lanzamiento", Paso: "inicio", Actor: spec.Provider, Intento: spec.Attempt,
		Datos: map[string]any{
			"ticket": spec.Ticket, "role": spec.Role, "branch": spec.Branch, "worktree": spec.Worktree, "pid": a.agent.PID,
			"starttime": a.agent.Starttime, "supervisor_pid": a.supervisor.PID, "supervisor_starttime": a.supervisor.Starttime,
			"log": spec.Log, "log_offset": a.logOffset, "sandbox": mode.sandbox, "approval": mode.approval, "cmd": spec.Command, "containment": "none",
		},
	}
	if spec.encargo != nil {
		a.start.Datos["encargo"] = spec.encargo.estado.Huella
		a.start.Datos["candidate"] = spec.encargo.estado.head()
	}
	if a.contextDigest != "" {
		a.start.Datos["context_sha256"] = a.contextDigest
	}
	if spec.drive != nil {
		a.start.Datos["workflow_id"] = spec.drive.id
		a.start.Datos["candidate"] = spec.drive.head
		if c := spec.drive.capture; c != nil {
			a.start.Datos["business_base"] = c.base
			a.start.Datos["task"] = spec.drive.job.Task
			a.start.Datos["revision"] = spec.drive.job.Revision
		}
	}
	if spec.Heavy != "" {
		a.start.Datos["heavy"] = spec.Heavy
		a.start.Datos["critical"] = spec.Critical
		a.start.Datos["heavy_wait_ms"] = a.heavyWait.Milliseconds()
	}
	if spec.gitDir != "" {
		a.start.Datos["git_dir"] = spec.gitDir
	}
	if a.scope != "" {
		a.start.Datos["containment"] = "cgroup"
		a.start.Datos["scope"] = filepath.Base(a.scope)
		a.start.Datos["scope_path"] = a.scope
	}
	if a.sinScope != "" {
		a.start.Datos["containment_note"] = "sin systemd de usuario, sin tope de cgroup: " + a.sinScope
	}
	if relativeTo(spec.Log, os.TempDir()) {
		a.start.Datos["log_ephemeral"] = true
	}

	rec := vida.Registro{Nombre: "run-" + op, Cwd: spec.Worktree, Proposito: spec.Role + " " + spec.Ticket,
		PID: a.agent.PID, Starttime: a.agent.Starttime, Log: spec.Log, Supervisor: &a.supervisor, Role: spec.Role, Heavy: spec.Heavy, RAMGB: ram, Scope: a.scope}
	if err := vida.RegistrarConCandado(s.life, rec); err != nil {
		return errors.Join(err, s.closeRunLife(op))
	}
	if err := s.noteUnlessRecorded(a.start); err != nil {
		return errors.Join(err, s.closeRunLife(op))
	}
	a.heavyPending = nil // The recorded launch now owns the terminal event.
	if err := s.releaseCommand(op, gate); err != nil {
		end := runEvent(a.start, "fin", "fallo")
		end.Detalle = err.Error()
		end.Datos = map[string]any{"ticket": spec.Ticket, "released": false, "interrupted": errors.Is(err, errRunInterrupted), "sandbox_observed": "unknown", "approval_observed": "unknown"}
		return errors.Join(err, s.noteUnlessRecorded(end), s.closeRunLife(op))
	}
	released = true
	return nil
}

var errRunInterrupted = errors.New("run interrupted")

// Writing run to the held shell is the release point. A cancellation
// observed before that write leaves the target unexecuted. Later arrivals
// can race with the write and must be treated as possibly effective.
func (s runStore) releaseCommand(op string, gate *os.File) error {
	current, err := s.currentRun(op)
	if err != nil {
		return err
	}
	if current.cancelled {
		return fmt.Errorf("%w before release by cancel", errRunInterrupted)
	}
	// Inspect the bounded queue including an interrupt following a hangup.
	for range cap(s.signals) {
		select {
		case sig, ok := <-s.signals:
			if !ok {
				break
			}
			if sig == syscall.SIGHUP {
				continue
			}
			return fmt.Errorf("%w before release by %v", errRunInterrupted, sig)
		default:
		}
		break
	}
	_, err = gate.WriteString("run\n")
	return err
}
