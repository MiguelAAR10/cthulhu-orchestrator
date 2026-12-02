package config

import (
	"os"
	"path/filepath"
	"testing"
)

// idioma is the Owner's language, es or en: what the /cthulhu skill writes into a new ticket. es by
// default; the user or project file changes it (the project wins), read like owner: nothing else in
// the config needs to be valid, and a bad value is a clear error.
func TestIdioma(t *testing.T) {
	dir := t.TempDir()
	usuario, proyecto := filepath.Join(dir, "u.json"), filepath.Join(dir, "p.json")
	if i, err := IdiomaDe(usuario, proyecto); err != nil || i != "es" {
		t.Fatalf("default: %q %v", i, err)
	}
	os.WriteFile(usuario, []byte(`{"idioma":"en","modelos":{"nope":1}}`), 0o644)
	if i, err := IdiomaDe(usuario, proyecto); err != nil || i != "en" {
		t.Fatalf("user layer, rest invalid: %q %v", i, err)
	}
	os.WriteFile(proyecto, []byte(`{"idioma":"es"}`), 0o644)
	if i, err := IdiomaDe(usuario, proyecto); err != nil || i != "es" {
		t.Fatalf("project wins: %q %v", i, err)
	}
	for _, malo := range []string{`{"idioma":""}`, `{"idioma":"fr"}`, `{"idioma":"ES"}`, `{"idioma":5}`, `{not json`} {
		os.WriteFile(proyecto, []byte(malo), 0o644)
		if i, err := IdiomaDe(usuario, proyecto); err == nil {
			t.Errorf("%s: idioma %q, want an error", malo, i)
		}
	}
	t.Setenv("ORQ_NOMBRE", "orq2")
	os.WriteFile(proyecto, []byte(`{"idioma":"en"}`), 0o644)
	if c, err := CargarDe(proyecto); err != nil || c.Idioma != "en" {
		t.Fatalf("CargarDe: %q %v", c.Idioma, err)
	}
	os.WriteFile(proyecto, []byte(`{"idioma":"fr"}`), 0o644)
	if _, err := CargarDe(proyecto); err == nil {
		t.Fatal("CargarDe accepted idioma fr")
	}
	if d := Defecto(); d.Idioma != "es" {
		t.Fatalf("Defecto().Idioma = %q", d.Idioma)
	}
}
