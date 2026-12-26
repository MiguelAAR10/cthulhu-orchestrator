package app

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"orq/internal/diario"
	"orq/internal/sysinfo"
	"orq/internal/vida"
)

func runTestStore(t *testing.T, gb float64) runStore {
	t.Setenv("ORQ_NOMBRE", "orq2")
	t.Helper()
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".orq"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".orq", "config.json"), []byte(`{"owner":"Miguel","recursos":{"ram_por_agente_gb":1,"reserva_ram_gb":0,"cpu_por_agente":1,"reserva_cpus":0,"carga_max":1},"encargo":{"revisor_mismo_proveedor":true}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	return runStore{
		root:     root,
		life:     vida.Entorno{Raiz: t.TempDir(), Ahora: time.Now},
		machine:  func() (sysinfo.Maquina, error) { return sysinfo.Maquina{MemDisponibleGB: gb, CPUs: 16}, nil },
		sinSlice: true,
	}
}

func runTestSpec(t *testing.T, s runStore, ticket, branch, role string, attempt int) RunSpec {
	t.Helper()
	return RunSpec{Ticket: ticket, Branch: branch, Attempt: attempt, Role: role, Provider: "codex",
		Worktree: s.root, Log: filepath.Join(t.TempDir(), "run.log"), Command: []string{"sleep", "30"}}
}

func runTestAdmit(t *testing.T, s runStore, spec RunSpec) *activeRun {
	t.Helper()
	a, err := s.admit(context.Background(), spec, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = a.cmd.Process.Kill()
		_ = a.cmd.Wait()
		a.close()
	})
	return a
}

func runCheckRefusal(t *testing.T, err error, guard string) {
	t.Helper()
	if err == nil || !strings.HasPrefix(err.Error(), "refused "+guard+":") {
		t.Fatalf("wanted refusal %s, got %v", guard, err)
	}
}

func TestRunAdmiteUnoConCapacidadUno(t *testing.T) {
	s := runTestStore(t, 1.6)
	other := runTestStore(t, 1.6)
	other.life = s.life
	type admission struct {
		active *activeRun
		err    error
	}
	results := make(chan admission, 2)
	for _, store := range []runStore{s, other} {
		spec := runTestSpec(t, store, "01", "topic", "scout", 1)
		go func() {
			a, err := store.admit(context.Background(), spec, nil)
			results <- admission{a, err}
		}()
	}
	admitted := 0
	for range 2 {
		r := <-results
		if r.err != nil {
			runCheckRefusal(t, r.err, "capacity")
			continue
		}
		admitted++
		defer r.active.close()
		defer r.active.cmd.Wait()
		defer r.active.cmd.Process.Kill()
	}
	if admitted != 1 {
		t.Fatalf("%d admissions", admitted)
	}
}

func TestRunReservaElPresupuestoDeLosVivos(t *testing.T) {
	s := runTestStore(t, 1.6)
	runTestAdmit(t, s, runTestSpec(t, s, "01", "a", "scout", 1))
	_, err := s.admit(context.Background(), runTestSpec(t, s, "01", "b", "review", 1), nil)
	runCheckRefusal(t, err, "capacity")
}

func TestRunPresupuestoTresBuildersDosLectores(t *testing.T) {
	s := runTestStore(t, 24)
	runTestTicket(t, s)
	for i := 1; i <= 3; i++ {
		spec := runTestSpec(t, s, "01", fmt.Sprintf("topic%d", i), "build", 1)
		spec.Worktree = t.TempDir()
		runTestAdmit(t, s, spec)
	}
	_, err := s.admit(context.Background(), runTestSpec(t, s, "01", "extra", "build", 1), nil)
	runCheckRefusal(t, err, "budget")
	runTestAdmit(t, s, runTestSpec(t, s, "01", "review", "review", 1))
	runTestAdmit(t, s, runTestSpec(t, s, "01", "scout", "scout", 1))
	_, err = s.admit(context.Background(), runTestSpec(t, s, "01", "plan", "plan", 1), nil)
	runCheckRefusal(t, err, "budget")
	s.machine = func() (sysinfo.Maquina, error) {
		return sysinfo.Maquina{MemDisponibleGB: 24, CPUs: 16, Carga1: 25}, nil
	}
	for _, role := range []string{"build", "review", "scout", "exam", "plan"} {
		_, err := s.admit(context.Background(), runTestSpec(t, s, "01", "load-"+role, role, 1), nil)
		runCheckRefusal(t, err, "capacity")
	}
}

func runTestTicket(t *testing.T, s runStore) {
	t.Helper()
	raw, err := os.ReadFile("../../../tickets/01-mission-control-tui.md")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(s.root, "tickets")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "01-mission-control-tui.md"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
}

func runTestUnfinished(t *testing.T, s runStore, worktree string) {
	t.Helper()
	event := diario.Evento{Tipo: "lanzamiento", Paso: "inicio", Op: "dead", Intento: 1, Actor: "codex",
		Datos: map[string]any{"ticket": "01", "role": "build", "branch": "topic", "worktree": worktree, "pid": os.Getpid(), "starttime": 1}}
	if err := diario.Anotar(s.journal(), event); err != nil {
		t.Fatal(err)
	}
}

func TestRunIntentoAnteriorSinFinalQuedaDesconocido(t *testing.T) {
	s := runTestStore(t, 2)
	runTestUnfinished(t, s, s.root)
	rs, err := s.list()
	if err != nil || len(rs) != 1 || rs[0].State != "unknown" || rs[0].Result != "" {
		t.Fatalf("list: %+v, %v", rs, err)
	}
}

func TestRunFrenteDesconocidoBloqueaHastaReconciliar(t *testing.T) {
	s := runTestStore(t, 2)
	runTestTicket(t, s)
	runTestUnfinished(t, s, s.root)
	if err := vida.Registrar(s.life, vida.Registro{Nombre: "run-dead", PID: os.Getpid(), Starttime: 1}); err != nil {
		t.Fatal(err)
	}
	holder := exec.Command("sleep", "30")
	holder.Dir = s.root
	if err := holder.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = holder.Process.Kill(); _ = holder.Wait() })
	spec := runTestSpec(t, s, "01", "topic", "build", 2)
	_, err := s.admit(context.Background(), spec, nil)
	runCheckRefusal(t, err, "front-unknown")
	_ = holder.Process.Kill()
	_ = holder.Wait()
	runTestAdmit(t, s, spec)
	evs, err := diario.Leer(s.journal())
	if err != nil || len(evs) != 3 || evs[1].Resultado != "desconocido" || evs[1].Detalle != "reconciled" {
		t.Fatalf("reconciliation: %+v, %v", evs, err)
	}
	if regs, err := vida.Leer(s.life); err != nil || len(regs) != 1 || regs[0].Nombre == "run-dead" {
		t.Fatalf("life records after reconciliation: %+v, %v", regs, err)
	}
}

func TestRunContencionCgroupEsOpcional(t *testing.T) {
	s := runTestStore(t, 2)
	runTestAdmit(t, s, runTestSpec(t, s, "01", "topic", "scout", 1))
	evs, err := diario.Leer(s.journal())
	if err != nil || len(evs) != 1 || evs[0].Datos["containment"] != "none" {
		t.Fatalf("containment: %+v, %v", evs, err)
	}
}

func TestRunNoRepiteEscritorNiIntento(t *testing.T) {
	s := runTestStore(t, 8)
	runTestTicket(t, s)
	spec := runTestSpec(t, s, "01", "a/b", "build", 1)
	r := runTestAdmit(t, s, spec)
	for _, provider := range []string{"codex", "agy"} {
		other := spec
		other.Attempt = 2
		other.Provider = provider
		_, err := s.admit(context.Background(), other, nil)
		runCheckRefusal(t, err, "branch-locked")
		if !strings.Contains(err.Error(), r.start.Op) {
			t.Fatalf("lock holder absent from %v", err)
		}
	}
	// The filename for a literal percent sequence must differ from the escaped slash.
	for _, branch := range []string{"a%2Fb", strings.Repeat("long/", 70) + "topic"} {
		other := runTestSpec(t, s, "01", branch, "build", 1)
		other.Worktree = t.TempDir()
		runTestAdmit(t, s, other)
	}
	_ = r.cmd.Process.Kill()
	_ = r.cmd.Wait()
	r.close()
	_, err := s.admit(context.Background(), spec, nil)
	runCheckRefusal(t, err, "attempt")
}

func TestRunRechazaOtroTicketEnLaMismaRama(t *testing.T) {
	s := runTestStore(t, 8)
	runTestTicket(t, s)
	raw, err := os.ReadFile(filepath.Join(s.root, "tickets", "01-mission-control-tui.md"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.root, "tickets", "03-other.md"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	firstSpec := runTestSpec(t, s, "01", "topic", "build", 1)
	firstSpec.gitDir = t.TempDir()
	first := runTestAdmit(t, s, firstSpec)
	spec := runTestSpec(t, s, "03", "topic", "build", 1)
	spec.Provider = "claude"
	spec.gitDir = firstSpec.gitDir
	for _, front := range []struct{ name, branch, worktree string }{
		{"same branch and worktree", spec.Branch, spec.Worktree},
		{"same branch in another linked worktree", spec.Branch, t.TempDir()},
		{"same worktree after switching branches", "different", spec.Worktree},
	} {
		t.Run(front.name, func(t *testing.T) {
			other := spec
			other.Branch, other.Worktree = front.branch, front.worktree
			next, err := s.admit(context.Background(), other, nil)
			if err == nil {
				_ = next.cmd.Process.Kill()
				_ = next.cmd.Wait()
				next.close()
			}
			runCheckRefusal(t, err, "branch-locked")
			if !strings.Contains(err.Error(), first.start.Op) {
				t.Fatalf("lock holder absent from %v", err)
			}
		})
	}
	spec.gitDir, spec.Worktree = t.TempDir(), t.TempDir()
	runTestAdmit(t, s, spec)
}

func TestRunSupervivienteDelSupervisorMuertoBloqueaHastaCancelar(t *testing.T) {
	if root := os.Getenv("ORQ_TEST_RUN_SUPERVISOR"); root != "" {
		s := runStore{
			root: root, life: vida.Entorno{Raiz: RaizVida(), Ahora: time.Now},
			machine: func() (sysinfo.Maquina, error) {
				return sysinfo.Maquina{MemDisponibleGB: 8, CPUs: 16}, nil
			},
			sinSlice: true,
		}
		spec := RunSpec{Ticket: "01", Attempt: 1, Role: "build", Provider: "codex", Branch: "topic",
			Worktree: root, Log: filepath.Join(s.life.Raiz, "first.log"),
			Command: []string{"sh", "-c", `cd / && touch "$1" && exec sleep 30`, "sh", filepath.Join(root, "ready")}}
		a, err := s.admit(context.Background(), spec, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer a.close()
		_, err = s.supervise(a, nil)
		if err != nil {
			t.Fatal(err)
		}
		return
	}

	s := runTestStore(t, 8)
	runTestTicket(t, s)
	t.Setenv("ORQ_ROOT", s.root)
	t.Setenv("CTHULHU_ESTADO", s.life.Raiz)
	supervisor := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$")
	supervisor.Env = append(os.Environ(), "ORQ_TEST_RUN_SUPERVISOR="+s.root)
	supervisor.Stderr = os.Stderr
	if err := supervisor.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = supervisor.Process.Kill()
		if supervisor.ProcessState == nil {
			_ = supervisor.Wait()
		}
	}()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(filepath.Join(s.root, "ready")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the agent never left the worktree")
		}
		time.Sleep(10 * time.Millisecond)
	}
	runs, err := s.readRuns()
	if err != nil || len(runs) != 1 {
		t.Fatalf("initial runs: %+v, %v", runs, err)
	}
	first := runs[0]
	t.Cleanup(func() { _ = sysinfo.Senalar(first.agent(), syscall.SIGKILL) })
	if err := supervisor.Process.Signal(syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	if err := supervisor.Wait(); err == nil || !supervisor.ProcessState.Sys().(syscall.WaitStatus).Signaled() {
		t.Fatalf("expected a supervisor killed by signal, got %v", err)
	}
	if !sysinfo.Vivo(first.agent()) {
		t.Fatal("the recorded agent should survive SIGKILL of its supervisor")
	}

	spec := runTestSpec(t, s, "01", "topic", "build", 2)
	next, err := s.admit(context.Background(), spec, nil)
	if err == nil {
		_ = next.cmd.Process.Kill()
		_ = next.cmd.Wait()
		next.close()
	}
	runCheckRefusal(t, err, "front-unknown")
	if !strings.Contains(err.Error(), fmt.Sprintf("%s: %d ", first.start.Op, first.agent().PID)) {
		t.Fatalf("recorded survivor absent from %v", err)
	}
	op := first.start.Op
	if out, err := CancelRun(op); err != nil || !strings.HasPrefix(out, "cancelled "+op+":") {
		t.Fatalf("cancel survivor: %q, %v", out, err)
	}
	if sysinfo.Vivo(first.agent()) {
		t.Fatal("the recorded agent survived cancel")
	}
	runs, err = s.readRuns()
	if err != nil || len(runs) != 1 || runs[0].end != nil {
		t.Fatalf("runs after cancel and before reconciliation: %+v, %v", runs, err)
	}
	runTestAdmit(t, s, spec)
	runs, err = s.readRuns()
	if err != nil || len(runs) != 2 || runs[0].end == nil || runs[0].end.Resultado != "desconocido" || runs[0].end.Detalle != "reconciled" {
		t.Fatalf("runs after reconciliation: %+v, %v", runs, err)
	}
	if out, err := CancelRun(op); err != nil || out != "already ended "+op {
		t.Fatalf("cancel reconciled run: %q, %v", out, err)
	}
}

func TestRunAnexaLogSinMezclarEvidenciaDeIntentos(t *testing.T) {
	s := runTestStore(t, 8)
	spec := runTestSpec(t, s, "01", "topic", "scout", 1)
	const first = "sandbox: workspace-write\napproval: never\nservice: quota\n"
	const second = "attempt 2\nsandbox: read-only\n"
	for i, output := range []string{first, second} {
		spec.Attempt = i + 1
		spec.Command = []string{"printf", "%s", output}
		a, err := s.admit(context.Background(), spec, nil)
		if err != nil {
			t.Fatal(err)
		}
		completed := a.cmd.Wait()
		code, err := s.finish(a, completed, nil, false)
		a.close()
		if err != nil || code != 0 {
			t.Fatalf("attempt %d: exit %d, %v", spec.Attempt, code, err)
		}
	}
	if got, err := os.ReadFile(spec.Log); err != nil || string(got) != first+second {
		t.Fatalf("shared log: %q, %v", got, err)
	}
	runs, err := s.readRuns()
	if err != nil || len(runs) != 2 || runs[0].end == nil || runs[1].end == nil {
		t.Fatalf("runs: %+v, %v", runs, err)
	}
	for i, offset := range []int{0, len(first)} {
		if got := runs[i].start.Datos["log_offset"]; got != float64(offset) {
			t.Errorf("attempt %d: log offset %v, want %d", i+1, got, offset)
		}
	}
	if got := runs[1].end.Datos; got["sandbox_observed"] != "read-only" || got["approval_observed"] != "unknown" || got["error_class"] != nil {
		t.Errorf("attempt 2 included evidence from attempt 1: %v", got)
	}
}

// Defecto 4: ningún lanzamiento, no solo los encargos, corre fuera del límite de la VM.
func TestRunSiempreVaEnElSlice(t *testing.T) {
	s := runTestStore(t, 8)
	s.sinSlice = false
	conSystemdUsuario(t) // existe, pero no puede poner el scope
	bin := t.TempDir()
	traza, corrio := filepath.Join(bin, "traza"), filepath.Join(bin, "corrio")
	if err := os.WriteFile(filepath.Join(bin, "systemd-run"), []byte("#!/bin/sh\necho \"$*\" >> "+traza+"\necho sin bus >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	spec := runTestSpec(t, s, "01", "topic", "scout", 1)
	spec.Command = []string{"touch", corrio}
	a, err := s.admit(context.Background(), spec, nil)
	if err == nil {
		_, _ = s.finish(a, a.cmd.Wait(), nil, false)
		a.close()
		t.Fatal("lanzó sin límite")
	}
	for _, dice := range []string{"cthulhu.slice", "sin bus"} {
		if !strings.Contains(err.Error(), dice) {
			t.Errorf("no explica %q: %v", dice, err)
		}
	}
	if raw, err := os.ReadFile(traza); err != nil || !strings.Contains(string(raw), "--slice=cthulhu.slice") {
		t.Errorf("no pidió el slice: %s %v", raw, err)
	}
	if _, err := os.Stat(corrio); err == nil {
		t.Error("el agente corrió")
	}
}

// conSystemdUsuario hace como si hubiera gestor de systemd de usuario, para probar qué pasa cuando falla.
func conSystemdUsuario(t *testing.T) {
	t.Helper()
	antes := sinSystemdUsuario
	sinSystemdUsuario = func() string { return "" }
	t.Cleanup(func() { sinSystemdUsuario = antes })
}

// Sin systemd de usuario (sin systemctl en el PATH) el agente corre directo, en su propia sesión,
// y el lanzamiento dice que fue sin el tope de cgroup.
func TestRunSinSystemdUsuarioLanzaDirectoYLoAnota(t *testing.T) {
	s := runTestStore(t, 8)
	s.sinSlice = false
	bin := t.TempDir()
	for _, cmd := range []string{"touch", "git"} {
		real, err := exec.LookPath(cmd)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(real, filepath.Join(bin, cmd)); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin)
	corrio := filepath.Join(t.TempDir(), "corrio")
	spec := runTestSpec(t, s, "01", "topic", "scout", 1)
	spec.Command = []string{"touch", corrio}
	a, err := s.admit(context.Background(), spec, nil)
	if err != nil {
		t.Fatalf("no lanzó sin systemd de usuario: %v", err)
	}
	if _, err := s.finish(a, a.cmd.Wait(), nil, false); err != nil {
		t.Fatal(err)
	}
	a.close()
	if _, err := os.Stat(corrio); err != nil {
		t.Fatal("el agente no corrió")
	}
	if a.cmd.SysProcAttr == nil || !a.cmd.SysProcAttr.Setsid {
		t.Fatal("corrió sin sesión ni grupo de procesos propios")
	}
	raw, err := os.ReadFile(s.journal())
	if err != nil {
		t.Fatal(err)
	}
	for _, dice := range []string{`"containment":"none"`, `"containment_note":"sin systemd de usuario`, "systemd-run"} {
		if !strings.Contains(string(raw), dice) {
			t.Errorf("el lanzamiento no anota %q:\n%s", dice, raw)
		}
	}
}

