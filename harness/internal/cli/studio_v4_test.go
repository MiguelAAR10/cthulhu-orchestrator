package cli

import (
	"path"
	"regexp"
	"strings"
	"testing"
)

// El Studio v4 solo pide archivos que van dentro del binario, y no puede escribir a Atena: el
// envío espera el sí de Miguel. Un archivo que falta deja la página a medias sin ningún error en Go.
func TestStudioV4PideSoloLoQueLlevaYNoEnvia(t *testing.T) {
	pedido := regexp.MustCompile(`(?:src|href)="([^"#?:]+)"|from '\./([^']+)'|url\(([^)"':]+)\)|fetch\(` + "`" + `([a-z]+)/`)
	vistos := 0
	for _, archivo := range []string{"index.html", "v4.css", "v4.js", "v4-mapa.js", "v4-util.js", "v4-mascotas.js"} {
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
	boton := regexp.MustCompile(`<button[^>]*disabled[^>]*>Pendiente de tu sí</button>`)
	if !boton.Match(raw) || strings.Contains(string(raw), "<form id=\"ask\" action") {
		t.Fatal("el envío a Atena debe quedar desactivado hasta el sí de Miguel")
	}
	for _, archivo := range []string{"v4.js", "v4-mapa.js", "v4-util.js", "v4-mascotas.js"} {
		js, _, _ := archivoEstudio(archivo)
		if regexp.MustCompile(`method:\s*['"](POST|PUT|PATCH|DELETE)`).Match(js) {
			t.Errorf("%s escribe en el servidor", archivo)
		}
	}
}
