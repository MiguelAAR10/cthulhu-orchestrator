package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"orq/internal/sandbox"
	"orq/internal/sysinfo"
	"orq/internal/vida"
)

var ( // solo las pruebas los cambian
	runTermGrace    = 120 * time.Millisecond
	runCleanupLimit = 800 * time.Millisecond
)

const (
	runPoll = 15 * time.Millisecond
	// Con la máquina cargada systemd tarda. Al agotarse, el agente no se lanza.
	runScopeLimit = 15 * time.Second
)

func subreaper() error {
	const prSetChildSubreaper = 36
	_, _, err := syscall.Syscall6(syscall.SYS_PRCTL, prSetChildSubreaper, 1, 0, 0, 0, 0)
	if err != 0 {
		return err
	}
	return nil
}

func (s runStore) command(ctx context.Context, spec RunSpec) (*exec.Cmd, error) {
	if !spec.Box {
		cmd := exec.Command(spec.Command[0], spec.Command[1:]...)
		return cmd, cmd.Err
	}
	tickets := filepath.Join(s.root, "tickets")
	if _, err := os.Stat(tickets); os.IsNotExist(err) {
		tickets = ""
	} else if err != nil {
		return nil, err
	}
	box, args, err := sandbox.Builder(spec.Worktree, tickets, spec.Command)
	if err != nil {
		return nil, err
	}
	return sandbox.Command(ctx, box, args...)
}

func scopeName(op string) string { return "orq-run-" + op + ".scope" }

// sinSystemdUsuario dice por qué no hay systemd de usuario, o vacío si lo hay. Solo cuenta lo
// que no cambia de un lanzamiento a otro: los comandos y el socket del gestor de usuario. Un
// systemd que existe pero falla no es ausencia: entonces no se lanza nada. Las pruebas lo cambian.
var sinSystemdUsuario = func() string {
	for _, bin := range []string{"systemd-run", "systemctl"} {
		if _, err := exec.LookPath(bin); err != nil {
			return "no hay " + bin + " en el PATH"
		}
	}
	runtime := os.Getenv("XDG_RUNTIME_DIR")
	if runtime == "" {
		runtime = fmt.Sprintf("/run/user/%d", os.Getuid())
	}
	if _, err := os.Stat(filepath.Join(runtime, "systemd", "private")); err != nil {
		return "no hay gestor de systemd de usuario (" + filepath.Join(runtime, "systemd", "private") + ")"
	}
	return ""
}

// startInSlice pone el agente en el límite de la VM. Donde no hay systemd de usuario (un
// contenedor, la CI) lo lanza directo, en su propia sesión y grupo de procesos, sin el tope de
// cgroup, y lo anota en el lanzamiento. Si systemd de usuario existe y no puede poner el
// scope, no se lanza nada.
func (a *activeRun) startInSlice(target *exec.Cmd, stdin io.Reader) (*os.File, error) {
	if motivo := sinSystemdUsuario(); motivo != "" {
		gate, err := a.startShell(target, stdin, "")
		if err == nil {
			a.sinScope = motivo
		}
		return gate, err
	}
	gate, err := a.startInScope(target, stdin)
	if err == nil {
		return gate, nil
	}
	// Lo que dijo systemd-run queda en el log de este intento.
	detalle := make([]byte, 300)
	n, _ := a.log.ReadAt(detalle, a.logOffset)
	return nil, fmt.Errorf("no se lanzó: systemd no pudo ponerlo en %s (%w) %s", a.slice, err, strings.TrimSpace(string(detalle[:n])))
}

func (a *activeRun) startInScope(target *exec.Cmd, stdin io.Reader) (*os.File, error) {
	name := scopeName(a.start.Op)
	gate, err := a.startShell(target, stdin, name)
	if err != nil {
		return nil, err
	}
	deadline := time.Now().Add(runScopeLimit)
	for time.Now().Before(deadline) && sysinfo.Vivo(a.agent) {
		path := sysinfo.Cgroup(a.agent.PID)
		if filepath.Base(path) == name {
			a.scope = path
			return gate, nil
		}
		time.Sleep(runPoll)
	}
	_ = gate.Close()
	_ = a.cmd.Process.Kill()
	_ = a.cmd.Wait()
	return nil, errors.New("transient scope did not start")
}

