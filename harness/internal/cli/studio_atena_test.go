package cli

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"orq/internal/app"
)

// herdrFalso pone en PATH, dentro de un TMPDIR propio, un «herdr» que lista los agentes de
// agentes.json y apunta cada «agent prompt» en prompts.log. Nunca llega al Herdr real.
func herdrFalso(t *testing.T, agentes ...string) (dir string) {
	t.Helper()
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	dir = filepath.Join(tmp, "herdr-falso")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	guion := "#!/bin/sh\ncase \"$1 $2\" in\n" +
		"\"agent list\") cat \"" + dir + "/agentes.json\" ;;\n" +
		"\"agent prompt\") [ \"$#\" -eq 4 ] || exit 3; printf '%s\\n%s\\n' \"$3\" \"$4\" >> \"" + dir + "/prompts.log\" ;;\n" +
		"*) exit 2 ;;\nesac\n"
	if err := os.WriteFile(filepath.Join(dir, "herdr"), []byte(guion), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "agentes.json"), []byte(`{"result":{"agents":[`+strings.Join(agentes, ",")+`]}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":/usr/bin:/bin")
	if p, err := exec.LookPath("herdr"); err != nil || p != filepath.Join(dir, "herdr") {
		t.Fatalf("herdr en PATH es %q (%v), no el falso", p, err)
	}
	return dir
}

func agenteHerdr(nombre, cwd string) string {
	return fmt.Sprintf(`{"name":%q,"agent":"claude","agent_status":"idle","cwd":%q,"pane_id":"p-%s","workspace_id":"w1"}`, nombre, cwd, nombre)
}

func enviados(t *testing.T, dir string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, "prompts.log"))
	if os.IsNotExist(err) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// El envío a Atena desde el Studio: sin token, con Origin o Host ajenos, por GET o con un carácter
// de control no llega nada; uno bueno llega con el prefijo y queda en el diario sin el texto largo.
func TestStudioEnviaAAtenaSoloConTokenOrigenYHostExactos(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	t.Setenv("ORQ_NOMBRE", "orq2")
	t.Setenv("ORQ_ROOT", "")
	t.Setenv("ORQ_ROL", "")
	t.Setenv("ORQ_STATE", t.TempDir())
	if b, err := exec.Command("git", "init", "-q").CombinedOutput(); err != nil {
		t.Fatal(string(b))
	}
	dir := herdrFalso(t, agenteHerdr("atena", root), agenteHerdr("constructor", root))
	s, err := app.AbrirEncargosDe("")
	if err != nil {
		t.Fatal(err)
	}
	const host = "127.0.0.1:13150"
	e := nuevoEnvioAtena()
	token := e.token
	if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(token) || nuevoEnvioAtena().token == token {
		t.Fatal("dos arranques comparten token, o no es de 32 bytes al azar")
	}
	if got := e.enlace(host); got != "http://"+host+"/estudio/#llave="+token {
		t.Fatalf("enlace: %q", got)
	}
	h := studioHandlerCon(s, "demo", host, e)
	var w *httptest.ResponseRecorder
	pide := func(metodo, host, origen, tok, tipo, cuerpo string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(metodo, rutaEnvioAtena, strings.NewReader(cuerpo))
		r.Host = host
		for k, v := range map[string]string{"Origin": origen, "X-Studio-Token": tok, "Content-Type": tipo} {
			if v != "" {
				r.Header.Set(k, v)
			}
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	const origen, json, hola = "http://" + host, "application/json", `{"texto":"hola\nAtena"}`
	for _, c := range []struct {
		que                                 string
		metodo, host, origen, tok, tipo, cu string
		want                                int
	}{
		{"sin token", "POST", host, origen, "", json, hola, http.StatusForbidden},
		{"token falso", "POST", host, origen, strings.Repeat("0", 64), json, hola, http.StatusForbidden},
		{"Origin ajeno", "POST", host, "http://evil.example", token, json, hola, http.StatusForbidden},
		{"sin Origin", "POST", host, "", token, json, hola, http.StatusForbidden},
		{"Host ajeno", "POST", "evil.example:13150", "http://evil.example:13150", token, json, hola, http.StatusForbidden},
		{"GET", "GET", host, origen, token, json, "", http.StatusMethodNotAllowed},
		{"sin JSON", "POST", host, origen, token, "text/plain", hola, http.StatusUnsupportedMediaType},
		{"con ESC", "POST", host, origen, token, json, `{"texto":"hola \u001b[31m"}`, http.StatusBadRequest},
		{"demasiado largo", "POST", host, origen, token, json, `{"texto":"` + strings.Repeat("a", 2001) + `"}`, http.StatusBadRequest},
	} {
		if w := pide(c.metodo, c.host, c.origen, c.tok, c.tipo, c.cu); w.Code != c.want {
			t.Errorf("%s: %d, quería %d: %s", c.que, w.Code, c.want, w.Body)
		}
	}
	if got := enviados(t, dir); got != "" {
		t.Fatalf("se envió algo antes de uno válido: %q", got)
	}
	largo := strings.Repeat("palabra ", 30) // 240 caracteres: el diario guarda solo el principio
	w = pide("POST", host, origen, token, "application/json; charset=utf-8", `{"texto":"hola\nAtena `+largo+`"}`)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"sesion":"atena"`) {
		t.Fatalf("envío bueno: %d %s", w.Code, w.Body)
	}
	if got := enviados(t, dir); got != "atena\n[Studio] hola · Atena "+strings.TrimSpace(largo)+"\n" {
		t.Fatalf("a herdr llegó %q", got)
	}
	diario, err := os.ReadFile(filepath.Join(root, ".orq", "diario.jsonl"))
	if err != nil || !strings.Contains(string(diario), `"tipo":"studio"`) || strings.Contains(string(diario), largo) {
		t.Fatalf("diario: %v %s", err, diario)
	}
}

