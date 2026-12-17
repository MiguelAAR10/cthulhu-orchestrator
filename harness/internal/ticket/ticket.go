// Package ticket decides whether a ticket file carries the sections of the Owner's format that its
// ceremony needs (Requeridas): a fix needs few, a slice more, a project all but the models. A section
// that is present must not be empty, whatever the ceremony. Canvas projects a ticket into a page for
// the Owner; the ticket stays the only source. The /cthulhu skill guides the conversation
// in prose; this check decides, in code, whether the ticket it wrote is complete. Adding a section to
// the format means changing Secciones and Requeridas here.
package ticket

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Hallazgo is one problem, always tied to the section it is in.
type Hallazgo struct {
	Seccion  string
	Problema string
}

func (h Hallazgo) String() string { return h.Seccion + ": " + h.Problema }

// Resultado is what the check found.
type Resultado struct {
	Hallazgos []Hallazgo
	Estado    string // draft | approved, when readable
	Ceremonia string // answer | fix | slice | project, when readable
	Revision  string // sha256 of the ticket without its Status section: what an approval binds to
	Idioma    string // es | en from the ticket's Language field; "" when it names none or a wrong one
	// Avisos never fail the check: model suggestions, and paths a repo does not have.
	Avisos []Hallazgo
}

// Completo says the ticket has every section its ceremony needs, filled in, with no contradiction.
func (r Resultado) Completo() bool { return len(r.Hallazgos) == 0 }

// Listo says the ticket may be handed off: complete, approved by the Owner, and the approval is
// current (a stale or invented approval is already a Hallazgo).
func (r Resultado) Listo() bool { return r.Completo() && r.Estado == "approved" }

// Modelos says whether a model name may take a role. desconocido is true when the name is not a
// model at all (so the check keeps looking at the next word); err says why a known one cannot.
type Modelos func(nombre, rol string) (desconocido bool, err error)

// seccion is one section of the format: its heading, the other headings accepted for it, and what
// its content must hold beyond not being empty.
type seccion struct {
	nombre  string
	alias   []string
	validar func(c []string, t *Ticket) []string
}

// Secciones are the Owner's format, in order. The template and the example write these headings.
var Secciones = []seccion{
	{"Type and value", []string{"type and value", "type value", "value"}, validarTipo},
	{"Functional requirements", []string{"functional requirements", "fr", "frs"}, nil},
	{"Non-functional requirements", []string{"non functional requirements", "nonfunctional requirements", "nfr", "nfrs"}, nil},
	{"Implementation criteria", []string{"implementation criteria", "implementation criterion"}, nil},
	{"Flow", []string{"flow"}, nil},
	{"C4", []string{"c4", "architecture c4", "c4 architecture"}, validarC4},
	{"Trade-offs", []string{"trade offs", "tradeoffs"}, nil},
	{"ADR", []string{"adr"}, validarADR},
	{"Out of scope", []string{"out of scope"}, nil},
	{"Acceptance criterion", []string{"acceptance criterion", "acceptance criteria"}, validarAceptacion},
	{"Ceremony", []string{"ceremony"}, validarCeremonia},
	{"Greenfield or brownfield", []string{"greenfield or brownfield", "greenfield brownfield", "brownfield or greenfield"}, validarCampo},
	{"Models per role", []string{"models per role", "models by role", "models"}, validarModelos},
	{"Status", []string{"status"}, validarEstado},
}

// paraFix is the floor every ticket needs; it is also what is asked when the ceremony is unreadable.
var paraFix = []string{"Type and value", "Acceptance criterion", "Ceremony", "Greenfield or brownfield", "Status"}

// paraSlice is what a slice adds to a fix.
var paraSlice = []string{"Functional requirements", "Non-functional requirements", "Implementation criteria", "Out of scope", "Flow", "Trade-offs"}

// Riesgos are the flags of fix criterion 5 a `Risk:` line may list; a slice with one also needs an ADR.
var Riesgos = []string{"data", "money", "auth", "schema", "external", "irreversible"}

// Requeridas are the sections a ticket of ceremonia must have; riesgo says it lists a Risk flag.
// Models per role is never required: models are a suggestion. An answer makes no ticket.
func Requeridas(ceremonia string, riesgo bool) []string {
	req := slices.Clone(paraFix)
	switch ceremonia {
	case "slice":
		req = append(req, paraSlice...)
		if riesgo {
			req = append(req, "ADR")
		}
	case "project":
		req = append(append(req, paraSlice...), "C4", "ADR")
	}
	return req
}

// Nombres are the section headings, in order.
func Nombres() []string {
	var xs []string
	for _, s := range Secciones {
		xs = append(xs, s.nombre)
	}
	return xs
}

// Ticket is a parsed ticket: the content lines of each section of the format it has.
type Ticket struct {
	cuerpos map[string][]string
	veces   map[string]int // how many `## ` headings name each section
	modelos Modelos
	owner   string
	status  []string // the raw approval block, comments kept: the revision does not cover it
	res     *Resultado
}

