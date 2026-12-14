package app

import (
	"os"
	"path/filepath"
	"testing"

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
	note(diario.Evento{Tipo: "lanzamiento", Paso: "respuesta", Op: "01"})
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
		{diario.Evento{Tipo: "integracion", Slice: "01", Resultado: "ok"}, "closed"},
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
