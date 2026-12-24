package app

import (
	"crypto/sha256"
	"fmt"
	"orq/internal/slice"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"orq/internal/diario"
	"orq/internal/plan"
	"orq/internal/sysinfo"
)

func nextForTest(t *testing.T, s runStore) NextReport {
	t.Helper()
	report, err := s.workflowNext(func() error { return s.capacity(RunSpec{Role: "build"}) })
	if err != nil {
		t.Fatal(err)
	}
	return report
}

func TestWorkflowNextJournal(t *testing.T) {
	s := runTestStore(t, 8)
	runTestTicket(t, s)
	raw, err := s.ready("01")
	if err != nil {
		t.Fatal(err)
	}
	for _, nn := range []string{"02", "03", "04", "05", "06", "07"} {
		if err := os.WriteFile(filepath.Join(s.root, "tickets", nn+".md"), []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(s.root, "tickets", "08.md"), []byte(raw+"\n## Extra\nchanged"), 0600); err != nil {
		t.Fatal(err)
	}
	note := func(e diario.Evento) {
		t.Helper()
		if err := diario.Anotar(s.journal(), e); err != nil {
			t.Fatal(err)
		}
	}
	self, err := sysinfo.Identidad(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	for nn, result := range map[string]string{"01": "question", "02": "ok", "03": "fallo", "04": "unknown", "05": "active"} {
		e := diario.Evento{Tipo: "lanzamiento", Paso: "inicio", Op: nn, Datos: map[string]any{"ticket": nn, "role": "build"}}
		if result == "active" {
			e.Datos["pid"], e.Datos["starttime"] = self.PID, self.Starttime
			e.Datos["supervisor_pid"], e.Datos["supervisor_starttime"] = self.PID, self.Starttime
		}
		note(e)
		if result != "active" && result != "unknown" {
			note(runEvent(e, "fin", result))
		}
	}
	report := nextForTest(t, s)
	if report.Next == nil || report.Next.Ticket != "06" || len(report.Blocked) != 6 {
		t.Fatalf("%+v", report)
	}
	for i, reason := range []string{"question", "review", "failed", "unknown", "active", "approval"} {
		if report.Blocked[i].Reason != reason {
			t.Fatal(report.Blocked)
		}
	}
	answer := filepath.Join(t.TempDir(), "answer.md")
	if err := os.WriteFile(answer, []byte("ok"), 0600); err != nil {
		t.Fatal(err)
	}
	note(diario.Evento{Tipo: "lanzamiento", Paso: "respuesta", Op: "01", Datos: map[string]any{"file": answer, "sha256": fmt.Sprintf("%x", sha256.Sum256([]byte("ok")))}})
	if next := nextForTest(t, s).Next; next == nil || next.Ticket != "01" || next.Reason != "answered" {
		t.Fatal(next)
	}
}

func TestWorkflowNextPlan(t *testing.T) {
	s := runTestStore(t, 8)
	runTestTicket(t, s)
	p := &plan.Plan{Slice: "01", Debatido: true, Tareas: []plan.Tarea{
		{ID: "first", Zona: "api", Rutas: []string{"api"}, Estado: "en_curso"},
		{ID: "dependent", Zona: "db", Rutas: []string{"db"}, DependeDe: []string{"first"}},
		{ID: "overlap", Zona: "api", Rutas: []string{"api/file"}},
		{ID: "independent", Zona: "ui", Rutas: []string{"ui"}},
	}}
	save := func() {
		t.Helper()
		if err := plan.Guardar(plan.Path(filepath.Join(s.root, ".orq"), "01"), p); err != nil {
			t.Fatal(err)
		}
	}
	save()
	if next := nextForTest(t, s).Next; next == nil || next.Task != "independent" {
		t.Fatal(next)
	}
	p.Tareas[3].Estado = "hecha"
	save()
	if r := nextForTest(t, s); r.Next != nil || len(r.Blocked) != 1 || r.Blocked[0].Reason != "dependencies" {
		t.Fatal(r)
	}
	p.Tareas[0].Estado = "hecha"
	save()
	if next := nextForTest(t, s).Next; next == nil || next.Task != "dependent" {
		t.Fatal(next)
	}
	p.Debatido = false
	save()
	if r := nextForTest(t, s); r.Next != nil || len(r.Blocked) != 1 || r.Blocked[0].Reason != "plan" {
		t.Fatal(r)
	}
}

func TestWorkflowNextCapacity(t *testing.T) {
	s := runTestStore(t, 0.1)
	if r := nextForTest(t, s); r.Next != nil || len(r.Blocked) != 0 || r.Capacity != "" {
		t.Fatal(r)
	}
	runTestTicket(t, s)
	if r := nextForTest(t, s); r.Next != nil || len(r.Blocked) != 1 || r.Blocked[0].Reason != "capacity" || r.Capacity != "unavailable" {
		t.Fatal(r)
	}
	if _, err := os.Stat(s.journal()); !os.IsNotExist(err) {
		t.Fatalf("journal changed: %v", err)
	}
}

func TestWorkflowNextClosed(t *testing.T) {
	s := runTestStore(t, 8)
	runTestTicket(t, s)
	for _, tc := range []struct {
		event diario.Evento
		want  string
	}{
		{diario.Evento{Tipo: "entrega", Paso: "merge_requested", Datos: map[string]any{"ticket": "tickets/01-mission-control-tui.md"}}, "delivery"},
		{diario.Evento{Tipo: "integracion", Paso: "base", Slice: "01", Resultado: "ok"}, "delivery"},
		{diario.Evento{Tipo: "fase", Slice: "01", A: "CERRADO", Resultado: "aceptado"}, "closed"},
	} {
		if err := diario.Anotar(s.journal(), tc.event); err != nil {
			t.Fatal(err)
		}
		if r := nextForTest(t, s); r.Next != nil || len(r.Blocked) != 1 || r.Blocked[0].Reason != tc.want {
			t.Fatal(r)
		}
	}
}

func TestWorkflowNextRecap(t *testing.T) {
	s := runTestStore(t, 8)
	runTestTicket(t, s)
	dir := filepath.Join(s.root, "docs", "deliveries", "01")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "recap-slice.md"), []byte("recap"), 0600); err != nil {
		t.Fatal(err)
	}
	if r := nextForTest(t, s); r.Next != nil || len(r.Blocked) != 1 || r.Blocked[0].Reason != "delivery" {
		t.Fatal(r)
	}
	if err := os.Rename(dir, dir+"-old"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(dir+"-old", dir); err != nil {
		t.Fatal(err)
	}
	if r := nextForTest(t, s); r.Next != nil || len(r.Blocked) != 1 || r.Blocked[0].Reason != "unknown" {
		t.Fatal(r)
	}
}

func TestWorkflowNextWorkerIntegrationDoesNotCloseSlice(t *testing.T) {
	s := runTestStore(t, 8)
	runTestTicket(t, s)
	for _, verified := range []bool{false, true} {
		event := diario.Evento{Tipo: "integracion", Paso: "worker", Slice: "01", Resultado: "ok", Datos: map[string]any{"verificado": verified}}
		if err := diario.Anotar(s.journal(), event); err != nil {
			t.Fatal(err)
		}
		if r := nextForTest(t, s); r.Next == nil || r.Next.Ticket != "01" || r.Next.Reason != "ready" {
			t.Fatal(r)
		}
	}
}

func TestWorkflowNextReconciled(t *testing.T) {
	start := diario.Evento{Tipo: "lanzamiento", Paso: "inicio", Op: "first", Datos: map[string]any{"ticket": "01", "role": "build"}}
	end := runEvent(start, "fin", "desconocido")
	end.Detalle = "reconciled"
	events := []diario.Evento{start, end}
	if state := nextBuildState("01", recordedRuns(events)); state != "unknown" {
		t.Fatal(state)
	}
	start.Op = "next"
	events = append(events, start, runEvent(start, "fin", "ok"))
	if state := nextBuildState("01", recordedRuns(events)); state != "review" {
		t.Fatal(state)
	}
}

func TestWorkflowNextMergedTicket(t *testing.T) {
	s := runTestStore(t, 8)
	runTestTicket(t, s)
	git := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-c", "user.name=Test", "-c", "user.email=test@example.org"}, args...)...)
		cmd.Dir = s.root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s %v", out, err)
		}
	}
	git("init", "-q", "-b", "main")
	git("add", "tickets")
	git("commit", "-qm", "inputs")
	git("branch", "local-before-merge")
	git("checkout", "-qb", "feature")
	git("commit", "--allow-empty", "-qm", "build")
	git("checkout", "-q", "main")
	git("merge", "--no-ff", "-qm", "Merge pull request #10\n\nTicket 01 · Mission Control TUI accepted through the full gate", "feature")
	git("checkout", "-q", "local-before-merge")
	git("merge", "--no-ff", "-qm", "Sync main", "main")
	if r := nextForTest(t, s); r.Next != nil || len(r.Blocked) != 1 || r.Blocked[0].Reason != "delivery" {
		t.Fatal(r)
	}
	raw, err := s.ready("01")
	if err != nil {
		t.Fatal(err)
	}
	if sameMergedTicket(s.root, "01", "01-mission-control-tui.md", raw+"\n", nextMergeTitles(s.root)) {
		t.Fatal("changed ticket matched")
	}
}

