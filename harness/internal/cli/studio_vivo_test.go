package cli

import (
	"html"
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

func TestStudioVivoSoloLocalYSoloLectura(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	t.Setenv("ORQ_NOMBRE", "orq2")
	t.Setenv("ORQ_ROOT", "")
	t.Setenv("ORQ_ROL", "")
	t.Setenv("ORQ_STATE", t.TempDir())
	if b, err := exec.Command("git", "init", "-q").CombinedOutput(); err != nil {
		t.Fatal(string(b))
	}
	// Uno dañado, con un motivo que intenta ser HTML, no tumba la página.
	malo := filepath.Join(root, ".orq", "encargos", "aaaaaaaaaaaa")
	if err := os.MkdirAll(malo, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(malo, "propuesta.json"), []byte(`{"titulo":"<script>x</script>"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := app.AbrirEncargosDe("")
	if err != nil {
		t.Fatal(err)
	}
	h := studioHandler(s, "demo", "127.0.0.1:13150")
	pide := func(metodo, host, ruta string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(metodo, ruta, nil)
		r.Host = host
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	for _, c := range []struct {
		metodo, host, ruta string
		want               int
	}{
		{"GET", "127.0.0.1:13150", "/", http.StatusOK},
		{"GET", "localhost:13150", "/", http.StatusOK},
		{"GET", "atacante.example:13150", "/", http.StatusForbidden},
		{"POST", "127.0.0.1:13150", "/", http.StatusMethodNotAllowed},
		{"GET", "127.0.0.1:13150", "/.orq/diario.jsonl", http.StatusNotFound},
		{"GET", "127.0.0.1:13150", "/conocimiento", http.StatusOK},
		{"GET", "127.0.0.1:13150", "/web/estudio.js", http.StatusOK},
		{"GET", "127.0.0.1:13150", "/web/../studio.go", http.StatusNotFound},
		{"GET", "atacante.example:13150", "/web/estudio.js", http.StatusForbidden},
		{"GET", "127.0.0.1:13150", "/mision/aaaaaaaaaaaa", http.StatusOK},
		{"GET", "atacante.example:13150", "/mision/aaaaaaaaaaaa", http.StatusForbidden},
		{"GET", "127.0.0.1:13150", "/mision/../../diario", http.StatusNotFound},
		{"GET", "127.0.0.1:13150", "/mision/ffffffffffff", http.StatusNotFound},
	} {
		if w := pide(c.metodo, c.host, c.ruta); w.Code != c.want {
			t.Errorf("%+v: %d", c, w.Code)
		}
	}
	for _, ruta := range []string{"/", "/mision/aaaaaaaaaaaa"} {
		w := pide("GET", "localhost:13150", ruta)
		body := w.Body.String()
		if !strings.Contains(body, "aaaaaaaaaaaa") || strings.Contains(body, "<script>") || !strings.Contains(body, "&lt;script&gt;") {
			t.Fatal(ruta, body)
		}
		if csp := w.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "script-src 'self';") || strings.Contains(csp, "unsafe") {
			t.Fatal(csp)
		}
	}
}

// Ningún recurso puede venir de fuera, ni una orden mostrada perder un carácter.
func TestStudioNoPideNadaFuera(t *testing.T) {
	archivos, err := studioWeb.ReadDir("studio_web")
	if err != nil {
		t.Fatal(err)
	}
	fuera := regexp.MustCompile(`(?i)(https?:)?//[a-z0-9.-]+\.[a-z]{2,}`)
	for _, a := range archivos {
		if strings.HasSuffix(a.Name(), ".css") || strings.HasSuffix(a.Name(), ".js") {
			raw, _ := studioWeb.ReadFile("studio_web/" + a.Name())
			if hit := fuera.Find(raw); hit != nil {
				t.Errorf("%s pide %s", a.Name(), hit)
			}
		}
	}
	if hit := fuera.FindString(misionesPage + barraPage + hoyPage + ayudaPage); hit != "" {
		t.Error(hit)
	}
	var out strings.Builder
	orden := app.OrdenStudio{Donde: "Terminal", Texto: `x "y" <z> & 'w'`, Para: "Prueba"}
	if err := pantallaTemplate.ExecuteTemplate(&out, "orden", orden); err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`data-copia="([^"]*)"`).FindStringSubmatch(out.String())
	if m == nil || html.UnescapeString(m[1]) != orden.Texto {
		t.Fatal(out.String())
	}
}

// Una propuesta o una nota vencida nunca aparece como decisión vigente.
func TestStudioSeparaLoVigenteDeLoPropuesto(t *testing.T) {
	brain := entornoBrain(t)
	ayer, hoy := "2098-12-31", "2099-01-01"
	repoConBrain(t, "demo")
	for _, c := range [][2]string{{notaValida, "anotar"}, {"sí\n", "adoptar acuse"}, {strings.NewReplacer(`"nota":"acuse"`, `"nota":"otra"`, `"titulo":"Aviso`, `"titulo":"<b>Aviso`).Replace(notaValida), "anotar"}} {
		if out, code := brain(c[0], strings.Fields(c[1])...); code != 0 {
			t.Fatal(out)
		}
	}
	v := leerSaber(ayer)
	if len(v.Vigentes) != 1 || v.Vigentes[0].Nota != "acuse" || len(v.Propuestas) != 1 || !strings.Contains(v.Propuestas[0].Orden.Texto, "brain adoptar otra") || v.FalloBrain+v.FalloMapa != "" {
		t.Fatalf("%+v", v)
	}
	var out strings.Builder
	if err := pantallaTemplate.ExecuteTemplate(&out, "conocimiento", v); err != nil || strings.Contains(out.String(), "<b>") {
		t.Fatal(err, out.String())
	}
	if v = leerSaber(hoy); len(v.Vigentes) != 0 || len(v.Propuestas) != 0 || len(v.Pasadas) != 2 || !strings.HasPrefix(v.Pasadas[0].Porque, "Venció") {
		t.Fatalf("%+v", v)
	}
}

// Lo que frena el trabajo va antes que lo ya entregado, y una espera sin anotar no es un cero.
func TestStudioOrdenaPorUrgenciaYNoInventaLaEspera(t *testing.T) {
	var p paginaStudio
	p.repartir([]app.MisionStudio{
		{ID: "entregada", TuTurno: true, Terminada: true}, {ID: "propuesta", TuTurno: true}, {ID: "detenida", TuTurno: true, DetalleStudio: app.DetalleStudio{Detenida: true}}, {ID: "viva"}, {ID: "cerrada", Terminada: true},
	})
	if len(p.Esperan) != 3 || p.Esperan[0].ID != "detenida" || p.Esperan[1].ID != "propuesta" || len(p.Vivas) != 1 || len(p.Cerradas) != 1 || !strings.HasPrefix(p.Titular, "3 cosas") {
		t.Fatalf("%+v", p)
	}
	m := app.MisionStudio{DetalleStudio: app.DetalleStudio{EsperaIncompleta: true}}
	if turno(m) != app.Desconocido {
		t.Fatal(turno(m))
	}
	if m.Espera = time.Minute; turno(m) != "al menos 1 min 0 s" {
		t.Fatal(turno(m))
	}
}
