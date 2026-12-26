package codigo

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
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
	if a := porID["tienda.init"]; !a.Posible {
		t.Fatalf("lo que llega por una referencia es posible, no directo: %+v", a)
	}
	if a := porID["tienda/inventario.Reservar"]; a.Distancia != 2 || a.Via != "tienda.Confirmar" || a.Posible {
		t.Fatalf("Reservar llega por Confirmar, desde otro paquete: %+v", a)
	}
	pruebas := ids(x.PruebasQueCubren([]string{validar}))
	if want := []string{"tienda.TestConfirmar", "tienda/inventario_test.TestReservar"}; !reflect.DeepEqual(pruebas, want) {
		t.Fatalf("pruebas = %v, quería %v (TestNada no llega)", pruebas, want)
	}
}

func TestLlamadasYBuscar(t *testing.T) {
	x := indexarTienda(t)
	if got := x.Buscar("Cobrar"); !reflect.DeepEqual(got, []string{"tienda.Tarjeta.Cobrar", "tienda.pagoFalso.Cobrar"}) {
		t.Fatalf("Buscar(Cobrar) = %v", got)
	}
	reservar := uno(t, x, "inventario.Reservar")
	got := ids(x.Llamadas([]string{reservar}, 0))
	if want := []string{"tienda.Confirmar", "tienda.Tarjeta.Cobrar", "tienda.validar", "tienda.validar$1"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("llamadas = %v, quería %v", got, want)
	}
}

