package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestStartBusinessContext(t *testing.T) {
	t.Setenv("ORQ_NOMBRE", "orq2")
	t.Setenv("ORQ_ROOT", "")
	t.Setenv("ORQ_ROL", "")
	t.Setenv("ORQ_STATE", t.TempDir())
	t.Chdir(t.TempDir())
	for _, args := range [][]string{{"init", "-q"}, {"-c", "user.name=Test", "-c", "user.email=test@example.org", "commit", "--allow-empty", "-qm", "start"}} {
		if b, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatal(err, string(b))
		}
	}
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "notes"), 0700); err != nil {
		t.Fatal(err)
	}
	write := func(path, header string) {
		if err := os.WriteFile(filepath.Join(dir, path), []byte("---\n"+header+"\n---\nsecreto"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("README.md", "id: demo\ntype: project")
	note := func(name, title, extra string) {
		write("notes/"+name+".md", "id: demo-"+name+"\ntitle: "+title+"\nsource: Owner\ncaptured: 2020-01-01\nstale_after: 2099-01-01\nevidence_level: owner-direction\ntags: [backend, ai]\n"+extra)
	}
	const scope = "aliases: [aviso, notifica, dar parte]\nobligation: entrega\n"
	const valid = "status: adopted\n" + scope + "context: Exige acuse del destino"
	note("avisar", "Aviso a recepción", valid)
	note("vieja", "Aviso a recepción", "status: superseded\n"+scope+"context: No exigir acuse")
	note("flete", "Tarifas de envíos", "status: adopted")
	note("legado", "Aviso requiere acuse", "status: adopted")
	if _, errs, code := run(t, "workflow", "brain", dir, "demo"); code != 0 {
		t.Fatal(errs)
	}
	start := func(need string, want int) string {
		t.Helper()
		out, errs, code := run(t, "workflow", "start", need)
		if code != want || strings.Contains(out+errs, "secreto") {
			t.Errorf("%q exit=%d %s %s", need, code, out, errs)
		}
		return out + errs
	}
	for _, s := range []string{"", " desde la API", " desde el asistente", " desde la API y el asistente", " desde el asistente y la API", " en frontend y backend con pruebas"} {
		out := start("Implementa el aviso a recepción"+s, 0)
		if strings.Count(out, "notes/avisar.md") != 1 || !strings.Contains(out, "notes/legado.md") || strings.Contains(out, "notes/flete.md") || strings.Contains(out, "notes/vieja.md") || !strings.Contains(out, "Exige acuse del destino") || !strings.Contains(out, "sha256") {
			t.Errorf("selección incorrecta para %q: %s", s, out)
		}
	}
	for _, q := range []string{"Quiero dar parte a recepción", "Prueba que se notifica a recepción", "Explícame cómo dar parte"} {
		if out := start(q, 0); !strings.Contains(out, "Exige acuse del destino") {
			t.Errorf("omitida en %s", q)
		}
	}
	note("acuerdo", "Informe de saldos", "status: adopted\naliases: [balance]")

	if out := start("Implementa el informe de saldos", 0); !strings.Contains(out, "notes/acuerdo.md") {
		t.Error("adding aliases lost exact title")
	}
	note("canal", "Chatbots", "status: adopted")
	if out := start("Corrige la portada para chatbots", 0); strings.Contains(out, "notes/canal.md") {
		t.Error("specialty selected irrelevant note")
	}
	for _, title := range []string{"Reintentos", "Servicios"} {
		note("mixto", title, "status: adopted")
		if out := start("Prueba los "+title, 0); !strings.Contains(out, "notes/mixto.md") {
			t.Error("lost business term", title)
		}
	}
	note("plazo", "Plazo de cobro", "status: adopted\naliases: [plazo]\ncontext: Diez días")
	const contract = "Aplicar el plazo de cobro y dar parte"
	if _, err := resolveBuildContext(contract, "", ""); err == nil {
		t.Error("omitted obligation accepted without pin")
	}
	simple, err := brainForNeed("plazo")
	if err != nil || len(simple.Cards) != 1 {
		t.Fatal(simple, err)
	}
	if _, err := resolveBuildContext(contract, "plazo", simple.Digest); err == nil {
		t.Error("pin covering only optional topic accepted")
	}
	if _, err := resolveBuildContext("plazo", "", ""); err != nil {
		t.Error("optional context required", err)
	}
	full, err := brainForNeed(contract)
	if err != nil {
		t.Fatal(err)
	}
	if ctx, err := resolveBuildContext(contract, contract, full.Digest); err != nil || !strings.Contains(ctx, "Exige acuse") {
		t.Error("correct pin refused", ctx, err)
	}
	note("duda", "Aviso alternativo", "status: adopted\n"+scope+"context: Basta con enviar")
	if out := start("Implementa el aviso", 2); !strings.Contains(out, "Solo lectura") {
		t.Error(out)
	}
	start("Explícame el aviso", 0)
	start("Implementa tarifas de envíos", 0)
	note("duda", "Otra denominación", "status: adopted\naliases: [mensaje]\nobligation: entrega\ncontext: Basta con enviar")
	start("Implementa el aviso", 2)
	oldPath := filepath.Join(dir, "notes/avisar.md")
	raw, err := os.ReadFile(oldPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(oldPath, []byte(strings.Replace(string(raw), "2099", "2021", 1)), 0600); err != nil {
		t.Fatal(err)
	}
	if out := start("Implementa el aviso", 0); !strings.Contains(out, "Basta con enviar") || strings.Contains(out, "Exige acuse") {
		t.Error(out)
	}
	note("duda", "Aviso alternativo", "status: superseded")
	start("Implementa el aviso", 2)

	note("avisar", "Aviso a recepción", "status: adopted\n"+scope+"context: |-\n  texto")
	start("Implementa el aviso", 2)
	note("avisar", "Aviso a recepción", "status: adopted\n"+scope)
	start("Implementa el aviso", 2)
	note("avisar", "Aviso a recepción", valid)
	for i := 0; i < 3; i++ {
		note(fmt.Sprintf("n%d", i), "Aviso adicional", "status: adopted")
	}
	start("Implementa el aviso", 2)
	if _, errs, code := run(t, "workflow", "brain", "off"); code != 0 {
		t.Fatal(errs)
	}
	if out := start("Implementa el aviso", 0); strings.Contains(out, "notes/") || !strings.Contains(out, "obligación crítica") {
		t.Error(out)
	}
}