func TestRunRechazaLogsEnElEstadoDelProyecto(t *testing.T) {
	s := runTestStore(t, 8)
	journal := s.journal()
	if err := diario.Anotar(journal, diario.Evento{Op: "evidence"}); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(journal)
	if err != nil {
		t.Fatal(err)
	}
	symlink := filepath.Join(t.TempDir(), "state")
	if err := os.Symlink(filepath.Dir(journal), symlink); err != nil {
		t.Fatal(err)
	}
	hardlink := filepath.Join(s.root, "journal-link.log")
	if err := os.Link(journal, hardlink); err != nil {
		t.Fatal(err)
	}
	for i, path := range []string{journal, filepath.Join(symlink, "new.log"), hardlink} {
		t.Run(filepath.Base(path), func(t *testing.T) {
			spec := runTestSpec(t, s, "01", "topic", "scout", i+1)
			spec.Log = path
			spec.Command = []string{"true"}
			a, err := s.admit(context.Background(), spec, nil)
			if err == nil {
				completed := a.cmd.Wait()
				_, _ = s.finish(a, completed, nil, false)
				a.close()
			}
			runCheckRefusal(t, err, "log")
		})
	}
	if after, err := os.ReadFile(journal); err != nil || string(after) != string(before) {
		t.Fatalf("journal changed: %q, %v", after, err)
	}
}

