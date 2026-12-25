package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// One binary: alone it answers «hoy», a command reaches the engine as orq2, and the old panel has its own command.
func TestCthulhuEjecutaComandosYConservaLaPantalla(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "cthulhu")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	corre := func(args ...string) (string, int) {
		t.Helper()
		cmd := exec.Command(bin, args...)
		cmd.Dir = t.TempDir()
		cmd.Env = append(os.Environ(), "HOME="+t.TempDir(), "ORQ_NOMBRE=")
		out, _ := cmd.CombinedOutput()
		return string(out), cmd.ProcessState.ExitCode()
	}
	if out, code := corre("version"); code != 0 || !strings.HasPrefix(out, "2.0.0 ") {
		t.Errorf("version: %d %s", code, out)
	}
	if out, code := corre("ayuda"); code != 0 || !strings.Contains(out, "cthulhu encargo proponer") {
		t.Errorf("ayuda: %d %s", code, out)
	}
	if out, code := corre("inventado"); code != 1 || !strings.Contains(out, "cthulhu ayuda") {
		t.Errorf("comando desconocido: %d %s", code, out)
	}
	if out, code := corre("--version"); code != 0 || !strings.HasPrefix(out, "cthulhu ") {
		t.Errorf("--version: %d %s", code, out)
	}
	solo, code := corre()
	if hoy, _ := corre("hoy"); code != 0 || solo != hoy || !strings.Contains(solo, "No hay proyectos dados de alta") {
		t.Errorf("sin argumentos no enseña hoy: %d %s", code, solo)
	}
	if out, code := corre("mission-control", "--once"); code != 0 || !strings.Contains(out, "WORKSTREAMS") {
		t.Errorf("panel antiguo: %d %s", code, out)
	}
	if out, code := corre("mission-control", "sobra"); code != 2 {
		t.Errorf("argumento de más: %d %s", code, out)
	}
	if out, code := corre("--once"); code != 0 || strings.Contains(out, "ayuda") {
		t.Errorf("pantalla: %d %s", code, out)
	}
}
