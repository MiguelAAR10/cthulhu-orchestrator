package ticket

import (
	"fmt"
	"html"
	"regexp"
	"slices"
	"strings"
)

// The Owner approves the revision, which covers every raw line of the ticket outside its Status
// section, comments included; the page is built from the parsed sections. Whatever the page leaves
// out, by whatever cause, must not pass for approved without being seen: sinUbicar compares the raw
// lines with what the page shows of the ticket, and the Te toca box shows the rest as written.

// Suelta is a raw line of the ticket the page could not place: its number in the file and its text.
type Suelta struct {
	N     int
	Texto string
}

// seccionTitulo is the key of the ticket's title in what the page shows, beside the section names.
const seccionTitulo = "#"

// seccionTicket names a problem outside the format's sections: the title, the preamble, a heading
// outside the format.
const seccionTicket = "Ticket"

// rotulos are the field labels the page shows as its own labels or chips, never as ticket text.
var rotulos = []string{"type", "value", "class", "language", "status", "context", "decision", "consequences", "services", "stack"}

var (
	// a word: letters and digits, or one symbol outside ASCII (an emoji, a circled letter, an arrow),
	// which carries meaning as a letter does
	palabraRe   = regexp.MustCompile(`[\p{L}\p{N}]+|\p{S}`)
	etiquetaTag = regexp.MustCompile(`(?s)<[^>]*>`)
	// a label the page writes inside a section (Servicios, Tecnología): not ticket text
	rotuloPagina = regexp.MustCompile(`<span class="k">[^<]*</span>`)
	// a list marker or requirement id the page replaces; a longer number is text the page would hide
	marca  = regexp.MustCompile(`^\s*(?:[-*+>]|[0-9]{1,3}[.)])\s+`)
	idSolo = regexp.MustCompile(`^(?i:n?frs?[0-9]{1,3})\b`)
	// Given/When/Then and their Spanish forms are one word each: the page may label them either way
	gwtCanon = map[string]string{"dado": "given", "dada": "given", "dados": "given", "dadas": "given", "cuando": "when", "entonces": "then"}
	// characters a reader does not see: controls, format characters (zero width, bidi overrides,
	// Unicode tags), private use, and the variation selectors that are not emoji style
	invisible = regexp.MustCompile(`[\x00-\x08\x0B-\x1F\x7F-\x9F\p{Cf}\p{Co}\x{FE00}-\x{FE0D}\x{E0100}-\x{E01EF}]`)
	// a line of markup the page draws rather than shows: a table separator, a fence, a rule
	marcado = regexp.MustCompile("^\\s*(?:\\|?\\s*:?-{2,}:?\\s*(?:\\|\\s*:?-{2,}:?\\s*)*\\|?|```+|~~~+|(?:[-*_]\\s*){3,})\\s*$")
	// what a comparison as written leaves out: spaces, and the Markdown the page turns into markup
	sinForma = regexp.MustCompile("[\\s|`*_]+")
)

// palabrasDe are the lowercase words of s; an ASCII sign is markup or punctuation, not a word.
func palabrasDe(s string) []string {
	var out []string
	for _, w := range palabraRe.FindAllString(strings.ToLower(s), -1) {
		if len(w) == 1 && !hayAlnum.MatchString(w) && w[0] < 0x80 {
			continue
		}
		if g, ok := gwtCanon[w]; ok {
			w = g
		}
		out = append(out, w)
	}
	return out
}

// visible writes each invisible character of s as ⟨U+XXXX⟩, so the Owner sees that it is there.
func visible(s string) string {
	return invisible.ReplaceAllStringFunc(s, func(c string) string {
		var b strings.Builder
		for _, r := range c {
			fmt.Fprintf(&b, "⟨U+%04X⟩", r)
		}
		return b.String()
	})
}

// comoEscrito is s for a comparison as written: no spaces, no Markdown emphasis, code or table bars.
func comoEscrito(s string) string { return sinForma.ReplaceAllString(s, "") }

