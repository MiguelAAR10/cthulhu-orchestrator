package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHookSoloDesdeUnaSesionInteractiva(t *testing.T) {
	for _, c := range []struct {
		argv    []string
		entrada string
		vale    bool
	}{
		{[]string{"claude", "--model", "opus"}, "/dev/pts/3", true},
		{[]string{"/x/claude", "--permission-mode", "auto"}, "/dev/tty1", true},
		{[]string{"claude", "-p", "sí"}, "/dev/pts/3", false},
		{[]string{"claude", "--print"}, "/dev/pts/3", false},
		{[]string{"claude", "-cp"}, "/dev/pts/3", false},
		{[]string{"claude"}, "/dev/null", false},
		{[]string{"claude"}, "pipe:[1]", false},
		{[]string{"bash", "-c", "x"}, "/dev/pts/3", false},
	} {
		if err := esInteractiva(c.argv, c.entrada); (err == nil) != c.vale {
			t.Errorf("%v %s: %v", c.argv, c.entrada, err)
		}
	}
}

// Un panel de agente, o un proceso que imita el aviso, no aprueba y lo dice.
func TestHookRechazaAgentes(t *testing.T) {
	t.Chdir(t.TempDir()) // el hook retoma lo parado del proyecto en que está
	aviso := `{"hook_event_name":"UserPromptSubmit","prompt":"sí","prompt_id":"p1","cwd":"` + t.TempDir() + `"}`
	corre := func() string {
		var out strings.Builder
		hookPrompt(strings.NewReader(aviso), &out)
		return out.String()
	}
	if out := corre(); !strings.Contains(out, "no aprobó nada") {
		t.Fatalf("imitado: %q", out)
	}
	viejo := sesionInteractiva
	sesionInteractiva = func(int) error { return nil }
	t.Cleanup(func() { sesionInteractiva = viejo })
	if out := corre(); out != "" {
		t.Fatalf("un sí sin tarjeta no dice nada: %q", out)
	}
	t.Setenv("ORQ_ROL", "worker-back")
	if out := corre(); !strings.Contains(out, "worker-back") {
		t.Fatalf("worker: %q", out)
	}
}

func TestHookInstalarConservaLoAjeno(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	path := filepath.Join(dir, ".claude", "settings.local.json")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"model":"opus","hooks":{"Stop":[1],"UserPromptSubmit":[{"hooks":[{"command":"ajeno"}]}]}}`), 0600); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := instalarHook(); err != nil {
			t.Fatal(err)
		}
	}
	raw, _ := os.ReadFile(path)
	var v struct {
		Model string
		Hooks map[string][]any
	}
	if err := json.Unmarshal(raw, &v); err != nil || v.Model != "opus" || len(v.Hooks["Stop"]) != 1 || len(v.Hooks["UserPromptSubmit"]) != 2 {
		t.Fatalf("%v %s", err, raw)
	}
	t.Setenv("HOME", dir)
	if _, err := instalarHook(); err == nil {
		t.Fatal("tocó la carpeta personal")
	}
}
