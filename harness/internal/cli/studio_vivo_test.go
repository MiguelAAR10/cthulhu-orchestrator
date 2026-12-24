package cli

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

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
	} {
		if w := pide(c.metodo, c.host, c.ruta); w.Code != c.want {
			t.Errorf("%+v: %d", c, w.Code)
		}
	}
	body := pide("GET", "localhost:13150", "/").Body.String()
	if !strings.Contains(body, "aaaaaaaaaaaa") || strings.Contains(body, "<script>") {
		t.Fatal(body)
	}
}
