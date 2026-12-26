package cli

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"orq/internal/app"
	"orq/internal/mapa"
	"orq/internal/proyectos"
)

// /api/brain e /api/impacto leen el proyecto elegido con ?p=, no la carpeta actual del proceso:
// el índice sale de la raíz del proyecto elegido aunque el Studio esté en otra carpeta.
func TestStudioBrainEImpactoLeenElProyectoElegido(t *testing.T) {
	repo := func(nombre string) string {
		dir, err := filepath.EvalSymlinks(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("package a\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		for _, args := range [][]string{{"init", "-q"}, {"add", "a.go"}, {"-c", "user.name=x", "-c", "user.email=x@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", nombre}} {
			c := exec.Command("git", args...)
			c.Dir = dir
			if b, err := c.CombinedOutput(); err != nil {
				t.Fatal(string(b))
			}
		}
		return dir
	}
	t.Setenv("ORQ_ROL", "")
	t.Setenv("ORQ_STATE", t.TempDir())
	arranque, elegido := repo("arranque"), repo("elegido")
	t.Setenv("ORQ_ROOT", "")

	// Solo el elegido tiene mapa: un componente «cobro» que sirve a la capacidad «pagar».
	raw := `{"producto":{"nombre":"P","que":"q","citas":["a.go:1"]},"componentes":[{"id":"cobro","nombre":"Cobro","proposito":"p","rutas":["a.go"]}],"funciones":[{"id":"pagar","nombre":"Pagar","proposito":"p","componentes":["cobro"]}]}`
	if err := os.WriteFile(filepath.Join(elegido, "mapa.json"), []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	v, err := mapa.Proponer(t.Context(), elegido, filepath.Join(elegido, "mapa.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = mapa.Adoptar(elegido, v.Huella); err != nil {
		t.Fatal(err)
	}
	p, err := proyectos.Alta(elegido, "Elegido", "el que se mira")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(elegido)
	eleg, err := app.AbrirEncargosDe("")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(arranque)
	s, err := app.AbrirEncargosDe("")
	if err != nil {
		t.Fatal(err)
	}
	// Directo: con la carpeta actual en el de arranque, el índice es el del elegido.
	ix, err := indiceStudio(consultaStudio{Ctx: t.Context(), Encargos: eleg})
	if err != nil {
		t.Fatal(err)
	}
	if im := ix.Impacto("cobro"); !im.Encontrado || len(im.Capacidades) != 1 || im.Capacidades[0].ID != "pagar" {
		t.Fatalf("el índice no sale del proyecto elegido sino de la carpeta actual: %+v", im)
	}
	h := studioHandler(s, "arranque", "127.0.0.1:13150")
	pide := func(ruta string) string {
		r := httptest.NewRequest("GET", ruta, nil)
		r.Host = "127.0.0.1:13150"
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Body.String()
	}
	if b := pide("/api/impacto?nodo=cobro&p=" + p.ID); !strings.Contains(b, `"encontrado":true`) || !strings.Contains(b, `"pagar"`) {
		t.Fatalf("el impacto no sale del proyecto elegido: %s", b)
	}
	if b := pide("/api/brain?p=" + p.ID); !strings.Contains(b, `"proyecto":"`+p.ID+`"`) || strings.Contains(b, `"fallo"`) || !strings.Contains(b, `"sin_brain":true`) {
		t.Fatalf("el Brain no sale del proyecto elegido: %s", b)
	}
	if b := pide("/api/impacto?nodo=cobro&p=aqui"); strings.Contains(b, `"encontrado":true`) {
		t.Fatalf("el proyecto de arranque no tiene mapa, pero el impacto lo encuentra: %s", b)
	}
}

// Si hay misiones cuya aceptación no se pudo leer, /api/medicion lo dice: la UI no pinta un 0 seguro.
func TestStudioMedicionDiceCuantasNoSePudieronLeer(t *testing.T) {
	raw, err := json.Marshal(medicionDe(app.ResumenMedicion{Aceptadas: 0, SinSaber: 2}))
	if err != nil || !strings.Contains(string(raw), `"sin_saber":2`) {
		t.Fatalf("%v %s", err, raw)
	}
}
