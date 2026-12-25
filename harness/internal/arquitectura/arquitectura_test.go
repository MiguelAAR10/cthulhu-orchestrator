package arquitectura

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// confirmar crea un repositorio con esos archivos en un commit.
func confirmar(t *testing.T, archivos map[string]string) string {
	t.Helper()
	r := t.TempDir()
	for ruta, texto := range archivos {
		p := filepath.Join(r, ruta)
		if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(texto), 0600); err != nil {
			t.Fatal(err)
		}
	}
	guardar(t, r)
	return r
}

func guardar(t *testing.T, r string) {
	t.Helper()
	for _, a := range [][]string{{"init", "-q"}, {"add", "-A"}, {"-c", "user.name=Prueba", "-c", "user.email=prueba@example.org", "-c", "commit.gpgsign=false", "commit", "-qm", "base"}} {
		if out, err := exec.Command("git", append([]string{"-C", r}, a...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", a, err, out)
		}
	}
}

func leerMapa(t *testing.T, r string) (Mapa, map[string]Componente) {
	t.Helper()
	m, err := Leer(context.Background(), r)
	if err != nil {
		t.Fatal(err)
	}
	porID := map[string]Componente{}
	for _, c := range m.Componentes {
		porID[c.ID] = c
	}
	return m, porID
}

// Cada función se cita en su línea y cada relación sale de un import que existe de verdad.
func TestMapaCitaLoQueHay(t *testing.T) {
	m, cs := leerMapa(t, confirmar(t, map[string]string{
		"go.mod":              "module ejemplo\n",
		"cmd/app/main.go":     "// Command app arranca.\npackage main\n\nimport (\n\t\"fmt\"\n\t\"ejemplo/nucleo\"\n\t\"ejemplo/noexiste\"\n)\n\nfunc main() { fmt.Println(nucleo.Sumar()) }\n",
		"nucleo/nucleo.go":    "package nucleo\n\n// Sumar suma.\nfunc Sumar() int { return 1 }\n\nfunc oculta() {}\n",
		"nucleo/otro_test.go": "package nucleo\n\nfunc Ayuda() {}\n",
		"web/con espacio.ts":  "export function pintar() {}\n\n\n", // el último: git recorta sus líneas finales
	}))
	if !slices.Equal(m.Relaciones, []Relacion{{"cmd/app", "nucleo"}}) {
		t.Fatalf("relaciones %+v", m.Relaciones)
	}
	if f := cs["nucleo"].Funciones; len(f) != 1 || f[0] != (Funcion{Nombre: "Sumar", Ruta: "nucleo/nucleo.go", Doc: "Sumar suma.", Linea: 4}) {
		t.Fatalf("funciones %+v", f)
	}
	if cs["cmd/app"].Capa != "entrada" || cs["nucleo"].Capa != "sin clasificar" || len(cs["web"].Funciones) != 1 {
		t.Fatalf("%+v", cs)
	}
}

// Un enlace confirmado no abre lo que hay fuera, y lo que no está en Git no aparece.
func TestMapaNoSaleDelRepositorio(t *testing.T) {
	fuera := filepath.Join(t.TempDir(), "secreto.go")
	if err := os.WriteFile(fuera, []byte("package secreto\n\nfunc Clave() {}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	r := t.TempDir()
	if err := os.WriteFile(filepath.Join(r, "dentro.go"), []byte("package dentro\n\nfunc Dentro() {}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(r, "sube.py"), []byte("from ......fuera import x\nimport os\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for enlace, destino := range map[string]string{"enlace.go": fuera, "carpeta": filepath.Dir(fuera)} {
		if err := os.Symlink(destino, filepath.Join(r, enlace)); err != nil {
			t.Fatal(err)
		}
	}
	guardar(t, r)
	if err := os.WriteFile(filepath.Join(r, "suelto.go"), []byte("package dentro\n\nfunc Suelto() {}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	m, cs := leerMapa(t, r)
	if len(m.Componentes) != 1 || cs["."].Archivos != 2 || len(cs["."].Funciones) != 1 || cs["."].Funciones[0].Nombre != "Dentro" || len(m.Relaciones) != 0 {
		t.Fatalf("%+v", m)
	}
}

// Lo que no se lee, por tamaño o por estar roto, se dice con un ejemplo y no tira el resto.
func TestMapaDiceLoQueOmite(t *testing.T) {
	m, cs := leerMapa(t, confirmar(t, map[string]string{
		"sano/a.go":            "package sano\n\nfunc Sano() {}\n",
		"sano/roto.go":         "package sano\n\nfunc (",
		"grande/a.go":          "package grande\n\nfunc Grande() {}\n//" + strings.Repeat("a", maxArchivo),
		"node_modules/x/a.js":  "export function ajena() {}\n",
		"sano/nota\x1b[31m.rs": "fn main() {}\n",
	}))
	if len(cs) != 1 || len(cs["sano"].Funciones) != 1 || cs["sano"].Archivos != 3 {
		t.Fatalf("%+v", m.Componentes)
	}
	dicho := strings.Join(m.Omitido, "\n")
	for _, w := range []string{"1 archivos de más de 512 kB, por ejemplo grande/a.go", "sano/roto.go", "node_modules/x/a.js", "Rust"} {
		if !strings.Contains(dicho, w) {
			t.Errorf("no dice %q en:\n%s", w, dicho)
		}
	}
	if strings.Contains(dicho, "\x1b") {
		t.Error("un nombre de archivo llega a la terminal con órdenes")
	}
}

func TestMapaSinCommits(t *testing.T) {
	r := t.TempDir()
	if _, err := Leer(context.Background(), r); err == nil {
		t.Fatal("dibujó una carpeta sin Git")
	}
	if out, err := exec.Command("git", "init", "-q", r).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	if _, err := Leer(context.Background(), r); err == nil || !strings.Contains(err.Error(), "no tiene commits") {
		t.Fatal(err)
	}
}
