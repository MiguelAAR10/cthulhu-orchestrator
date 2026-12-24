package app

import (
	"os"
	"path/filepath"
	"testing"

	"orq/internal/diario"
)

// Una respuesta vale mientras su archivo siga siendo el que se registró.
func TestRespuestaCambiadaOAusenteNoVale(t *testing.T) {
	s := runTestStore(t, 8)
	runTestTicket(t, s)
	t.Setenv("CTHULHU_ESTADO", t.TempDir())
	t.Setenv("ORQ_ROOT", s.root)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	start := diario.Evento{Tipo: "lanzamiento", Paso: "inicio", Op: "q1", Intento: 1, Datos: map[string]any{"role": "build", "ticket": "01"}}
	must(diario.Anotar(s.journal(), start))
	end := runEvent(start, "fin", "question")
	end.Datos = map[string]any{"kind": "contract", "question": "caso.md"}
	must(diario.Anotar(s.journal(), end))
	path := filepath.Join(t.TempDir(), "decision.txt")
	const texto = "Exige verificacion de candidato."
	must(os.WriteFile(path, []byte(texto), 0600))
	runCheckRefusal(t, AnswerRun("q1", "planner", path), "not-delegated")
	must(AnswerRun("q1", "owner", path))

	vale := func(etapa string, want bool) {
		t.Helper()
		rep := nextForTest(t, s)
		if want && (rep.Next == nil || rep.Next.Reason != "answered") {
			t.Fatalf("%s: %+v", etapa, rep)
		}
		if !want && (rep.Next != nil || len(rep.Blocked) != 1 || rep.Blocked[0].Reason != "answer") {
			t.Fatalf("%s: dio por válida la respuesta: %+v", etapa, rep)
		}
	}
	vale("intacta", true)
	must(os.WriteFile(path, []byte("Texto distinto."), 0600))
	runCheckRefusal(t, AnswerRun("q1", "owner", path), "answer")
	vale("modificada", false)
	must(os.Remove(path))
	vale("ausente", false)
	must(os.WriteFile(path, []byte(texto), 0600))
	vale("restaurada", true)
}
