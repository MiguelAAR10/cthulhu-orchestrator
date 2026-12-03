package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"orq/internal/app"
	"orq/internal/terminal"
	"orq/internal/vida"
)

type herdrVida struct{ paneles []terminal.PanelEstado }

func (h *herdrVida) Paneles(context.Context) ([]terminal.PanelEstado, error) { return h.paneles, nil }

// conVidaFalsa replaces Herdr, the clock, the boot and the notifier: no test calls powershell.exe.
func conVidaFalsa(t *testing.T) (*herdrVida, *[]string, string) {
	t.Helper()
	h := &herdrVida{paneles: []terminal.PanelEstado{{ID: "w1:p1", Agente: "claude", Estado: "working", Cwd: "/w/builder"}}}
	var avisos []string
	raiz := t.TempDir()
	orig := app.EntornoVida
	app.EntornoVida = func() (vida.Entorno, error) {
		return vida.Entorno{
			Raiz: raiz, Herdr: h,
			Avisar:   func(s string) error { avisos = append(avisos, s); return nil },
			Ahora:    time.Now,
			Arranque: time.Now().Add(-time.Hour), ArranqueID: "boot-x",
		}, nil
	}
	t.Cleanup(func() { app.EntornoVida = orig })
	t.Setenv("CLAUDE_CONFIG_DIR", "/cfg")
	return h, &avisos, raiz
}

func TestVidaRegistrarVerCerrar(t *testing.T) {
	t.Setenv("ORQ_ROL", "")
	conVidaFalsa(t)
	out, errs, code := run(t, "vida", "registrar", "builder-vida", "--panel", "w1:p1", "--proposito", "liveness signal", "--para-owner", "la señal de vida")
	if code != 0 {
		t.Fatalf("code %d: %s", code, errs)
	}
	// cwd comes from the pane Herdr shows; the transcript dir from it and CLAUDE_CONFIG_DIR.
	if !strings.Contains(out, "/cfg/projects/-w-builder") {
		t.Fatalf("registrar does not say where it will read the transcript: %q", out)
	}
	out, _, code = run(t, "vida", "ver")
	if code != 0 || !strings.Contains(out, "builder-vida") || !strings.Contains(out, "w1:p1") || !strings.Contains(out, "working") {
		t.Fatalf("ver: %d %q", code, out)
	}
	if _, errs, code := run(t, "vida", "cerrar", "builder-vida"); code != 0 {
		t.Fatalf("cerrar: %d %s", code, errs)
	}
	if out, _, _ := run(t, "vida", "ver"); strings.Contains(out, "builder-vida") {
		t.Fatalf("closed record still listed: %q", out)
	}
	if _, _, code := run(t, "vida", "cerrar", "builder-vida"); code == 0 {
		t.Fatal("closing an unknown record exits 0")
	}
}

// A pane Herdr does not show cannot be recorded: the record would be wrong from its first second.
func TestVidaRegistrarPanelInexistente(t *testing.T) {
	t.Setenv("ORQ_ROL", "")
	_, _, raiz := conVidaFalsa(t)
	if _, errs, code := run(t, "vida", "registrar", "x", "--panel", "w1:p404", "--proposito", "p", "--para-owner", "la prueba"); code == 0 || !strings.Contains(errs, "w1:p404") {
		t.Fatalf("code %d %q", code, errs)
	}
	if fs, _ := os.ReadDir(filepath.Join(raiz, "vivos")); len(fs) != 0 {
		t.Fatal("a record was written for a pane that does not exist")
	}
}

// The boot check exits 3 when sessions did not come back, after notifying and writing the report.
func TestVidaArranqueExit3(t *testing.T) {
	t.Setenv("ORQ_ROL", "")
	h, avisos, raiz := conVidaFalsa(t)
	if _, errs, code := run(t, "vida", "registrar", "b1", "--panel", "w1:p1", "--proposito", "p", "--para-owner", "la prueba", "--transcripts", t.TempDir()); code != 0 {
		t.Fatal(errs)
	}
	h.paneles = nil
	out, _, code := run(t, "vida", "arranque")
	if code != 3 || len(*avisos) != 1 || !strings.Contains(out, filepath.Join(raiz, vida.ReporteArranque)) {
		t.Fatalf("code %d avisos %q out %q", code, *avisos, out)
	}
	if out, _, code := run(t, "vida", "arranque"); code != 0 || len(*avisos) != 1 {
		t.Fatalf("second run in the same boot: code %d %q %q", code, out, *avisos)
	}
}