var (
	h2          = regexp.MustCompile(`^##\s+(.+?)\s*#*\s*$`)
	cerca       = regexp.MustCompile("^\\s*(```|~~~)")
	comentario  = regexp.MustCompile(`(?s)<!--.*?-->`)
	marcador    = regexp.MustCompile(`<[^<>\n]*>`)
	separador   = regexp.MustCompile(`^\s*\|?\s*:?-{2,}:?\s*(\|\s*:?-{2,}:?\s*)*\|?\s*$`)
	noAlnum     = regexp.MustCompile(`[^a-z0-9]+`)
	numeracion  = regexp.MustCompile(`^[0-9]+[.)]?\s+`)
	vineta      = regexp.MustCompile(`^\s*(?:[-*+]|[0-9]+[.)])\s+`) // a list marker is not content
	hayAlnum    = regexp.MustCompile(`[\p{L}\p{N}]`)
	adrNumerado = regexp.MustCompile(`^adr(\s|[0-9]|$)`)
)

// normalizar turns a heading into lowercase words: "3. Trade-offs" → "trade offs".
func normalizar(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = numeracion.ReplaceAllString(s, "")
	return strings.TrimSpace(noAlnum.ReplaceAllString(s, " "))
}

// cual says which section of the format a heading is, or "" for a heading outside the format.
func cual(titulo string) string {
	n := normalizar(titulo)
	for _, s := range Secciones {
		if s.nombre == "ADR" && adrNumerado.MatchString(n) {
			return s.nombre
		}
		for _, a := range s.alias {
			if n == a || strings.HasPrefix(n, a+" ") && s.nombre != "Type and value" && a != "fr" && a != "nfr" {
				return s.nombre
			}
		}
	}
	return ""
}

// Parse splits a ticket into the sections of the format. Text before the first section, headings
// outside the format and anything inside fenced code blocks are not sections.
func Parse(texto string) *Ticket {
	texto = comentario.ReplaceAllString(strings.ReplaceAll(texto, "\r\n", "\n"), "")
	t := &Ticket{cuerpos: map[string][]string{}, veces: map[string]int{}}
	actual, enCodigo := "", false
	for _, l := range strings.Split(texto, "\n") {
		if cerca.MatchString(l) {
			enCodigo = !enCodigo
		}
		if m := h2.FindStringSubmatch(l); m != nil && !enCodigo && !strings.HasPrefix(l, "###") {
			actual = cual(m[1])
			if actual != "" {
				t.veces[actual]++
			}
			if _, ok := t.cuerpos[actual]; !ok && actual != "" {
				t.cuerpos[actual] = []string{}
			}
			continue
		}
		if actual != "" {
			t.cuerpos[actual] = append(t.cuerpos[actual], l)
		}
	}
	return t
}

// contenido keeps the lines that say something: no blank lines, no placeholders, no table
// headers or separators.
func contenido(ls []string) []string {
	var out []string
	for i, l := range ls {
		if separador.MatchString(l) {
			continue
		}
		if strings.HasPrefix(strings.TrimSpace(l), "|") && i+1 < len(ls) && separador.MatchString(ls[i+1]) {
			continue // a table header row: the rows below carry the content
		}
		if vacio(l) {
			continue
		}
		out = append(out, l)
	}
	return out
}

// vacio: nothing but placeholders (<…>), markup and punctuation.
func vacio(s string) bool {
	s = vineta.ReplaceAllString(marcador.ReplaceAllString(s, ""), "")
	t := strings.ToUpper(strings.TrimSpace(strings.Trim(strings.TrimSpace(s), "-*+>|`_: ")))
	return !hayAlnum.MatchString(s) || t == "TODO" || t == "TBD"
}

// Opciones are what the check needs from outside the ticket.
type Opciones struct {
	Modelos Modelos // nil: model names are not checked against a catalog
	Owner   string  // the only one who may approve; "" means nobody can
}

// Revision is what an approval binds to: the sha256, in hex, of the ticket without its approval block.
// The approval block is every `## Status` section, from its heading to the next `## ` heading outside
// fenced code; it holds the status word, `Approved by:` and `Approved revision:`. Line endings count
// as LF, trailing spaces and tabs and trailing blank lines do not count. Any other edit changes it.
func Revision(texto string) string {
	sum := sha256.Sum256([]byte(RevisionBody(texto)))
	return hex.EncodeToString(sum[:])
}

// RevisionBody excludes mutable status lines from both approval and context selection.
func RevisionBody(texto string) string {
	keep, _ := partirStatus(texto)
	for i, l := range keep {
		keep[i] = strings.TrimRight(l, " \t")
	}
	for len(keep) > 0 && keep[len(keep)-1] == "" {
		keep = keep[:len(keep)-1]
	}
	return strings.Join(keep, "\n")
}

