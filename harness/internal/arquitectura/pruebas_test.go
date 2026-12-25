package arquitectura

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestSinPruebasYResumen(t *testing.T) {
	dir := t.TempDir()
	for ruta, texto := range map[string]string{
		"README.md": "# T\n\n![x](y)\n\n\nVende y cobra.\n", "ventas/tienda.py": "def vender():\n    return 1\n",
		"cobros/caja.py": "def cobrar():\n    return 1\n", "tests/test_tienda.py": "import ventas\n",
	} {
		if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(ruta)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, ruta), []byte(texto), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}, {"-c", "user.name=p", "-c", "user.email=p@example.invalid", "commit", "-qm", "i"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	if texto, linea := Resumen(context.Background(), dir); texto != "Vende y cobra." || linea != 6 {
		t.Errorf("resumen %q en %d", texto, linea)
	}
	m, err := Leer(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	solos, err := SinPruebas(context.Background(), dir, m)
	if err != nil || len(solos) != 1 || solos[0].Ruta != "cobros" {
		t.Errorf("%v %+v", err, solos)
	}
}
