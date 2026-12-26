package discovery

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"orq/internal/mapa"
)

// Estado en código de una afirmación: sale de las citas de código y prueba de las funciones y
// reglas del mapa a las que apunta, releídas en el commit actual. Sin vínculo con una función o
// una regla queda vacío: sin evidencia, no se adivina.
const (
	CodigoProbado = "probado"    // 🟢 código y prueba citados, sin cambios
	CodigoParcial = "parcial"    // 🟡 código citado sin prueba
	CodigoCambio  = "cambió"     // 🟡 una cita cambió desde que se adoptó el mapa: perdió el verde
	SinCodigo     = "sin_codigo" // 🔴 la función o la regla no cita código
)

type EnCodigo struct {
	Estado    string   `json:"estado,omitempty"`
	Evidencia []string `json:"evidencia"` // ruta:línea · estado de la cita
}

// esPruebaReal: la línea citada declara una prueba (Go, o test/it de JavaScript), no un comentario
// ni cualquier línea de un archivo de pruebas. Que se haya ejecutado en verde es otra cosa: pendiente.
var declaraPrueba = regexp.MustCompile("^\\s*(func (Test|Fuzz)\\w*\\(|(test|it)\\(\\s*['\"`])")

func esPruebaReal(linea string) bool { return declaraPrueba.MatchString(linea) }

var diceIncompleto = palabras("incompleta", "incompleto", "incompletas", "incompletos", "parcial", "parcialmente", "pendiente", "falta", "faltan", "no existe", "aún no", "todavía no", "sin implementar")

type citasNodo struct{ codigo, pruebas []string }

// citasPorNodo da las partes con código de cada nodo: una función o una regla es una parte; un
// componente son sus funciones y sus reglas.
func citasPorNodo(m mapa.Mapa) map[string][]citasNodo {
	out := map[string][]citasNodo{}
	for _, f := range m.Funciones {
		parte := citasNodo{f.Codigo, f.Pruebas}
		out[f.ID] = append(out[f.ID], parte)
		for _, c := range f.Componentes {
			out[c] = append(out[c], parte)
		}
	}
	for _, r := range m.Reglas {
		parte := citasNodo{r.Codigo, r.Pruebas}
		out[r.ID] = append(out[r.ID], parte)
		out[r.Componente] = append(out[r.Componente], parte)
	}
	return out
}

// enCodigo calcula el estado de una afirmación y el nodo que lo decide. Probado exige que todas
// las partes tengan código y prueba vigentes; basta una cita cambiada para perder el verde.
func enCodigo(a Afirmacion, nodos map[string][]citasNodo, citas map[string]mapa.Cita) (EnCodigo, string) {
	out := EnCodigo{Evidencia: []string{}}
	var partes []citasNodo
	nodo := ""
	for _, r := range a.Relaciones {
		// Solo acredita implementación quien implementa o verifica; depender de algo probado no lo es.
		if ps, ok := nodos[r.A]; ok && (r.Tipo == "implementa" || r.Tipo == "verifica") {
			partes, nodo = append(partes, ps...), primero(nodo, r.A)
		}
	}
	if nodo == "" {
		return out, ""
	}
	cambio, conCodigo, probadas := false, 0, 0
	for _, p := range partes {
		for _, c := range slices.Concat(p.codigo, p.pruebas) {
			estado := citas[c].Estado
			if estado == "" {
				estado = "sin releer"
			}
			cambio = cambio || estado != mapa.CitaVigente && estado != mapa.CitaMovida
			if e := c + " · " + estado; !slices.Contains(out.Evidencia, e) {
				out.Evidencia = append(out.Evidencia, e)
			}
		}
		if len(p.codigo) > 0 {
			conCodigo++
			if slices.ContainsFunc(p.pruebas, func(c string) bool { return esPruebaReal(citas[c].Texto) }) {
				probadas++
			}
		}
	}
	switch {
	case conCodigo == 0:
		out.Estado = SinCodigo
	case cambio:
		out.Estado = CodigoCambio
	case probadas == len(partes):
		out.Estado = CodigoProbado
	default:
		out.Estado = CodigoParcial
	}
	return out, nodo
}

func primero(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// tensionConCodigo dice por qué la afirmación choca con el código, o vacío.
func tensionConCodigo(a Afirmacion, c EnCodigo) string {
	switch {
	case c.Estado == CodigoProbado && diceIncompleto.MatchString(a.Texto):
		return "el original lo da por incompleto, pero tiene código y prueba: " + strings.Join(c.Evidencia, ", ")
	case c.Estado == SinCodigo && a.Naturaleza == "hecho" && !negado.MatchString(a.Texto):
		return "el original lo da por hecho, pero el mapa no cita código"
	}
	return ""
}

func disputaConCodigo(a Afirmacion, fuente, nodo, motivo string, version int, adoptada bool) Disputa {
	return Disputa{a.ID, a.Texto, "original " + fuente + " «" + a.Cita.Texto + "»", nodo, motivo, fmt.Sprintf("mapa v%d, citas releídas en el commit actual", version),
		!adoptada && (a.Horizonte == "ahora" || a.Horizonte == "proximo")}
}

// contradiceCodigo: cada «contradice» contra una función o un componente que cita código choca con
// ese código. Devuelve nodo → evidencia.
func contradiceCodigo(a Afirmacion, nodos map[string][]citasNodo, citas map[string]mapa.Cita) [][2]string {
	var out [][2]string
	for _, r := range a.Relaciones {
		if r.Tipo != "contradice" {
			continue
		}
		c, _ := enCodigo(Afirmacion{Relaciones: []Relacion{{Tipo: "implementa", A: r.A}}}, nodos, citas)
		if c.Estado != "" && c.Estado != SinCodigo {
			out = append(out, [2]string{r.A, "el original lo contradice, pero tiene código: " + strings.Join(c.Evidencia, ", ")})
		}
	}
	return out
}
