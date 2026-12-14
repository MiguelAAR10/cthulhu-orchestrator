package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Exercise the installed supervisor logic in temporary stores, without an LLM.
func TestRunQuestionHandoff(t *testing.T) {
	for _, tc := range []struct {
		name, message, status string
		exit                  int
	}{
		{"contract", "¿Qué debe ocurrir cuando falta la fuente?", "question", 75},
		{"invented-quote", "¿Qué falta?", "fallo", 75},
		{"stale", "¿Qué falta?", "fallo", 75},
		{"missing", "", "fallo", 75},
		{"exit-zero", "¿Qué falta?", "ok", 0},
		{"empty-body", "", "fallo", 75},
		{"only-heading", "## Question", "fallo", 75},
		{"blank-quote", "¿Qué falta?", "fallo", 75},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := runTestStore(t, 8)
			runTestTicket(t, s)
			contract, err := s.ready("01")
			if err != nil {
				t.Fatal(err)
			}
			var quote string
			for _, line := range strings.Split(contract, "\n") {
				if strings.HasPrefix(line, "- FR4:") {
					quote = line
					break
				}
			}
			if quote == "" {
				t.Fatal("missing FR4")
			}
			if tc.name == "invented-quote" {
				quote = "FR0: invented"
			}
			q := "Kind: contract\n> " + quote + "\n" + tc.message + "\n"
			if tc.name == "blank-quote" {
				q = "Kind: contract\n> " + quote + "\n>    \n" + tc.message + "\n"
			}
			dir := filepath.Join(s.root, ".cthulhu")
			if err := os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			spec := runTestSpec(t, s, "01", "test/14b", "build", 1)
			script := "printf '%s' \"$1\" > .cthulhu/question.md; exit 75"
			if tc.name == "stale" {
				if err := os.WriteFile(filepath.Join(s.root, questionPath), []byte(q), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if tc.name == "stale" || tc.name == "missing" {
				script = "exit 75"
			}
			if tc.exit == 0 {
				script = "printf '%s' \"$1\" > .cthulhu/question.md"
			}
			spec.Command = []string{"sh", "-ec", script, "fixture", q}
			a, err := s.admit(context.Background(), spec, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer a.close()
			result, err := s.finish(a, a.cmd.Wait(), nil, false)
			if err != nil || result != tc.exit {
				t.Fatalf("exit=%d err=%v", result, err)
			}
			runs, err := s.readRuns()
			if err != nil || len(runs) != 1 || runs[0].end == nil {
				t.Fatalf("journal: %v", err)
			}
			end := runs[0].end
			t.Logf("exit=%d state=%s kind=%v", result, end.Resultado, end.Datos["kind"])
			if end.Resultado != tc.status || (tc.status == "question" && end.Datos["kind"] != "contract") {
				t.Fatalf("unexpected status %q", end.Resultado)
			}
		})
	}
}
