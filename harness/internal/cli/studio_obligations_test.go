package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStudioObligationActions(t *testing.T) {
	for _, tc := range []struct {
		name, data, headline, action string
	}{
		{"legacy", `"passed":1`, "Cobertura sin declarar", "Declara las obligaciones críticas"},
		{"uncovered", `"passed":1,"obligations":{"FR2":"pendiente"}`, "Falta evidencia", "FR2 · pendiente — Comprueba"},
		{"failed", `"failed":1,"obligations":{"FR1":"fallido"}`, "Hay fallos", "FR1 · fallido — Contrasta"},
		{"historical", `"passed":1,"obligations":{"FR1":"aprobado"}`, "Falta evidencia", "FR1 · pendiente — Comprueba"},
		{"verified", `"origin":"supervisada","passed":1,"obligations":{"FR1":"aprobado"}`, "Casos superados", "FR1 · aprobado"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			dir := filepath.Join(root, ".orq")
			if err := os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			event := `{"tipo":"workflow","paso":"negocio","datos":{"sha":"current",` + tc.data + `}}`
			if err := os.WriteFile(filepath.Join(dir, "diario.jsonl"), []byte(event), 0600); err != nil {
				t.Fatal(err)
			}
			v := studioView{Head: "current", Reports: map[string]studioReport{}}
			if err := v.read(root); err != nil {
				t.Fatal(err)
			}
			var page strings.Builder
			if err := studioTemplate.Execute(&page, v); err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"<h2>" + tc.headline + "</h2>", tc.action, "Casos evaluados"} {
				if !strings.Contains(page.String(), want) {
					t.Errorf("falta %q", want)
				}
			}
		})
	}
}