var (
	businessEvidenceToken = regexp.MustCompile(`(^|[^\p{L}\p{Nd}])Business-Evidence($|[^\p{L}\p{Nd}])`)
	businessEvidenceID    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)
)

// BusinessEvidence reads the literal critical obligation in the approved body.
func BusinessEvidence(texto string) (string, error) {
	var id string
	inAcceptance, inComment, unclosedFence := false, false, false
	lines := lineas(RevisionBody(texto))
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		visible := line
		if !inComment && !unclosedFence {
			marker, info := businessFenceDelimiter(line)
			if marker != "" && (marker[0] == '~' || !strings.ContainsRune(info, '`')) {
				visible, _ = businessEvidenceLine(line, false)
				if businessEvidenceToken.MatchString(visible) {
					return "", businessEvidenceSyntax(i + 1)
				}
				if end := businessFenceEnd(lines, i, marker); end >= 0 {
					i = end
				} else {
					unclosedFence = true
				}
				continue
			}
		}
		if !unclosedFence {
			visible, inComment = businessEvidenceLine(line, inComment)
			if h2.MatchString(visible) {
				inAcceptance = line == "## Acceptance criterion"
			}
		}
		if !businessEvidenceToken.MatchString(visible) {
			continue
		}
		value, _ := strings.CutPrefix(line, "Business-Evidence: ")
		if unclosedFence || !inAcceptance || id != "" || !businessEvidenceID.MatchString(value) || businessEvidenceToken.MatchString(value) {
			return "", businessEvidenceSyntax(i + 1)
		}
		id = value
	}
	return id, nil
}

func businessEvidenceSyntax(line int) error {
	return fmt.Errorf("line %d: expected exactly one Business-Evidence: <ID> under ## Acceptance criterion", line)
}

// The declaration reader applies delimiter rules only to the already signed body.
func businessFenceDelimiter(line string) (marker, suffix string) {
	content := strings.TrimLeft(line, " ")
	if len(line)-len(content) > 3 || len(content) < 3 || content[0] != '`' && content[0] != '~' {
		return "", ""
	}
	suffix = strings.TrimLeft(content, content[:1])
	length := len(content) - len(suffix)
	if length < 3 {
		return "", ""
	}
	return content[:length], suffix
}

func businessFenceEnd(lines []string, opening int, marker string) int {
	for i := opening + 1; i < len(lines); i++ {
		closeMarker, suffix := businessFenceDelimiter(lines[i])
		if strings.HasPrefix(closeMarker, marker) && strings.Trim(suffix, " \t") == "" {
			return i
		}
	}
	return -1
}

// Leave a boundary where a comment occurs so that its removal cannot form a token.
func businessEvidenceLine(line string, inComment bool) (string, bool) {
	var visible strings.Builder
	for {
		if inComment {
			_, tail, closed := strings.Cut(line, "-->")
			if !closed {
				return visible.String(), true
			}
			line = tail
		}
		head, tail, opened := strings.Cut(line, "<!--")
		if !opened {
			return visible.String() + head, false
		}
		visible.WriteString(head)
		visible.WriteByte(' ')
		line, inComment = tail, true
	}
}

// partirStatus splits the raw ticket (comments kept) into the lines the revision covers and the lines
// of its approval block, headings included.
func partirStatus(texto string) (fuera, status []string) {
	ls := lineas(texto)
	for i, en := range enStatus(ls) {
		if en {
			status = append(status, ls[i])
		} else {
			fuera = append(fuera, ls[i])
		}
	}
	return fuera, status
}

// lineas are the raw lines of the ticket, line endings read as LF.
func lineas(texto string) []string {
	return strings.Split(strings.ReplaceAll(texto, "\r\n", "\n"), "\n")
}

// enStatus says, for each raw line, whether it is in a `## Status` section (heading included), the
// approval block the revision leaves out.
func enStatus(ls []string) []bool {
	out := make([]bool, len(ls))
	en, enCodigo := false, false
	for i, l := range ls {
		if cerca.MatchString(l) {
			enCodigo = !enCodigo
		}
		if m := h2.FindStringSubmatch(l); m != nil && !enCodigo && !strings.HasPrefix(l, "###") {
			en = cual(m[1]) == "Status"
		}
		out[i] = en
	}
	return out
}

var (
	codigoRe   = regexp.MustCompile("`([^`\n]+)`")
	sufijoLin  = regexp.MustCompile(`:[0-9]+(?:[-:][0-9]+)?$`)
	archivoExt = regexp.MustCompile(`^[\w.-]*\w\.[a-z0-9]{1,5}$`)
)

