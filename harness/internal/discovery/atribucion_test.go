package discovery

import (
	"strings"
	"testing"
)

// Una cita auténtica no basta: la interpretación tiene que decir lo que dice la cita. «Sigue en
// evaluación» respalda «se evalúa», no «ya se aprobó».
func TestLaInterpretacionNoContradiceSuCita(t *testing.T) {
	o := Original{Huella: strings.Repeat("e", 64), Tipo: "reunion"}
	lineas := []string{"Reunión de la Tienda de ejemplo.", "La opción de pago automático sigue en evaluación."}
	linea := func(texto, clase string) string {
		return `{"texto":"` + texto + `","desde":2,"hasta":2,"cita":"La opción de pago automático sigue en evaluación","clase":"` + clase + `","tipo":"hecho","horizonte":"proximo","relaciones":[]}`
	}
	x, err := Validar(o, lineas, true, strings.Join([]string{
		linea("Se evalúa el pago automático", "dicho"),
		linea("Ya se aprobó el pago automático", "dicho"),
		linea("El pago automático funciona", "observado"),
	}, "\n"), "m", map[string]string{})
	if err != nil {
		t.Fatal(err)
	}
	if len(x.Afirmaciones) != 1 || x.Afirmaciones[0].Texto != "Se evalúa el pago automático" {
		t.Fatalf("aceptó una interpretación contraria a su cita: %+v", x.Afirmaciones)
	}
	motivos := ""
	for _, d := range x.Descartadas {
		motivos += d.Motivo + "\n"
	}
	if strings.Count(motivos, "contradicho") != 2 {
		t.Fatalf("motivos: %s", motivos)
	}
	// Ambigua: una hipótesis redactada como hecho queda en disputa, nunca adoptable.
	x, err = Validar(o, []string{"x", "Pago automático para diez clientes de la tienda en enero."}, true,
		`{"texto":"El pago automático está aprobado para diez clientes","desde":2,"hasta":2,"cita":"Pago automático para diez clientes","clase":"hipotesis","tipo":"hipotesis","horizonte":"proximo","relaciones":[]}`+"\n"+
			`{"texto":"Quizá haya pago automático para diez clientes","desde":2,"hasta":2,"cita":"Pago automático para diez clientes","clase":"observado","tipo":"hecho","horizonte":"proximo","relaciones":[]}`, "m", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(x.Afirmaciones) != 2 {
		t.Fatalf("%+v", x)
	}
	for _, a := range x.Afirmaciones {
		if a.Atribucion != Ambiguo {
			t.Errorf("%q debería quedar ambigua: %q", a.Texto, a.Atribucion)
		}
	}
	h := o.Huella
	e := Entrada{Originales: []Original{o}, Extracciones: []Extraccion{{Original: h, Afirmaciones: x.Afirmaciones}}, Intactos: map[string]bool{h: true},
		Adopciones: map[string]string{x.Afirmaciones[0].ID: ClaveAdopcion(x.Afirmaciones[0])}}
	for _, v := range Construir(e).Afirmaciones {
		if v.Estado != EnDisputa {
			t.Errorf("una afirmación ambigua no puede quedar %s", v.Estado)
		}
	}
}