// Recording and closing write state; a worker may only read it (standing rule: a command that
// writes a file is refused to workers unless the gate sees the write).
func TestVidaWorkerSoloLee(t *testing.T) {
	t.Setenv("ORQ_NOMBRE", "orq2")
	t.Setenv("ORQ_ROL", "worker-back-s02")
	conVidaFalsa(t)
	for _, a := range [][]string{
		{"vida", "registrar", "x", "--panel", "w1:p1", "--proposito", "p", "--para-owner", "la prueba"},
		{"vida", "cerrar", "x"}, {"vida", "arranque"}, {"vida", "vigilar"},
	} {
		if _, errs, code := run(t, a...); code == 0 || !strings.Contains(errs, "worker") {
			t.Errorf("%v from a worker: code %d %q", a, code, errs)
		}
	}
	if _, errs, code := run(t, "vida", "ver"); code != 0 {
		t.Fatalf("a worker cannot read: %d %s", code, errs)
	}
}

func TestVidaEnElUso(t *testing.T) {
	_, errs, _ := run(t)
	for _, w := range []string{"orq vida registrar", "orq vida cerrar", "orq vida arranque", "orq vida vigilar"} {
		if !strings.Contains(errs, w) {
			t.Errorf("usage lacks %q", w)
		}
	}
}

// --para-owner is the phrase the Owner reads for the session; one that breaks his rules is refused.
func TestVidaRegistrarParaOwner(t *testing.T) {
	t.Setenv("ORQ_ROL", "")
	_, _, raiz := conVidaFalsa(t)
	if _, errs, code := run(t, "vida", "registrar", "b1", "--panel", "w1:p1", "--proposito", "p", "--para-owner", "la verificación automática"); code != 0 {
		t.Fatal(errs)
	}
	raw, err := os.ReadFile(filepath.Join(raiz, "vivos", "b1.json"))
	if err != nil || !strings.Contains(string(raw), `"para_owner": "la verificación automática"`) {
		t.Fatalf("phrase not recorded: %s %v", raw, err)
	}
	if _, errs, code := run(t, "vida", "registrar", "b2", "--panel", "w1:p1", "--proposito", "p", "--para-owner", "el panel w1:p1"); code == 0 || !strings.Contains(errs, "Owner") {
		t.Fatalf("a phrase with a pane id was accepted: %d %q", code, errs)
	}
}

// --para-owner is required: a forgotten phrase would put the technical purpose in the Owner's
// notice. Without it nothing is recorded, and the usage shows it as required.
func TestVidaRegistrarExigeParaOwner(t *testing.T) {
	t.Setenv("ORQ_ROL", "")
	_, _, raiz := conVidaFalsa(t)
	for _, a := range [][]string{
		{"vida", "registrar", "b1", "--panel", "w1:p1", "--proposito", "p"},
		{"vida", "registrar", "b1", "--panel", "w1:p1", "--proposito", "p", "--para-owner", ""},
	} {
		_, errs, code := run(t, a...)
		if code == 0 || !strings.Contains(errs, "--para-owner") {
			t.Errorf("%v: code %d %q", a, code, errs)
		}
	}
	if fs, _ := os.ReadDir(filepath.Join(raiz, "vivos")); len(fs) != 0 {
		t.Fatal("a record was written without the phrase for the Owner")
	}
	_, errs, _ := run(t, "vida", "registrar")
	if strings.Contains(errs, "[--para-owner") {
		t.Errorf("vida usage shows --para-owner as optional: %q", errs)
	}
	_, errs, _ = run(t)
	if strings.Contains(errs, "[--para-owner") || !strings.Contains(errs, "--para-owner") {
		t.Errorf("orq usage does not show --para-owner as required: %q", errs)
	}
}
