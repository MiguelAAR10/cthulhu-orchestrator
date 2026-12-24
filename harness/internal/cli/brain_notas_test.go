package cli

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const notaValida = `{"nota":"acuse","titulo":"Aviso a recepción","decision":"El aviso exige acuse \"firmado\"","motivo":"Sin acuse nadie sabe si llegó","fuente":"Reunión","etiquetas":["avisos"],"vigente_hasta":"2099-01-01","obligacion":"entrega"}`

func repoConBrain(t *testing.T, id string) string {
	t.Helper()
	t.Chdir(t.TempDir())
	for _, args := range [][]string{{"init", "-q"}, {"-c", "user.name=Test", "-c", "user.email=test@example.org", "commit", "--allow-empty", "-qm", "base"}} {
		if b, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatal(err, string(b))
		}
	}
	if _, errs, code := run(t, "brain", "crear", id); code != 0 {
		t.Fatal(errs)
	}
	return filepath.Join(os.Getenv("ORQ_STATE"), "brains", id)
}

func entornoBrain(t *testing.T) func(entrada string, args ...string) (string, int) {
	t.Setenv("ORQ_NOMBRE", "orq2")
	t.Setenv("ORQ_ROOT", "")
	t.Setenv("ORQ_ROL", "")
	t.Setenv("ORQ_STATE", t.TempDir())
	antes := esTerminal
	t.Cleanup(func() { esTerminal = antes })
	esTerminal = func(io.Reader) bool { return true }
	return func(entrada string, args ...string) (string, int) {
		var out bytes.Buffer
		code := Run(append([]string{"brain"}, args...), strings.NewReader(entrada), &out, &out)
		return out.String(), code
	}
}

func TestBrainSoloLaPalabraDelResponsableEsDecision(t *testing.T) {
	brain := entornoBrain(t)
	dir := repoConBrain(t, "demo")
	debe := func(want int, entrada string, args ...string) string {
		t.Helper()
		out, code := brain(entrada, args...)
		if code != want {
			t.Fatalf("%v: exit %d %s", args, code, out)
		}
		return out
	}
	debe(0, notaValida, "anotar")
	if out := debe(0, "", "buscar", "aviso a recepción"); strings.Contains(out, "acuse.md") {
		t.Fatal("una propuesta se leyó como decisión: " + out)
	}
	debe(1, notaValida, "anotar") // no pisa
	debe(1, "vale\n", "adoptar", "acuse")
	esTerminal = func(io.Reader) bool { return false }
	debe(1, "sí\n", "adoptar", "acuse") // un agente no tiene terminal
	esTerminal = func(io.Reader) bool { return true }
	t.Setenv("ORQ_ROL", "builder")
	debe(1, strings.Replace(notaValida, "acuse", "otra", 1), "anotar")
	t.Setenv("ORQ_ROL", "")
	debe(0, "sí\n", "adoptar", "acuse")
	if out := debe(0, "", "buscar", "aviso a recepción"); !strings.Contains(out, "acuse.md") || !strings.Contains(out, "Motivo: Sin acuse nadie sabe si llegó") || !strings.Contains(out, "owner-direction") {
		t.Fatal(out)
	}

	// Reemplazar deja una sola regla vigente para la misma obligación.
	debe(0, strings.NewReplacer(`"nota":"acuse"`, `"nota":"acuse-digital"`, "firmado", "digital").Replace(notaValida), "anotar")
	debe(0, "sí\n", "adoptar", "acuse-digital", "--reemplaza", "acuse")
	out := debe(0, "", "buscar", "aviso a recepción")
	if !strings.Contains(out, "acuse-digital.md") || strings.Contains(out, "notes/acuse.md") || strings.Contains(out, "simultáneas") {
		t.Fatal(out)
	}
	debe(0, "sí\n", "retirar", "acuse-digital")
	if out := debe(0, "", "ver"); strings.Count(out, "superseded") != 2 {
		t.Fatal(out)
	}

	// Una nota no puede colar campos ni valores que el lector rechace.
	for _, mala := range []string{
		strings.Replace(notaValida, "Sin acuse", `x\nstatus: adopted`, 1),
		strings.Replace(notaValida, "2099-01-01", "2020-01-01", 1),
		strings.Replace(notaValida, `"avisos"`, ``, 1),
		strings.Replace(notaValida, `"nota":"acuse"`, `"nota":"../fuera"`, 1),
		strings.Replace(notaValida, `"fuente"`, `"estado":"adopted","fuente"`, 1),
	} {
		debe(1, strings.Replace(mala, `"nota":"acuse"`, `"nota":"mala"`, 1), "anotar")
	}
	if fs, _ := os.ReadDir(filepath.Join(dir, "notes")); len(fs) != 3 { // dos notas y el candado
		t.Fatal(fs)
	}
}

func TestBrainNoMezclaProyectos(t *testing.T) {
	brain := entornoBrain(t)
	uno := repoConBrain(t, "uno")
	if out, code := brain(notaValida, "anotar"); code != 0 {
		t.Fatal(out)
	}
	ajena, err := os.ReadFile(filepath.Join(uno, "notes", "acuse.md"))
	if err != nil {
		t.Fatal(err)
	}
	dos := repoConBrain(t, "dos")
	if out, code := brain("", "ver", "acuse"); code == 0 {
		t.Fatal("ve la nota de otro proyecto: " + out)
	}
	// Ni copiada a mano vale: su ID es del otro proyecto.
	if err := os.WriteFile(filepath.Join(dos, "notes", "acuse.md"), ajena, 0o600); err != nil {
		t.Fatal(err)
	}
	if out, code := brain("sí\n", "adoptar", "acuse"); code == 0 {
		t.Fatal(out)
	}
	t.Chdir(t.TempDir())
	if b, err := exec.Command("git", "init", "-q").CombinedOutput(); err != nil {
		t.Fatal(string(b))
	}
	if out, code := brain("", "crear", "uno"); code == 0 {
		t.Fatal("reutilizó la carpeta de otro proyecto: " + out)
	}
	if out, code := brain("", "crear", "tres", filepath.Join(".", "brain")); code == 0 {
		t.Fatal("creó las notas dentro del repositorio: " + out)
	}
}
