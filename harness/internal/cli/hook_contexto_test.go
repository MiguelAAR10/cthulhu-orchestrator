package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// El aviso de contexto sale una vez, nunca junto a un sí, y no le quita su valor a ese sí.
func TestHookAvisaDelContextoSinTocarElSi(t *testing.T) {
	bin, repo := t.TempDir(), t.TempDir()
	t.Chdir(repo)
	for k, v := range map[string]string{"ORQ_NOMBRE": "orq2", "ORQ_ROL": "", "ORQ_STATE": t.TempDir(), "PATH": bin + ":" + os.Getenv("PATH"),
		"ORQ_LIMITS": filepath.Join(bin, "limits.json"), "ORQ_CONFIG": filepath.Join(bin, "config.json"), "TRAZA": filepath.Join(bin, "traza")} {
		t.Setenv(k, v)
	}
	for path, texto := range map[string]string{
		os.Getenv("ORQ_LIMITS"):           `{"min_free_gb":{"/":1},"state_max_age_hours":24,"scratch":{"paths":["/tmp"],"quota_gb":1,"critical_free_gb":1}}`,
		filepath.Join(bin, "systemd-run"): "#!/bin/sh\necho lanzar >> \"$TRAZA\"\n",
		filepath.Join(bin, "t.json"):      `{"revisor":"grok","titulo":"T","para_que":"P","instrucciones":"I","toca":["dato"],"no_toca":[],"termina_cuando":"F","comando":["true"],"clase":"test"}`,
		"dato":                            "x\n",
	} {
		if err := os.WriteFile(path, []byte(texto), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	gitT(t, ".", "init", "-q")
	gitT(t, ".", "add", ".")
	gitT(t, ".", "-c", "user.name=t", "-c", "user.email=t@example.org", "commit", "-qm", "inicio")
	out, errs, _ := run(t, "encargo", "proponer", filepath.Join(bin, "t.json"))
	id := regexp.MustCompile(`Encargo ([0-9a-f]{12})`).FindStringSubmatch(out)
	if id == nil {
		t.Fatal(out, errs)
	}
	tarjeta, _, _ := run(t, "encargo", "ver", id[1])
	tarjeta = tarjeta[strings.Index(tarjeta, "Encargo "):]

	viejo := sesionInteractiva
	sesionInteractiva = func(int) error { return nil }
	t.Cleanup(func() { sesionInteractiva = viejo })
	chat := filepath.Join(bin, "sesion.jsonl")
	fila := func(v map[string]any) {
		raw, _ := json.Marshal(v)
		f, _ := os.OpenFile(chat, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		defer f.Close()
		_, _ = f.Write(append(raw, '\n'))
	}
	dice := func(promptID, texto string) string {
		var b strings.Builder
		raw, _ := json.Marshal(map[string]string{"hook_event_name": "UserPromptSubmit", "session_id": "ses-1", "transcript_path": chat, "cwd": repo, "prompt": texto, "prompt_id": promptID})
		hookPrompt(strings.NewReader(string(raw)), &b)
		fila(map[string]any{"type": "user", "promptId": promptID, "origin": map[string]any{"kind": "human"}, "promptSource": "typed", "entrypoint": "cli", "message": map[string]any{"content": texto}})
		return b.String()
	}
	asistente := func(texto string) {
		fila(map[string]any{"type": "assistant", "message": map[string]any{"model": "claude-opus-5-6", "content": []any{map[string]any{"type": "text", "text": texto}},
			"usage": map[string]any{"input_tokens": 1, "cache_read_input_tokens": 210000, "cache_creation_input_tokens": 0}}})
	}
	asistente("```\n" + tarjeta + "```\n👉 ¿Lo ejecuto?")
	if out = dice("p1", "sí"); !strings.Contains(out, "aprobó la tarjeta "+id[1]) || strings.Contains(out, "relevo") {
		t.Fatalf("el sí no llegó solo: %q", out)
	}
	if _, errs, code := run(t, "encargo", "aprobar", id[1], "--chat"); code != 0 {
		t.Fatalf("el sí dejó de valer: %s", errs)
	}
	asistente("en marcha")
	if out = dice("p2", "¿y ahora?"); !strings.Contains(out, "retomar --guardar ses-1") || !strings.Contains(out, "210001 tokens") {
		t.Fatalf("no avisó: %q", out)
	}
	if out = dice("p3", "vale, sigue"); out != "" {
		t.Fatalf("avisó dos veces: %q", out)
	}
	// Un trabajador en su terminal también se llena.
	t.Setenv("ORQ_ROL", "worker-back")
	chat = filepath.Join(bin, "otra.jsonl")
	asistente("x")
	raw, _ := json.Marshal(map[string]string{"hook_event_name": "UserPromptSubmit", "session_id": "ses-2", "transcript_path": chat, "cwd": repo, "prompt": "sigue", "prompt_id": "p9"})
	var b strings.Builder
	if hookPrompt(strings.NewReader(string(raw)), &b); !strings.Contains(b.String(), "retomar --guardar ses-2") {
		t.Fatalf("no avisó al trabajador: %q", b.String())
	}
}