// Rutas are the paths cited in backticks in the Acceptance criterion and then the Flow, each once and
// without a `:line` suffix: a span with a slash or a file extension, no spaces, no URL, no placeholder.
func Rutas(texto string) []string {
	t := Parse(texto)
	var out []string
	for _, sec := range []string{"Acceptance criterion", "Flow"} {
		for _, m := range codigoRe.FindAllStringSubmatch(strings.Join(contenido(t.cuerpos[sec]), "\n"), -1) {
			p := sufijoLin.ReplaceAllString(strings.TrimSpace(m[1]), "")
			switch {
			case p == "", strings.ContainsAny(p, " \t<>*?$"), strings.Contains(p, "://"), strings.HasPrefix(p, "-"):
				continue
			case !strings.Contains(p, "/") && !archivoExt.MatchString(p):
				continue
			}
			if p = strings.TrimPrefix(p, "./"); !slices.Contains(out, p) {
				out = append(out, p)
			}
		}
	}
	return out
}

// Check runs every rule on texto.
func Check(texto string, o Opciones) Resultado {
	t := Parse(texto)
	t.modelos, t.owner = o.Modelos, o.Owner
	_, t.status = partirStatus(texto)
	r := Resultado{Revision: Revision(texto)}
	t.res = &r
	cer := t.ceremonia()
	if cer == "answer" {
		r.Ceremonia = cer
		r.Hallazgos = []Hallazgo{{"Ceremony", "an answer makes no ticket: answer the Owner and write no file"}}
		return r
	}
	riesgos, malos := t.riesgos()
	for _, m := range malos {
		r.Hallazgos = append(r.Hallazgos, Hallazgo{"Ceremony", fmt.Sprintf("Risk: unknown flag %q; use none or %s", m, strings.Join(Riesgos, ", "))})
	}
	req := Requeridas(cer, len(riesgos) > 0)
	for _, s := range Secciones {
		cuerpo, ok := t.cuerpos[s.nombre]
		c := contenido(cuerpo)
		switch {
		case !ok && !slices.Contains(req, s.nombre):
			// optional for this ceremony and absent: fine
		case !ok:
			motivo := ""
			if s.nombre == "ADR" && cer == "slice" {
				motivo = " (the slice lists Risk: " + strings.Join(riesgos, ", ") + ")"
			}
			r.Hallazgos = append(r.Hallazgos, Hallazgo{s.nombre, "missing (add a `## " + s.nombre + "` section)" + motivo})
		case len(c) == 0 && s.nombre == "Models per role":
			r.Avisos = append(r.Avisos, Hallazgo{s.nombre, "empty; models are a suggestion: fill it or delete the section"})
		case len(c) == 0:
			r.Hallazgos = append(r.Hallazgos, Hallazgo{s.nombre, "empty"})
		case s.validar != nil:
			for _, p := range s.validar(c, t) {
				r.Hallazgos = append(r.Hallazgos, Hallazgo{s.nombre, p})
			}
		}
		if n := t.veces[s.nombre]; n > 1 {
			r.Hallazgos = append(r.Hallazgos, Hallazgo{s.nombre, fmt.Sprintf("duplicate: %d `## %s` sections; keep one", n, s.nombre)})
		}
	}
	r.Hallazgos = append(r.Hallazgos, t.contradicciones(cer, riesgos)...)
	r.Hallazgos = append(r.Hallazgos, comentarios(texto)...)
	if r.Idioma != "" {
		r.Avisos = append(r.Avisos, t.otroIdioma(r.Idioma)...)
	}
	return r
}

// comentarioCrudo is an HTML comment as a ticket may write it, closed or not.
var comentarioCrudo = regexp.MustCompile(`(?s)<!--.*?(?:-->|\z)`)

// comentarios: a ticket holds no HTML comment. The Owner approves the whole file and the page renders
// no comment, so one is text the approval covers that nobody reads: a place to hide an instruction.
// Each is named by the line it starts on, so the skill removes it. Read on the raw file: in fenced
// code, in the Status section and unclosed too.
func comentarios(texto string) []Hallazgo {
	ls := lineas(texto)
	sec, _, _ := seccionesDe(ls)
	texto = strings.Join(ls, "\n")
	var hs []Hallazgo
	for _, m := range comentarioCrudo.FindAllStringIndex(texto, -1) {
		n := strings.Count(texto[:m[0]], "\n")
		cita, resto, _ := strings.Cut(texto[m[0]:m[1]], "\n")
		if r := []rune(cita); len(r) > 80 {
			cita, resto = string(r[:80]), "…"
		}
		if resto != "" {
			cita += " …"
		}
		donde := sec[n]
		if donde == "" {
			donde = seccionTicket
		}
		hs = append(hs, Hallazgo{donde, fmt.Sprintf("line %d: remove the HTML comment %q; a ticket holds none, as the Owner approves the whole file and the page shows no comment", n+1, cita)})
	}
	return hs
}

