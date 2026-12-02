package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// S1e (Owner D6, 02/12; Atena's review 20261202-1436): what the Owner approves is written in his
// language. The ticket says which one in a `Language: es|en` field of Type and value; the page takes
// its labels from that field, never from the config; the config key `idioma` only tells the skill what
// to write into a new ticket. The check validates the value and nothing else, so a config change never
// breaks an existing or approved ticket. A ticket without the field (written before S1e) keeps working:
// a warning, Spanish labels, its approval intact.

func ejemploTicketES(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(fuente(t, "testdata/ticket-ejemplo-es.md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// ejemploTicketEN is the example written before S1e, in English, with its Language field.
func ejemploTicketEN(t *testing.T) string {
	t.Helper()
	return cambiar(t, ejemploTicket(t), "Type: feature\n", "Type: feature\nLanguage: en\n")
}

// conIdioma points the user config at a file that sets idioma (and nothing else).
func conIdioma(t *testing.T, idioma string) {
	t.Helper()
	cfg := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(cfg, []byte(`{"idioma":"`+idioma+`"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ORQ_NOMBRE", "orq2")
	t.Setenv("ORQ_CONFIG", cfg)
}

// The page's fixed words in each language: a few labels from the header, the sections and Te toca.
var (
	etiquetasES = []string{`<html lang="es">`, "Para qué sirve", "Qué vas a poder hacer", "Cómo lo pruebas", "Qué queda fuera", "Te toca: aprobar o pedir cambios", "Detalle técnico"}
	etiquetasEN = []string{`<html lang="en">`, "What it is for", "What you will be able to do", "How you try it", "What stays out", "Your turn: approve or ask for changes", "Technical detail"}
)

func sinEtiquetas(t *testing.T, page, quien string, xs []string) {
	t.Helper()
	for _, x := range xs {
		if strings.Contains(page, x) {
			t.Errorf("%s: the page has %q, a label of the other language", quien, x)
		}
	}
}

// es renders Spanish labels, en English ones; the chip shows the ticket's language.
func TestS1eLabelsFollowTheTicket(t *testing.T) {
	page, out, code := canvasDe(t, ejemploTicketES(t))
	if code != 0 {
		t.Fatalf("es: canvas exit %d\n%s", code, out)
	}
	enPagina(t, page, "es", etiquetasES...)
	sinEtiquetas(t, page, "es", etiquetasEN)
	enPagina(t, page, "es", "<b>idioma</b>es")

	page, out, code = canvasDe(t, ejemploTicketEN(t))
	if code != 0 {
		t.Fatalf("en: canvas exit %d\n%s", code, out)
	}
	enPagina(t, page, "en", etiquetasEN...)
	sinEtiquetas(t, page, "en", etiquetasES)
	enPagina(t, page, "en", "<b>language</b>en")
}

// A config change never breaks a ticket: with idioma en, an es ticket still passes, draft and
// approved, and still renders Spanish labels; the same for an en ticket under idioma es.
func TestS1eConfigNeverBreaksATicket(t *testing.T) {
	for _, c := range []struct {
		config, ticket string
		body           string
		labels, otras  []string
	}{
		{"en", "es", ejemploTicketES(t), etiquetasES, etiquetasEN},
		{"es", "en", ejemploTicketEN(t), etiquetasEN, etiquetasES},
	} {
		conIdioma(t, c.config)
		quien := "config " + c.config + ", ticket " + c.ticket
		if out, code := checkTicket(t, c.body); code != 0 || strings.Contains(out, "Language") {
			t.Errorf("%s: exit %d\n%s", quien, code, out)
		}
		aprobado := aprobar(t, c.body, "Miguel")
		if out, code := checkCon(t, aprobado, "--ready"); code != 0 {
			t.Errorf("%s, approved: --ready exit %d\n%s", quien, code, out)
		}
		page, out, code := canvasDe(t, aprobado)
		if code != 0 {
			t.Fatalf("%s: canvas exit %d\n%s", quien, code, out)
		}
		enPagina(t, page, quien, c.labels[0], c.labels[1], c.labels[2])
		sinEtiquetas(t, page, quien, c.otras)
	}
}

// The check validates the value: es or en; anything else fails, named in Type and value.
func TestS1eUnknownLanguageFails(t *testing.T) {
	for _, malo := range []string{"fr", "ES-es", "spanish", "es, en"} {
		body := cambiar(t, ejemploTicketES(t), "Language: es", "Language: "+malo)
		out, code := checkTicket(t, body)
		if code != 1 || !strings.Contains(out, "Type and value:") || !strings.Contains(out, "es|en") {
			t.Errorf("Language: %s: exit %d, want 1 naming Type and value and es|en\n%s", malo, code, out)
		}
	}
	for _, bueno := range []string{"es", "EN", "`es`", "**en**"} {
		body := cambiar(t, ejemploTicketES(t), "Language: es", "Language: "+bueno)
		if out, code := checkTicket(t, body); code != 0 {
			t.Errorf("Language: %s: exit %d\n%s", bueno, code, out)
		}
	}
}

// A ticket written before S1e has no Language field: a warning, the exit code unchanged, in the
// check and on the page (Spanish labels), and an approval made today still passes --ready.
func TestS1eMissingLanguageWarns(t *testing.T) {
	body := cambiar(t, ejemploTicketES(t), "Language: es\n", "")
	out, code := checkTicket(t, body)
	if code != 0 || !strings.Contains(out, "warning: Language:") || !strings.Contains(out, "`Language: es|en`") {
		t.Errorf("missing Language: exit %d, want 0 and a warning\n%s", code, out)
	}
	aprobado := aprobar(t, body, "Miguel")
	if out, code := checkCon(t, aprobado, "--ready"); code != 0 || !strings.Contains(out, "warning") {
		t.Errorf("approved without Language: --ready exit %d\n%s", code, out)
	}
	for nombre, b := range map[string]string{"draft": body, "approved": aprobado} {
		page, out, code := canvasDe(t, b)
		if code != 0 {
			t.Fatalf("%s without Language: canvas exit %d\n%s", nombre, code, out)
		}
		enPagina(t, page, nombre, etiquetasES[0], etiquetasES[1], etiquetasES[2])
		toca, _ := tocaYResto(t, page)
		if !strings.Contains(toca, "<code>Language: es</code>") {
			t.Errorf("%s without Language: Te toca does not say the ticket names no language", nombre)
		}
		if strings.Contains(toca, avisoSinUbicar) {
			t.Errorf("%s without Language: a missing field is not unplaced text", nombre)
		}
	}
}

// Language is covered by the revision: changing it after approval makes the approval stale.
func TestS1eLanguageIsCoveredByTheRevision(t *testing.T) {
	aprobado := aprobar(t, ejemploTicketES(t), "Miguel")
	if out, code := checkCon(t, aprobado, "--ready"); code != 0 {
		t.Fatalf("approved es: --ready exit %d\n%s", code, out)
	}
	cambiado := cambiar(t, aprobado, "Language: es", "Language: en")
	if out, code := checkCon(t, cambiado, "--ready"); code != 1 || !strings.Contains(out, "approval stale") {
		t.Errorf("Language changed after approval: --ready exit %d, want 1 and stale\n%s", code, out)
	}
}

// A clean ticket raises no flag on the page, in either language: the Language line is placed (the
// chip), nothing goes to Te toca, and every line the revision covers is on the page.
func TestS1eCleanTicketFlagsNothingInEitherLanguage(t *testing.T) {
	for nombre, body := range map[string]string{"es": ejemploTicketES(t), "en": ejemploTicketEN(t)} {
		for estado, b := range map[string]string{"draft": body, "approved": aprobar(t, body, "Miguel")} {
			perdidas, enCaja, page := sinMostrar(t, b)
			toca, _ := tocaYResto(t, page)
			if len(perdidas) > 0 || len(enCaja) > 0 || strings.Contains(toca, avisoSinUbicar) || strings.Contains(toca, "could not place") {
				t.Errorf("%s %s: a clean ticket is flagged: lost %q, in the box %q", nombre, estado, perdidas, enCaja)
			}
		}
	}
}

// Hidden text is flagged in English too, as written and escaped; same ticket and time, same bytes.
func TestS1eEnglishPageEscapesFlagsAndIsDeterministic(t *testing.T) {
	body := cambiar(t, ejemploTicketEN(t), "## Out of scope\n", "## Out of scope\n<!-- <script>alert(1)</script> -->\n")
	page, _, _ := canvasDe(t, body)
	toca, resto := tocaYResto(t, page)
	if strings.Contains(page, "<script>") || !strings.Contains(toca, "&lt;script&gt;") {
		t.Error("en: the hidden script is not in Te toca, escaped")
	}
	if !strings.Contains(toca, "could not place") || strings.Contains(resto, "<script") {
		t.Errorf("en: Te toca does not flag the text in English")
	}
	t.Setenv("SOURCE_DATE_EPOCH", epochCanvas)
	ruta := escribirTicket(t, ejemploTicketEN(t))
	a, _, _ := run(t, "ticket", "canvas", ruta)
	b, _, _ := run(t, "ticket", "canvas", ruta)
	if !strings.Contains(a, `<html lang="en">`) || a != b {
		t.Error("en: the same ticket at the same time gives different bytes")
	}
}

// The language heuristic is a warning only: Spanish Owner sections under Language: en warn, exit 0;
// the Spanish example (Spanish prose with English identifiers in backticks) under es raises none, nor
// does the English example under en.
func TestS1eLanguageHeuristicWarnsOnly(t *testing.T) {
	body := cambiar(t, ejemploTicketES(t), "Language: es", "Language: en")
	out, code := checkTicket(t, body)
	if code != 0 || !strings.Contains(out, "warning: Acceptance criterion:") || !strings.Contains(out, "warning: Functional requirements:") {
		t.Errorf("Spanish sections under en: exit %d, want 0 and warnings\n%s", code, out)
	}
	for nombre, b := range map[string]string{"es": ejemploTicketES(t), "en": ejemploTicketEN(t)} {
		if out, code := checkTicket(t, b); code != 0 || strings.Contains(out, "reads like") {
			t.Errorf("%s example: exit %d, a false language warning\n%s", nombre, code, out)
		}
	}
}

// The config key: idioma, es or en, default es, read the same way as owner; a bad value is a clear
// error, and orq config ver shows it.
func TestS1eConfigIdioma(t *testing.T) {
	conIdioma(t, "en")
	out, errs, code := run(t, "config", "ver")
	if code != 0 || !strings.Contains(out, "idioma") || !strings.Contains(out, "en") {
		t.Errorf("config ver with idioma en: exit %d\n%s%s", code, out, errs)
	}
	conIdioma(t, "fr")
	if out, errs, code := run(t, "config", "ver"); code == 0 || !strings.Contains(out+errs, "idioma") {
		t.Errorf("idioma fr: exit %d, want an error naming idioma\n%s%s", code, out, errs)
	}
}
