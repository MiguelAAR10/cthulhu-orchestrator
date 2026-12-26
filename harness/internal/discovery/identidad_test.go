package discovery

import (
	"slices"
	"strings"
	"testing"
)

// La identidad de una afirmación sale de lo que dice y de dónde lo dice, no del orden en que el
// Escriba la devolvió: volver a extraer en otro orden no pierde lo que el responsable adoptó.
func TestReextraerEnOtroOrdenNoPierdeAdopciones(t *testing.T) {
	o := Original{Huella: strings.Repeat("f", 64), Tipo: "reunion"}
	lineas := []string{"Reunión de la Tienda de ejemplo.", "Ana: el catálogo tarda en cargar por la mañana.", "Luis: no sabemos cuántos clientes abandonan."}
	props := []string{
		`{"texto":"El catálogo tarda en cargar por la mañana","desde":2,"hasta":2,"cita":"el catálogo tarda en cargar","clase":"dicho","tipo":"hecho","horizonte":"ahora","relaciones":[]}`,
		`{"texto":"No se sabe cuántos clientes abandonan","desde":3,"hasta":3,"cita":"no sabemos cuántos clientes abandonan","clase":"desconocido","tipo":"pregunta","horizonte":"senal","relaciones":[]}`,
	}
	x1, err := Validar(o, lineas, true, strings.Join(props, "\n"), "m", nil)
	if err != nil {
		t.Fatal(err)
	}
	adoptada := x1.Afirmaciones[0]
	slices.Reverse(props)
	x2, err := Validar(o, lineas, true, strings.Join(props, "\n"), "m", nil)
	if err != nil {
		t.Fatal(err)
	}
	e := Entrada{Originales: []Original{o}, Extracciones: []Extraccion{x2}, Intactos: map[string]bool{o.Huella: true},
		Adopciones: map[string]string{adoptada.ID: o.Huella}}
	for _, v := range Construir(e).Afirmaciones {
		if v.Texto == adoptada.Texto && v.Estado != Adoptado {
			t.Fatalf("al reextraer en otro orden, %q perdió su adopción (id %s, antes %s)", v.Texto, v.ID, adoptada.ID)
		}
		if v.Texto != adoptada.Texto && v.Estado == Adoptado {
			t.Fatalf("la adopción pasó a otra afirmación: %q", v.Texto)
		}
	}
}
