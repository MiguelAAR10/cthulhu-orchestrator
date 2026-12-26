package discovery

import (
	"fmt"
	"strings"
	"testing"
)

// Un original largo se lee entero: cada línea va a un solo tramo, con su número de todo el original,
// y lo que se cita al final se valida igual que lo del principio.
func TestUnOriginalLargoSeLeeEnteroPorTramos(t *testing.T) {
	var lineas []string
	for i := 1; i <= 450; i++ {
		l := fmt.Sprintf("línea %d de la Tienda de ejemplo", i)
		if i%120 == 0 {
			l = fmt.Sprintf("# Sección %d", i/120)
		}
		lineas = append(lineas, l)
	}
	tramos := Tramos(lineas, TamTramo)
	if len(tramos) < 3 {
		t.Fatalf("%d tramos", len(tramos))
	}
	todo := strings.Join(tramos, "")
	for i := 1; i <= 450; i++ {
		if n := strings.Count(todo, fmt.Sprintf("L%d: ", i)); n != 1 {
			t.Fatalf("L%d aparece %d veces", i, n)
		}
	}
	if !strings.HasPrefix(tramos[1], "L120: # Sección 1") {
		t.Errorf("no cortó en el título: %.40s", tramos[1])
	}
	o := Original{Huella: strings.Repeat("2", 64), Tipo: "research"}
	x, err := Validar(o, lineas, true, `{"texto":"Hay una línea 400","desde":400,"hasta":400,"cita":"línea 400 de la Tienda","clase":"dicho","tipo":"hecho","horizonte":"senal","relaciones":[]}`, "m", nil)
	if err != nil || len(x.Afirmaciones) != 1 {
		t.Fatal(err, x)
	}
}