func TestRunPreguntaRequiereArchivoNuevoTipoYCita(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, questionPath)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	absent := snapshotQuestion(dir)
	const contract = "- FR1: use a working tree"
	write("Kind: technical\n> " + contract + "\nWhich branch should I use?\n")
	if got, kind := runQuestion(dir, contract, absent); got != path || kind != "technical" {
		t.Fatalf("question %q %q", got, kind)
	}
	future := time.Now().Add(time.Hour)
	if err := os.Chtimes(path, future, future); err != nil {
		t.Fatal(err)
	}
	alreadyThere := snapshotQuestion(dir)
	if _, kind := runQuestion(dir, contract, alreadyThere); kind != "" {
		t.Fatal("accepted an unchanged question with a future timestamp")
	}
	for _, bad := range []string{
		"Kind: technical\n> invented\n", "> " + contract + "\n",
		"Kind: technical\nKind: contract\n> " + contract + "\n",
		"Kind: owner\n> " + contract + "\n", "Kind: technical\n" + contract + "\n",
	} {
		write(bad + "Which branch?\n")
		if _, kind := runQuestion(dir, contract, absent); kind != "" {
			t.Fatalf("accepted %q", bad)
		}
	}
	for _, body := range []string{"", "  \t\n", "Pregunta:", "TODO", contract, "> another quote", ">", "Kind: unknown", "Kind: invalid\n¿Rama?", "> invented\n¿Rama?", "?"} {
		write("Kind: contract\n> " + contract + "\n" + body)
		if _, kind := runQuestion(dir, contract, absent); kind != "" {
			t.Errorf("accepted question without a body: %q", body)
		}
	}

	write("Kind: contract\n> " + contract + "\nConfirmar la rama de entrega\n")
	if got, kind := runQuestion(dir, contract, alreadyThere); got != path || kind != "contract" {
		t.Fatalf("rewritten question %q %q", got, kind)
	}
}