func TestDeliveredAfterAnswerOrReview(t *testing.T) {
	for _, result := range []string{"question", "ok"} {
		t.Run(result, func(t *testing.T) {
			s := runTestStore(t, 8)
			runTestTicket(t, s)
			dir := filepath.Join(s.root, "docs", "deliveries", "01")
			if err := os.MkdirAll(dir, 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "recap-slice.md"), []byte("receipt"), 0600); err != nil {
				t.Fatal(err)
			}
			e := diario.Evento{Tipo: "lanzamiento", Paso: "inicio", Op: "prior", Datos: map[string]any{"ticket": "01", "role": "build"}}
			for _, v := range []diario.Evento{e, runEvent(e, "fin", result), {Tipo: "lanzamiento", Paso: "respuesta", Op: e.Op}} {
				if err := diario.Anotar(s.journal(), v); err != nil {
					t.Fatal(err)
				}
			}
			if r := nextForTest(t, s); r.Next != nil || len(r.Blocked) != 1 || r.Blocked[0].Reason != "delivery" {
				t.Fatal(r)
			}
		})
	}
}

func TestWorkflowPauses(t *testing.T) {
	s := runTestStore(t, 8)
	runTestTicket(t, s)
	r := slice.Repo{OrqDir: filepath.Join(s.root, ".orq")}
	now := time.Now()
	if err := r.PausarTodo(true, "stop", now); err != nil {
		t.Fatal(err)
	}
	if nextForTest(t, s).Next != nil {
		t.Fatal("global pause ignored")
	}
	if err := r.PausarTodo(false, "", now); err != nil {
		t.Fatal(err)
	}
	if _, err := r.AbrirHistoria("orders", "Orders", now); err != nil {
		t.Fatal(err)
	}
	if err := r.PausarHistoria("orders", true, now); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(r.OrqDir, "slices")
	if err := os.MkdirAll(path, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "01.json"), []byte(`{"nn":"01","esquema":2,"historia":"orders"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if nextForTest(t, s).Next != nil || s.drivePolicy("01", false) == nil {
		t.Fatal("story pause ignored")
	}
	if err := r.PausarHistoria("orders", false, now); err != nil {
		t.Fatal(err)
	}
	if err := s.drivePolicy("01", false); err != nil {
		t.Fatal(err)
	}
	if s.drivePolicy("01", true) == nil {
		t.Fatal("missing approval card")
	}
}
