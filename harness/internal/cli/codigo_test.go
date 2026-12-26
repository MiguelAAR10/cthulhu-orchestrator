package cli

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

// tiendaEjemplo es absoluta: se calcula antes de que TestMain cambie de carpeta.
var tiendaEjemplo = func() string {
	p, err := filepath.Abs("../codigo/testdata/tienda")
	if err != nil {
		panic(err)
	}
	return p
}()

func TestCodigoQuienLlamaDeclaraLimites(t *testing.T) {
	var out, errs bytes.Buffer
	if code := runCodigo([]string{"quien-llama", "Cobrar", "--dir", tiendaEjemplo}, &out, &errs); code != 0 {
		t.Fatalf("código %d: %s", code, errs.String())
	}
	for _, want := range []string{"tienda.Tarjeta.Cobrar", "tienda.Confirmar", "inventario.Reservar",
		"pruebas que llegan: 2", "sin resolver: 1 (1 por interfaz", "límite: no se siguen llamadas por interfaz"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("falta %q en:\n%s", want, out.String())
		}
	}
}

func TestCodigoPruebasJSON(t *testing.T) {
	var out, errs bytes.Buffer
	if code := runCodigo([]string{"pruebas", "validar", "--json", "--dir", tiendaEjemplo}, &out, &errs); code != 0 {
		t.Fatalf("código %d: %s", code, errs.String())
	}
	var r RespuestaCodigo
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	var texto bytes.Buffer
	if code := runCodigo([]string{"pruebas", "validar", "--dir", tiendaEjemplo}, &texto, &errs); code != 0 ||
		!strings.Contains(texto.String(), "inventario_test.TestReservar") || !strings.Contains(texto.String(), "(→ inventario.Reservar)") {
		t.Fatalf("código %d:\n%s", code, texto.String())
	}
	if r.Pruebas != 2 || len(r.Funciones) != 2 || r.Funciones[0].ID != "tienda.TestConfirmar" || r.Limite == "" {
		t.Fatalf("respuesta: %+v", r)
	}
}

func TestCodigoUso(t *testing.T) {
	var out, errs bytes.Buffer
	if code := runCodigo([]string{"quien-llama"}, &out, &errs); code != 2 || !strings.Contains(errs.String(), "codigo quien-llama FUNC") {
		t.Fatalf("código %d: %s", code, errs.String())
	}
	if code := runCodigo([]string{"pruebas", "noexiste", "--dir", tiendaEjemplo}, &out, &errs); code != 1 || !strings.Contains(errs.String(), "ninguna función") {
		t.Fatalf("código %d: %s", code, errs.String())
	}
}
