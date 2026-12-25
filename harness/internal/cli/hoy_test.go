package cli

import (
	"strings"
	"testing"
)

func TestHoyCabeEnDiezLineasYNoCallaLoQueNoLeyo(t *testing.T) {
	muchas := func(n int) []CosaHoy {
		out := make([]CosaHoy, n)
		for i := range out {
			out[i] = CosaHoy{Proyecto: "p", Titulo: "t\nu", Estado: "e", Cita: "encargo:x"}
		}
		return out
	}
	h := Hoy{Deciden: muchas(20), Paradas: muchas(1), Corren: muchas(9), Desconocido: []string{"otro: sin leer"}, SinLeer: 1}
	ls := h.lineas()
	texto := strings.Join(ls, "\n")
	if len(strings.Split(texto, "\n")) != lineasHoy {
		t.Fatalf("no son %d líneas:\n%s", lineasHoy, texto)
	}
	for _, quiere := range []string{"decisión: 20 (faltan", "pararon: 1\n", "vencen: 0 conocidas", "otro: sin leer"} {
		if !strings.Contains(texto, quiere) {
			t.Errorf("falta %q en:\n%s", quiere, texto)
		}
	}
}

func TestTresMejorasNoRepiteClaseSiHayOtras(t *testing.T) {
	ms := []MejoraDiagnostico{{clase: 0}, {clase: 0}, {clase: 0}, {clase: 3}, {clase: 5}}
	got := tresMejoras(ms)
	if len(got) != 3 || got[0].clase != 0 || got[1].clase != 3 || got[2].clase != 5 {
		t.Fatalf("%+v", got)
	}
}
