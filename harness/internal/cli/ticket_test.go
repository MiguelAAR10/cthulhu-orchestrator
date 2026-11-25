package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// secciones are the Owner's ticket format, in order, as the example and the template write them.
var secciones = []string{
	"Type and value", "Functional requirements", "Non-functional requirements", "Implementation criteria",
	"Flow", "C4", "Trade-offs", "ADR", "Out of scope", "Acceptance criterion", "Ceremony",
	"Greenfield or brownfield", "Models per role", "Status",
}

// fuente is a path relative to this test file: TestMain moves the working directory.
func fuente(t *testing.T, rel string) string {
	t.Helper()
	_, aqui, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(aqui), rel)
}

func ejemploTicket(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(fuente(t, "testdata/ticket-ejemplo.md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// escribirTicket writes body to a temp ticket file and returns its path.
func escribirTicket(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "01.md")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// sinSeccion removes the "## name" heading and its body.
func sinSeccion(t *testing.T, body, name string) string {
	t.Helper()
	re := regexp.MustCompile(`(?ms)^## ` + regexp.QuoteMeta(name) + `\n.*?(^## |\z)`)
	if !re.MatchString(body) {
		t.Fatalf("example has no section %q", name)
	}
	return re.ReplaceAllString(body, "$1")
}

// vaciarSeccion keeps the heading of name and blanks its body.
func vaciarSeccion(t *testing.T, body, name string) string {
	t.Helper()
	re := regexp.MustCompile(`(?ms)^## ` + regexp.QuoteMeta(name) + `\n.*?(^## |\z)`)
	return re.ReplaceAllString(body, "## "+name+"\n\n$1")
}

func cambiar(t *testing.T, body, viejo, nuevo string) string {
	t.Helper()
	if !strings.Contains(body, viejo) {
		t.Fatalf("example has no %q", viejo)
	}
	return strings.Replace(body, viejo, nuevo, 1)
}

func checkTicket(t *testing.T, body string) (string, int) {
	t.Helper()
	out, errs, code := run(t, "ticket", "check", escribirTicket(t, body))
	return out + errs, code
}

// A complete ticket passes with exit 0.
func TestTicketCheckCompletoPasa(t *testing.T) {
	if out, code := checkTicket(t, ejemploTicket(t)); code != 0 {
		t.Fatalf("exit %d\n%s", code, out)
	}
}

// Each missing section fails on its own: exit 1, that section named, no other one blamed.
func TestTicketCheckCadaSeccionFaltante(t *testing.T) {
	for _, s := range secciones {
		t.Run(s, func(t *testing.T) {
			out, code := checkTicket(t, sinSeccion(t, ejemploTicket(t), s))
			if code != 1 || !strings.Contains(out, s) {
				t.Fatalf("without %q: exit %d\n%s", s, code, out)
			}
			for _, otra := range secciones {
				if otra != s && strings.Contains(out, otra+":") {
					t.Fatalf("without %q it also blames %q:\n%s", s, otra, out)
				}
			}
		})
	}
}

// A heading with nothing under it is as missing as no heading.
func TestTicketCheckCadaSeccionVacia(t *testing.T) {
	for _, s := range secciones {
		t.Run(s, func(t *testing.T) {
			out, code := checkTicket(t, vaciarSeccion(t, ejemploTicket(t), s))
			if code != 1 || !strings.Contains(out, s) {
				t.Fatalf("empty %q: exit %d\n%s", s, code, out)
			}
		})
	}
}

// Every problem is named, not only the first one.
func TestTicketCheckNombraTodas(t *testing.T) {
	body := sinSeccion(t, sinSeccion(t, ejemploTicket(t), "Flow"), "Trade-offs")
	out, code := checkTicket(t, body)
	if code != 1 || !strings.Contains(out, "Flow") || !strings.Contains(out, "Trade-offs") {
		t.Fatalf("exit %d\n%s", code, out)
	}
}

// A template placeholder or an HTML comment is not content.
func TestTicketCheckPlaceholderEsVacio(t *testing.T) {
	body := cambiar(t, ejemploTicket(t), "Approving from the status command, tickets in other repositories, notifications.", "<what this ticket does not do>\n<!-- one line -->")
	if out, code := checkTicket(t, body); code != 1 || !strings.Contains(out, "Out of scope") {
		t.Fatalf("exit %d\n%s", code, out)
	}
}

// A "## Flow" inside a fenced code block is not a section.
func TestTicketCheckIgnoraCodigo(t *testing.T) {
	body := sinSeccion(t, ejemploTicket(t), "Flow")
	body = cambiar(t, body, "## C4\n", "## C4\n```\n## Flow\n1. a step\n```\n")
	if out, code := checkTicket(t, body); code != 1 || !strings.Contains(out, "Flow") {
		t.Fatalf("exit %d\n%s", code, out)
	}
}

// Type must be fix or feature, and the value must be there.
func TestTicketCheckTipoYValor(t *testing.T) {
	for nombre, body := range map[string]string{
		"bad type":   cambiar(t, ejemploTicket(t), "Type: feature", "Type: bug"),
		"no type":    cambiar(t, ejemploTicket(t), "Type: feature\n", ""),
		"no value":   regexp.MustCompile(`(?m)^Value: .*\n`).ReplaceAllString(ejemploTicket(t), ""),
		"empty type": cambiar(t, ejemploTicket(t), "Type: feature", "Type:"),
	} {
		if out, code := checkTicket(t, body); code != 1 || !strings.Contains(out, "Type and value") {
			t.Errorf("%s: exit %d\n%s", nombre, code, out)
		}
	}
	if out, code := checkTicket(t, cambiar(t, ejemploTicket(t), "Type: feature", "Type: fix")); code != 0 {
		t.Fatalf("fix: exit %d\n%s", code, out)
	}
}

// The ADR carries status, context, decision and consequences; each one missing fails on its own.
func TestTicketCheckADRCampos(t *testing.T) {
	for _, campo := range []string{"Status", "Context", "Decision", "Consequences"} {
		body := regexp.MustCompile(`(?m)^`+campo+`: .*\n`).ReplaceAllString(ejemploTicket(t), "")
		out, code := checkTicket(t, body)
		if code != 1 || !strings.Contains(out, "ADR") || !strings.Contains(strings.ToLower(out), strings.ToLower(campo)) {
			t.Errorf("ADR without %s: exit %d\n%s", campo, code, out)
		}
	}
	if out, code := checkTicket(t, cambiar(t, ejemploTicket(t), "Status: accepted", "Status: maybe")); code != 1 || !strings.Contains(out, "ADR") {
		t.Fatalf("ADR status maybe: exit %d\n%s", code, out)
	}
}

// Ceremony, greenfield|brownfield and status only take their own words.
func TestTicketCheckValoresCerrados(t *testing.T) {
	casos := []struct{ seccion, viejo, nuevo string }{
		{"Ceremony", "slice: two layers", "sprint: two layers"},
		{"Greenfield or brownfield", "brownfield: harness/go.mod", "maybe: harness/go.mod"},
		{"Status", "approved\nApproved by", "done\nApproved by"},
	}
	for _, c := range casos {
		if out, code := checkTicket(t, cambiar(t, ejemploTicket(t), c.viejo, c.nuevo)); code != 1 || !strings.Contains(out, c.seccion) {
			t.Errorf("%s = %q: exit %d\n%s", c.seccion, c.nuevo, code, out)
		}
	}
	for _, cer := range []string{"answer", "fix", "slice"} {
		if out, code := checkTicket(t, cambiar(t, ejemploTicket(t), "slice: two layers", cer+": two layers")); code != 0 {
			t.Errorf("ceremony %s: exit %d\n%s", cer, code, out)
		}
	}
	// A project (greenfield, from scratch) does not skip services and stack in its C4.
	proyecto := cambiar(t, ejemploTicket(t), "slice: two layers", "project: two layers")
	if out, code := checkTicket(t, proyecto); code != 1 || !strings.Contains(out, "C4") || !strings.Contains(out, "Stack") {
		t.Errorf("project without stack: exit %d\n%s", code, out)
	}
	conStack := cambiar(t, proyecto, "## Trade-offs", "- Services: one CLI binary, no server.\n- Stack: Go 1.25, standard library only.\n\n## Trade-offs")
	if out, code := checkTicket(t, conStack); code != 0 {
		t.Errorf("project with services and stack: exit %d\n%s", code, out)
	}
	if out, code := checkTicket(t, cambiar(t, ejemploTicket(t), "brownfield: harness/go.mod", "greenfield: harness/go.mod")); code != 0 {
		t.Errorf("greenfield: exit %d\n%s", code, out)
	}
}

// approved needs an approval line with who and when; draft does not.
func TestTicketCheckAprobadoSinLinea(t *testing.T) {
	sinLinea := cambiar(t, ejemploTicket(t), "Approved by: Owner, 2026-11-24\n", "")
	if out, code := checkTicket(t, sinLinea); code != 1 || !strings.Contains(out, "Status") {
		t.Fatalf("approved without line: exit %d\n%s", code, out)
	}
	for _, malo := range []string{"Approved by: Owner", "Approved by: 2026-11-24", "Approved by: Owner, 2026-13-45"} {
		body := cambiar(t, ejemploTicket(t), "Approved by: Owner, 2026-11-24", malo)
		if out, code := checkTicket(t, body); code != 1 || !strings.Contains(out, "Status") {
			t.Errorf("%q: exit %d\n%s", malo, code, out)
		}
	}
	borrador := cambiar(t, sinLinea, "## Status\napproved", "## Status\ndraft")
	if out, code := checkTicket(t, borrador); code != 0 {
		t.Fatalf("draft: exit %d\n%s", code, out)
	}
}

// Each role (plan, build, scout, review) names a model, and only an available one.
func TestTicketCheckModelosPorRol(t *testing.T) {
	for _, rol := range []string{"plan", "build", "scout", "review"} {
		body := regexp.MustCompile(`(?m)^- `+rol+`: .*\n`).ReplaceAllString(ejemploTicket(t), "")
		if out, code := checkTicket(t, body); code != 1 || !strings.Contains(out, "Models per role") || !strings.Contains(out, rol) {
			t.Errorf("without %s: exit %d\n%s", rol, code, out)
		}
	}
	body := cambiar(t, ejemploTicket(t), "- build: opus", "- build: wizard")
	if out, code := checkTicket(t, body); code != 1 || !strings.Contains(out, "wizard") {
		t.Fatalf("unknown model: exit %d\n%s", code, out)
	}
	// A model the Owner marked unavailable is not proposed.
	t.Setenv("ORQ_NOMBRE", "orq2")
	cfg := filepath.Join(t.TempDir(), "config.json")
	os.WriteFile(cfg, []byte(`{"modelos":{"suscripciones":{"grok":{"disponible":false}}}}`), 0o644)
	t.Setenv("ORQ_CONFIG", cfg)
	t.Setenv("ORQ_ROOT", t.TempDir())
	if out, code := checkTicket(t, ejemploTicket(t)); code != 1 || !strings.Contains(out, "grok") || !strings.Contains(out, "not available") {
		t.Fatalf("unavailable grok: exit %d\n%s", code, out)
	}
}

// Unreadable input exits 2: no argument, a missing file, a directory, binary bytes.
func TestTicketCheckIlegible(t *testing.T) {
	binario := filepath.Join(t.TempDir(), "x.md")
	os.WriteFile(binario, []byte{0xff, 0xfe, 0x00, 0x01}, 0o644)
	for nombre, args := range map[string][]string{
		"no arg":    {"ticket", "check"},
		"missing":   {"ticket", "check", filepath.Join(t.TempDir(), "nope.md")},
		"directory": {"ticket", "check", t.TempDir()},
		"binary":    {"ticket", "check", binario},
	} {
		if out, errs, code := run(t, args...); code != 2 {
			t.Errorf("%s: exit %d\n%s%s", nombre, code, out, errs)
		}
	}
}

// The template has every section, in the example's order, and fails the check until filled in.
func TestTicketPlantilla(t *testing.T) {
	raw, err := os.ReadFile(fuente(t, "../../../templates/ticket.md"))
	if err != nil {
		t.Fatal(err)
	}
	titulos := func(s string) []string {
		var xs []string
		for _, m := range regexp.MustCompile(`(?m)^## (.+)$`).FindAllStringSubmatch(s, -1) {
			xs = append(xs, strings.TrimSpace(m[1]))
		}
		return xs
	}
	if got := titulos(string(raw)); strings.Join(got, "|") != strings.Join(secciones, "|") {
		t.Fatalf("template sections %q", got)
	}
	if got := titulos(ejemploTicket(t)); strings.Join(got, "|") != strings.Join(secciones, "|") {
		t.Fatalf("example sections %q", got)
	}
	out, code := checkTicket(t, string(raw))
	if code != 1 {
		t.Fatalf("unfilled template: exit %d\n%s", code, out)
	}
	for _, s := range secciones {
		if !strings.Contains(out, s) {
			t.Errorf("unfilled template: %q not reported\n%s", s, out)
		}
	}
}
