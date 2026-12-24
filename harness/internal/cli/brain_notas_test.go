package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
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

// Defectos 3b-2 y 3: lo que no se pueda guardar en una línea limpia, o no se vuelva a leer igual, no entra.
func TestBrainSoloGuardaLoQueSeVuelveALeer(t *testing.T) {
	brain := entornoBrain(t)
	dir := repoConBrain(t, "demo")
	for _, campo := range []string{"titulo", "decision", "motivo", "fuente", "vigente_hasta", "obligacion", "nota"} {
		for i, malo := range []string{`a\u001b[2J`, `a\naliases: [zzz]`, `a\u009b2J`, `a\u202eb`, `a\u2028b`} {
			var n map[string]any
			if err := json.Unmarshal([]byte(notaValida), &n); err != nil {
				t.Fatal(err)
			}
			var valor string
			_ = json.Unmarshal([]byte(`"`+malo+`"`), &valor)
			if campo == "vigente_hasta" {
				valor = "2099-01-01\nz: " + valor
			}
			n["nota"] = fmt.Sprintf("%s-%d", strings.ReplaceAll(campo, "_", "-"), i)
			n[campo] = valor
			raw, _ := json.Marshal(n)
			if out, code := brain(string(raw), "anotar"); code == 0 {
				t.Errorf("%s aceptó %q: %s", campo, malo, out)
			}
		}
	}
	if fs, _ := os.ReadDir(filepath.Join(dir, "notes")); len(fs) != 0 {
		t.Fatal("quedaron notas", len(fs))
	}
	for i, decision := range []string{">= 2 firmas en cada aviso", "|x| menor que 1", "null", "'todo' o 'nada'"} {
		nota := fmt.Sprintf("n%d", i)
		entrada := strings.NewReplacer(`"nota":"acuse"`, `"nota":"`+nota+`"`, `El aviso exige acuse \"firmado\"`, decision, `"entrega"`, `"regla-`+nota+`"`, "avisos", nota, "Aviso a recepción", "Tema"+nota).Replace(notaValida)
		if out, code := brain(entrada, "anotar"); code != 0 {
			t.Fatal(decision, out)
		}
		if out, code := brain("sí\n", "adoptar", nota); code != 0 {
			t.Fatal(decision, out)
		}
		if out, _ := brain("", "buscar", "tema"+nota); !strings.Contains(out, "notes/"+nota+".md") || !strings.Contains(out, decision+". Motivo") || strings.Contains(out, "Solo lectura") {
			t.Errorf("%q se adoptó y no se recupera: %s", decision, out)
		}
	}
	// Tampoco llega a la terminal del responsable lo que alguien metió a mano en el archivo.
	if out, code := brain(notaValida, "anotar"); code != 0 {
		t.Fatal(out)
	}
	path := filepath.Join(dir, "notes", "acuse.md")
	raw, _ := os.ReadFile(path)
	if err := os.WriteFile(path, append(raw, "\x1b[2J"...), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"adoptar", "acuse"}, {"ver", "acuse"}} {
		if out, code := brain("sí\n", args...); code == 0 || strings.Contains(out, "\x1b") {
			t.Errorf("%v: %q", args, out)
		}
	}
}

// Defecto 3b-4: un worktree enlazado también es el repositorio.
func TestBrainFueraDeCualquierWorktree(t *testing.T) {
	brain := entornoBrain(t)
	t.Chdir(t.TempDir())
	otro := filepath.Join(t.TempDir(), "enlazado")
	for _, args := range [][]string{{"init", "-q"}, {"-c", "user.name=Test", "-c", "user.email=test@example.org", "commit", "--allow-empty", "-qm", "base"}, {"worktree", "add", "-q", "--detach", otro}} {
		if b, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatal(err, string(b))
		}
	}
	for _, destino := range []string{filepath.Join(otro, "brain"), filepath.Join(otro, "sub", "dir", "brain"), filepath.Join("sub", "brain")} {
		if out, code := brain("", "crear", "demo", destino); code == 0 {
			t.Errorf("creó las notas en %s: %s", destino, out)
		}
	}
	for _, dir := range []string{".", otro} {
		if b, err := exec.Command("git", "-C", dir, "status", "--porcelain").CombinedOutput(); err != nil || len(b) != 0 {
			t.Errorf("dejó restos: %s %v", b, err)
		}
		if _, err := os.Stat(filepath.Join(dir, "sub")); err == nil {
			t.Error("dejó carpetas en", dir)
		}
	}
	if out, code := brain("", "crear", "demo", filepath.Join(t.TempDir(), "nueva", "brain")); code != 0 {
		t.Fatal(out)
	}
}

// Defecto 3b-5: dos reglas vigentes para lo mismo dejarían al proyecto sin ninguna.
func TestBrainNoAdoptaDosVecesLaMismaObligacion(t *testing.T) {
	brain := entornoBrain(t)
	repoConBrain(t, "demo")
	for _, nota := range []string{"una", "dos"} {
		if out, code := brain(strings.Replace(notaValida, `"nota":"acuse"`, `"nota":"`+nota+`"`, 1), "anotar"); code != 0 {
			t.Fatal(out)
		}
	}
	if out, code := brain("sí\n", "adoptar", "una"); code != 0 {
		t.Fatal(out)
	}
	if out, code := brain("sí\n", "adoptar", "dos"); code == 0 || !strings.Contains(out, "--reemplaza una") {
		t.Fatal(out)
	}
	if out, _ := brain("", "buscar", "aviso a recepción"); !strings.Contains(out, "notes/una.md") {
		t.Fatal(out)
	}
	if out, code := brain("sí\n", "adoptar", "dos", "--reemplaza", "una"); code != 0 {
		t.Fatal(out)
	}
}

// Defecto 3b-6: una nota ilegible se nombra y no bloquea las demás.
func TestBrainNotaIlegibleSeNombra(t *testing.T) {
	brain := entornoBrain(t)
	dir := repoConBrain(t, "demo")
	if out, code := brain(notaValida, "anotar"); code != 0 {
		t.Fatal(out)
	}
	if out, code := brain("sí\n", "adoptar", "acuse"); code != 0 {
		t.Fatal(out)
	}
	if err := os.WriteFile(filepath.Join(dir, "notes", "cortada.md"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"buscar", "aviso a recepción"}, {"ver"}} {
		out, code := brain("", args...)
		if code != 0 || !strings.Contains(out, "cortada") || !strings.Contains(out, "acuse") || strings.Contains(out, "Solo lectura") {
			t.Errorf("%v: %s", args, out)
		}
	}
}