// palabrasDeLinea are the words of a raw line the page must show, and the rest of the line as written
// once the page's own labels are taken off ("" for a heading). The name of a format heading is shown
// as its Spanish label, never what follows the name; a list marker, a field label (Type:, Context:,
// ### Decision) and a requirement id (FR1) are replaced by the page's own labels.
func palabrasDeLinea(l string) ([]string, string) {
	if m := h2.FindStringSubmatch(l); m != nil && !strings.HasPrefix(l, "###") {
		if sec := cual(m[1]); sec != "" {
			return masAllaDelNombre(m[1], sec), ""
		}
	}
	l = marca.ReplaceAllString(l, "")
	if _, v, ok := etiqueta(l, rotulos); ok {
		// a ### subheading is a label only when it is the label's one word, in any script
		if m := subtitulo.FindStringSubmatch(l); m == nil || len(palabrasDe(m[1])) == 1 {
			l = v
		}
	}
	l = idSolo.ReplaceAllString(strings.TrimSpace(l), "")
	return palabrasDe(l), strings.TrimLeft(l, " :.-–—")
}

// masAllaDelNombre are the words of a heading of section sec after its name: `## Flow`, `## 3. Flow`
// and `## Acceptance criteria` give none, `## Flow HIDDEN…` gives the rest. cual reads a heading
// normalized to ASCII, so the words are read again as written, in any script: a heading whose words do
// not start with one of the section's names gives them all.
func masAllaDelNombre(titulo, sec string) []string {
	ws := palabrasDe(numeracion.ReplaceAllString(strings.TrimSpace(titulo), ""))
	largo := 0
	for _, s := range Secciones {
		if s.nombre != sec {
			continue
		}
		for _, a := range s.alias {
			if aw := palabrasDe(a); len(aw) > largo && len(ws) >= len(aw) && slices.Equal(ws[:len(aw)], aw) {
				largo = len(aw)
			}
		}
	}
	return ws[largo:]
}

// flujo is the words the page shows of one section, in order; a place accounts for one line only.
type flujo struct {
	ws       []string
	usado    []bool
	palabras map[string]string // the format's words as the page shows them, in its language
}

// nuevoFlujo reads the HTML fragments that carry ticket text, without the page's own labels. A
// fragment ends with an empty word, so no line is matched across two of them.
func nuevoFlujo(fragmentos []string, palabras map[string]string) *flujo {
	f := &flujo{palabras: palabras}
	for _, h := range fragmentos {
		h = etiquetaTag.ReplaceAllString(rotuloPagina.ReplaceAllString(h, " "), " ")
		f.ws = append(append(f.ws, palabrasDe(html.UnescapeString(h))...), "")
	}
	f.usado = make([]bool, len(f.ws))
	return f
}

// plano is the text of the fragments as a comparison as written reads it.
func plano(fragmentos []string) string {
	var b strings.Builder
	for _, h := range fragmentos {
		b.WriteString(comoEscrito(html.UnescapeString(etiquetaTag.ReplaceAllString(rotuloPagina.ReplaceAllString(h, ""), ""))) + "\n")
	}
	return b.String()
}

// tomar finds ws side by side in places not yet taken, a format word possibly in its Spanish form,
// and takes them.
func (f *flujo) tomar(ws []string) bool {
	if f == nil {
		return false
	}
	for i := range f.ws {
		j := i
		for _, w := range ws {
			if j < len(f.ws) && !f.usado[j] && f.ws[j] == w {
				j++
				continue
			}
			es, ok := f.palabras[w]
			if !ok {
				j = -1
				break
			}
			esw := palabrasDe(es)
			if j+len(esw) > len(f.ws) || !slices.Equal(f.ws[j:j+len(esw)], esw) || slices.Contains(f.usado[j:j+len(esw)], true) {
				j = -1
				break
			}
			j += len(esw)
		}
		if j > i {
			for k := i; k < j; k++ {
				f.usado[k] = true
			}
			return true
		}
	}
	return false
}