// contradicciones are claims the ticket disproves on its own: a fix must meet fix criterion 5 (no
// risk flag) and never lands on greenfield, which is always a project.
func (t *Ticket) contradicciones(cer string, riesgos []string) []Hallazgo {
	if cer != "fix" {
		return nil
	}
	var hs []Hallazgo
	if len(riesgos) > 0 {
		hs = append(hs, Hallazgo{"Ceremony", "a fix with Risk: " + strings.Join(riesgos, ", ") + " fails fix criterion 5: it is a slice (with an ADR)"})
	}
	if c := contenido(t.cuerpos["Greenfield or brownfield"]); len(c) > 0 {
		if w, _ := palabra(c, []string{"greenfield", "brownfield"}); w == "greenfield" {
			hs = append(hs, Hallazgo{"Greenfield or brownfield", "a fix on greenfield: greenfield is always a project"})
		}
	}
	return hs
}

// campos reads "Name: value" lines (also "- **Name:** value" and "### Name" subheadings) for the
// names asked; a value may continue on the lines below its label.
func campos(c []string, nombres ...string) map[string]string {
	out := camposCrudos(c, nombres...)
	for n, v := range out {
		if vacio(v) {
			out[n] = ""
		} else {
			out[n] = strings.TrimSpace(marcador.ReplaceAllString(v, ""))
		}
	}
	return out
}

// camposCrudos reads the same fields as campos but keeps each value as written, placeholders and
// markup included: the canvas shows the ticket's words, escaped, not a cleaned copy.
func camposCrudos(c []string, nombres ...string) map[string]string {
	out := map[string]string{}
	actual := ""
	for _, l := range c {
		if n, v, ok := etiqueta(l, nombres); ok {
			actual = n
			out[n] = strings.TrimSpace(out[n] + " " + v)
			continue
		}
		if actual != "" {
			out[actual] = strings.TrimSpace(out[actual] + " " + strings.TrimSpace(l))
		}
	}
	return out
}

var etiquetaRe = regexp.MustCompile(`^\s*(?:[-*+]\s+)?[*_]{0,2}([A-Za-z][A-Za-z -]*?)[*_]{0,2}\s*:\s*[*_]{0,2}\s*(.*)$`)
var subtitulo = regexp.MustCompile(`^\s*###+\s+(.+?)\s*#*\s*$`)

func etiqueta(l string, nombres []string) (nombre, valor string, ok bool) {
	if m := subtitulo.FindStringSubmatch(l); m != nil {
		if n := normalizar(m[1]); slices.Contains(nombres, n) {
			return n, "", true
		}
		return "", "", false
	}
	m := etiquetaRe.FindStringSubmatch(l)
	if m == nil {
		return "", "", false
	}
	n := normalizar(m[1])
	if !slices.Contains(nombres, n) {
		return "", "", false
	}
	return n, m[2], true
}

// palabra is the first of the first two words of the section's first line that is one of validas:
// "slice", "Ceremony: slice", "**fix** — one file" all read as their value.
func palabra(c []string, validas []string) (string, string) {
	ws := strings.Fields(normalizar(marcador.ReplaceAllString(c[0], "")))
	for i, w := range ws {
		if i > 1 {
			break
		}
		if slices.Contains(validas, w) {
			return w, ""
		}
	}
	return "", fmt.Sprintf("%q is not one of %s", strings.TrimSpace(c[0]), strings.Join(validas, "|"))
}

func validarTipo(c []string, t *Ticket) []string {
	f := campos(c, "type", "value", "language")
	var ps []string
	switch tipo := strings.ToLower(strings.Trim(f["type"], "*`_ ")); {
	case tipo == "":
		ps = append(ps, "missing `Type: fix|feature`")
	case tipo != "fix" && tipo != "feature":
		ps = append(ps, fmt.Sprintf("type %q is not fix|feature", f["type"]))
	}
	if f["value"] == "" {
		ps = append(ps, "missing `Value:` (who gains what, measurable)")
	}
	switch idioma := strings.ToLower(strings.Trim(f["language"], "*`_ ")); {
	case slices.Contains(Idiomas, idioma):
		t.res.Idioma = idioma
	case idioma == "":
		t.res.Avisos = append(t.res.Avisos, Hallazgo{"Language", "Type and value has no `Language: es|en` line; the page shows Spanish labels. A new ticket writes the Owner's language, `idioma` in `orq config ver`"})
	default:
		ps = append(ps, fmt.Sprintf("language %q is not es|en: the language the Owner-facing sections are written in", f["language"]))
	}
	return ps
}

// Idiomas are the languages a ticket may be written in: the Owner-facing sections (the value, what
// the Owner can do, how he tries it, what stays out) are in it, the technical ones in English.
var Idiomas = []string{"es", "en"}

// paraOwner are the sections the Owner reads in his language.
var paraOwner = []string{"Type and value", "Functional requirements", "Acceptance criterion", "Out of scope"}

// stopwords of each language, a few words that are frequent in one and absent from the other.
var stopwords = map[string][]string{
	"es": strings.Fields("el la los las que de del en un una por para con se y su sus es al lo como pero más este esta cuando dado entonces sin hay ve"),
	"en": strings.Fields("the and of to in is for with that when then given it on an as by from this are be or which can its"),
}

