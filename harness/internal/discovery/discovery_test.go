package discovery

import (
	"strings"
	"testing"

	"orq/internal/mapa"
)

var reunion = []string{
	"Daily del equipo de recepción.",
	"Ana: los avisos llegan tarde cuando la bandeja está llena.",
	"Luis: propongo probar un aviso por SMS el mes que viene.",
}

func TestUnaCitaInventadaSeRechaza(t *testing.T) {
	o := Original{Huella: strings.Repeat("a", 64), Tipo: "daily"}
	nodos := map[string]string{"avisos": "componente · Avisos"}
	salida := strings.Join([]string{
		`{"texto":"Los avisos llegan tarde con la bandeja llena","desde":2,"hasta":2,"cita":"los avisos llegan tarde","clase":"dicho","tipo":"hecho","horizonte":"ahora","relaciones":[{"tipo":"depende_de","a":"avisos"},{"tipo":"implementa","a":"inventado"}]}`,
		`{"texto":"El cliente pidió cancelar el contrato","desde":1,"hasta":3,"cita":"el cliente quiere cancelar","clase":"dicho","tipo":"hecho","horizonte":"ahora","relaciones":[]}`,
		`{"texto":"Fuera del texto","desde":7,"hasta":9,"cita":"cualquier cosa larga","clase":"dicho","tipo":"hecho","horizonte":"ahora","relaciones":[]}`,
		`{"texto":"Probar SMS","desde":3,"hasta":3,"cita":"probar un aviso por SMS","clase":"seguro","tipo":"hecho","horizonte":"proximo","relaciones":[]}`,
	}, "\n")
	x, err := Validar(o, reunion, true, salida, "haiku", nodos)
	if err != nil || len(x.Afirmaciones) != 1 || len(x.Afirmaciones[0].Relaciones) != 1 {
		t.Fatalf("%v %+v", err, x)
	}
	if a := x.Afirmaciones[0]; a.Cita != (Cita{2, 2, "los avisos llegan tarde"}) || !strings.Contains(a.Relaciones[0].Procedencia, "aaaaaaaaaaaa:L2-2") {
		t.Fatalf("%+v", a)
	}
	motivos := ""
	for _, d := range x.Descartadas {
		motivos += d.Motivo + "\n"
	}
	for _, m := range []string{"no aparece literal en L1-3", "fuera del original", `clase "seguro"`, `"inventado", que no está en el mapa`} {
		if !strings.Contains(motivos, m) {
			t.Errorf("falta el motivo %q en:\n%s", m, motivos)
		}
	}
	// Sobre un original que ya no es el de su huella no se cita nada.
	if _, err := Validar(o, reunion, false, salida, "haiku", nodos); err == nil {
		t.Fatal("extrajo de un original cambiado")
	}
}

func TestElImpactoEncuentraLoDependiente(t *testing.T) {
	m := mapa.Mapa{
		Componentes: []mapa.Componente{{ID: "avisos", Nombre: "Avisos"}, {ID: "panel-ui", Nombre: "Panel"}},
		Reglas:      []mapa.Regla{{ID: "acuse", Texto: "Exigir acuse", Componente: "avisos"}},
		Funciones: []mapa.Funcion{
			{ID: "avisar", Nombre: "Avisar", Componentes: []string{"avisos"}, Reglas: []string{"acuse"}},
			{ID: "ver-avisos", Nombre: "Ver avisos", Componentes: []string{"panel-ui"}, Depende: []string{"avisar"}},
			{ID: "ajena", Nombre: "Ajena", Componentes: []string{"panel-ui"}},
		},
	}
	h := strings.Repeat("b", 64)
	a := Afirmacion{ID: h[:8] + "-1", Original: h, Texto: "SMS", Relaciones: []Relacion{{Tipo: "implementa", A: "acuse"}}}
	e := Entrada{Mapa: m, Adoptado: true, Version: 1, Originales: []Original{{Huella: h, Tipo: "daily"}},
		Extracciones: []Extraccion{{Original: h, Afirmaciones: []Afirmacion{a}}}, Intactos: map[string]bool{h: true}}
	im := Construir(e).Impacto("avisos")
	if len(im.Reglas) != 1 || len(im.Capacidades) != 2 || im.Capacidades[0].ID != "avisar" || im.Capacidades[1].ID != "ver-avisos" || im.Capacidades[1].Distancia != 2 || len(im.Incompleto) != 0 {
		t.Fatalf("%+v", im)
	}
	// Desde la afirmación: toca la regla y todo lo que depende de ella, nada más.
	if im := Construir(e).Impacto(a.ID); len(im.Reglas) != 1 || len(im.Capacidades) != 2 || len(im.Componentes) != 0 {
		t.Fatalf("%+v", im)
	}
	// Si el original cambió, sus relaciones no cuentan y el grafo lo dice.
	e.Intactos[h] = false
	e.Adoptado = false
	if im := Construir(e).Impacto(a.ID); len(im.Reglas) != 0 || len(im.Incompleto) != 2 {
		t.Fatalf("%+v", im)
	}
	if im := Construir(e).Impacto("no-existe"); im.Encontrado || !strings.Contains(strings.Join(im.Incompleto, " "), `"no-existe" no está en el grafo`) {
		t.Fatalf("%+v", im)
	}
}

// Una disputa solo espera al responsable si pide decidir ya: la de futuro queda a la vista, sin prisa.
func TestUnaDisputaDeFuturoNoTeEspera(t *testing.T) {
	m := mapa.Mapa{Componentes: []mapa.Componente{{ID: "avisos", Nombre: "Avisos"}}, Reglas: []mapa.Regla{{ID: "acuse", Texto: "Exigir acuse", Componente: "avisos"}}}
	h := strings.Repeat("c", 64)
	contra := []Relacion{{Tipo: "contradice", A: "acuse"}}
	ya := Afirmacion{ID: h[:8] + "-1", Original: h, Texto: "Sin acuse", Horizonte: "ahora", Relaciones: contra}
	luego := Afirmacion{ID: h[:8] + "-2", Original: h, Texto: "Algún día sin acuse", Horizonte: "futuro", Relaciones: contra}
	e := Entrada{Mapa: m, Adoptado: true, Version: 1, Originales: []Original{{Huella: h, Tipo: "reunion"}},
		Extracciones: []Extraccion{{Original: h, Afirmaciones: []Afirmacion{ya, luego}}}, Intactos: map[string]bool{h: true}}
	ds := Construir(e).Disputas
	if len(ds) != 2 || !ds[0].TeEspera || ds[1].TeEspera {
		t.Fatalf("%+v", ds)
	}
}