// seccionesDe reads the raw lines as Parse reads the ticket: for each, the section of the format it is
// in ("" before the first one or under a heading outside the format), whether any of it is inside an
// HTML comment, and its text without comments.
func seccionesDe(ls []string) (sec []string, coment []bool, limpia []string) {
	texto := strings.Join(ls, "\n")
	en := make([]bool, len(texto))
	for _, m := range comentario.FindAllStringIndex(texto, -1) {
		for k := m[0]; k < m[1]; k++ {
			en[k] = true
		}
	}
	sec, coment, limpia = make([]string, len(ls)), make([]bool, len(ls)), make([]string, len(ls))
	actual, enCodigo, ini := "", false, 0
	for i, l := range ls {
		var b strings.Builder
		for k := 0; k < len(l); k++ {
			if en[ini+k] {
				coment[i] = true
			} else {
				b.WriteByte(l[k])
			}
		}
		ini += len(l) + 1
		limpia[i] = b.String()
		if cerca.MatchString(limpia[i]) {
			enCodigo = !enCodigo
		}
		if m := h2.FindStringSubmatch(limpia[i]); m != nil && !enCodigo && !strings.HasPrefix(limpia[i], "###") {
			actual = cual(m[1])
		}
		sec[i] = actual
	}
	return sec, coment, limpia
}

// sinUbicar are the raw lines outside Status, and the Status headings themselves, that the page does
// not show, given what it shows of each section of the ticket (mostrado, by section name, the title
// under seccionTitulo). A line is placed only in its own section: text outside the format's sections
// is never placed. A line with words is shown when its words are, side by side, in places no other
// line took (longer lines first, then the one the page shows as written); a line of signs only when
// they are on the page as written; a comment or an invisible character never, as the page renders
// neither. Each comes with the neighbouring lines that carry no letter or digit (a `<!--`, a `-->`, a
// fence), so the text reads as written, and invisible characters are written as ⟨U+XXXX⟩.
func sinUbicar(texto string, mostrado map[string][]string, palabras map[string]string) []Suelta {
	ls := lineas(texto)
	st := enStatus(ls)
	sec, coment, limpia := seccionesDe(ls)
	flujos, planos := map[string]*flujo{}, map[string]string{}
	for k, fs := range mostrado {
		flujos[k], planos[k] = nuevoFlujo(fs, palabras), plano(fs)
	}
	suelta := make([]bool, len(ls))
	palabrasL := make([][]string, len(ls))
	literal := make([]bool, len(ls))
	var orden []int
	enCodigo := false
	for i, l := range ls {
		if cerca.MatchString(l) {
			enCodigo = !enCodigo
		}
		cabecera := !enCodigo && h2.MatchString(l) && !strings.HasPrefix(l, "###")
		if st[i] && !cabecera || strings.TrimSpace(l) == "" {
			continue
		}
		if coment[i] || invisible.MatchString(strings.TrimRight(l, " \t")) {
			suelta[i] = true
			continue
		}
		ws, resto := palabrasDeLinea(l)
		switch {
		case len(ws) > 0:
			palabrasL[i] = ws
			literal[i] = resto != "" && strings.Contains(planos[sec[i]], comoEscrito(resto))
			orden = append(orden, i)
		case len(palabrasDe(l)) > 0, marcado.MatchString(l):
			// only a heading's name, a label, a marker or an id: the page's own labels; or its markup
		default:
			suelta[i] = !strings.Contains(planos[sec[i]], comoEscrito(marca.ReplaceAllString(l, "")))
		}
	}
	slices.SortStableFunc(orden, func(a, b int) int {
		if d := len(palabrasL[b]) - len(palabrasL[a]); d != 0 {
			return d
		}
		switch {
		case literal[a] && !literal[b]:
			return -1
		case literal[b] && !literal[a]:
			return 1
		}
		return 0
	})
	for _, i := range orden {
		ok := flujos[sec[i]].tomar(palabrasL[i])
		if !ok && titulo.MatchString(limpia[i]) {
			ok = flujos[seccionTitulo].tomar(palabrasL[i])
		}
		suelta[i] = !ok
	}
	muda := func(i int) bool { return !st[i] && strings.TrimSpace(ls[i]) != "" && !hayAlnum.MatchString(ls[i]) }
	for i := range ls {
		if !suelta[i] {
			continue
		}
		for k := i - 1; k >= 0 && muda(k) && !suelta[k]; k-- {
			suelta[k] = true
		}
		for k := i + 1; k < len(ls) && muda(k) && !suelta[k]; k++ {
			suelta[k] = true
		}
	}
	var out []Suelta
	for i, s := range suelta {
		if s {
			out = append(out, Suelta{i + 1, visible(strings.TrimRight(ls[i], " \t"))})
		}
	}
	return out
}
