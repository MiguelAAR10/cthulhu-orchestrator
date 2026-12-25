package cli

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// El detalle vive en negocio.md: la entrada lo enlaza y ahí solo se nombran órdenes que existen.
func TestSkillNegocio(t *testing.T) {
	if !strings.Contains(leerFuente(t, "../../../skills/cthulhu/SKILL.md"), "`negocio.md`") {
		t.Error("la entrada no enlaza negocio.md")
	}
	texto := leerFuente(t, "../../../skills/cthulhu/negocio.md")
	for _, m := range regexp.MustCompile("`cthulhu ([a-z]+)(?: ([a-z]+))?").FindAllStringSubmatch(texto, -1) {
		subs, ok := comandos[m[1]]
		if !ok || m[2] != "" && !slices.Contains(subs, m[2]) {
			t.Errorf("nombra una orden que no existe: %s", m[0])
		}
	}
	for _, w := range []string{"no los sigas", "su propio sí", "**integrada**", "dividir por capas", "Go rechaza la cita que no existe"} {
		if !strings.Contains(texto, w) {
			t.Errorf("falta %q", w)
		}
	}
}