// otroIdioma is a warning when a section the Owner reads looks like the other language: more of its
// stopwords than of the declared one, outside backticks. A heuristic, so it never fails the ticket.
func (t *Ticket) otroIdioma(idioma string) []Hallazgo {
	otro := map[string]string{"es": "en", "en": "es"}[idioma]
	var hs []Hallazgo
	for _, sec := range paraOwner {
		texto := strings.Join(contenido(t.cuerpos[sec]), " ")
		if sec == "Type and value" {
			texto = campos(contenido(t.cuerpos[sec]), "class", "type", "language", "value")["value"]
		}
		n := map[string]int{}
		for _, w := range strings.Fields(strings.ToLower(codigoRe.ReplaceAllString(texto, " "))) {
			for _, l := range []string{idioma, otro} {
				if slices.Contains(stopwords[l], strings.Trim(w, `.,;:()"«»“”'¿?¡!`)) {
					n[l]++
				}
			}
		}
		if n[otro] >= 3 && n[otro] > n[idioma] {
			hs = append(hs, Hallazgo{sec, fmt.Sprintf("reads like %s (%d %s stopwords, %d %s) but Language is %s: write it in %s, once, with values in backticks", otro, n[otro], otro, n[idioma], idioma, idioma, idioma)})
		}
	}
	return hs
}

// EstadosADR are the statuses an ADR may have.
var EstadosADR = []string{"proposed", "accepted", "rejected", "deprecated", "superseded"}

func validarADR(c []string, _ *Ticket) []string {
	f := campos(c, "status", "context", "decision", "consequences")
	var ps []string
	for _, n := range []string{"status", "context", "decision", "consequences"} {
		if f[n] == "" {
			ps = append(ps, "missing "+n)
		}
	}
	if e := f["status"]; e != "" {
		w := strings.Fields(normalizar(e))
		if len(w) == 0 || !slices.Contains(EstadosADR, w[0]) {
			ps = append(ps, fmt.Sprintf("status %q is not one of %s", e, strings.Join(EstadosADR, "|")))
		}
	}
	return ps
}

// ceremonia is the ceremony the ticket declares, or "" when it is missing or unreadable.
func (t *Ticket) ceremonia() string {
	c := contenido(t.cuerpos["Ceremony"])
	if len(c) == 0 {
		return ""
	}
	w, _ := palabra(c, Ceremonias)
	return w
}

// riesgos reads the optional `Risk:` line of the Ceremony section: the known flags, and the unknown words.
func (t *Ticket) riesgos() (flags, desconocidos []string) {
	v := campos(contenido(t.cuerpos["Ceremony"]), "risk")["risk"]
	for _, w := range strings.Fields(normalizar(v)) {
		switch {
		case w == "none" || w == "no":
		case slices.Contains(Riesgos, w):
			flags = append(flags, w)
		default:
			desconocidos = append(desconocidos, w)
		}
	}
	return flags, desconocidos
}

var (
	dadoCuando    = []*regexp.Regexp{regexp.MustCompile(`(?i)\b(given|dad[oa]s?)\b`), regexp.MustCompile(`(?i)\b(when|cuando)\b`), regexp.MustCompile(`(?i)\b(then|entonces)\b`)}
	valorConcreto = []*regexp.Regexp{
		regexp.MustCompile(`[0-9]`),                                 // a number
		regexp.MustCompile(`"[^"\n]+"|“[^”\n]+”|«[^»\n]+»`),         // a quoted string
		regexp.MustCompile(`(^|[\s(])'[^'\n]+'([\s.,;:)]|$)`),       // 'single quoted'
		regexp.MustCompile("`[^`\n]+`"),                             // a named element in code
		regexp.MustCompile(`\b[\w-]{2,}\.[a-z0-9]{1,5}\b|\w/\w`),    // a file or a path
		regexp.MustCompile(`\b[a-z]+[A-Z]\w*\b|\b[a-z]+_[a-z_]+\b`), // an identifier
	}
)

// validarAceptacion is the minimum semantic floor: a given/when/then with one concrete value. Judging
// whether the criterion is good is the reviewer's job, not this check's.
func validarAceptacion(c []string, _ *Ticket) []string {
	texto := strings.Join(c, "\n")
	var ps []string
	for _, re := range dadoCuando {
		if !re.MatchString(texto) {
			ps = append(ps, "needs a Given/When/Then (or Dado/Cuando/Entonces)")
			break
		}
	}
	concreto := false
	for _, re := range valorConcreto {
		concreto = concreto || re.MatchString(texto)
	}
	if !concreto {
		ps = append(ps, "needs one concrete value: a number, a quoted string or a named element (`code`, a file)")
	}
	return ps
}

// Ceremonias are the lanes, lightest first.
var Ceremonias = []string{"answer", "fix", "slice", "project"}

func validarCeremonia(c []string, t *Ticket) []string {
	w, p := palabra(c, Ceremonias)
	if w == "" {
		return []string{p}
	}
	t.res.Ceremonia = w
	return nil
}

