package config

import (
	"os"
	"path/filepath"
	"testing"
)

// The Owner is who may approve a ticket: Miguel by default, owner in the user or project file changes
// it (the project wins), and reading it needs nothing else in the config to be valid.
func TestOwner(t *testing.T) {
	dir := t.TempDir()
	usuario, proyecto := filepath.Join(dir, "u.json"), filepath.Join(dir, "p.json")
	if o, err := OwnerDe(usuario, proyecto); err != nil || o != "Miguel" {
		t.Fatalf("default: %q %v", o, err)
	}
	os.WriteFile(usuario, []byte(`{"owner":"Ana","modelos":{"nope":1}}`), 0o644)
	if o, err := OwnerDe(usuario, proyecto); err != nil || o != "Ana" {
		t.Fatalf("user layer, rest invalid: %q %v", o, err)
	}
	os.WriteFile(proyecto, []byte(`{"owner":"Luz"}`), 0o644)
	if o, err := OwnerDe(usuario, proyecto); err != nil || o != "Luz" {
		t.Fatalf("project wins: %q %v", o, err)
	}
	for _, malo := range []string{`{"owner":"  "}`, `{"owner":5}`, `{not json`} {
		os.WriteFile(proyecto, []byte(malo), 0o644)
		if o, err := OwnerDe(usuario, proyecto); err == nil {
			t.Errorf("%s: owner %q, want an error", malo, o)
		}
	}
	// The full config accepts the field under orq2 and keeps it.
	t.Setenv("ORQ_NOMBRE", "orq2")
	os.WriteFile(proyecto, []byte(`{"owner":"Luz"}`), 0o644)
	c, err := CargarDe(proyecto)
	if err != nil || c.Owner != "Luz" {
		t.Fatalf("CargarDe: %q %v", c.Owner, err)
	}
	if d := Defecto(); d.Owner != "Miguel" {
		t.Fatalf("Defecto().Owner = %q", d.Owner)
	}
}
