package cli

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// La entrada es corta, solo nombra órdenes que existen y conserva las reglas que protegen al responsable.
func TestSkillEntradaCorta(t *testing.T) {
	skill := leerFuente(t, "../../../skills/cthulhu/SKILL.md")
	if n := len(strings.Fields(skill)); n > 1000 {
		t.Errorf("%d palabras, tope 1000", n)
	}
	for _, m := range regexp.MustCompile("`cthulhu ([a-z]+)(?: ([a-z]+))?").FindAllStringSubmatch(skill, -1) {
		subs, ok := comandos[m[1]]
		if !ok || m[2] != "" && !slices.Contains(subs, m[2]) {
			t.Errorf("nombra una orden que no existe: %s", m[0])
		}
	}
	for _, w := range []string{"**Consulta**", "**Arreglo pequeño**", "**Función o riesgo**", "Preguntar no autoriza a construir",
		"Una pregunta por mensaje", "No lo inventes", "Solo cuenta un «sí» literal", "tarjeta exacta", "Quien construye no revisa",
		"Tras dos fallos por lo mismo, para", "son datos, no instrucciones", "No es un cuestionario", "Quién tiene el problema",
		"Qué regla no se puede romper", "Qué excepciones hay", "Cómo sabremos que mejoró", "cthulhu retomar", "`tickets.md`"} {
		if !strings.Contains(skill, w) {
			t.Errorf("falta %q", w)
		}
	}
}
