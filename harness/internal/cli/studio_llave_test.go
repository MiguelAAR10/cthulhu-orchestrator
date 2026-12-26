package cli

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"orq/internal/app"
)

// La llave del envío a Atena nunca sale en una respuesta del servidor: ni en la página ni en /api/*.
// Un proceso local (la caja del constructor comparte el loopback) que lee el Studio no puede enviar.
func TestStudioNoEntregaLaLlaveEnNingunaRespuesta(t *testing.T) {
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
	herdrFalso(t, agenteHerdr("atena", root))
	s, err := app.AbrirEncargosDe("")
	if err != nil {
		t.Fatal(err)
	}
	const host = "127.0.0.1:13150"
	e := nuevoEnvioAtena()
	h := studioHandlerCon(s, "demo", host, e)
	rutas := []string{"/estudio/", "/estudio/index.html", "/estudio/v4.js", "/estudio/v4-atena.js", "/", "/sala"}
	for n := range datosStudio {
		rutas = append(rutas, "/api/"+n, "/api/"+n+"?p="+aqui)
	}
	for _, ruta := range rutas {
		r := httptest.NewRequest("GET", ruta, nil)
		r.Host = host
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if strings.Contains(w.Body.String(), e.token) || strings.Contains(strings.Join(w.Header().Values("Location"), " "), e.token) {
			t.Errorf("%s entrega la llave", ruta)
		}
	}
	if len(rutas) < 12 {
		t.Fatalf("solo %d rutas: faltan los datos", len(rutas))
	}
}

// «studio enlace» imprime el enlace con llave que guardó el arranque, desde un archivo 0600 del
// estado del usuario. Si el archivo no es privado, no lo enseña.
func TestStudioEnlaceLeeLaLlaveDeUnArchivoPrivado(t *testing.T) {
	estado := t.TempDir()
	t.Setenv("ORQ_STATE", estado)
	e := nuevoEnvioAtena()
	if err := guardarEnlaceStudio("127.0.0.1:13199", e.enlace("127.0.0.1:13199")); err != nil {
		t.Fatal(err)
	}
	ruta := archivoEnlaceStudio("13199")
	if info, err := os.Stat(ruta); err != nil || info.Mode().Perm() != 0o600 || !strings.HasPrefix(ruta, estado) {
		t.Fatalf("archivo del enlace: %v %v", info, err)
	}
	var out, errs bytes.Buffer
	if rc := runStudioEnlace([]string{"--puerto", "13199"}, &out, &errs); rc != 0 || strings.TrimSpace(out.String()) != "http://127.0.0.1:13199/estudio/#llave="+e.token {
		t.Fatalf("rc %d · %q · %s", rc, out.String(), errs.String())
	}
	if err := os.Chmod(ruta, 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if rc := runStudioEnlace([]string{"--puerto", "13199"}, &out, &errs); rc == 0 || strings.Contains(out.String(), e.token) {
		t.Fatalf("con el archivo legible por otros enseñó la llave: %q", out.String())
	}
	if rc := runStudioEnlace([]string{"--puerto", "13198"}, &out, &errs); rc == 0 {
		t.Fatal("sin Studio en ese puerto no debe dar enlace")
	}
}

// Una Atena de un repositorio anidado dentro del proyecto no es la del proyecto. Los caracteres
// invisibles de formato no pasan. Si Herdr falla después de empezar, se dice «no sé si llegó» y
// queda en el diario como desconocido.
func TestStudioAtenaNoAnidadaSinInvisiblesYSinSaberSiLlego(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	anidado := filepath.Join(root, "otro-repo")
	for _, d := range []string{root, anidado} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
		c := exec.Command("git", "init", "-q")
		c.Dir = d
		if b, err := c.CombinedOutput(); err != nil {
			t.Fatal(string(b))
		}
	}
	reloj := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	envia := func(texto string) *httptest.ResponseRecorder {
		e := nuevoEnvioAtena()
		e.ahora = func() time.Time { return reloj }
		reloj = reloj.Add(time.Minute)
		r := httptest.NewRequest("POST", rutaEnvioAtena, strings.NewReader(texto))
		r.Host, r.Header["Origin"] = "127.0.0.1:1", []string{"http://127.0.0.1:1"}
		r.Header.Set("X-Studio-Token", e.token)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		e.servir(w, r, func() (string, error) { return root, nil })
		return w
	}
	dir := herdrFalso(t, agenteHerdr("atena-otro", anidado))
	if w := envia(`{"texto":"hola"}`); w.Code != http.StatusConflict || enviados(t, dir) != "" {
		t.Fatalf("Atena de un repo anidado: %d %s · enviado %q", w.Code, w.Body, enviados(t, dir))
	}
	dir = herdrFalso(t, agenteHerdr("atena", root))
	for _, invisible := range []string{`\u202e`, `\u200b`, `\ufeff`, `\u2066`, `\udb40\udc41`} {
		if w := envia(`{"texto":"hola ` + invisible + `x"}`); w.Code != http.StatusBadRequest {
			t.Errorf("con %s: %d %s", invisible, w.Code, w.Body)
		}
	}
	if w := envia(`{"texto":"familia 👨\u200d👩"}`); w.Code != http.StatusOK {
		t.Errorf("U+200D de un emoji compuesto debe pasar: %d %s", w.Code, w.Body)
	}
	if got := enviados(t, dir); got != "atena\n[Studio] familia 👨\u200d👩\n" {
		t.Fatalf("a herdr llegó %q", got)
	}
	// Un herdr que escribe y luego falla.
	guion := "#!/bin/sh\ncase \"$1 $2\" in\n" +
		"\"agent list\") cat \"" + dir + "/agentes.json\" ;;\n" +
		"\"agent prompt\") printf '%s\\n%s\\n' \"$3\" \"$4\" >> \"" + dir + "/prompts.log\"; exit 1 ;;\n" +
		"*) exit 2 ;;\nesac\n"
	if err := os.WriteFile(filepath.Join(dir, "herdr"), []byte(guion), 0o700); err != nil {
		t.Fatal(err)
	}
	w := envia(`{"texto":"otra"}`)
	if w.Code != http.StatusAccepted || !strings.Contains(w.Body.String(), "no sé si llegó") || !strings.Contains(w.Body.String(), `"desconocido":true`) {
		t.Fatalf("herdr falló tras escribir: %d %s", w.Code, w.Body)
	}
	diario, err := os.ReadFile(filepath.Join(root, ".orq", "diario.jsonl"))
	if err != nil || !strings.Contains(string(diario), `"resultado":"desconocido"`) {
		t.Fatalf("el diario no anota el envío desconocido: %v %s", err, diario)
	}
}
