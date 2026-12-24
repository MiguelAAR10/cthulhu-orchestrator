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
	vale("modificada", false)
	must(os.Remove(path))
	vale("ausente", false)
	must(os.WriteFile(path, []byte(texto), 0600))
	vale("restaurada", true)
}

// Defecto 5: tampoco vale perdida si quien preguntó revisaba o planificaba.
func TestRespuestaPerdidaDeCualquierRol(t *testing.T) {
	for _, rol := range []string{"build", "review", "plan"} {
		start := diario.Evento{Tipo: "lanzamiento", Paso: "inicio", Op: "q1", Intento: 1, Datos: map[string]any{"role": rol, "ticket": "01"}}
		fin := runEvent(start, "fin", "question")
		respuesta := runEvent(start, "respuesta", "")
		respuesta.Datos = map[string]any{"file": filepath.Join(t.TempDir(), "no-existe"), "sha256": "x"}
		r := recordedRun{start: start, end: &fin, answer: &respuesta}
		if got := nextBuildState("01", []recordedRun{r}); got != "answer" {
			t.Errorf("%s: %s", rol, got)
		}
		explora := start
		explora.Op, explora.Datos = "s2", map[string]any{"role": "scout", "ticket": "01"}
		visto := runEvent(explora, "fin", "ok")
		if got := nextBuildState("01", []recordedRun{r, {start: explora, end: &visto}}); got != "answer" {
			t.Errorf("%s, tras un explorador ajeno: %s", rol, got)
		}
		// Si alguien ya siguió con ella, no bloquea para siempre.
		otro := start
		otro.Op, otro.Intento, otro.Datos = "b2", 2, map[string]any{"role": "build", "ticket": "01"}
		ok := runEvent(otro, "fin", "ok")
		if got := nextBuildState("01", []recordedRun{r, {start: otro, end: &ok}}); got != "review" {
			t.Errorf("%s, ya construida: %s", rol, got)
		}
	}
}

// Defecto 8: perdida la respuesta, quien decide puede volver a darla en otro archivo.
func TestRespuestaPerdidaSePuedeRepetir(t *testing.T) {
	for _, texto := range []string{"la misma", "otra"} {
		s := runTestStore(t, 8)
		t.Setenv("CTHULHU_ESTADO", t.TempDir())
		t.Setenv("ORQ_ROOT", s.root)
		start := diario.Evento{Tipo: "lanzamiento", Paso: "inicio", Op: "q1", Intento: 1, Datos: map[string]any{"role": "build", "ticket": "01"}}
		fin := runEvent(start, "fin", "question")
		fin.Datos = map[string]any{"kind": "contract"}
		for _, e := range []diario.Evento{start, fin} {
			if err := diario.Anotar(s.journal(), e); err != nil {
				t.Fatal(err)
			}
		}
		dir := t.TempDir()
		escribe := func(nombre, texto string) string {
			path := filepath.Join(dir, nombre)
			if err := os.WriteFile(path, []byte(texto), 0600); err != nil {
				t.Fatal(err)
			}
			return path
		}
		if err := AnswerRun("q1", "owner", escribe("uno", "la misma")); err != nil {
			t.Fatal(err)
		}
		runCheckRefusal(t, AnswerRun("q1", "owner", escribe("dos", "distinta")), "answer") // intacta, no se cambia
		if err := os.Remove(filepath.Join(dir, "uno")); err != nil {
			t.Fatal(err)
		}
		if err := AnswerRun("q1", "owner", escribe("tres", texto)); err != nil {
			t.Fatalf("%s: %v", texto, err)
		}
		runs, err := s.readRuns()
		if err != nil || nextBuildState("01", runs) != "answered" {
			t.Fatalf("%s: sigue atascada: %s %v", texto, nextBuildState("01", runs), err)
		}
	}
}
