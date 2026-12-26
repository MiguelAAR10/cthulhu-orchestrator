package cuentas

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ejecutable anota sus argumentos y su entorno en $TRAZA antes de responder.
func ejecutable(t *testing.T, dir, nombre, cuerpo string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, nombre), []byte("#!/bin/sh\n{ echo \"ARGS $(basename $0) $*\"; env | sed 's/^/ENV /'; } >> \""+filepath.Join(dir, "traza")+"\"\n"+cuerpo+"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
}

// Las tres con ejecutables falsos: argumentos exactos, entorno mínimo, plan de lista cerrada,
// modelos solo del catálogo, binario fuera del PATH, y ningún secreto de la salida.
func TestDetectarSinSecretos(t *testing.T) {
	bin, casa := t.TempDir(), t.TempDir()
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	t.Setenv("HOME", casa)
	t.Setenv("OTRA_CLAVE", "sk-DEL-ENTORNO")
	ejecutable(t, bin, "claude", `echo '{"loggedIn": true, "email": "secreto@example.org", "token": "sk-SECRETO", "subscriptionType": "max"}'`)
	ejecutable(t, bin, "codex", `echo "Logged in using an API key - sk-SECRETO"`)
	grok := filepath.Join(casa, ".grok", "bin")
	if err := os.MkdirAll(grok, 0o700); err != nil {
		t.Fatal(err)
	}
	ejecutable(t, grok, "grok", `echo "You are not authenticated."; echo "Available models:"; echo "  * modelo-a (default)"`)

	cs := Detectar(context.Background(), []string{"grok", "codex", "claude", "inventado", "codex"}, nil)
	por := map[string]Cuenta{}
	for _, c := range cs {
		por[c.Proveedor] = c
	}
	if len(cs) != 3 {
		t.Fatalf("un proveedor fuera del catálogo no se consulta: %+v", cs)
	}
	if c := por["claude"]; !c.Disponible() || c.Plan != "max" || c.Cuota != Desconocido {
		t.Fatalf("claude %+v", c)
	}
	if c := por["codex"]; !c.Disponible() || c.Plan != Desconocido {
		t.Fatalf("codex %+v", c)
	}
	if c := por["grok"]; !c.Instalado || c.EnPath || c.Sesion != SesionCerrada || c.Disponible() || len(c.Modelos) != 0 {
		t.Fatalf("grok %+v", c)
	}
	raw, _ := json.Marshal(cs)
	if strings.Contains(string(raw), "SECRETO") || strings.Contains(string(raw), "@") {
		t.Fatalf("la detección guarda la salida: %s", raw)
	}
	traza, _ := os.ReadFile(filepath.Join(bin, "traza"))
	trazaG, _ := os.ReadFile(filepath.Join(grok, "traza"))
	todo := string(traza) + string(trazaG)
	for _, quiere := range []string{"ARGS claude auth status --json\n", "ARGS codex login status\n", "ARGS grok models\n"} {
		if !strings.Contains(todo, quiere) {
			t.Fatalf("no lanzó %q exacto:\n%s", quiere, todo)
		}
	}
	for _, l := range strings.Split(todo, "\n") {
		if v, ok := strings.CutPrefix(l, "ENV "); ok && !strings.HasPrefix(v, "PATH=") && !strings.HasPrefix(v, "HOME=") && !strings.HasPrefix(v, "PWD=") && !strings.HasPrefix(v, "SHLVL=") && !strings.HasPrefix(v, "_=") {
			t.Fatalf("la sonda hereda %q: solo PATH y HOME", v)
		}
	}
}

// Analizadores fijos: solo campos permitidos, aunque la salida intente colar otra cosa.
func TestAnalizadores(t *testing.T) {
	if l := analizarClaude([]byte(`{"loggedIn":true,"subscriptionType":"sk-ROBADO"}`), 0); l.sesion != SesionAbierta || l.plan != Desconocido {
		t.Fatalf("plan fuera de la lista: %+v", l)
	}
	if l := analizarClaude([]byte(`no es json`), 0); l.sesion != SesionNoSeSabe {
		t.Fatalf("%+v", l)
	}
	if l := analizarClaude([]byte(`{"loggedIn":false}`), 0); l.sesion != SesionCerrada {
		t.Fatalf("%+v", l)
	}
	if l := analizarCodex([]byte("Logged in using ChatGPT"), 1); l.sesion != SesionNoSeSabe {
		t.Fatalf("con exit 1 no se confirma: %+v", l)
	}
	if l := analizarCodex([]byte("Not logged in"), 1); l.sesion != SesionCerrada {
		t.Fatalf("%+v", l)
	}
	l := analizarGrok([]byte("You are logged in with grok.com.\n  * modelo-a (default)\n  - TOKEN=sk-x\n  - modelo-b\n"), 0)
	if l.sesion != SesionAbierta || strings.Join(l.modelos, ",") != "modelo-a,modelo-b" {
		t.Fatalf("%+v", l)
	}
	if l := analizarGrok([]byte("You are logged in\nYou are not authenticated."), 0); l.sesion != SesionCerrada {
		t.Fatalf("cerrada gana: %+v", l)
	}
}

// De lo que lista la CLI solo se enseña lo que está en el catálogo; el resto solo se cuenta.
func TestModelosSoloDelCatalogo(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	ejecutable(t, bin, "grok", `echo "You are logged in with grok.com."; echo "  * modelo-a (default)"; echo "  - modelo-raro"`)
	c := Detectar(context.Background(), []string{"grok"}, map[string][]string{"grok": {"modelo-a"}})[0]
	if !c.Disponible() || strings.Join(c.Modelos, ",") != "modelo-a" || c.FueraCatalogo != 1 {
		t.Fatalf("%+v", c)
	}
}

// Una consulta que falla sin decir nada deja la sesión sin confirmar: no está disponible.
func TestSinConfirmarNoEstaDisponible(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	ejecutable(t, bin, "codex", `echo "argumentos inesperados" >&2; exit 2`)
	c := Detectar(context.Background(), []string{"codex"}, nil)[0]
	if c.Disponible() || c.Sesion != SesionNoSeSabe || !strings.Contains(c.PorQueNo(), "exit 2") {
		t.Fatalf("%+v %q", c, c.PorQueNo())
	}
}

// Escritura privada: 0600 y un enlace simbólico en el destino se sustituye, no se sigue.
func TestEscribirPrivadoNoSigueEnlaces(t *testing.T) {
	dir := t.TempDir()
	victima := filepath.Join(dir, "victima")
	if err := os.WriteFile(victima, []byte("intacta"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(victima, RutaCache(dir)); err != nil {
		t.Fatal(err)
	}
	if _, err := Leer(dir); err == nil {
		t.Fatal("leyó a través de un enlace")
	}
	if err := Guardar(dir, []Cuenta{{Proveedor: "codex"}}); err != nil {
		t.Fatal(err)
	}
	if raw, _ := os.ReadFile(victima); string(raw) != "intacta" {
		t.Fatalf("siguió el enlace: %s", raw)
	}
	st, _ := os.Lstat(RutaCache(dir))
	if !st.Mode().IsRegular() || st.Mode().Perm() != 0o600 {
		t.Fatalf("%v", st.Mode())
	}
	if c, err := Leer(dir); err != nil || len(c.Cuentas) != 1 {
		t.Fatalf("%v %+v", err, c)
	}
}
