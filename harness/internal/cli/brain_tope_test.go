package cli

import (
	"strconv"
	"strings"
	"testing"
)

// El reparto del tope nunca suma más que el tope: centavos enteros, el resto a los primeros, y un
// tope que no da ni un centavo por pregunta se rechaza en vez de redondear a cero.
func TestRepartirTopeNoSuperaElPresupuesto(t *testing.T) {
	for _, c := range []struct {
		tope string
		n    int
	}{{"2", 3}, {"3", 7}, {"0.10", 3}, {"1", 1}} {
		partes, err := repartirTope(c.tope, c.n)
		if err != nil || len(partes) != c.n {
			t.Fatalf("%s/%d: %v %v", c.tope, c.n, partes, err)
		}
		total := 0
		for _, p := range partes {
			cents, err := strconv.Atoi(strings.Replace(p, ".", "", 1))
			if err != nil || cents <= 0 {
				t.Fatalf("%s/%d: importe %q", c.tope, c.n, p)
			}
			total += cents
		}
		want, _ := strconv.ParseFloat(c.tope, 64)
		if total != int(want*100+0.5) {
			t.Errorf("%s entre %d suma %d centavos: %v", c.tope, c.n, total, partes)
		}
	}
	if _, err := repartirTope("0.02", 3); err == nil {
		t.Error("aceptó un tope que no alcanza para cada pregunta")
	}
	if partes, err := repartirTope("", 3); err != nil || partes[0] != "" {
		t.Errorf("sin tope debe seguir sin tope: %v %v", partes, err)
	}
}
