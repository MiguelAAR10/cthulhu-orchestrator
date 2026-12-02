package ticket

import (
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

// rotulos are the field labels the page shows as its own labels or chips, never as ticket text.
var rotulos = []string{"type", "value", "class", "status", "context", "decision", "consequences", "services", "stack"}

var (
	palabraRe   = regexp.MustCompile(`[\p{L}\p{N}]+`)
	etiquetaTag = regexp.MustCompile(`(?s)<[^>]*>`)
	idSolo      = regexp.MustCompile(`^(?i:n?frs?[0-9]+)\b`)
	gwtPalabras = []string{"given", "when", "then", "dado", "dada", "dados", "dadas", "cuando", "entonces"}
)

// palabrasDe are the lowercase words of s, without Given/When/Then, which the page turns into labels.
func palabrasDe(s string) []string {
	var out []string
	for _, w := range palabraRe.FindAllString(strings.ToLower(s), -1) {
		if !slices.Contains(gwtPalabras, w) {
			out = append(out, w)
		}
	}
	return out
}

// palabrasDeLinea are the words of a raw line the page must show. The name of a format heading is
// shown as its Spanish label, never what follows the name; a list marker, a field label (Type:,
// Context:, ### Decision) and a requirement id (FR1) are replaced by the page's own labels.
func palabrasDeLinea(l string) []string {
	if m := h2.FindStringSubmatch(l); m != nil && !strings.HasPrefix(l, "###") {
		if sec := cual(m[1]); sec != "" {
			return masAllaDelNombre(m[1], sec)
		}
	}
	l = vineta.ReplaceAllString(l, "")
	if _, v, ok := etiqueta(l, rotulos); ok {
		l = v
	}
	return palabrasDe(idSolo.ReplaceAllString(strings.TrimSpace(l), ""))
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

// flujo is the words the page shows of the ticket, in order; a place accounts for one line only.
type flujo struct {
	ws    []string
	usado []bool
}

// nuevoFlujo reads the HTML fragments that carry ticket text (never the page's own labels). A
// fragment ends with an empty word, so no line is matched across two of them.
func nuevoFlujo(fragmentos []string) *flujo {
	f := &flujo{}
	for _, h := range fragmentos {
		f.ws = append(append(f.ws, palabrasDe(html.UnescapeString(etiquetaTag.ReplaceAllString(h, " ")))...), "")
	}
	f.usado = make([]bool, len(f.ws))
	return f
}

// tomar finds ws side by side in places not yet taken, a format word possibly in its Spanish form,
// and takes them.
func (f *flujo) tomar(ws []string) bool {
	for i := range f.ws {
		j := i
		for _, w := range ws {
			if j < len(f.ws) && !f.usado[j] && f.ws[j] == w {
				j++
				continue
			}
			es, ok := palabras[w]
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

// sinUbicar are the raw lines outside Status, and the Status headings themselves, that carry a letter
// or a digit and whose words are not on the page, side by side, in what fragmentos show of the ticket;
// each comes with the neighbouring lines that carry none (a `<!--`, a `-->`, a fence), so the text
// reads as written. Longer lines are placed first, so a short line does not take the place of a long
// one.
func sinUbicar(texto string, fragmentos []string) []Suelta {
	ls := lineas(texto)
	st := enStatus(ls)
	palabrasL := make([][]string, len(ls))
	var orden []int
	enCodigo := false
	for i, l := range ls {
		if cerca.MatchString(l) {
			enCodigo = !enCodigo
		}
		cabecera := !enCodigo && h2.MatchString(l) && !strings.HasPrefix(l, "###")
		if (!st[i] || cabecera) && hayAlnum.MatchString(l) {
			palabrasL[i] = palabrasDeLinea(l)
			if len(palabrasL[i]) > 0 {
				orden = append(orden, i)
			}
		}
	}
	slices.SortStableFunc(orden, func(a, b int) int { return len(palabrasL[b]) - len(palabrasL[a]) })
	f := nuevoFlujo(fragmentos)
	suelta := make([]bool, len(ls))
	for _, i := range orden {
		suelta[i] = !f.tomar(palabrasL[i])
	}
	muda := func(i int) bool { return !st[i] && strings.TrimSpace(ls[i]) != "" && !hayAlnum.MatchString(ls[i]) }
	for i := range ls {
		if !suelta[i] || !hayAlnum.MatchString(ls[i]) {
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
			out = append(out, Suelta{i + 1, strings.TrimRight(ls[i], " \t")})
		}
	}
	return out
}