func (a *activeRun) startShell(target *exec.Cmd, stdin io.Reader, scope string) (*os.File, error) {
	// exec preserves the PID and start time. EOF leaves the launch unperformed
	// if the supervisor dies before it finishes writing the admission records.
	args := []string{"/bin/sh", "-c", `IFS= read -r start <&3 || exit 1; exec 3<&-; exec "$@"`, "orq-run"}
	if scope != "" {
		prefix := []string{"systemd-run", "--user", "--scope", "--quiet", "--unit", scope}
		if a.slice != "" {
			prefix = append(prefix, "--slice="+a.slice)
		}
		args = append(append(prefix, "--"), args...)
	}
	if target.Env != nil && a.contextText == "" {
		args = append(args, "/usr/bin/env", "-i")
		args = append(args, withoutBusinessContext(target.Env)...)
	}
	args = append(args, target.Path)
	args = append(args, target.Args[1:]...)

	read, gate, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	defer read.Close()
	cmd := exec.Command(args[0], args[1:]...)
	// A new attempt must never inherit another task’s context.
	if _, ok := os.LookupEnv("ORQ_BUSINESS_CONTEXT"); ok {
		cmd.Env = withoutBusinessContext(os.Environ())
	}
	if a.contextText != "" {
		// A boxed launch starts the gate itself with only the sandbox environment.
		// Never put the selection in the command line, including before release.
		base := target.Env
		if base == nil {
			base = os.Environ()
		}
		cmd.Env = withoutBusinessContext(base)
		cmd.Env = append(cmd.Env, "ORQ_BUSINESS_CONTEXT="+a.contextText)
	}
	cmd.Dir, cmd.Stdin, cmd.Stdout, cmd.Stderr = a.spec.Worktree, stdin, a.log, a.log
	if o := a.spec.encargo; o != nil {
		cmd.Env = o.entorno(a.spec.Role)
		if a.spec.Role == "review" {
			cmd.Stdout = io.MultiWriter(o, a.log)
			cmd.WaitDelay = runCleanupLimit
		}
	}
	if d := a.spec.drive; d != nil && d.capture != nil {
		cmd.Stdout = d.capture
		cmd.WaitDelay = runCleanupLimit
	}
	cmd.ExtraFiles = []*os.File{read}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		_ = gate.Close()
		return nil, err
	}
	id, err := sysinfo.Identidad(cmd.Process.Pid)
	if err != nil {
		_ = gate.Close()
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return nil, err
	}
	a.cmd, a.agent = cmd, id
	return gate, nil
}

func (s runStore) supervise(a *activeRun, signals <-chan os.Signal) (int, error) {
	wait := make(chan error, 1)
	go func() { wait <- a.cmd.Wait() }()
	forced := false
	var completed, stopErr error
loop:
	for {
		select {
		case completed = <-wait:
			break loop
		case sig, ok := <-signals:
			if !ok {
				signals = nil
				continue
			}
			if sig == syscall.SIGHUP {
				continue
			}
			forced = true
			stopErr = stopRunTree(a.supervisor, a.scope, sig.(syscall.Signal))
			select {
			case completed = <-wait:
			case <-time.After(runPoll):
				_ = sysinfo.Senalar(a.agent, syscall.SIGKILL)
				completed = <-wait
			}
			break loop
		}
	}
	cleanupErr := stopRunTree(a.supervisor, a.scope, syscall.SIGKILL)
	reapRunChildren()
	ps, err := sysinfo.ListProcs()
	var holders []sysinfo.Proc
	if err == nil {
		holders, err = runHolders(ps, a.spec.Worktree, a.scope)
	}
	cleanupErr = errors.Join(stopErr, cleanupErr, err)
	if len(holders) > 0 {
		cleanupErr = errors.Join(cleanupErr, refused("holders", describeHolders(holders)))
	}
	return s.finish(a, completed, cleanupErr, forced)
}

