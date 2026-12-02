package ticket

import (
	"bytes"
	_ "embed"
	"errors"
	"html/template"
	"regexp"
	"slices"
	"strings"
	"time"
)

// The canvas is a projection of one ticket into a local page for the Owner, never a second source of
// truth (vision/decisiones.md, "Product & Architecture Canvas"). It holds only what the ticket file
// and its check say, plus the time it was made, so a stale page shows. It is proportional: a fix gets
// none, a slice shows what the Owner decides on, a project adds C4. Every word from the ticket is
// escaped: the page runs nothing.

//go:embed canvas.html
var canvasHTML string

var plantilla = template.Must(template.New("canvas").Parse(canvasHTML))

// ErrSinCanvas is returned for a ceremony that gets no canvas (a fix, an answer).
var ErrSinCanvas = errors.New("sin canvas")

// errSinCanvas names why, in Spanish, for the Owner.
type errSinCanvas string

func (e errSinCanvas) Error() string        { return string(e) }
func (e errSinCanvas) Is(target error) bool { return target == ErrSinCanvas }

// etiquetas are the Spanish names of the sections, as the Owner reads them.
var etiquetas = map[string]string{
	"Type and value":              "Valor",
	"Functional requirements":     "Requisitos funcionales",
	"Non-functional requirements": "Requisitos no funcionales",
	"Implementation criteria":     "Criterios de implementación",
	"Flow":                        "Flujo",
	"C4":                          "Arquitectura (C4)",
	"Trade-offs":                  "Trade-offs",
	"ADR":                         "ADR · la decisión",
	"Out of scope":                "Fuera de alcance",
	"Acceptance criterion":        "Criterio de aceptación",
	"Ceremony":                    "Ceremonia",
	"Greenfield or brownfield":    "Proyecto nuevo o existente",
	"Models per role":             "Modelos por rol",
	"Status":                      "Estado",
	"Grounding":                   "Rutas citadas",
}

// Etiqueta is the Spanish name of a section; an unknown one keeps its name.
func Etiqueta(seccion string) string {
	if e, ok := etiquetas[seccion]; ok {
		return e
	}
	return seccion
}

type (
	bloque struct {
		ID, Titulo string
		Cuerpo     template.HTML
	}
	campo     struct{ K, V string }
	campoHTML struct {
		K string
		V template.HTML
	}
	pregunta struct{ Seccion, Detalle string }
	toca     struct {
		Titulo     string
		Clase      string // draft | ready | stale
		Texto      string
		Aprobador  string
		Fecha      string
		RevAprob   string // short approved revision, as written in Status
		RevActual  string // short revision of the ticket now
		Ready      bool
		Preguntas  []pregunta
		Incompleto bool
	}
	datosCanvas struct {
		Titulo, Ruta string
		Chips        []campo
		Toca         toca
		Valor        template.HTML
		Secciones    []bloque
		ADR          []campoHTML
		ADRCrudo     template.HTML
		Detalle      []bloque
		Revision     string
		Generado     string
	}
)

var titulo = regexp.MustCompile(`^#\s+(.+?)\s*#*\s*$`)

