package app

import (
	"encoding/json"
	"testing"
)

// La misma tarjeta escrita en una línea o en dos, con el mismo cambio y la misma comprobación,
// tiene que acabar igual: lo que la comprobación respalda por nombre queda respaldado, y lo que
// nadie respalda sigue pendiente.
func TestEvidenciaNoDependeDelFormato(t *testing.T) {
	pasa := 0
	estado := func(t *testing.T, tarjeta string) EstadoEncargo {
		t.Helper()
		var e EstadoEncargo
		if err := json.Unmarshal([]byte(tarjeta), &e.Propuesta); err != nil {
			t.Fatal(err)
		}
		e.Resultado = "entregado"
		e.Calidad.Controles = []resultadoControl{{Nombre: nombreComando, Obligatorio: true, Exit: &pasa}}
		return e
	}
	for _, c := range []struct {
		nombre        string
		junto, suelto string
		pendientes    bool
	}{
		{"la comprobación las respalda por su texto",
			`{"termina_cuando":"guarda el pedido y avisa al cliente","respaldos":{"comprobación":["guarda el pedido y avisa al cliente"]}}`,
			`{"termina_cuando":"guarda el pedido\navisa al cliente","respaldos":{"comprobación":["guarda el pedido","avisa al cliente"]}}`, false},
		{"sin vínculo nada queda respaldado",
			`{"termina_cuando":"guarda el pedido y avisa al cliente"}`,
			`{"termina_cuando":"guarda el pedido\navisa al cliente"}`, true},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			junto, suelto := estado(t, c.junto).sinRespaldo(), estado(t, c.suelto).sinRespaldo()
			if (len(junto) > 0) != c.pendientes || (len(suelto) > 0) != c.pendientes {
				t.Fatalf("en una línea %q, en dos %q; esperaba pendientes=%v en las dos", junto, suelto, c.pendientes)
			}
		})
	}
}

// Cada obligación tiene un id estable: no cambia con espacios ni mayúsculas, sí con la clase.
// El revisor respalda por id y lo guardado con el número antiguo sigue valiendo.
func TestObligacionConIdentidadEstable(t *testing.T) {
	a := idObligacion("Termina cuando", "Guarda  el pedido")
	if a != idObligacion("Termina cuando", "guarda el pedido") || a == idObligacion("Regla", "guarda el pedido") {
		t.Fatalf("id inestable %s", a)
	}
	var e EstadoEncargo
	e.Resultado = "entregado"
	e.Propuesta.Fin, e.Propuesta.Reglas = "guarda el pedido\navisa al cliente", []string{"nunca cobra dos veces"}
	ids := []string{}
	for _, o := range e.Propuesta.criterios() {
		ids = append(ids, o.id)
	}
	e.Calidad.Observaciones = []observacion{
		{Obligacion: ids[1], Evidencia: "pedido_test.go:12 avisa"},
		{Criterio: 3, Evidencia: "cobro.go:40 lo impide"}, // guardado antes de los ids
		{Obligacion: "o-00000000", Evidencia: "no existe"},
	}
	falta := e.sinRespaldo()
	if len(falta) != 1 || falta[0] != "Termina cuando: guarda el pedido" {
		t.Fatalf("pendientes %q", falta)
	}
}
