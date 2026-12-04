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

	"orq/internal/config"
	"orq/internal/diario"
	"orq/internal/sysinfo"
	"orq/internal/vida"
)

type activeRun struct {
	spec              RunSpec
	start             diario.Evento
	agent, supervisor sysinfo.ProcesoID
	question          questionSnapshot
	scope, contract   string
	cmd               *exec.Cmd
	log               *os.File
	branchLock        *os.File
}

func (a *activeRun) close() {
	_ = a.log.Close()
	if a.branchLock != nil {
		_ = a.branchLock.Close()
	}
}

func (s runStore) admit(ctx context.Context, spec RunSpec, stdin io.Reader) (*activeRun, error) {
	unlock, err := s.life.Bloquear()
	if err != nil {
		return nil, err
	}
	defer unlock()

	runs, err := s.readRuns()
	if err != nil {
		return nil, err
	}
	a := &activeRun{spec: spec, start: diario.Evento{Op: diario.NuevaOp()}}
	if spec.Role == "build" {
		a.contract, err = s.ready(spec.Ticket)
		if err != nil {
			return nil, err
		}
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
		if r.sameFront(a.spec) && r.start.Intento == a.spec.Attempt {
			return refused("attempt", fmt.Sprintf("attempt %d already recorded as %s", a.spec.Attempt, r.start.Op))
		}
	}
	if a.spec.Role == "build" {
		if err := s.reconcile(a.spec, runs); err != nil {
			return err
		}
	}
	cfg, err := config.Cargar(s.root)
	if err != nil {
		return refused("capacity", err.Error())
	}
	if err := s.capacity(a.spec.Role); err != nil {
		return err
	}

	cmd, err := s.command(ctx, a.spec)
	if err != nil {
		return refused("command", err.Error())
	}
	a.log, err = openRunLog(a.spec.Log)
	if err != nil {
		return refused("log", err.Error())
	}
	if err := s.startLocked(a, cmd, cfg.Recursos.RAMPorAgenteGB, stdin); err != nil {
		_ = a.log.Close()
		return err
	}
	return nil
}

func openRunLog(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|syscall.O_NONBLOCK, 0o600)
	if err != nil {
		return nil, err
	}
	fi, err := f.Stat()
	if err == nil && !fi.Mode().IsRegular() {
		err = fmt.Errorf("expected a regular log file")
	}
	if err == nil {
		err = f.Truncate(0)
	}
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	return f, nil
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
	path := filepath.Join(dir, spec.Ticket+"-"+slug+".lock")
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

func (s runStore) capacity(role string) error {
	regs, err := vida.Leer(s.life)
	if err != nil {
		return refused("capacity", err.Error())
	}
	ps, err := sysinfo.ListProcs()
	if err != nil {
		return refused("capacity", err.Error())
	}
	var total, builders, readers int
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
		if !sysinfo.Vivo(agent) && !sysinfo.Vivo(supervisor) {
			continue
		}
		total++
		if rec.Role == "build" {
			builders++
		} else {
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
		return refused("capacity", motivo)
	}
	return runBudget(role, builders, readers)
}

func runBudget(role string, builders, readers int) error {
	if role == "build" {
		if builders >= 3 {
			return refused("budget", "3 builders are already live")
		}
		return nil
	}
	if readers >= 2 {
		return refused("budget", "2 readers are already live")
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

func (s runStore) reconcile(spec RunSpec, runs []recordedRun) error {
	var ps []sysinfo.Proc
	for _, r := range runs {
		if r.end != nil || !r.sameFront(spec) || dataString(r.start, "role") != "build" {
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
		if len(holders) > 0 {
			return refused("front-unknown", r.start.Op+": "+describeHolders(holders))
		}
		event := runEvent(r.start, "fin", "desconocido")
		event.Detalle = "reconciled"
		event.Datos = map[string]any{"ticket": spec.Ticket}
		if err := s.noteUnlessRecorded(event); err != nil {
			return err
		}
		if err := s.closeRunLife(r.start.Op); err != nil {
			return err
		}
	}
	return nil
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
	gate, err := a.startHeld(target, stdin, s.scopeAvailable())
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
			"log": spec.Log, "sandbox": mode.sandbox, "approval": mode.approval, "cmd": spec.Command, "containment": "none",
		},
	}
	if a.scope != "" {
		a.start.Datos["containment"] = "cgroup"
		a.start.Datos["scope"] = filepath.Base(a.scope)
		a.start.Datos["scope_path"] = a.scope
	}
	if relativeTo(spec.Log, os.TempDir()) {
		a.start.Datos["log_ephemeral"] = true
	}

	rec := vida.Registro{Nombre: "run-" + op, Cwd: spec.Worktree, Proposito: spec.Role + " " + spec.Ticket,
		PID: a.agent.PID, Starttime: a.agent.Starttime, Log: spec.Log, Supervisor: &a.supervisor, Role: spec.Role, RAMGB: ram, Scope: a.scope}
	if err := vida.RegistrarConCandado(s.life, rec); err != nil {
		return errors.Join(err, s.closeRunLife(op))
	}
	if err := s.noteUnlessRecorded(a.start); err != nil {
		return errors.Join(err, s.closeRunLife(op))
	}
	if _, err := gate.WriteString("run\n"); err != nil {
		end := runEvent(a.start, "fin", "fallo")
		end.Detalle = err.Error()
		end.Datos = map[string]any{"ticket": spec.Ticket, "exit_code": 1, "sandbox_observed": "unknown", "approval_observed": "unknown"}
		return errors.Join(err, s.noteUnlessRecorded(end), s.closeRunLife(op))
	}
	released = true
	return nil
}
