package discovery

import (
	"strings"
	"testing"
)

// Las etiquetas son independientes: aprobar una hipótesis cambia su gobierno, no su naturaleza ni
// su madurez. Una hipótesis aprobada sigue siendo una hipótesis.
func TestUnaHipotesisAprobadaSigueSiendoHipotesis(t *testing.T) {
	o := Original{Huella: strings.Repeat("1", 64), Tipo: "idea"}
	lineas := []string{"Idea para la Tienda de ejemplo.", "Creemos que un catálogo más rápido subiría las ventas un 10 %."}
	salida := strings.Join([]string{
		`{"texto":"Un catálogo más rápido subiría las ventas un 10 %","desde":2,"hasta":2,"cita":"un catálogo más rápido subiría las ventas","clase":"dicho","tipo":"hipotesis","madurez":"conceptual","capa":"resultados","horizonte":"proximo","relaciones":[]}`,
		`{"texto":"Sin tipo","desde":2,"hasta":2,"cita":"un catálogo más rápido","clase":"dicho","horizonte":"proximo","relaciones":[]}`,
		`{"texto":"Madurez inventada","desde":2,"hasta":2,"cita":"un catálogo más rápido","clase":"dicho","tipo":"hecho","madurez":"casi","horizonte":"proximo","relaciones":[]}`,
	}, "\n")
	x, err := Validar(o, lineas, true, salida, "m", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(x.Afirmaciones) != 1 || len(x.Descartadas) != 2 {
		t.Fatalf("%+v", x)
	}
	a := x.Afirmaciones[0]
	e := Entrada{Originales: []Original{o}, Extracciones: []Extraccion{x}, Intactos: map[string]bool{o.Huella: true}, Adopciones: map[string]string{a.ID: ClaveAdopcion(a)}}
	v := Construir(e).Afirmaciones[0]
	if v.Gobierno != "adoptada" || v.Naturaleza != "hipotesis" || v.Madurez != "conceptual" || v.Capa != "resultados" || v.Vigencia != "vigente" || v.Clase != "dicho" {
		t.Fatalf("la adopción mezcló dimensiones: %+v", v)
	}
	e.Intactos[o.Huella] = false
	if v := Construir(e).Afirmaciones[0]; v.Vigencia != "pendiente_revision" || v.Naturaleza != "hipotesis" {
		t.Fatalf("%+v", v)
	}
}