func (s runStore) finish(a *activeRun, completed, cleanupErr error, forced bool) (int, error) {
	code := 0
	end := runEvent(a.start, "fin", "ok")
	end.Datos = map[string]any{"ticket": a.spec.Ticket, "released": true}
	if a.cmd != nil && a.cmd.ProcessState != nil {
		state := a.cmd.ProcessState
		end.Datos["cpu_ms"] = (state.UserTime() + state.SystemTime()).Milliseconds()
		if usage, ok := state.SysUsage().(*syscall.Rusage); ok {
			end.Datos["max_rss_kib"] = usage.Maxrss
		}
	}
	if a.spec.drive != nil && completed == nil && !forced && cleanupErr == nil {
		head, err := driveHead(context.Background(), a.spec)
		if err != nil {
			cleanupErr = err
		} else {
			end.Datos["candidate"] = head
			if c := a.spec.drive.capture; c != nil {
				cleanupErr = c.save(a.start.Op, a.spec.drive.job, end.Datos)
			}
		}
	}
	mode, quota := readRunLog(a.log, a.logOffset)
	renovada := false
	if o := a.spec.encargo; o != nil {
		renovada = o.renovar.Load()
		if a.spec.Provider == "claude" {
			anotarContexto(end.Datos, s.medirContexto(a.spec.Log), renovada)
		}
		if a.spec.Role == rolOrquestador && !strings.Contains(quota, `"type":"result"`) && strings.HasPrefix(quota, "{") {
			quota = "" // es la conversación, que puede hablar de cualquier cosa
		}
	}
	end.Datos["sandbox_observed"], end.Datos["approval_observed"] = mode.sandbox, mode.approval
	if quota != "" {
		end.Datos["error_class"] = quota
	}
	var exit *exec.ExitError
	if errors.As(completed, &exit) {
		status := exit.Sys().(syscall.WaitStatus)
		code = status.ExitStatus()
		if status.Signaled() {
			code = 128 + int(status.Signal())
			end.Datos["signal"] = int(status.Signal())
		}
	} else if completed != nil {
		code = 1
	}
	if _, signaled := end.Datos["signal"]; !signaled {
		end.Datos["exit_code"] = code
	}

	unlock, err := s.life.Bloquear()
	if err != nil {
		return max(code, 1), errors.Join(cleanupErr, err)
	}
	defer unlock()
	// Cancellation may have reached the journal while we waited for the
	// child or the lock, even if the signal lost the race with Wait.
	current, readErr := s.currentRun(a.start.Op)
	cleanupErr = errors.Join(cleanupErr, readErr, s.closeRunLife(a.start.Op))
	if forced && !renovada || current.cancelled {
		end.Datos["interrupted"] = true
		cleanupErr = errors.Join(fmt.Errorf("%w after release, effects may persist", errRunInterrupted), cleanupErr)
	}
	if code != 0 && !renovada || cleanupErr != nil {
		end.Resultado = "fallo"
	}
	if cleanupErr != nil {
		delete(end.Datos, "candidate")
		end.Detalle = cleanupErr.Error()
		code = max(code, 1)
	}
	if code == 75 && cleanupErr == nil && a.spec.Role == "build" && a.spec.encargo == nil {
		if path, kind := runQuestion(a.spec.Worktree, a.contract, a.question); kind != "" {
			end.Resultado = "question"
			end.Datos["question"], end.Datos["kind"] = path, kind
		}
	}
	if err := s.noteUnlessRecorded(end); err != nil {
		return max(code, 1), errors.Join(cleanupErr, err)
	}
	return code, cleanupErr
}

func reapRunChildren() {
	for {
		n, err := syscall.Wait4(-1, nil, syscall.WNOHANG, nil)
		if err != nil || n <= 0 {
			return
		}
	}
}

