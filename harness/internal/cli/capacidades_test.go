package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"orq/internal/ticket"
)

// skills/cthulhu/capabilities.json is well formed. Only a malformed file fails here: a changed
// digest of an external skill is a warning of `orq ticket check --capabilities`, never a failure.
func TestCapacidadesJSONBienFormado(t *testing.T) {
	cs, err := ticket.LeerCapacidades([]byte(leerFuente(t, "../../../skills/cthulhu/capabilities.json")))
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) == 0 {
		t.Fatal("capabilities.json lists no external skill")
	}
}

func TestLeerCapacidadesRechazaMalformado(t *testing.T) {
	bien := `{"skills":[{"name":"x","path":"~/s/x","origin":"o","sha256":"` + strings.Repeat("a", 64) + `","recorded":"2026-11-24"}]}`
	if _, err := ticket.LeerCapacidades([]byte(bien)); err != nil {
		t.Fatalf("well formed: %v", err)
	}
	for nombre, js := range map[string]string{
		"not json":      `{"skills":[`,
		"unknown field": strings.Replace(bien, `"name"`, `"color":"r","name"`, 1),
		"no name":       strings.Replace(bien, `"name":"x"`, `"name":""`, 1),
		"no path":       strings.Replace(bien, `"path":"~/s/x"`, `"path":""`, 1),
		"bad digest":    strings.Replace(bien, strings.Repeat("a", 64), "abc", 1),
		"bad date":      strings.Replace(bien, "2026-11-24", "ayer", 1),
	} {
		if _, err := ticket.LeerCapacidades([]byte(js)); err == nil {
			t.Errorf("%s: accepted", nombre)
		}
	}
}

// Drift is a warning with exit 0; a malformed or unreadable file exits 2.
func TestTicketCheckCapacidadesDeriva(t *testing.T) {
	dir := t.TempDir()
	skill := filepath.Join(dir, "ext")
	os.MkdirAll(skill, 0o755)
	os.WriteFile(filepath.Join(skill, "SKILL.md"), []byte("v1\n"), 0o644)
	sum := sha256.Sum256([]byte("v1\n"))
	js := filepath.Join(dir, "capabilities.json")
	os.WriteFile(js, []byte(`{"skills":[{"name":"ext","path":"`+skill+`","origin":"someone/skills","sha256":"`+hex.EncodeToString(sum[:])+`","recorded":"2026-11-24"},
		{"name":"gone","path":"`+filepath.Join(dir, "gone")+`","origin":"x","sha256":"`+strings.Repeat("b", 64)+`","recorded":"2026-11-24"}]}`), 0o644)
	out, errs, code := run(t, "ticket", "check", "--capacidades", js)
	if code != 0 || !strings.Contains(out, "ok") || !strings.Contains(out+errs, "warning") || !strings.Contains(out+errs, "gone") {
		t.Fatalf("exit %d\n%s%s", code, out, errs)
	}
	os.WriteFile(filepath.Join(skill, "SKILL.md"), []byte("v2\n"), 0o644)
	out, errs, code = run(t, "ticket", "check", "--capacidades", js)
	if code != 0 || !strings.Contains(out+errs, "warning: ext") {
		t.Fatalf("drift: exit %d\n%s%s", code, out, errs)
	}
	os.WriteFile(js, []byte(`{"skills":`), 0o644)
	if _, _, code := run(t, "ticket", "check", "--capacidades", js); code != 2 {
		t.Fatalf("malformed: exit %d", code)
	}
	if _, _, code := run(t, "ticket", "check", "--capacidades", filepath.Join(dir, "nope.json")); code != 2 {
		t.Fatalf("missing: exit %d", code)
	}
}

// Models are a policy, not an assignment: orq modelos says its proposal is a suggestion.
func TestModelosEsSugerencia(t *testing.T) {
	t.Setenv("ORQ_ROOT", t.TempDir())
	out, _, code := run(t, "modelos")
	if code != 0 || !strings.Contains(out, "suggestion; configurable") {
		t.Fatalf("exit %d\n%s", code, out)
	}
}