// validarC4: a project ceremony (greenfield, from scratch) names its services and stack, each in its
// own `Services:` and `Stack:` line with a real value; a placeholder, TODO or TBD is not one.
func validarC4(c []string, t *Ticket) []string {
	if t.ceremonia() != "project" {
		return nil
	}
	f := campos(c, "services", "stack")
	var ps []string
	for _, w := range []string{"Services", "Stack"} {
		if f[strings.ToLower(w)] == "" {
			ps = append(ps, "a project ceremony needs a `"+w+":` line with a real value, not a placeholder (architecture, services and stack)")
		}
	}
	return ps
}

func validarCampo(c []string, _ *Ticket) []string {
	if w, p := palabra(c, []string{"greenfield", "brownfield"}); w == "" {
		return []string{p}
	}
	return nil
}

var rolLinea = regexp.MustCompile(`(?i)^\s*(?:[-*+]\s+)?\|?\s*[*_]{0,2}(plan|build|scout|review)[*_]{0,2}\s*(?:[:=|]|\s-\s|\s—\s)\s*(.*)$`)
var (
	palabraModelo = regexp.MustCompile(`[A-Za-z0-9][A-Za-z0-9./-]*`)
	motivo        = regexp.MustCompile(`\s+[·—–-]\s+|[(,;:]`)
)

// validarModelos: each role names one model the catalog offers for it, or says none. Models are a
// suggestion: every problem here is a warning (Avisos), never a reason to fail the ticket.
func validarModelos(c []string, t *Ticket) []string {
	for _, p := range problemasModelos(c, t) {
		t.res.Avisos = append(t.res.Avisos, Hallazgo{"Models per role", p})
	}
	return nil
}

func problemasModelos(c []string, t *Ticket) []string {
	vistos := map[string]string{}
	for _, l := range c {
		if m := rolLinea.FindStringSubmatch(l); m != nil {
			rol := strings.ToLower(m[1])
			if _, ok := vistos[rol]; !ok {
				vistos[rol] = strings.TrimSpace(strings.Trim(strings.TrimSpace(m[2]), "|"))
			}
		}
	}
	var ps []string
	for _, rol := range []string{"plan", "build", "scout", "review"} {
		v, ok := vistos[rol]
		if !ok || vacio(v) {
			ps = append(ps, "missing `- "+rol+": <model> · <why>`")
			continue
		}
		if t.modelos == nil {
			continue
		}
		// Only the words before the reason name the model: "<model> · builds", "<sub> <model> (fresh session)".
		ws := palabraModelo.FindAllString(motivo.Split(v, 2)[0], -1)
		if len(ws) > 0 && strings.EqualFold(ws[0], "none") {
			continue
		}
		var err error
		conocido := false
		for _, w := range ws {
			desconocido, e := t.modelos(strings.TrimRight(w, ".-"), rol)
			if !desconocido {
				conocido, err = true, e
				break
			}
		}
		switch {
		case !conocido:
			ps = append(ps, fmt.Sprintf("%s: %q names no model in the catalog (see orq modelos), nor none", rol, v))
		case err != nil:
			ps = append(ps, rol+": "+err.Error())
		}
	}
	return ps
}

var (
	fecha    = regexp.MustCompile(`\b(\d{4}-\d{2}-\d{2})\b`)
	sha256Re = regexp.MustCompile(`\b[0-9a-f]{64}\b`)
)

// validarEstado: draft or approved. approved needs who approved it (the configured Owner, nobody
// else), when, and the revision approved, which must still be the ticket's revision.
func validarEstado(c []string, t *Ticket) []string {
	w, p := palabra(c, []string{"draft", "approved"})
	if w == "" {
		return []string{p}
	}
	t.res.Estado = w
	if w != "approved" {
		return nil
	}
	ps := append(validarAprobador(c, t), bloqueAprobacion(t.status)...)
	rev := sha256Re.FindString(campos(c, "approved revision")["approved revision"])
	switch {
	case rev == "":
		ps = append(ps, "approved without `Approved revision: <sha256>`: copy the revision `orq ticket check` printed for the draft the Owner approved")
	case rev != t.res.Revision:
		ps = append(ps, fmt.Sprintf("approval stale: the ticket changed after it was approved (approved %s…, now %s…); set it back to draft and ask the Owner again", rev[:12], t.res.Revision[:12]))
	}
	return ps
}