func stopRunTree(root sysinfo.ProcesoID, scope string, first syscall.Signal) error {
	known := make(map[sysinfo.ProcesoID]struct{})
	var freezeErr error
	if root.PID != os.Getpid() {
		// With no subreaper left, preserve parentage until every known process
		// has stopped forking. Killing a parent first would lose its new children.
		freezeErr = freezeRunTree(root, scope, known)
		for id := range known {
			_ = sysinfo.Senalar(id, syscall.SIGKILL)
		}
		first = syscall.SIGKILL
	}
	started := time.Now()
	empty := false
	for {
		ps, err := sysinfo.ListProcs()
		if err != nil {
			return err
		}
		owned, scopeErr := runTree(ps, root, scope, known)
		if len(owned) == 0 && empty {
			return errors.Join(freezeErr, scopeErr)
		}
		empty = len(owned) == 0
		elapsed := time.Since(started)
		sig := first
		if elapsed >= runTermGrace {
			sig = syscall.SIGKILL
		}
		for _, id := range owned {
			if _, seen := known[id]; !seen || sig == syscall.SIGKILL {
				_ = sysinfo.Senalar(id, sig)
			}
			known[id] = struct{}{}
		}
		if elapsed >= runCleanupLimit && !empty { // vacío, falta solo la segunda lectura que lo confirma
			return fmt.Errorf("could not stop %d owned processes", len(owned))
		}
		time.Sleep(runPoll)
	}
}

func freezeRunTree(root sysinfo.ProcesoID, scope string, known map[sysinfo.ProcesoID]struct{}) error {
	deadline := time.Now().Add(runCleanupLimit)
	for {
		ps, err := sysinfo.ListProcs()
		if err != nil {
			return err
		}
		owned, scopeErr := runTree(ps, root, scope, known)
		stopped := make(map[sysinfo.ProcesoID]bool)
		for _, p := range ps {
			if p.State == "T" || p.State == "t" {
				stopped[sysinfo.ProcesoID{PID: p.PID, Starttime: p.Starttime}] = true
			}
		}
		allStopped := true
		for _, id := range owned {
			known[id] = struct{}{}
			if !stopped[id] {
				allStopped = false
				_ = sysinfo.Senalar(id, syscall.SIGSTOP)
			}
		}
		if allStopped {
			return scopeErr
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("could not freeze the process tree for pid %d", root.PID)
		}
		time.Sleep(runPoll)
	}
}

func runTree(ps []sysinfo.Proc, root sysinfo.ProcesoID, scope string, known map[sysinfo.ProcesoID]struct{}) ([]sysinfo.ProcesoID, error) {
	wanted := make(map[int]bool)
	for id := range known {
		if sysinfo.Vivo(id) {
			wanted[id.PID] = true
			for _, p := range sysinfo.Descendientes(ps, id.PID) {
				wanted[p.PID] = true
			}
		}
	}
	if sysinfo.Vivo(root) {
		if root.PID != os.Getpid() {
			wanted[root.PID] = true
		}
		for _, p := range sysinfo.Descendientes(ps, root.PID) {
			wanted[p.PID] = true
		}
	}
	var scopeErr error
	if scope != "" {
		var members []int
		members, scopeErr = sysinfo.MiembrosCgroup(scope)
		for _, pid := range members {
			wanted[pid] = true
		}
	}
	var ids []sysinfo.ProcesoID
	for _, p := range ps {
		if !wanted[p.PID] || p.PID == os.Getpid() {
			continue
		}
		id := sysinfo.ProcesoID{PID: p.PID, Starttime: p.Starttime}
		if sysinfo.Vivo(id) {
			ids = append(ids, id)
		}
	}
	return ids, scopeErr
}

func runHolders(ps []sysinfo.Proc, dir, scope string) ([]sysinfo.Proc, error) {
	if !filepath.IsAbs(dir) {
		return nil, fmt.Errorf("invalid recorded worktree %q", dir)
	}
	holders := sysinfo.Retienen(ps, dir)
	if scope == "" {
		return holders, nil
	}
	pids, err := sysinfo.MiembrosCgroup(scope)
	if err != nil {
		return nil, err
	}
	seen := make(map[int]bool)
	for _, p := range holders {
		seen[p.PID] = true
	}
	members := make(map[int]bool)
	for _, pid := range pids {
		members[pid] = true
	}
	for _, p := range ps {
		if !seen[p.PID] && members[p.PID] && sysinfo.Vivo(sysinfo.ProcesoID{PID: p.PID, Starttime: p.Starttime}) {
			holders = append(holders, p)
		}
	}
	return holders, nil
}