// Con dos Atenas, ninguna, o un nombre repetido en Herdr, no se envía y se dice por qué. Y nunca
// más de un envío cada 3 s.
func TestStudioNoEnviaSiNoHayUnaSolaAtenaNiMasDeUnoCada3s(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	fuera := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	c := exec.Command("git", "init", "-q")
	c.Dir = root
	if b, err := c.CombinedOutput(); err != nil {
		t.Fatal(string(b))
	}
	reloj := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		que     string
		agentes []string
		dice    string
	}{
		{"dos Atenas", []string{agenteHerdr("atena", root), agenteHerdr("Atena-2", filepath.Join(root, "sub"))}, "hay 2 sesiones de Atena"},
		{"ninguna", []string{agenteHerdr("atena", fuera), agenteHerdr("constructor", root)}, "no hay ninguna sesión de Atena"},
		{"nombre repetido", []string{agenteHerdr("atena", root), agenteHerdr("atena", fuera)}, "se repite en Herdr"},
	} {
		dir := herdrFalso(t, c.agentes...)
		e := nuevoEnvioAtena()
		e.ahora = func() time.Time { return reloj }
		reloj = reloj.Add(time.Minute)
		r := httptest.NewRequest("POST", rutaEnvioAtena, strings.NewReader(`{"texto":"hola"}`))
		r.Host, r.Header["Origin"] = "127.0.0.1:1", []string{"http://127.0.0.1:1"}
		r.Header.Set("X-Studio-Token", e.token)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		e.servir(w, r, func() (string, error) { return root, nil })
		if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), c.dice) || enviados(t, dir) != "" {
			t.Errorf("%s: %d %s · enviado %q", c.que, w.Code, w.Body, enviados(t, dir))
		}
	}
	dir := herdrFalso(t, agenteHerdr("atena", root))
	e := nuevoEnvioAtena()
	e.ahora = func() time.Time { return reloj }
	envia := func() int {
		r := httptest.NewRequest("POST", rutaEnvioAtena, strings.NewReader(`{"texto":"hola"}`))
		r.Host, r.Header["Origin"] = "127.0.0.1:1", []string{"http://127.0.0.1:1"}
		r.Header.Set("X-Studio-Token", e.token)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		e.servir(w, r, func() (string, error) { return root, nil })
		return w.Code
	}
	if a, b := envia(), envia(); a != http.StatusOK || b != http.StatusTooManyRequests {
		t.Fatalf("dos seguidos: %d y %d", a, b)
	}
	reloj = reloj.Add(cadaEnvioAtena)
	if c := envia(); c != http.StatusOK || strings.Count(enviados(t, dir), "[Studio] hola") != 2 {
		t.Fatalf("pasados 3 s: %d, enviados %q", c, enviados(t, dir))
	}
}

// El Studio escucha solo en 127.0.0.1: el envío a Atena no se alcanza desde otra máquina.
func TestStudioEscuchaSoloEn127(t *testing.T) {
	ln, err := escucharStudio(0)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	if ip := ln.Addr().(*net.TCPAddr).IP; !ip.Equal(net.IPv4(127, 0, 0, 1)) {
		t.Fatalf("el Studio escucha en %s, no solo en 127.0.0.1", ip)
	}
}
