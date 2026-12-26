package cuentas

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ejecutable(t *testing.T, dir, nombre, cuerpo string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, nombre), []byte("#!/bin/sh\necho \"$0 $*\" >> \"$TRAZA\"\n"+cuerpo), 0o700); err != nil {
		t.Fatal(err)
	}
}

func sondas() []Sonda {
	return []Sonda{
		{Nombre: "claude", CLI: "claude", Sesion: []string{"auth", "status", "--json"}, SesionAbierta: `"loggedIn":\s*true`, SesionCerrada: `"loggedIn":\s*false`, Plan: `"subscriptionType":\s*"([a-z0-9_]+)"`},
		{Nombre: "codex", CLI: "codex", Sesion: []string{"login", "status"}, SesionAbierta: `(?im)^logged in`, SesionCerrada: `(?i)not logged in`},
		{Nombre: "grok", CLI: "grok", Rutas: []string{"~/.grok/bin/grok"}, Sesion: []string{"models"}, SesionAbierta: `(?m)^Available models:`, SesionCerrada: `(?i)not authenticated`,
			Modelos: []string{"models"}, ModeloLinea: `(?m)^\s*[*-]\s+([A-Za-z0-9][A-Za-z0-9._:-]*)`},
		{Nombre: "otro", CLI: "otro-que-no-existe"},
	}
}

// Detecta las tres cuentas con ejecutables falsos: sesión, plan, modelos y binario fuera del PATH.
// El correo y el token que imprime la consulta no salen nunca de la detección.
func TestDetectarSinSecretos(t *testing.T) {
	bin, casa := t.TempDir(), t.TempDir()
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	t.Setenv("HOME", casa)
	t.Setenv("TRAZA", filepath.Join(bin, "traza"))
	ejecutable(t, bin, "claude", `[ "$*" = "auth status --json" ] || exit 9
echo '{"loggedIn": true, "email": "secreto@example.org", "token": "sk-SECRETO", "subscriptionType": "max"}'`)
	ejecutable(t, bin, "codex", `[ "$*" = "login status" ] || exit 9
echo "Logged in using an API key - sk-SECRETO"`)
	grok := filepath.Join(casa, ".grok", "bin")
	if err := os.MkdirAll(grok, 0o700); err != nil {
		t.Fatal(err)
	}
	ejecutable(t, grok, "grok", `[ "$*" = "models" ] || exit 9
echo "You are not authenticated."; echo "Available models:"; echo "  * modelo-a (default)"; echo "  - modelo-b"`)

	cs := Detectar(context.Background(), sondas())
	por := map[string]Cuenta{}
	for _, c := range cs {
		por[c.Proveedor] = c
	}
	if c := por["claude"]; !c.Disponible() || c.Sesion != SesionAbierta || c.Plan != "max" || c.Cuota != Desconocido {
		t.Fatalf("claude %+v", c)
	}
	if c := por["codex"]; !c.Disponible() || c.Sesion != SesionAbierta || c.Plan != Desconocido {
		t.Fatalf("codex %+v", c)
	}
	// Cerrada gana a abierta: el patrón de cerrada se mira primero. Sin sesión no se listan modelos.
	if c := por["grok"]; !c.Instalado || c.EnPath || c.Sesion != SesionCerrada || c.Disponible() || len(c.Modelos) != 0 || !strings.Contains(c.PorQueNo(), "PATH") {
		t.Fatalf("grok %+v", c)
	}
	if c := por["otro"]; c.Instalado || c.Disponible() || c.PorQueNo() != "no está instalado" {
		t.Fatalf("otro %+v", c)
	}
	raw, _ := json.Marshal(cs)
	if strings.Contains(string(raw), "SECRETO") || strings.Contains(string(raw), "@") {
		t.Fatalf("la detección guarda la salida: %s", raw)
	}
	traza, _ := os.ReadFile(os.Getenv("TRAZA"))
	for _, l := range strings.Split(strings.TrimSpace(string(traza)), "\n") {
		if strings.Contains(l, "logout") || strings.Contains(l, " login") && !strings.HasSuffix(l, "login status") {
			t.Fatalf("lanzó algo que no es una consulta: %s", l)
		}
	}
	if err := Guardar(t.TempDir(), cs); err != nil {
		t.Fatal(err)
	}
}

func TestModelosConSesion(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	t.Setenv("TRAZA", filepath.Join(bin, "traza"))
	ejecutable(t, bin, "grok", `echo "Available models:"; echo "  * modelo-a (default)"; echo "  - modelo-b"`)
	c := Detectar(context.Background(), sondas()[2:3])[0]
	if !c.Disponible() || strings.Join(c.Modelos, ",") != "modelo-a,modelo-b" {
		t.Fatalf("%+v", c)
	}
}

func TestCache(t *testing.T) {
	dir := t.TempDir()
	if err := Guardar(dir, []Cuenta{{Proveedor: "codex", Instalado: true}}); err != nil {
		t.Fatal(err)
	}
	c, err := Leer(dir)
	if err != nil || len(c.Cuentas) != 1 || c.Comprobado.IsZero() {
		t.Fatalf("%v %+v", err, c)
	}
	if st, _ := os.Stat(RutaCache(dir)); st.Mode().Perm() != 0o600 {
		t.Fatalf("permisos %v", st.Mode())
	}
}