func describeHolders(holders []sysinfo.Proc) string {
	names := make([]string, 0, len(holders))
	for _, p := range holders {
		names = append(names, fmt.Sprintf("%d %s", p.PID, p.Comm))
	}
	return strings.Join(names, ", ")
}

func CancelRun(op string) (string, error) {
	s, err := openRunStore()
	if err != nil {
		return "", err
	}
	runs, err := s.readRuns()
	if err != nil {
		return "", err
	}
	r, err := namedRun(runs, op)
	if err != nil {
		return "", err
	}
	if r.end != nil && !sysinfo.Vivo(r.agent()) {
		return "already ended " + op, nil
	}
	if err := s.stopRecorded(r); err != nil {
		return "", err
	}

	// The request may have arrived after the supervisor decided its result.
	// Only an acknowledged interruption counts, not the request alone.
	current, err := s.currentRun(op)
	if err != nil {
		return "", err
	}
	if current.end != nil && current.end.Datos["interrupted"] != true {
		return "already ended " + op, nil
	}
	dir := dataString(r.start, "worktree")
	ps, err := sysinfo.ListProcs()
	if err != nil {
		return "", err
	}
	holders, err := runHolders(ps, dir, r.scope())
	if err != nil {
		return "", err
	}
	if len(holders) > 0 {
		return "", refused("holders", describeHolders(holders))
	}
	return fmt.Sprintf("cancelled %s: 0 processes hold %s", op, dir), nil
}

func (s runStore) stopRecorded(r recordedRun) error {
	sup := r.supervisor()
	if sysinfo.Vivo(sup) {
		// Publish the request first. Waiting for the admission lock here
		// would make cancellation invisible until after command release.
		current, err := s.currentRun(r.start.Op)
		if err != nil {
			return err
		}
		if current.end != nil {
			return nil
		}
		if !current.cancelled {
			event := runEvent(current.start, "cancel", "")
			event.Actor = "run cancel"
			if err := s.noteUnlessRecorded(event); err != nil {
				return err
			}
		}
		// A batch reuses its supervisor PID. Serialize signalling against
		// finish so a stale cancellation cannot hit the next command.
		unlock, err := s.life.Bloquear()
		if err != nil {
			return err
		}
		current, err = s.currentRun(r.start.Op)
		if err == nil && current.end == nil {
			err = s.signalRecordedLocked(current)
		}
		unlock()
		if err != nil && !errors.Is(err, os.ErrProcessDone) {
			return err
		}
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) && sysinfo.Vivo(sup) {
			runs, err := s.readRuns()
			if err != nil {
				return err
			}
			current, err := namedRun(runs, r.start.Op)
			if err != nil {
				return err
			}
			if current.end != nil {
				return nil
			}
			time.Sleep(runPoll)
		}
		if sysinfo.Vivo(sup) {
			return refused("supervisor", "cleanup is still in progress for "+r.start.Op)
		}
	}
	if agent := r.agent(); sysinfo.Vivo(agent) {
		return stopRunTree(agent, r.scope(), syscall.SIGTERM)
	}
	current, err := s.currentRun(r.start.Op)
	if err != nil {
		return err
	}
	if current.end == nil {
		return refused("supervisor", "missing outcome for "+r.start.Op)
	}
	return nil
}

// An open journal entry alone does not prove ownership: appending fin may
// have failed and a drive batch can reuse the same supervisor for another job.
// Check both identities under the same lock as admission and retirement.
func (s runStore) signalRecordedLocked(r recordedRun) error {
	regs, err := vida.Leer(s.life)
	if err != nil {
		return err
	}
	sup, agent := r.supervisor(), r.agent()
	owned := false
	for _, reg := range regs {
		if reg.Supervisor == nil || *reg.Supervisor != sup {
			continue
		}
		if reg.Nombre != "run-"+r.start.Op || reg.PID != agent.PID || reg.Starttime != agent.Starttime {
			return refused("supervisor", "conflicting reservation for "+r.start.Op)
		}
		owned = true
	}
	if !owned {
		return refused("supervisor", "missing reservation for "+r.start.Op)
	}
	return sysinfo.Senalar(sup, syscall.SIGTERM)
}