// Lo que no se resuelve se cuenta: una llamada por interfaz, una por valor y ningún cierre local.
func TestSinResolverDeclarado(t *testing.T) {
	x := indexarTienda(t)
	// Interfaz: Cerrar 1, CerrarDos 2 (dos sitios), Leer 1. Valor: Ejecutar y Reasignar (f se reasigna).
	if got := x.Resumen().SinResolver; got != (SinResolver{Interfaz: 4, Valor: 2}) {
		t.Fatalf("sin resolver en el módulo = %+v", got)
	}
	if got := x.Ocultos([]string{uno(t, x, "Tarjeta.Cobrar")}); got.Interfaz != 3 {
		t.Fatalf("Cerrar (1 sitio) y CerrarDos (2) pueden llegar a Tarjeta.Cobrar por Pago: %+v", got)
	}
	if got := x.Ocultos([]string{uno(t, x, "pagoFalso.Cobrar")}); got.Interfaz != 3 {
		t.Fatalf("un tipo declarado solo en pruebas también atiende Pago: %+v", got)
	}
	if got := x.Ocultos([]string{uno(t, x, "Caja.Get")}); got.Interfaz != 1 {
		t.Fatalf("Caja[int] atiende Getter aunque Caja sea genérica: %+v", got)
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

// Un literal es su propio nodo: si nadie lo invoca, quien lo crea no llama a lo que hay dentro.
func TestLiteralNoInvocadoNoEsLlamador(t *testing.T) {
	x := indexarTienda(t)
	porID := map[string]Alcance{}
	for _, a := range x.Llamadores([]string{uno(t, x, "Auditar")}, 0) {
		porID[a.ID] = a
	}
	for _, id := range []string{"tienda.Guardar$1", "tienda.Devolver$1"} {
		if a, ok := porID[id]; !ok || a.Posible || a.Distancia != 1 {
			t.Errorf("%s llama a Auditar directamente: %+v", id, a)
		}
	}
	for _, id := range []string{"tienda.Guardar", "tienda.Devolver"} {
		if a := porID[id]; !a.Posible {
			t.Errorf("%s solo crea el literal: debe ser posible, no directo: %+v", id, a)
		}
	}
}

// Una prueba que solo guarda la función en una tabla no la cubre; una subprueba (t.Run) sí.
func TestCoberturaDirectaYPosible(t *testing.T) {
	x := indexarTienda(t)
	got := map[string]bool{}
	for _, a := range x.PruebasQueCubren([]string{uno(t, x, "Notificar")}) {
		got[a.ID] = a.Posible
	}
	if want := map[string]bool{"tienda.TestSub": false, "tienda.TestRegistrar": true}; !reflect.DeepEqual(got, want) {
		t.Fatalf("pruebas (id → posible) = %v, quería %v", got, want)
	}
}

func TestBuscarPrefiereLoExacto(t *testing.T) {
	x := indexarTienda(t)
	if got := x.Buscar("Confirmar"); len(got) != 2 {
		t.Fatalf("Confirmar existe en dos paquetes: %v", got)
	}
	if got := x.Buscar("tienda.Confirmar"); !reflect.DeepEqual(got, []string{"tienda.Confirmar"}) {
		t.Fatalf("el id exacto gana: %v", got)
	}
	if got := x.Buscar("inventario.Confirmar"); !reflect.DeepEqual(got, []string{"tienda/inventario.Confirmar"}) {
		t.Fatalf("el nombre corto gana al nombre suelto: %v", got)
	}
	if !slices.Contains(ids(x.Llamadores([]string{"tienda.Confirmar"}, 1)), "tienda/inventario.Confirmar") {
		t.Fatal("inventario.Confirmar llama a tienda.Confirmar")
	}
}

// Una directiva //line no cambia dónde está de verdad la función.
func TestPosicionReal(t *testing.T) {
	x := indexarTienda(t)
	if f, _ := x.Funcion("tienda.Linea"); f.Archivo != "linea.go" || f.Linea != 4 {
		t.Fatalf("Linea = %s:%d, quería linea.go:4", f.Archivo, f.Linea)
	}
}

// Una importación que parece una opción no llega a go list: el índice sigue y lo avisa.
func TestImportacionComoOpcion(t *testing.T) {
	x, err := Indexar(context.Background(), "testdata/opcion")
	if err != nil {
		t.Fatalf("una ruta «-h» no debe romper go list: %v", err)
	}
	r := x.Resumen()
	if !r.Parcial || !slices.ContainsFunc(r.Avisos, func(a string) bool { return strings.Contains(a, `"-h"`) }) {
		t.Fatalf("debe quedar parcial y nombrar la ruta rechazada: %+v", r)
	}
}

func TestIndiceParcialSeDeclara(t *testing.T) {
	x, err := Indexar(context.Background(), "testdata/rota")
	if err != nil {
		t.Fatal(err)
	}
	r := x.Resumen()
	if r.ErroresTipos == 0 || !r.Parcial || len(r.Avisos) == 0 {
		t.Fatalf("un módulo con errores de tipos es parcial: %+v", r)
	}
}

func TestEnlaceFueraDelModulo(t *testing.T) {
	fuera := t.TempDir()
	if err := os.WriteFile(filepath.Join(fuera, "ajeno.go"), []byte("package m\n\nfunc Ajena() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mod := t.TempDir()
	if err := os.WriteFile(filepath.Join(mod, "go.mod"), []byte("module m\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(fuera, "ajeno.go"), filepath.Join(mod, "ajeno.go")); err != nil {
		t.Fatal(err)
	}
	if _, err := Indexar(context.Background(), mod); err == nil || !strings.Contains(err.Error(), "fuera del módulo") {
		t.Fatalf("un .go enlazado fuera del módulo no se lee: %v", err)
	}
}

func TestTopesYCancelacion(t *testing.T) {
	antes := maxArchivos
	maxArchivos = 1
	_, err := Indexar(context.Background(), "testdata/tienda")
	maxArchivos = antes
	if err == nil || !strings.Contains(err.Error(), "demasiado grande") {
		t.Fatalf("con tope de 1 archivo: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Indexar(ctx, "testdata/tienda"); err == nil {
		t.Fatal("un contexto cancelado debe parar el índice")
	}
}
