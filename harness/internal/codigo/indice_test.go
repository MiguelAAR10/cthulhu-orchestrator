package codigo

import (
	"context"
	"reflect"
	"slices"
	"testing"
)

func indexarTienda(t *testing.T) *Indice {
	t.Helper()
	x, err := Indexar(context.Background(), "testdata/tienda")
	if err != nil {
		t.Fatal(err)
	}
	if x.ErroresTipos != 0 {
		t.Fatalf("errores de tipos en la tienda de ejemplo: %d", x.ErroresTipos)
	}
	return x
}

func ids(as []Alcance) []string {
	var out []string
	for _, a := range as {
		out = append(out, a.ID)
	}
	return out
}

func uno(t *testing.T, x *Indice, nombre string) string {
	t.Helper()
	r := x.Buscar(nombre)
	if len(r) != 1 {
		t.Fatalf("Buscar(%q) = %v, quería uno", nombre, r)
	}
	return r[0]
}

func TestLlamadoresEntrePaquetesYPruebas(t *testing.T) {
	x := indexarTienda(t)
	validar := uno(t, x, "validar")
	if got, want := ids(x.Llamadores([]string{validar}, 1)), []string{"tienda.Confirmar", "tienda.Tarjeta.Cobrar", "tienda.init"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("llamadores a 1 salto = %v, quería %v", got, want)
	}
	todos := x.Llamadores([]string{validar}, 0)
	porID := map[string]Alcance{}
	for _, a := range todos {
		porID[a.ID] = a
	}
	if a := porID["tienda.init"]; a.Tipo != Referencia {
		t.Fatalf("la tabla acciones guarda validar como valor: %+v", a)
	}
	if a := porID["tienda/inventario.Reservar"]; a.Distancia != 2 || a.Via != "tienda.Confirmar" {
		t.Fatalf("Reservar llega por Confirmar, desde otro paquete: %+v", a)
	}
	pruebas := ids(x.PruebasQueCubren([]string{validar}))
	if want := []string{"tienda.TestConfirmar", "tienda/inventario_test.TestReservar"}; !reflect.DeepEqual(pruebas, want) {
		t.Fatalf("pruebas = %v, quería %v (TestNada no llega)", pruebas, want)
	}
}

func TestLlamadasYBuscar(t *testing.T) {
	x := indexarTienda(t)
	if got := x.Buscar("Cobrar"); !reflect.DeepEqual(got, []string{"tienda.Tarjeta.Cobrar"}) {
		t.Fatalf("Buscar(Cobrar) = %v", got)
	}
	reservar := uno(t, x, "inventario.Reservar")
	got := ids(x.Llamadas([]string{reservar}, 0))
	if want := []string{"tienda.Confirmar", "tienda.Tarjeta.Cobrar", "tienda.validar"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("llamadas = %v, quería %v", got, want)
	}
}

// Lo que no se resuelve se cuenta: una llamada por interfaz, una por valor y ningún cierre local.
func TestSinResolverDeclarado(t *testing.T) {
	x := indexarTienda(t)
	if got := x.Resumen().SinResolver; got != (SinResolver{Interfaz: 1, Valor: 1}) {
		t.Fatalf("sin resolver en el módulo = %+v", got)
	}
	if got := x.Ocultos([]string{uno(t, x, "Tarjeta.Cobrar")}); got.Interfaz != 1 {
		t.Fatalf("Cerrar puede llegar a Tarjeta.Cobrar por la interfaz Pago: %+v", got)
	}
	if got := x.Ocultos([]string{uno(t, x, "validar")}); got.Valor != 1 {
		t.Fatalf("validar se guarda como valor una vez: %+v", got)
	}
	// La llamada por interfaz no se sigue: Cerrar no aparece como llamador.
	if slices.Contains(ids(x.Llamadores([]string{uno(t, x, "Tarjeta.Cobrar")}, 0)), "tienda.Cerrar") {
		t.Fatal("una llamada por interfaz no debe seguirse")
	}
}

func TestSubgrafoMinimoYDeterminista(t *testing.T) {
	x := indexarTienda(t)
	semillas := []string{uno(t, x, "validar"), uno(t, x, "Reservar")}
	g := x.Subgrafo(semillas)
	var nodos []string
	for _, f := range g.Funciones {
		nodos = append(nodos, f.ID)
	}
	if want := []string{"tienda.Confirmar", "tienda.Tarjeta.Cobrar", "tienda.validar", "tienda/inventario.Reservar"}; !reflect.DeepEqual(nodos, want) {
		t.Fatalf("nodos = %v, quería %v", nodos, want)
	}
	var aristas [][2]string
	for _, a := range g.Aristas {
		aristas = append(aristas, [2]string{a.De, a.A})
	}
	want := [][2]string{{"tienda.Confirmar", "tienda.Tarjeta.Cobrar"}, {"tienda.Confirmar", "tienda.validar"},
		{"tienda.Tarjeta.Cobrar", "tienda.validar"}, {"tienda/inventario.Reservar", "tienda.Confirmar"}}
	if !reflect.DeepEqual(aristas, want) {
		t.Fatalf("aristas = %v, quería %v", aristas, want)
	}
	slices.Reverse(semillas)
	if otra := x.Subgrafo(semillas); !reflect.DeepEqual(otra, g) {
		t.Fatal("el subgrafo depende del orden de las semillas")
	}
}
