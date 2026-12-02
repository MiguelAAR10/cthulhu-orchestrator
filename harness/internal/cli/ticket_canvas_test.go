package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// S1a · `orq ticket canvas` projects a ticket into one local HTML page for the Owner. The ticket is the
// only source: the page is regenerated, never edited. It is proportional to the ceremony: a fix gets
// no canvas, a slice shows its value, acceptance criterion, FR, NFR, Flow, Trade-offs, Out of scope and
// ADR, and a project adds C4. "Te toca" comes first.

// epochCanvas is a fixed generation time: the footer shows it, so a stale page is visible.
const epochCanvas = "1764000000"

// canvasDe renders body with `orq ticket canvas FILE -o OUT` and returns the page, the CLI output and
// the exit code. The page is "" when no file was written.
func canvasDe(t *testing.T, body string) (string, string, int) {
	t.Helper()
	t.Setenv("SOURCE_DATE_EPOCH", epochCanvas)
	out := filepath.Join(t.TempDir(), "canvas.html")
	so, se, code := run(t, "ticket", "canvas", escribirTicket(t, body), "-o", out)
	raw, err := os.ReadFile(out)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return string(raw), so + se, code
}

func enPagina(t *testing.T, html string, quien string, xs ...string) {
	t.Helper()
	for _, x := range xs {
		if !strings.Contains(html, x) {
			t.Errorf("%s: the page has no %q", quien, x)
		}
	}
}

// A slice draft renders every section a slice shows, under plain Spanish labels, never the format's
// jargon (FR, NFR, C4, ADR, Trade-offs). "Te toca" comes first, then the value, then what the Owner
// can do, how he tries it and what stays out; the Given/When/Then becomes Dado/Cuando/Entonces.
func TestCanvasSliceRendersEverySection(t *testing.T) {
	html, out, code := canvasDe(t, ejemploTicket(t))
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, out)
	}
	orden := []string{
		"Te toca: aprobar o pedir cambios",
		"orq status lists the tickets waiting for the Owner",             // the title
		"Para qué sirve", "so no approved idea sits unnoticed for a day", // Type and value
		"Qué vas a poder hacer", "prints one line per", "folder prints", // Functional requirements
		"Cómo lo pruebas", ">Dado<", "tickets 01 (approved)", ">Cuando<", "the Owner runs", ">Entonces<", "03 marked", // Acceptance criterion
		"Qué queda fuera", "Approving from the status command", // Out of scope
		"Qué tan bien debe funcionar", "100 tickets add under 50 ms", "works in a plain Claude Code terminal", // NFR
		"Paso a paso", "The Owner runs", "approved ones are counted", // Flow
		"Opciones que se pesaron", "<table", "A favor", "En contra", "elegida", "Keep an index in .orq", "a second truth that drifts", "descartada", // Trade-offs
		"Decisión registrada", "aceptada", "reuses the ticket check; no index", "past about 1,000 tickets an index may be needed", // ADR
	}
	enPagina(t, html, "slice", append([]string{"<!DOCTYPE html>", `lang="es"`}, orden...)...)
	cuerpo := html[strings.Index(html, "<body"):]
	for i := 1; i < len(orden); i++ {
		if a, b := strings.Index(cuerpo, orden[i-1]), strings.Index(cuerpo, orden[i]); a >= 0 && b >= 0 && a > b {
			t.Errorf("%q must come before %q", orden[i-1], orden[i])
		}
	}
	for _, jerga := range []string{">FR1", "FR1:", "NFR1", "Requisitos funcionales", "Requisitos no funcionales", ">Trade-offs<", ">ADR", ">Option<", ">Against<"} {
		if strings.Contains(cuerpo, jerga) {
			t.Errorf("the page shows the format's jargon %q", jerga)
		}
	}
	if n := strings.Count(html, `class="gwt"`); n < 3 {
		t.Errorf("Dado/Cuando/Entonces: %d marked, want 3", n)
	}
	if strings.Contains(html, `id="c4"`) {
		t.Error("a slice shows no C4 section of its own; C4 is for a project")
	}
	if strings.Contains(html, "<script") {
		t.Error("the page runs no script")
	}
}

// An incomplete draft lists what is still open after "Te toca".
func TestCanvasDraftListsOpenQuestions(t *testing.T) {
	html, out, code := canvasDe(t, sinSeccion(t, ejemploTicket(t), "Flow"))
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, out)
	}
	enPagina(t, html, "incomplete draft", "Te toca: aprobar o pedir cambios", "Preguntas abiertas", "Paso a paso")
}

// A fix gets no canvas: exit 1, a clear message, no file.
func TestCanvasFixIsRefused(t *testing.T) {
	fix := cambiar(t, ejemploTicket(t), "slice: two layers change", "fix: two layers change")
	html, out, code := canvasDe(t, fix)
	if code != 1 || !strings.Contains(out, "un fix no lleva canvas") {
		t.Fatalf("fix: exit %d, want 1 with \"un fix no lleva canvas\"\n%s", code, out)
	}
	if html != "" {
		t.Error("fix: a page was written")
	}
}