// Canvas renders the page for the ticket texto read from ruta, whose check gave r, made at ahora.
// Same texto, r, ruta and ahora: same bytes. A fix or an answer is refused with ErrSinCanvas.
func Canvas(texto string, r Resultado, ruta string, ahora time.Time) ([]byte, error) {
	switch r.Ceremonia {
	case "fix":
		return nil, errSinCanvas("un fix no lleva canvas: es una ceremonia ligera; léelo con orq ticket check")
	case "answer":
		return nil, errSinCanvas("una respuesta no lleva ticket ni canvas")
	}
	t := Parse(texto)
	d := datosCanvas{Ruta: ruta, Revision: corta(r.Revision), Generado: ahora.Format("2006-01-02 15:04 -0700")}
	for _, l := range strings.Split(strings.ReplaceAll(comentario.ReplaceAllString(texto, ""), "\r\n", "\n"), "\n") {
		if m := titulo.FindStringSubmatch(l); m != nil {
			d.Titulo = m[1]
			break
		}
	}
	if d.Titulo == "" {
		d.Titulo = "Ticket sin título"
	}
	d.Toca = tocaDe(t, r)

	// Header chips: what the ticket is, in one line.
	tv := camposCrudos(t.cuerpos["Type and value"], "class", "type", "value")
	if cer := r.Ceremonia; cer != "" {
		d.Chips = append(d.Chips, campo{"ceremonia", map[string]string{"slice": "slice", "project": "proyecto"}[cer]})
	}
	if v := strings.TrimSpace(tv["type"]); v != "" {
		d.Chips = append(d.Chips, campo{"tipo", v})
	}
	if v := strings.TrimSpace(tv["class"]); v != "" {
		d.Chips = append(d.Chips, campo{"clase", v})
	}
	if c := contenido(t.cuerpos["Greenfield or brownfield"]); len(c) > 0 {
		if w, _ := palabra(c, []string{"greenfield", "brownfield"}); w != "" {
			d.Chips = append(d.Chips, campo{"código", map[string]string{"greenfield": "nuevo (greenfield)", "brownfield": "existente (brownfield)"}[w]})
		}
	}

	if v := strings.TrimSpace(tv["value"]); v != "" {
		d.Valor = template.HTML(enLinea(v, false))
	} else if c, ok := t.cuerpos["Type and value"]; ok {
		d.Valor = bloques(c, false)
	}
	agregar := func(sec string, gwt bool) {
		if c, ok := t.cuerpos[sec]; ok && len(contenido(c)) > 0 {
			d.Secciones = append(d.Secciones, bloque{idDe(sec), Etiqueta(sec), bloques(c, gwt)})
		}
	}
	for _, sec := range []string{"Acceptance criterion", "Functional requirements", "Non-functional requirements", "Flow"} {
		agregar(sec, sec == "Acceptance criterion")
	}
	if _, ok := t.cuerpos["C4"]; ok && r.Ceremonia == "project" {
		d.Secciones = append(d.Secciones, bloque{"c4", Etiqueta("C4"), c4De(t.cuerpos["C4"])})
	}
	agregar("Trade-offs", false)
	agregar("Out of scope", false)
	if c, ok := t.cuerpos["ADR"]; ok && len(contenido(c)) > 0 {
		f := camposCrudos(c, "status", "context", "decision", "consequences")
		for _, k := range []struct{ n, es string }{{"status", "Estado"}, {"context", "Contexto"}, {"decision", "Decisión"}, {"consequences", "Consecuencias"}} {
			if v := strings.TrimSpace(f[k.n]); v != "" {
				d.ADR = append(d.ADR, campoHTML{k.es, template.HTML(enLinea(v, false))})
			}
		}
		if len(d.ADR) == 0 {
			d.ADRCrudo = bloques(c, false)
		}
	}
	// The rest of what the approval covers, folded: the Owner approves the whole file.
	for _, sec := range []string{"Ceremony", "Greenfield or brownfield", "Implementation criteria", "C4", "Models per role"} {
		if sec == "C4" && r.Ceremonia == "project" {
			continue
		}
		if c, ok := t.cuerpos[sec]; ok && len(contenido(c)) > 0 {
			d.Detalle = append(d.Detalle, bloque{idDe(sec), Etiqueta(sec), bloques(c, false)})
		}
	}
	var b bytes.Buffer
	if err := plantilla.Execute(&b, d); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func corta(rev string) string { return rev[:min(12, len(rev))] }

func idDe(sec string) string { return strings.ReplaceAll(normalizar(sec), " ", "-") }

// tocaDe is the first box: what waits on the Owner, read from the Status section and the check.
func tocaDe(t *Ticket, r Resultado) toca {
	k := toca{Clase: "draft", RevActual: corta(r.Revision)}
	for _, h := range r.Hallazgos {
		k.Preguntas = append(k.Preguntas, pregunta{Etiqueta(h.Seccion), h.Problema})
	}
	if r.Estado != "approved" {
		k.Titulo = "Te toca: aprobar o pedir cambios"
		k.Texto = "Lee esta página. Si está bien, responde «aprobado» en /cthulhu; si no, di qué cambio."
		k.Incompleto = len(k.Preguntas) > 0
		return k
	}
	c := t.cuerpos["Status"]
	f := campos(c, "approved by", "approved revision")
	if m := fecha.FindStringSubmatchIndex(f["approved by"]); m != nil {
		a := f["approved by"]
		k.Fecha = a[m[2]:m[3]]
		k.Aprobador = strings.TrimSpace(strings.TrimSuffix(strings.TrimRight(strings.TrimSpace(a[:m[0]]), " ,;:·—–-"), " on"))
	} else {
		k.Aprobador = f["approved by"]
	}
	k.RevAprob = corta(sha256Re.FindString(f["approved revision"]))
	k.Ready = r.Listo()
	if k.Ready {
		k.Clase, k.Titulo = "ready", "Aprobado: nada te toca"
		k.Texto = "Listo para el plan. Si cambias de idea, dilo en /cthulhu: el ticket vuelve a borrador."
	} else {
		k.Clase, k.Titulo = "stale", "Te toca: volver a aprobar"
		k.Texto = "La aprobación ya no vale para este ticket; no se entrega hasta un nuevo «aprobado»."
	}
	return k
}

// c4De shows a project's Services and Stack lines as two cells, then the rest of its C4.
func c4De(c []string) template.HTML {
	f := map[string]string{}
	var resto []string
	for _, l := range c {
		if n, v, ok := etiqueta(l, []string{"services", "stack"}); ok {
			f[n] = enLinea(strings.TrimSpace(v), false)
			continue
		}
		resto = append(resto, l)
	}
	var b strings.Builder
	b.WriteString(`<div class="grid">` + "\n")
	for _, k := range []struct{ n, es string }{{"services", "Servicios"}, {"stack", "Stack"}} {
		b.WriteString(`<div class="cell"><span class="k">` + k.es + `</span><span class="v">` + f[k.n] + "</span></div>\n")
	}
	b.WriteString("</div>\n")
	if len(contenido(resto)) > 0 {
		b.WriteString(string(bloques(resto, false)))
	}
	return template.HTML(b.String())
}

var (
	negrita  = regexp.MustCompile(`\*\*([^*]+?)\*\*`)
	gwtRe    = regexp.MustCompile(`(?i)\b(given|when|then|dad[oa]s?|cuando|entonces)\b`)
	itemUL   = regexp.MustCompile(`^\s*[-*+]\s+(.*)$`)
	itemOL   = regexp.MustCompile(`^\s*[0-9]+[.)]\s+(.*)$`)
	sangrado = regexp.MustCompile(`^(\s{2,}|\t)\S`)
)

// enLinea escapes one line of ticket text and then marks `code`, **bold** and, in an acceptance
// criterion, Given/When/Then. Only escaped text is ever wrapped: no ticket byte reaches the page raw.
func enLinea(s string, gwt bool) string {
	var b strings.Builder
	texto := func(x string) {
		e := template.HTMLEscapeString(x)
		e = negrita.ReplaceAllString(e, "<strong>$1</strong>")
		if gwt {
			e = gwtRe.ReplaceAllString(e, `<mark class="gwt">$1</mark>`)
		}
		b.WriteString(e)
	}
	prev := 0
	for _, m := range codigoRe.FindAllStringSubmatchIndex(s, -1) {
		texto(s[prev:m[0]])
		b.WriteString("<code>" + template.HTMLEscapeString(s[m[2]:m[3]]) + "</code>")
		prev = m[1]
	}
	texto(s[prev:])
	return b.String()
}

// bloques renders a section's lines: paragraphs, lists, tables, ### subheadings and fenced code. It
// is a small reading of Markdown, enough for the ticket format, not a full one.
func bloques(ls []string, gwt bool) template.HTML {
	var b strings.Builder
	var parrafo []string
	lista, items := "", []string(nil)
	cerrar := func() {
		if len(parrafo) > 0 {
			b.WriteString("<p>" + enLinea(strings.Join(parrafo, " "), gwt) + "</p>\n")
			parrafo = nil
		}
		if lista != "" {
			b.WriteString("<" + lista + ">\n")
			for _, it := range items {
				b.WriteString("<li>" + enLinea(it, gwt) + "</li>\n")
			}
			b.WriteString("</" + lista + ">\n")
			lista, items = "", nil
		}
	}
	for i := 0; i < len(ls); i++ {
		l := strings.TrimRight(ls[i], " \t")
		switch {
		case cerca.MatchString(l):
			cerrar()
			var code []string
			for i++; i < len(ls) && !cerca.MatchString(ls[i]); i++ {
				code = append(code, ls[i])
			}
			b.WriteString("<pre><code>" + template.HTMLEscapeString(strings.Join(code, "\n")) + "</code></pre>\n")
		case strings.TrimSpace(l) == "":
			cerrar()
		case subtitulo.MatchString(l):
			cerrar()
			b.WriteString("<h3>" + enLinea(subtitulo.FindStringSubmatch(l)[1], gwt) + "</h3>\n")
		case strings.HasPrefix(strings.TrimSpace(l), "|"):
			cerrar()
			var filas []string
			for ; i < len(ls) && strings.HasPrefix(strings.TrimSpace(ls[i]), "|"); i++ {
				filas = append(filas, ls[i])
			}
			i--
			b.WriteString(tabla(filas, gwt))
		case lista != "" && sangrado.MatchString(l) && !itemUL.MatchString(l) && !itemOL.MatchString(l):
			items[len(items)-1] += " " + strings.TrimSpace(l)
		case itemUL.MatchString(l), itemOL.MatchString(l):
			tipo, m := "ul", itemUL.FindStringSubmatch(l)
			if m == nil {
				tipo, m = "ol", itemOL.FindStringSubmatch(l)
			}
			if len(parrafo) > 0 || lista != tipo {
				cerrar()
			}
			lista, items = tipo, append(items, m[1])
		default:
			if lista != "" {
				cerrar()
			}
			parrafo = append(parrafo, strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(l), ">")))
		}
	}
	cerrar()
	return template.HTML(b.String())
}

