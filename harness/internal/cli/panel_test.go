package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"orq/internal/panel"
)

// proyectoPanel copies the panel fixture into a temp project and points ORQ_ROOT at it.
func proyectoPanel(t *testing.T) string {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("CTHULHU_ESTADO", t.TempDir())
	root := filepath.Join(t.TempDir(), "real-estate")
	_, aqui, _, _ := runtime.Caller(0) // TestMain chdirs to a temp dir
	src := filepath.Join(filepath.Dir(aqui), "..", "panel", "testdata", "orq")
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		r, _ := filepath.Rel(src, p)
		dst := filepath.Join(root, ".orq", r)
		if d.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		if strings.HasPrefix(d.Name(), ".env") {
			return nil
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, raw, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("ORQ_ROOT", root)
	return root
}

func arbol(t *testing.T, dir string) string {
	t.Helper()
	h := sha256.New()
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		st, _ := d.Info()
		fmt.Fprintf(h, "%s|%v|%d|%d\n", p, st.Mode(), st.Size(), st.ModTime().UnixNano())
		if d.Type().IsRegular() {
			fh, _ := os.Open(p)
			io.Copy(h, fh)
			fh.Close()
		}
		return nil
	})
	return hex.EncodeToString(h.Sum(nil))
}

func TestPanelNoEscribeOrq(t *testing.T) {
	t.Setenv("ORQ_NOMBRE", "orq2")
	root := proyectoPanel(t)
	antes := arbol(t, root)
	salida := filepath.Join(t.TempDir(), "panel.html")
	for _, args := range [][]string{{"panel"}, {"panel", "--json"}, {"panel", "--html", salida}, {"panel", "--html", salida, "--json"}} {
		if _, errs, code := run(t, args...); code != 0 {
			t.Fatalf("%v: %d %s", args, code, errs)
		}
	}
	if arbol(t, root) != antes {
		t.Fatal("orq2 panel changed something under the project")
	}
	if raw, err := os.ReadFile(salida); err != nil || !strings.Contains(string(raw), "<aside ") {
		t.Fatalf("html not written: %v", err)
	}
}

func TestPanelJSONEsElContrato(t *testing.T) {
	t.Setenv("ORQ_NOMBRE", "orq2")
	proyectoPanel(t)
	out, errs, code := run(t, "panel", "--json")
	if code != 0 {
		t.Fatalf("%d %s", code, errs)
	}
	var v struct {
		SchemaVersion int `json:"schemaVersion"`
		Product       struct {
			Purpose struct {
				Value  *string `json:"value"`
				Source string  `json:"source"`
			} `json:"purpose"`
		} `json:"product"`
		Workstreams json.RawMessage `json:"workstreams"`
	}
	if err := json.Unmarshal([]byte(out), &v); err != nil {
		t.Fatal(err)
	}
	if v.SchemaVersion != 1 || len(v.Workstreams) == 0 {
		t.Fatalf("missing v1 schema version or workstreams: %+v", v)
	}
	if v.Product.Purpose.Value != nil || v.Product.Purpose.Source != ".orq/PROYECTO.md#Qué es" ||
		!strings.Contains(out, `"value": null`) {
		t.Fatalf("missing purpose must be null with provenance: %+v", v.Product.Purpose)
	}
	// Story text keeps its own words: the orq→orq2 text rewriter does not touch the data.
	if strings.Contains(out, "panel escrito") {
		t.Fatal("--json mixed a status line into the JSON")
	}
}

// Every command the board offers is a real orq2 command: its words are in the usage text.
func TestPanelComandosEstanEnElUso(t *testing.T) {
	t.Setenv("ORQ_NOMBRE", "orq2")
	root := proyectoPanel(t)
	f, _ := panel.Leer(filepath.Join(root, ".orq"))
	v := panel.Construir(f, time.Now())
	vistos := 0
	for _, c := range v.Proyectos[0].Columnas {
		for _, k := range c.Tarjetas {
			for _, cmd := range k.Comandos {
				vistos++
				campos := strings.Fields(cmd)
				if campos[0] != "orq2" {
					t.Errorf("%q does not call orq2", cmd)
				}
				sub := "orq " + strings.Join(campos[1:3], " ")
				if !strings.Contains(usage, sub) {
					t.Errorf("%q: %q is not in the usage text", cmd, sub)
				}
				for _, f := range campos[3:] {
					if strings.HasPrefix(f, "--") && !strings.Contains(usage, f) {
						t.Errorf("%q: flag %s is not in the usage text", cmd, f)
					}
				}
			}
		}
	}
	if vistos < 4 {
		t.Fatalf("only %d commands", vistos)
	}
}

// Under orq 1.0.0 `panel` is an unknown command: same output and exit code as any other.
func TestPanelNoExisteEnOrq(t *testing.T) {
	t.Setenv("ORQ_NOMBRE", "orq")
	proyectoPanel(t)
	o1, e1, c1 := run(t, "panel", "--json")
	o2, e2, c2 := run(t, "no-existe")
	if o1 != o2 || e1 != e2 || c1 != c2 || c1 != 1 || o1 != "" {
		t.Fatalf("orq panel differs from an unknown command: %d %q", c1, e1)
	}
	if e1 != usage || strings.Contains(usage, "orq panel") {
		t.Fatal("orq 1.0.0 usage text changed")
	}
}

func TestPanelEnUsoDeOrq2(t *testing.T) {
	t.Setenv("ORQ_NOMBRE", "orq2")
	_, errs, _ := run(t)
	if !strings.Contains(errs, "orq2 panel [--html RUTA] [--json]") {
		t.Fatal("orq2 usage lacks panel")
	}
}

func TestPanelSinOrq(t *testing.T) {
	t.Setenv("ORQ_NOMBRE", "orq2")
	root := t.TempDir()
	t.Setenv("ORQ_ROOT", root)
	if _, errs, code := run(t, "panel"); code != 1 || !strings.Contains(errs, "no tiene .orq/") {
		t.Fatalf("%d %s", code, errs)
	}
	out, errs, code := run(t, "panel", "--json")
	var view panel.ViewV1
	if code != 0 || json.Unmarshal([]byte(out), &view) != nil || view.SchemaVersion != 1 ||
		view.Decisions.Value != nil || view.Decisions.Source != ".orq/slices/*.json" {
		t.Fatalf("missing .orq: %d %s %s", code, errs, out)
	}
	if _, err := os.Stat(filepath.Join(root, ".orq")); !os.IsNotExist(err) {
		t.Fatal("panel created .orq")
	}
}