func TestRunModoObservadoYPrimerErrorDeCuota(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "run.log")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	_, err = fmt.Fprint(f, "sandbox: danger-full-access\napproval: never\n"+
		strings.Repeat("line\n", 48)+"sandbox: workspace-write\nservice: RESOURCE_EXHAUSTED\nrepeated 429\n")
	if err != nil {
		t.Fatal(err)
	}
	mode, quota := readRunLog(f, 0)
	if mode.sandbox != "danger-full-access" || mode.approval != "never" || quota != "service: RESOURCE_EXHAUSTED" {
		t.Fatalf("mode %+v, first quota line %q", mode, quota)
	}
}

func TestRunCancelaArbolSinSupervisorSinDejarForkDuranteSenal(t *testing.T) {
	dir := t.TempDir()
	child := exec.Command("sh", "-c", `trap 'nohup sleep 30 & exit 0' TERM
printf ready > ready
while :; do sleep 0.02; done`)
	child.Dir = dir
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = child.Process.Kill()
		_ = child.Wait()
		ps, _ := sysinfo.ListProcs()
		for _, p := range sysinfo.Usan(ps, dir) {
			_ = sysinfo.Senalar(sysinfo.ProcesoID{PID: p.PID, Starttime: p.Starttime}, syscall.SIGKILL)
		}
	})
	id, err := sysinfo.Identidad(child.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		if _, err := os.Stat(filepath.Join(dir, "ready")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the fixture never started")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := stopRunTree(id, "", syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	ps, err := sysinfo.ListProcs()
	if err != nil {
		t.Fatal(err)
	}
	if got := sysinfo.Retienen(ps, dir); len(got) > 0 {
		t.Fatalf("running descendants after cancellation: %v", got)
	}
}

func TestRunNoArrancaSiElDiarioNoSePuedeEscribir(t *testing.T) {
	s := runTestStore(t, 2)
	if err := os.Symlink(filepath.Join(s.root, "missing", "journal"), s.journal()); err != nil {
		t.Fatal(err)
	}
	spec := runTestSpec(t, s, "01", "topic", "scout", 1)
	spec.Command = []string{"touch", "started"}
	_, err := s.admit(context.Background(), spec, nil)
	if err == nil {
		t.Fatal("admitted with an unwritable journal")
	}
	if _, err := os.Stat(filepath.Join(s.root, "started")); !os.IsNotExist(err) {
		t.Fatalf("command wrote before durable admission: %v", err)
	}
	regs, err := vida.Leer(s.life)
	if err != nil || len(regs) != 0 {
		t.Fatalf("provisional vida record leaked: %+v, %v", regs, err)
	}
}

func TestRunRestaResidenteSinContarElSupervisor(t *testing.T) {
	external := exec.Command("sleep", "20")
	if err := external.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = external.Process.Kill(); _ = external.Wait() }()
	id, err := sysinfo.Identidad(external.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	sup, err := sysinfo.Identidad(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	ps, err := sysinfo.ListProcs()
	if err != nil {
		t.Fatal(err)
	}
	// The same child appears via both the recorded agent and supervisor tree.
	// Use the current process as the supervisor and its independent live child as the agent.
	const budget = 2.0
	got := remainingRAM(budget, ps, id, sup, "")
	if got >= budget || got < budget-0.05 {
		t.Fatalf("remaining budget %f for a sleep process", got)
	}
	if got := remainingRAM(0, ps, id, sup, ""); got != 0 {
		t.Fatalf("a tree larger than its budget cannot reserve %f", got)
	}
}

func TestRunReconciliacionConservaFinSiFallaElCierreDeVida(t *testing.T) {
	s := runTestStore(t, 2)
	runTestTicket(t, s)
	runTestUnfinished(t, s, s.root)
	dir := filepath.Join(s.life.Raiz, vida.DirVivos, "run-dead.json")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "occupied"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := s.admit(context.Background(), runTestSpec(t, s, "01", "topic", "build", 2), nil)
	if err == nil {
		t.Fatal("admission continued with a failed vida close")
	}
	events, err := diario.Leer(s.journal())
	if err != nil || len(events) != 2 || events[1].Resultado != "desconocido" {
		t.Fatalf("recorded reconciliation: %+v, %v", events, err)
	}
}