// tabla renders Markdown table rows; a header row (one followed by a separator) labels each cell, so
// on a phone every row becomes a card.
func tabla(filas []string, gwt bool) string {
	celdas := func(l string) []string {
		l = strings.TrimSpace(l)
		l = strings.TrimSuffix(strings.TrimPrefix(l, "|"), "|")
		cs := strings.Split(l, "|")
		for i := range cs {
			cs[i] = strings.TrimSpace(cs[i])
		}
		return cs
	}
	var cab []string
	if len(filas) > 1 && separador.MatchString(filas[1]) {
		cab, filas = celdas(filas[0]), filas[2:]
	}
	var b strings.Builder
	b.WriteString(`<div class="tbl"><table>` + "\n")
	if cab != nil {
		b.WriteString("<tr>")
		for _, c := range cab {
			b.WriteString("<th>" + enLinea(c, gwt) + "</th>")
		}
		b.WriteString("</tr>\n")
	}
	for _, f := range filas {
		if separador.MatchString(f) {
			continue
		}
		b.WriteString("<tr>")
		for i, c := range celdas(f) {
			etq := ""
			if i < len(cab) {
				etq = ` data-label="` + template.HTMLEscapeString(cab[i]) + `"`
			}
			clase := ""
			if i == len(cab)-1 && slices.Contains([]string{"chosen", "rejected", "elegida", "descartada"}, strings.ToLower(strings.Trim(c, "*_ "))) {
				clase = ` class="dec ` + strings.ToLower(strings.Trim(c, "*_ ")) + `"`
			}
			b.WriteString("<td" + etq + clase + ">" + enLinea(c, gwt) + "</td>")
		}
		b.WriteString("</tr>\n")
	}
	b.WriteString("</table></div>\n")
	return b.String()
}
