package discovery

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
)

// Capa determinista y barata de atribución: compara la modalidad de la cita con la del texto. No
// demuestra que la cita respalde la afirmación (eso pide criterio); solo caza las incompatibilidades
// que se ven en la superficie: «sigue en evaluación» no puede sostener «ya se aprobó».
var (
	modal     = palabras("en evaluación", "se evalúa", "se evalua", "evaluar", "evaluando", "propuesta", "propongo", "proponemos", "propone", "quizá", "quizás", "tal vez", "podría", "podríamos", "hipótesis", "pendiente", "por decidir", "sin decidir", "todavía no", "aún no", "probar", "experimento", "borrador", "a futuro")
	consumado = palabras("ya se", "se aprobó", "aprobado", "aprobada", "se decidió", "decidido", "decidida", "ya existe", "implementado", "implementada", "está hecho", "funciona", "se adoptó", "adoptado", "adoptada", "ya está", "en producción", "completado", "terminado")
	negado    = palabras("no", "aún no", "todavía no", "sin", "pendiente", "falta", "faltan")
)

func palabras(ps ...string) *regexp.Regexp {
	for i, p := range ps {
		ps[i] = regexp.QuoteMeta(p)
	}
	return regexp.MustCompile(`(?i)(^|[^\p{L}])(` + strings.Join(ps, "|") + `)($|[^\p{L}])`)
}

// Atribuir da Contradicho, Ambiguo o vacío (no se puede juzgar aquí). Nunca da Respaldado: eso solo
// lo puede decir un juez con criterio o el responsable.
func Atribuir(cita, texto, clase, tipo string) string {
	afirmaHecho := consumado.MatchString(texto) && !negado.MatchString(texto)
	switch {
	case modal.MatchString(cita) && afirmaHecho:
		return Contradicho
	case clase == "observado" && (modal.MatchString(cita) || modal.MatchString(texto)):
		return Ambiguo
	case (clase == "hipotesis" || tipo == "hipotesis") && afirmaHecho:
		return Ambiguo
	}
	return ""
}

// AplicarJuicio incorpora el veredicto del juez a las afirmaciones que la capa determinista no
// pudo juzgar. Lo contradicho sale y queda entre las descartadas con su motivo; lo demás guarda su
// veredicto. Una línea ilegible, un id que no está o un veredicto desconocido no cambian nada.
func AplicarJuicio(x *Extraccion, salida string) (juzgadas int) {
	veredictos := map[string]string{}
	for l := range strings.SplitSeq(salida, "\n") {
		var v struct{ ID, Veredicto string }
		if json.Unmarshal([]byte(strings.TrimSpace(l)), &v) == nil && slices.Contains([]string{Respaldado, Contradicho, Insuficiente, Ambiguo}, v.Veredicto) {
			veredictos[v.ID] = v.Veredicto
		}
	}
	quedan := x.Afirmaciones[:0]
	for _, a := range x.Afirmaciones {
		if v, ok := veredictos[a.ID]; ok && a.Atribucion == "" {
			juzgadas++
			if v == Contradicho {
				x.Descartadas = append(x.Descartadas, Descartada{corto(a.Texto), "contradicho según el juez: la cita «" + corto(a.Cita.Texto) + "» no lo sostiene"})
				continue
			}
			a.Atribucion = v
		}
		quedan = append(quedan, a)
	}
	x.Afirmaciones = quedan
	return juzgadas
}

// ParaJuzgar presenta al juez las afirmaciones sin veredicto, una por línea en JSON.
func ParaJuzgar(x Extraccion) string {
	var b strings.Builder
	for _, a := range x.Afirmaciones {
		if a.Atribucion == "" {
			raw, _ := json.Marshal(map[string]string{"id": a.ID, "afirmacion": a.Texto, "cita": a.Cita.Texto})
			b.Write(append(raw, '\n'))
		}
	}
	return b.String()
}

// CerrarAtribucion marca pendiente lo que quedó sin veredicto: vacío nunca se lee como respaldo.
func CerrarAtribucion(x *Extraccion) (cuenta map[string]int) {
	cuenta = map[string]int{}
	for i := range x.Afirmaciones {
		if x.Afirmaciones[i].Atribucion == "" {
			x.Afirmaciones[i].Atribucion = Pendiente
		}
		cuenta[x.Afirmaciones[i].Atribucion]++
	}
	return cuenta
}
