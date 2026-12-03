package panel

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// huellaArbol hashes every name, mode, size, mtime and content under dir.
func huellaArbol(t *testing.T, dir string) string {
	t.Helper()
	h := sha256.New()
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		st, err := d.Info()
		if err != nil {
			return err
		}
		fmt.Fprintf(h, "%s|%v|%d|%d\n", p, st.Mode(), st.Size(), st.ModTime().UnixNano())
		if d.Type().IsRegular() {
			fh, err := os.Open(p)
			if err != nil {
				return err
			}
			defer fh.Close()
			io.Copy(h, fh)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// CopiaFixture copies testdata/orq into a temp project so a test can watch it for writes.
func CopiaFixture(t *testing.T) string {
	t.Helper()
	raiz := filepath.Join(t.TempDir(), "proyecto")
	src := filepath.Join("testdata", "orq")
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		r, _ := filepath.Rel(src, p)
		dst := filepath.Join(raiz, ".orq", r)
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
	// A v0.4 slice.json is what slice.Repo would migrate (write): Leer must leave it alone.
	os.WriteFile(filepath.Join(raiz, ".orq", "slice.json"), []byte(`{"nn":"99","fase":"IMPLEMENTANDO"}`), 0o644)
	return filepath.Join(raiz, ".orq")
}

func TestLeerNoEscribe(t *testing.T) {
	orq := CopiaFixture(t)
	antes := huellaArbol(t, filepath.Dir(orq))
	f, avisos := Leer(orq)
	Construir(f, time.Now())
	if despues := huellaArbol(t, filepath.Dir(orq)); despues != antes {
		t.Fatal("Leer changed something under the project")
	}
	if len(f.Slices) != 6 {
		t.Fatalf("%d slices", len(f.Slices))
	}
	if len(avisos) != 1 || !strings.Contains(avisos[0], "diario.jsonl: 1") {
		t.Fatalf("avisos %v", avisos)
	}
}

func TestLeerNuncaLeeEnvNiConfig(t *testing.T) {
	f, _ := Leer(filepath.Join("testdata", "orq"))
	raw, _ := json.Marshal(Construir(f, time.Now()))
	for _, s := range []string{"never-read", "never shown", "SECRET"} {
		if strings.Contains(string(raw), s) {
			t.Fatalf("the view carries %q", s)
		}
	}
}

func TestArchivoRotoEsAviso(t *testing.T) {
	orq := CopiaFixture(t)
	os.WriteFile(filepath.Join(orq, "slices", "02.json"), []byte("{not json"), 0o644)
	big := make([]byte, MaxArchivo+10)
	os.WriteFile(filepath.Join(orq, "planes", "03.json"), big, 0o644)
	f, avisos := Leer(orq)
	if len(f.Slices) != 5 {
		t.Fatalf("%d slices", len(f.Slices))
	}
	todo := strings.Join(avisos, "\n")
	if !strings.Contains(todo, "slices/02.json") || !strings.Contains(todo, "planes/03.json: pasa de") {
		t.Fatalf("avisos %v", avisos)
	}
}

func TestEscala(t *testing.T) {
	if testing.Short() {
		t.Skip("50 MB")
	}
	orq := filepath.Join(t.TempDir(), "p", ".orq")
	os.MkdirAll(filepath.Join(orq, "slices"), 0o755)
	fh, err := os.Create(filepath.Join(orq, "diario.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	linea := []byte(`{"ts":"2026-11-19T10:00:00Z","tipo":"fase","slice":"01","detalle":"` + strings.Repeat("x", 400) + `"}` + "\n")
	for n := 0; n < 50<<20; n += len(linea) {
		fh.Write(linea)
	}
	fh.Close()
	for i := 0; i < 500; i++ {
		raw := fmt.Sprintf(`{"nn":"%03d","fase":"IMPLEMENTANDO","titulo":"t%d","abierto":"2026-11-19T10:00:00Z"}`, i, i)
		os.WriteFile(filepath.Join(orq, "slices", fmt.Sprintf("%03d.json", i)), []byte(raw), 0o644)
	}
	inicio := time.Now()
	f, _ := Leer(orq)
	v := Construir(f, time.Now())
	if d := time.Since(inicio); d > time.Second {
		t.Fatalf("took %v", d)
	}
	if len(f.Eventos) != MaxEventosLeer {
		t.Fatalf("%d events kept", len(f.Eventos))
	}
	n := 0
	for _, c := range v.Proyectos[0].Columnas {
		n += len(c.Tarjetas)
	}
	if n != 500 {
		t.Fatalf("%d cards", n)
	}
}
