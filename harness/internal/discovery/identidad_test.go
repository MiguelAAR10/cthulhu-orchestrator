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
		Adopciones: map[string]string{adoptada.ID: ClaveAdopcion(adoptada)}}
	for _, v := range Construir(e).Afirmaciones {
		if v.Texto == adoptada.Texto && v.Estado != Adoptado {
			t.Fatalf("al reextraer en otro orden, %q perdió su adopción (id %s, antes %s)", v.Texto, v.ID, adoptada.ID)
		}
		if v.Texto != adoptada.Texto && v.Estado == Adoptado {
			t.Fatalf("la adopción pasó a otra afirmación: %q", v.Texto)
		}
	}
}

// La adopción es de una interpretación concreta: misma cita y mismo texto, pero otro tipo, otro
// horizonte u otros vínculos, es otra versión y vuelve a «propuesta».
func TestLaAdopcionNoPasaAOtraInterpretacion(t *testing.T) {
	o := Original{Huella: strings.Repeat("9", 64), Tipo: "idea"}
	lineas := []string{"Idea de la Tienda de ejemplo.", "Un catálogo más rápido subiría las ventas."}
	nodos := map[string]string{"catalogo": "componente · Catálogo", "ventas": "componente · Ventas"}
	linea := func(tipo, horizonte, rel string) string {
		return `{"texto":"Un catálogo más rápido subiría las ventas","desde":2,"hasta":2,"cita":"Un catálogo más rápido subiría las ventas","clase":"dicho","tipo":"` + tipo + `","horizonte":"` + horizonte + `","relaciones":[{"tipo":"depende_de","a":"` + rel + `"}]}`
	}
	x, err := Validar(o, lineas, true, linea("hipotesis", "futuro", "catalogo"), "m", nodos)
	if err != nil {
		t.Fatal(err)
	}
	adoptadas := map[string]string{x.Afirmaciones[0].ID: ClaveAdopcion(x.Afirmaciones[0])}
	estado := func(salida string) string {
		x, err := Validar(o, lineas, true, salida, "m", nodos)
		if err != nil {
			t.Fatal(err)
		}
		e := Entrada{Originales: []Original{o}, Extracciones: []Extraccion{x}, Intactos: map[string]bool{o.Huella: true}, Adopciones: adoptadas}
		return Construir(e).Afirmaciones[0].Estado
	}
	if got := estado(linea("hipotesis", "futuro", "catalogo")); got != Adoptado {
		t.Fatalf("la misma versión perdió su adopción: %s", got)
	}
	for nombre, otra := range map[string]string{
		"tipo":      linea("hecho", "futuro", "catalogo"),
		"horizonte": linea("hipotesis", "ahora", "catalogo"),
		"vínculos":  linea("hipotesis", "futuro", "ventas"),
	} {
		if got := estado(otra); got == Adoptado {
			t.Errorf("cambiar %s conservó la adopción", nombre)
		}
	}
}
