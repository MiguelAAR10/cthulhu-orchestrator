package cli

import (
	"path"
	"regexp"
	"strings"
	"testing"
)

// El Studio v4 solo pide archivos que van dentro del binario, y su única escritura es el envío a
// Atena, desde v4-atena.js y con el token de la página. Un archivo que falta deja la página a medias
// sin ningún error en Go.
func TestStudioV4PideSoloLoQueLlevaYSoloEscribeAAtena(t *testing.T) {
	pedido := regexp.MustCompile(`(?:src|href)="([^"#?:]+)"|from '\./([^']+)'|url\(([^)"':]+)\)|fetch\(` + "`" + `([a-z]+)/`)
	vistos := 0
	for _, archivo := range []string{"index.html", "v4.css", "v4.js", "v4-mapa.js", "v4-util.js", "v4-mascotas.js", "v4-atena.js"} {
		raw, _, ok := archivoEstudio(archivo)
		if !ok {
			t.Fatalf("falta %s", archivo)
		}
		for _, m := range pedido.FindAllStringSubmatch(string(raw), -1) {
			ruta := strings.Join(m[1:], "")
			if ruta == "" {
				continue
			}
			vistos++
			if m[4] != "" { // una carpeta: basta con que exista una hoja
				ruta = path.Join(ruta, "claude.json")
			}
			if _, _, ok := archivoEstudio(ruta); !ok {
				t.Errorf("%s pide %s, que no está dentro del binario", archivo, ruta)
			}
		}
	}
	if vistos < 8 {
		t.Fatalf("solo vi %d recursos: el patrón ya no los encuentra", vistos)
	}
	raw, _, _ := archivoEstudio("index.html")
	boton := regexp.MustCompile(`<button id="send"[^>]*>Enviar</button>`)
	if !boton.Match(raw) || strings.Contains(string(raw), "Pendiente de tu sí") || strings.Contains(string(raw), "<form id=\"ask\" action") || strings.Contains(string(raw), "studio-token") {
		t.Fatal("la barra de Atena debe decir «Enviar», enviar por JS y la página no lleva token")
	}
	atena, _, _ := archivoEstudio("v4-atena.js")
	if !strings.Contains(string(atena), "'/api/atena/enviar?p='") || !strings.Contains(string(atena), "'X-Studio-Token': token") || strings.Count(string(atena), "method: 'POST'") != 1 {
		t.Error("v4-atena.js debe enviar un solo POST, a /api/atena/enviar y con el token")
	}
	for _, debe := range []string{"llave=", "sessionStorage", "history.replaceState", "cthulhu studio enlace"} {
		if !strings.Contains(string(atena), debe) {
			t.Errorf("v4-atena.js debe leer la llave del enlace y quitarla de la barra: falta %q", debe)
		}
	}
	for _, archivo := range []string{"v4.js", "v4-mapa.js", "v4-util.js", "v4-mascotas.js", "v4-kanban.js", "v4-ficha.js", "v4-c4.js", "v4-evolucion.js", "v4-startup.js"} {
		js, _, _ := archivoEstudio(archivo)
		if regexp.MustCompile(`method:\s*['"](POST|PUT|PATCH|DELETE)`).Match(js) {
			t.Errorf("%s escribe en el servidor", archivo)
		}
	}
}