// The closed forms of an approved Status, matched on the raw lines: nothing is normalized away, so a
// non-Latin letter, a punctuation mark or a <…> marker is an extra character and fails.
var (
	cabeceraStatus = regexp.MustCompile(`^## Status[ \t]*$`)
	palabraAprob   = regexp.MustCompile(`^[ \t]*(?:(?i:status):[ \t]*)?(?:(?i:approved)|\*\*(?i:approved)\*\*|__(?i:approved)__|\*(?i:approved)\*|_(?i:approved)_)[ \t]*$`)
	aprobadoPor    = regexp.MustCompile(`^[ \t]*(?i:approved by):[ \t]*[\p{L}\p{N}][\p{L}\p{N} .'-]*?(?:,|[ \t](?i:on))[ \t]+\d{4}-\d{2}-\d{2}(?:[ T]\d{1,2}:\d{2}(?::\d{2})?)?[ \t]*$`)
	revisionSola   = regexp.MustCompile("^[ \\t]*(?i:approved revision):[ \\t]*(?:[0-9a-f]{64}|`[0-9a-f]{64}`)[ \\t]*$")
	lineaBlanca    = regexp.MustCompile(`^[ \t]*$`)
)

// bloqueAprobacion: the revision leaves the Status section out, so an approved one may hold only what
// the approval needs, each in a closed form read on the raw file: the heading exactly `## Status`; one
// status word line (`approved`, `Status: approved`, the word in bold or italics); one `Approved by:
// <who>, <YYYY-MM-DD>` (or `<who> on <date>`, an optional time; validarAprobador checks who); one
// `Approved revision: <sha256>`; and blank lines. Anything else, a comment, a <…> marker or one more
// character included, could carry an instruction no approval covers.
func bloqueAprobacion(raw []string) []string {
	const regla = "an approved Status holds only `approved` (or `Status: approved`), `Approved by: <Owner>, <YYYY-MM-DD>` and `Approved revision: <sha256>`, nothing more on those lines (the revision does not cover this section)"
	var ps []string
	if len(raw) > 0 && !cabeceraStatus.MatchString(raw[0]) {
		ps = append(ps, fmt.Sprintf("an approved ticket's heading is exactly `## Status` (the revision does not cover it): rewrite %q, or set the ticket back to draft", strings.TrimSpace(raw[0])))
	}
	vistas := map[string]int{}
	for _, l := range raw[min(1, len(raw)):] { // raw[0] is the `## Status` heading
		if lineaBlanca.MatchString(l) {
			continue
		}
		tipo := ""
		switch {
		case palabraAprob.MatchString(l):
			tipo = "status"
		case aprobadoPor.MatchString(l):
			tipo = "approved by"
		case revisionSola.MatchString(l):
			tipo = "approved revision"
		}
		switch vistas[tipo]++; {
		case tipo == "":
			ps = append(ps, fmt.Sprintf("%s: remove %q, or set the ticket back to draft", regla, strings.TrimSpace(l)))
		case vistas[tipo] == 2:
			ps = append(ps, fmt.Sprintf("%s, each once: remove the second %q", regla, strings.TrimSpace(l)))
		}
	}
	return ps
}

// validarAprobador: `Approved by: <Owner>, <YYYY-MM-DD>`, the Owner being the one configured.
func validarAprobador(c []string, t *Ticket) []string {
	linea := campos(c, "approved by", "approved", "approval", "approved revision")
	a := linea["approved by"]
	for _, n := range []string{"approved", "approval"} {
		if a == "" {
			a = linea[n]
		}
	}
	if a == "" {
		return []string{"approved without an approval line: add `Approved by: <who>, <YYYY-MM-DD>`"}
	}
	m := fecha.FindStringSubmatch(a)
	if m == nil {
		return []string{fmt.Sprintf("approval line %q has no date (YYYY-MM-DD)", a)}
	}
	if _, err := time.Parse("2006-01-02", m[1]); err != nil {
		return []string{fmt.Sprintf("approval line %q: %s is not a real date", a, m[1])}
	}
	quien := strings.TrimSpace(a[:strings.Index(a, m[1])])
	quien = strings.TrimSpace(strings.TrimSuffix(strings.TrimRight(quien, " ,;:·—–-"), " on"))
	switch {
	case !hayAlnum.MatchString(quien):
		return []string{fmt.Sprintf("approval line %q does not say who approved", a)}
	case t.owner == "":
		return []string{fmt.Sprintf("approved by %q, but no Owner is configured (owner in the config)", quien)}
	case !strings.EqualFold(quien, t.owner):
		return []string{fmt.Sprintf("approved by %q: only the Owner (%s) approves a ticket", quien, t.owner)}
	}
	return nil
}

// BrainContext reads only the part covered by Revision. Status cannot opt a
// worker into receiving private knowledge. An absent directive keeps Brain optional.
func BrainContext(text string) (need, digest string, err error) {
	lines, _ := partirStatus(text)
	for _, line := range lines {
		value, found := strings.CutPrefix(strings.TrimSpace(line), "Brain-Context:")
		if !found {
			continue
		}
		pin, goal, _ := strings.Cut(strings.TrimSpace(value), " ")
		if digest != "" || len(pin) != 64 || strings.Trim(pin, "0123456789abcdef") != "" || strings.TrimSpace(goal) == "" || len(goal) > 2048 {
			return "", "", fmt.Errorf("expected a single Brain-Context: SHA256 objective")
		}
		need, digest = strings.TrimSpace(goal), pin
	}
	return
}