// A project adds C4 with its services and stack.
func TestCanvasProjectShowsC4(t *testing.T) {
	p := cambiar(t, ejemploTicket(t), "slice: two layers change", "project: a new service")
	p = cambiar(t, p, "brownfield: harness/go.mod", "greenfield: nothing but harness/go.mod")
	p = cambiar(t, p, "- Context: Owner → orq CLI → project files.",
		"- Context: Owner → orq CLI → project files.\nServices: status-api, ticket-reader\nStack: Go 1.23, SQLite")
	html, out, code := canvasDe(t, p)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, out)
	}
	enPagina(t, html, "project", `id="c4"`, "Piezas y tecnología", "Servicios", "status-api, ticket-reader", "Tecnología", "Go 1.23, SQLite",
		"Owner → orq CLI → project files.")
}

// Every piece of ticket text is escaped: nothing in the ticket runs in the page.
func TestCanvasEscapesHTML(t *testing.T) {
	const ataque = `<script>alert(1)</script><img src=x onerror=alert(2)>"><svg onload=alert(3)>`
	b := ejemploTicket(t)
	b = cambiar(t, b, "# Ticket 02 · orq status", "# Ticket 02 · "+ataque+" orq status")
	b = cambiar(t, b, "Value: the Owner sees", "Value: "+ataque+" **bold "+ataque+"** the Owner sees")
	b = cambiar(t, b, "- FR1: `orq status`", "- FR1: `"+ataque+"` "+ataque+" `orq status`")
	b = cambiar(t, b, "1. The Owner runs", "1. "+ataque+" The Owner runs")
	b = cambiar(t, b, "| chosen |", "| "+ataque+" |")
	b = cambiar(t, b, "Approving from the status command", ataque+" Approving from the status command")
	b = cambiar(t, b, "Decision: `orq status` reads", "Decision: "+ataque+" `orq status` reads")
	b = cambiar(t, b, "Given tickets 01", "Given "+ataque+" tickets 01")
	html, out, code := canvasDe(t, b)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, out)
	}
	for _, malo := range []string{"<script", "<img", "<svg", "onerror=alert(2)>"} {
		if strings.Contains(html, malo) {
			t.Errorf("the page holds raw %q from the ticket", malo)
		}
	}
	if n := strings.Count(html, "&lt;script&gt;alert(1)&lt;/script&gt;"); n < 8 {
		t.Errorf("the attack shows escaped %d times, want 8 (one per place)", n)
	}
}

// An approved ticket shows who approved it, when, and its short revision, and that --ready passed;
// a stale approval says --ready failed.
func TestCanvasApprovedShowsRevision(t *testing.T) {
	ej := ejemploTicket(t)
	rev := revisionDe(ej)
	html, out, code := canvasDe(t, aprobar(t, ej, "Miguel"))
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, out)
	}
	enPagina(t, html, "approved", "Miguel", "2026-11-26", rev[:12], "--ready", "pasó")
	if strings.Contains(html, "aprobar o pedir cambios") {
		t.Error("an approved ticket does not ask to be approved")
	}
	viejo := cambiar(t, aprobar(t, ej, "Miguel"), "Value: the Owner sees", "Value: the Owner now sees")
	html, out, code = canvasDe(t, viejo)
	if code != 0 {
		t.Fatalf("stale: exit %d\n%s", code, out)
	}
	enPagina(t, html, "stale approval", "Miguel", rev[:12], "--ready", "falló", "approval stale")
}

// Same ticket, same time: the same bytes. The footer carries the revision and the generation time.
func TestCanvasIsDeterministic(t *testing.T) {
	t.Setenv("SOURCE_DATE_EPOCH", epochCanvas)
	ruta := escribirTicket(t, ejemploTicket(t))
	a, ea, ca := run(t, "ticket", "canvas", ruta)
	b, eb, cb := run(t, "ticket", "canvas", ruta)
	if ca != 0 || cb != 0 {
		t.Fatalf("exit %d, %d\n%s%s", ca, cb, ea, eb)
	}
	if a != b {
		t.Fatal("two renders of the same ticket at the same time differ")
	}
	cuando := time.Unix(1764000000, 0).UTC().Format("2006-01-02 15:04")
	enPagina(t, a, "footer", revisionDe(ejemploTicket(t))[:12], cuando)
	t.Setenv("SOURCE_DATE_EPOCH", "1764003600")
	if c, _, _ := run(t, "ticket", "canvas", ruta); c == a {
		t.Error("another generation time gives the same page: the footer does not show when it was made")
	}
}

// A wrong call is exit 2 and names the usage.
func TestCanvasWrongCall(t *testing.T) {
	for _, args := range [][]string{
		{"ticket", "canvas"},
		{"ticket", "canvas", "-o"},
		{"ticket", "canvas", "a.md", "b.md"},
		{"ticket", "canvas", filepath.Join(t.TempDir(), "missing.md")},
	} {
		if _, errs, code := run(t, args...); code != 2 || errs == "" {
			t.Errorf("%v: exit %d, want 2 with a message", args, code)
		}
	}
}
