package sysinfo

import (
	"os"
	"path/filepath"
	"testing"
)

// testdata/psi/pressure son lecturas reales de /proc/pressure (Linux 6.8); la prueba no lee /proc.
func TestLeerPresionDeFixtureReal(t *testing.T) {
	p := LeerPresionDe(filepath.Join("testdata", "psi"))
	if !p.Disponible || p.Memoria != 0 || p.CPU != 4.65 || p.ES != 0.01 {
		t.Fatalf("PSI leída %+v; quiero disponible, memoria 0, cpu 4.65, io 0.01", p)
	}
}

func TestSomeAvg10SoloLaLineaSome(t *testing.T) {
	v, err := SomeAvg10("full avg10=9.99 avg60=0 avg300=0 total=1\nsome avg10=23.50 avg60=12.00 avg300=3.00 total=99\n")
	if err != nil || v != 23.5 {
		t.Fatalf("avg10 = %v, %v; quiero 23.5 de la línea some, no la full", v, err)
	}
	if _, err := SomeAvg10("basura"); err == nil {
		t.Fatal("un texto sin línea some debe dar error")
	}
}

func TestSinPSINoEsError(t *testing.T) {
	if p := LeerPresionDe(t.TempDir()); p.Disponible {
		t.Fatalf("sin /proc/pressure la PSI no está disponible: %+v", p)
	}
	// LeerMaquinaDe sigue funcionando sin pressure/ (contenedor, kernel viejo).
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "meminfo"), []byte("MemTotal: 8000000 kB\nMemAvailable: 4000000 kB\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "loadavg"), []byte("1.0 1.0 1.0 1/100 1\n"), 0o644)
	m, err := LeerMaquinaDe(dir)
	if err != nil || m.Presion.Disponible {
		t.Fatalf("sin PSI: %+v, %v", m, err)
	}
}
