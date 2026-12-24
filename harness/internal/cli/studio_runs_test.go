package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStudioSupervisor(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".orq"), 0700); err != nil {
		t.Fatal(err)
	}
	lines := `{"tipo":"workflow","paso":"ruta","datos":{"sha":"candidate","route":"research","brain":true,"refs":2,"selection":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","incomplete":true}}
{"tipo":"heavy","paso":"espera","op":"a","intento":2,"datos":{"ticket":"07"}}
{"ts":"2026-12-10T11:02:03Z","tipo":"lanzamiento","paso":"inicio","op":"a","intento":2,"datos":{"ticket":"07","role":"exam","heavy_wait_ms":1534,"cmd":["PRIVATE"],"context_sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}}
{"ts":"2026-12-10T11:02:09Z","tipo":"lanzamiento","paso":"fin","op":"a","resultado":"ok","datos":{"candidate":"0123456789abcdef0123456789abcdef01234567","max_rss_kib":4000,"cpu_ms":983,"error_class":"PRIVATE"}}
{"tipo":"lanzamiento","paso":"inicio","op":"b","intento":3,"datos":{"ticket":"08","role":"build"}}
{"tipo":"lanzamiento","paso":"fin","op":"b","resultado":"question","datos":{"kind":"contract","question":"PRIVATE"}}
{"tipo":"lanzamiento","paso":"respuesta","op":"b","actor":"owner","datos":{"file":"ANSWER","sha256":"2689367b205c16ce32ed4200942b8b8b1e262dfc70d9bc9fbc77c49699a4f1df"}}
{"tipo":"heavy","paso":"espera","op":"c","intento":4,"datos":{"ticket":"09"}}
{"tipo":"heavy","paso":"fin","op":"c","resultado":"fallo","datos":{"heavy_wait_ms":2500}}
{"tipo":"lanzamiento","paso":"inicio","op":"d","intento":5,"datos":{"ticket":"10","role":"PRIVATE","context_sha256":"PRIVATE"}}
{"tipo":"heavy","paso":"espera","op":"e","intento":1,"datos":{"ticket":"11"}}
{"tipo":"lanzamiento","paso":"inicio","op":"f","intento":6,"datos":{"ticket":"12","role":"build"}}
{"tipo":"lanzamiento","paso":"fin","op":"f","resultado":"question","datos":{"kind":"contract","question":"PRIVATE"}}
{"tipo":"lanzamiento","paso":"respuesta","op":"f","actor":"owner","datos":{"file":"PRIVATE","sha256":"PRIVATE"}}`
	answer := filepath.Join(root, "answer.md")
	if err := os.WriteFile(answer, []byte("ok"), 0600); err != nil {
		t.Fatal(err)
	}
	lines = strings.Replace(lines, "ANSWER", answer, 1)
	if err := os.WriteFile(filepath.Join(root, ".orq", "diario.jsonl"), []byte(lines), 0600); err != nil {
		t.Fatal(err)
	}
	v := studioView{Head: "candidate"}
	if err := v.read(root); err != nil {
		t.Fatal(err)
	}
	var page strings.Builder
	if err := studioTemplate.Execute(&page, v); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"07 · Verificación · intento 2", "Duración 6s", "Espera 1.534s", "4000 KiB", "0123456789ab", "983 ms", "Respuesta del responsable registrada", "Sin lanzamiento", "Espera 2.5s", "Estado sin confirmar", "Espera sin cierre", "4 lanzamientos", "La respuesta registrada cambió o falta", strings.Repeat("a", 64), strings.Repeat("b", 64), "Selección incompleta", "Contexto al inicio"} {
		if !strings.Contains(page.String(), want) {
			t.Errorf("falta %q", want)
		}
	}
	if strings.Contains(page.String(), "PRIVATE") {
		t.Fatal("private data leaked")
	}
}

func TestStudioRecentAttemptsOnly(t *testing.T) {
	var v studioView
	for i := 1; i <= 12; i++ {
		e := studioRunEvent{Tipo: "lanzamiento", Paso: "inicio", Op: string(rune('a' + i)), Intento: i}
		e.Datos.Ticket = "10"
		v.observe(e)
		v.observe(e)
	}
	if len(v.Runs) != 10 || v.Launches != 12 || v.Runs[0].Attempt != 12 || v.Runs[9].Attempt != 3 {
		t.Fatal(v)
	}
}
