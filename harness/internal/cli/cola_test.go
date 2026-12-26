package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"orq/internal/app"
	"orq/internal/diario"
	"orq/internal/orqdir"
)

// Tras reiniciar la VM no queda ningún motor. Escribir a Claude en el proyecto relanza lo aprobado,
// y solo eso; un worker no puede ni adelantar ni relanzar.
func TestHablarRetomaLoAprobado(t *testing.T) {
	root, bin := t.TempDir(), t.TempDir()
	t.Chdir(root)
	t.Setenv("ORQ_NOMBRE", "orq2")
	t.Setenv("ORQ_ROOT", "")
	t.Setenv("ORQ_ROL", "")
	t.Setenv("ORQ_STATE", t.TempDir())
	t.Setenv("ORQ_CONFIG", filepath.Join(bin, "config.json"))
	t.Setenv("ORQ_LIMITS", filepath.Join(bin, "limits.json"))
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	lanzados := filepath.Join(bin, "lanzados")
	for path, body := range map[string]string{
		"limits.json": `{"min_free_gb":{"/":1},"state_max_age_hours":24,"scratch":{"paths":["/tmp"],"quota_gb":1,"critical_free_gb":1}}`,
		"systemd-run": "#!/bin/sh\necho \"$*\" | sed 's/.* encargo /encargo /' >> " + lanzados + "\n",
		"a.json":      `{"revisor":"grok","titulo":"A","para_que":"P","instrucciones":"I","toca":["a"],"no_toca":[],"termina_cuando":"F","comando":["true"],"clase":"test"}`,
	} {
		if err := os.WriteFile(filepath.Join(bin, path), []byte(body), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if b, err := exec.Command("sh", "-c", "git init -q && git -c user.name=P -c user.email=p@example.org commit -q --allow-empty --no-gpg-sign -m base").CombinedOutput(); err != nil {
		t.Fatal(string(b))
	}
	s, err := app.AbrirEncargosDe("")
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for range 2 { // el segundo se queda sin aprobar
		e, err := s.Proponer(filepath.Join(bin, "a.json"))
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, e.ID)
	}
	if err = s.Aprobar(ids[0], func(app.EstadoEncargo) error { return nil }); err != nil {
		t.Fatal(err)
	}
	// La aprobación fue hace rato.
	ruta := diario.Ruta(filepath.Join(root, ".orq", "encargos", ids[0]))
	evs, err := diario.Leer(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if err = orqdir.WriteAtomic(ruta, nil); err != nil {
		t.Fatal(err)
	}
	for _, v := range evs {
		v.TS = v.TS.Add(-3600e9)
		if err = diario.Anotar(ruta, v); err != nil {
			t.Fatal(err)
		}
	}
	if err = os.Remove(lanzados); err != nil {
		t.Fatal(err)
	}
	viejo := sesionInteractiva
	sesionInteractiva = func(int) error { return nil }
	t.Cleanup(func() { sesionInteractiva = viejo })
	habla := func() string {
		var out strings.Builder
		hookPrompt(strings.NewReader(`{"hook_event_name":"UserPromptSubmit","prompt":"hola","prompt_id":"p","cwd":"`+root+`"}`), &out)
		return out.String()
	}
	t.Setenv("ORQ_ROL", "worker-x")
	var out strings.Builder
	if habla() != "" || runEncargo([]string{"prioridad", ids[0], "alta"}, nil, &out, &out) == 0 || runEncargo([]string{"reanudar"}, nil, &out, &out) == 0 {
		t.Fatalf("un worker mandó en la cola: %s", out.String())
	}
	t.Setenv("ORQ_ROL", "")
	if got := habla(); !strings.Contains(got, ids[0]) || strings.Contains(got, ids[1]) {
		t.Fatalf("%q", got)
	}
	if raw, _ := os.ReadFile(lanzados); strings.TrimSpace(string(raw)) != "encargo ejecutar "+ids[0] {
		t.Fatalf("%q", raw)
	}
	out.Reset()
	if code := runEncargo([]string{"cola"}, nil, &out, &out); code != 0 || !strings.Contains(out.String(), "esperan 1") || !strings.Contains(out.String(), "1 sin tu sí") {
		t.Fatalf("%d %s", code, out.String())
	}
}
