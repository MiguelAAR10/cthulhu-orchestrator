package cli

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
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
	if code := runCodigo([]string{"quien-llama", "Tarjeta.Cobrar", "--dir", tiendaEjemplo}, &out, &errs); code != 0 {
		t.Fatalf("código %d: %s", code, errs.String())
	}
	for _, want := range []string{"tienda.Tarjeta.Cobrar", "tienda.Confirmar", "inventario.Reservar",
		"pruebas que llegan: 2 directas · 0 posibles", "sin resolver: 3 (3 llamadas por interfaz", "límite: las llamadas por interfaz"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("falta %q en:\n%s", want, out.String())
		}
	}
}

func TestCodigoPruebasDirectasYPosibles(t *testing.T) {
	var out, errs bytes.Buffer
	if code := runCodigo([]string{"pruebas", "Notificar", "--json", "--dir", tiendaEjemplo}, &out, &errs); code != 0 {
		t.Fatalf("código %d: %s", code, errs.String())
	}
	var r RespuestaCodigo
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.PruebasDirectas != 1 || r.PruebasPosibles != 1 || r.Funciones[0].ID != "tienda.TestSub" || !r.Funciones[1].Posible || r.Parcial {
		t.Fatalf("respuesta: %+v", r)
	}
	var texto bytes.Buffer
	if code := runCodigo([]string{"pruebas", "validar", "--dir", tiendaEjemplo}, &texto, &errs); code != 0 ||
		!strings.Contains(texto.String(), "inventario_test.TestReservar") || !strings.Contains(texto.String(), "(→ inventario.Reservar)") {
		t.Fatalf("código %d:\n%s", code, texto.String())
	}
}

// Un índice con errores no responde «nadie» como si fuera concluyente.
func TestCodigoParcial(t *testing.T) {
	var out, errs bytes.Buffer
	if code := runCodigo([]string{"quien-llama", "Sola", "--dir", filepath.Join(tiendaEjemplo, "..", "rota")}, &out, &errs); code != 0 {
		t.Fatalf("código %d: %s", code, errs.String())
	}
	if !strings.Contains(out.String(), "PARCIAL: el índice tiene errores") || !strings.Contains(out.String(), "de tipos)") {
		t.Fatalf("falta el aviso de parcial:\n%s", out.String())
	}
	out.Reset()
	runCodigo([]string{"quien-llama", "Sola", "--json", "--dir", filepath.Join(tiendaEjemplo, "..", "rota")}, &out, &errs)
	var r RespuestaCodigo
	if err := json.Unmarshal(out.Bytes(), &r); err != nil || !r.Parcial || r.Indice.ErroresTipos == 0 {
		t.Fatalf("JSON sin parcial: %v %s", err, out.String())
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
	errs.Reset()
	if code := runCodigo([]string{"quien-llama", "Confirmar", "--dir", tiendaEjemplo}, &out, &errs); code != 1 ||
		!strings.Contains(errs.String(), "ambiguo") || !strings.Contains(errs.String(), "inventario.Confirmar") {
		t.Fatalf("Confirmar está en dos paquetes: código %d: %s", code, errs.String())
	}
}

// Desde Run, con identidad orq2 y rol worker: el comando llega y no sale del checkout.
func TestCodigoDesdeRunComoWorker(t *testing.T) {
	checkout := t.TempDir()
	if err := os.Mkdir(filepath.Join(checkout, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	copia := filepath.Join(checkout, "tienda")
	err := filepath.WalkDir(tiendaEjemplo, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(tiendaEjemplo, p)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(copia, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(copia, rel), b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(checkout)
	t.Setenv("ORQ_NOMBRE", "orq2")
	t.Setenv("ORQ_ROL", "worker")
	out, errs, code := run(t, "codigo", "quien-llama", "Tarjeta.Cobrar", "--dir", "tienda")
	if code != 0 || !strings.Contains(out, "tienda.Confirmar") {
		t.Fatalf("un worker puede indexar su checkout: código %d: %s%s", code, out, errs)
	}
	_, errs, code = run(t, "codigo", "quien-llama", "Tarjeta.Cobrar", "--dir", tiendaEjemplo)
	if code != 1 || !strings.Contains(errs, "fuera del checkout") {
		t.Fatalf("un worker no indexa fuera de su checkout: código %d: %s", code, errs)
	}
}
