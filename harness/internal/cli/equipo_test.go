package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"orq/internal/equipo"
)

// cuentasFalsas pone claude, codex y grok falsos en el PATH. Cada uno imprime un secreto en su
// consulta de estado: no debe salir nunca en lo que muestra o guarda Cthulhu.
func cuentasFalsas(t *testing.T, grokSesion bool) string {
	t.Helper()
	bin := t.TempDir()
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	t.Setenv("HOME", t.TempDir())
	t.Setenv("ORQ_NOMBRE", "orq2")
	t.Setenv("ORQ_STATE", t.TempDir())
	grok := `echo "You are not authenticated."`
	if grokSesion {
		grok = `echo "You are logged in with grok.com."; echo "Available models:"; echo "  * modelo-g (default)"`
	}
	for n, cuerpo := range map[string]string{
		"claude": `[ "$*" = "auth status --json" ] || exit 9; echo '{"loggedIn": true, "email": "secreto@example.org", "subscriptionType": "max"}'`,
		"codex":  `[ "$*" = "login status" ] || exit 9; echo "Logged in using an API key - sk-SECRETO"`,
		"grok":   `[ "$*" = "models" ] || exit 9; ` + grok,
	} {
		if err := os.WriteFile(filepath.Join(bin, n), []byte("#!/bin/sh\n"+cuerpo+"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	root := t.TempDir()
	t.Setenv("ORQ_ROOT", root)
	return root
}

func correr(t *testing.T, stdin io.Reader, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := commandRouter{}.Run(args, stdin, &out, &errb)
	return code, out.String(), errb.String()
}

func TestCuentasDetectaLasTresSinSecretos(t *testing.T) {
	cuentasFalsas(t, true)
	code, out, errb := correr(t, nil, "cuentas")
	if code != 0 {
		t.Fatalf("%d %s", code, errb)
	}
	for _, dice := range []string{"🟢 claude", "🟢 codex", "🟢 grok", "plan max", "cuota desconocido", "+1 fuera del catálogo"} {
		if !strings.Contains(out, dice) {
			t.Fatalf("no dice %q:\n%s", dice, out)
		}
	}
	_, js, _ := correr(t, nil, "cuentas", "--json")
	cache, _ := os.ReadFile(filepath.Join(os.Getenv("ORQ_STATE"), "cuentas.json"))
	for _, s := range []string{out, js, string(cache)} {
		if strings.Contains(s, "SECRETO") || strings.Contains(s, "secreto@") {
			t.Fatalf("enseña un secreto:\n%s", s)
		}
	}
	if !strings.Contains(string(cache), `"proveedor": "grok"`) {
		t.Fatalf("sin cache por máquina: %s", cache)
	}
}

func TestEquipoProponerAprobarVer(t *testing.T) {
	root := cuentasFalsas(t, false)
	if code, _, errb := correr(t, nil, "equipo", "proponer"); code == 0 || !strings.Contains(errb, "no tiene perfil") {
		t.Fatalf("sin perfil: %d %s", code, errb)
	}
	if err := os.MkdirAll(filepath.Join(root, ".orq"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(equipo.RutaPerfil(root), []byte(`{"prioridad":["calidad","velocidad","coste"]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, errb := correr(t, nil, "equipo", "proponer")
	if code != 0 || !strings.Contains(out, "🔍 revisor: codex") || !strings.Contains(out, "🔨 constructor: claude") || !strings.Contains(out, "grok: sin sesión abierta") || !strings.Contains(out, "cthulhu equipo aprobar ") {
		t.Fatalf("%d %s\n%s", code, errb, out)
	}
	_, js, _ := correr(t, nil, "equipo", "proponer", "--json")
	var prop struct{ Huella string }
	if err := json.Unmarshal([]byte(js), &prop); err != nil || len(prop.Huella) != 64 {
		t.Fatalf("%v %s", err, js)
	}
	if _, out, _ = correr(t, nil, "equipo", "ver"); !strings.Contains(out, "no tiene equipo") {
		t.Fatalf("propuesto ya cuenta como aprobado: %s", out)
	}
	// Desde un agente (sin terminal o con ORQ_ROL) no se aprueba.
	viejo := esTerminal
	t.Cleanup(func() { esTerminal = viejo })
	esTerminal = func(io.Reader) bool { return false }
	if code, _, errb = correr(t, nil, "equipo", "aprobar", prop.Huella); code == 0 || !strings.Contains(errb, "terminal") {
		t.Fatalf("aprobó sin terminal: %d %s", code, errb)
	}
	esTerminal = func(io.Reader) bool { return true }
	t.Setenv("ORQ_ROL", "constructor")
	if code, _, errb = correr(t, nil, "equipo", "aprobar", prop.Huella); code == 0 || !strings.Contains(errb, "constructor") {
		t.Fatalf("aprobó con ORQ_ROL: %d %s", code, errb)
	}
	t.Setenv("ORQ_ROL", "")
	if code, _, _ = correr(t, nil, "equipo", "aprobar"); code == 0 {
		t.Fatal("aprobó sin huella")
	}
	if code, _, errb = correr(t, nil, "equipo", "aprobar", strings.Repeat("0", 64)); code == 0 || !strings.Contains(errb, "la propuesta cambió") {
		t.Fatalf("aprobó otra huella: %d %s", code, errb)
	}
	if code, out, errb = correr(t, nil, "equipo", "aprobar", prop.Huella); code != 0 || !strings.Contains(out, prop.Huella) {
		t.Fatalf("%d %s %s", code, errb, out)
	}
	_, js, _ = correr(t, nil, "equipo", "ver", "--json")
	var eq struct {
		Huella string
		Equipo equipo.Propuesta
	}
	if err := json.Unmarshal([]byte(js), &eq); err != nil || eq.Equipo.Papeles["revisor"].Proveedor != "codex" || eq.Huella != prop.Huella {
		t.Fatalf("%v %s", err, js)
	}
}
