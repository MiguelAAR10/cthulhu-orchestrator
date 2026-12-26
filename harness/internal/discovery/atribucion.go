package discovery

import (
	"regexp"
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
