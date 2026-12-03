package cli

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Each English alias is rewritten to its Spanish name and reaches the same handler: the same call in
// both languages gives the same exit code and the same output, and never the unknown-command usage.
func TestAliasInglesLlegaAlMismoHandler(t *testing.T) {
	t.Setenv("ORQ_NOMBRE", "orq2")
	t.Setenv("ORQ_ROL", "")
	t.Setenv("HOME", t.TempDir())
	t.Setenv("ORQ_ROOT", t.TempDir())
	conVidaFalsa(t)
	falta := filepath.Join(t.TempDir(), "missing.json")
	casos := []struct{ en, es []string }{
		{[]string{"life", "ver"}, []string{"vida", "ver"}},
		{[]string{"life", "register", "x", "--panel", "w1:p404", "--purpose", "p", "--for-owner", "la prueba"},
			[]string{"vida", "registrar", "x", "--panel", "w1:p404", "--proposito", "p", "--para-owner", "la prueba"}},
		{[]string{"life", "register", "x", "--panel=w1:p404", "--purpose=p", "--for-owner=la prueba"},
			[]string{"vida", "registrar", "x", "--panel=w1:p404", "--proposito=p", "--para-owner=la prueba"}},
		{[]string{"life", "close", "nobody"}, []string{"vida", "cerrar", "nobody"}},
		{[]string{"dispatch", "--bogus"}, []string{"despachar", "--bogus"}},
		{[]string{"metrics", "--json"}, []string{"metricas", "--json"}},
		{[]string{"learn", "ver"}, []string{"aprender", "ver"}},
		{[]string{"learn", "add"}, []string{"aprender", "add"}},
		{[]string{"models", "--bogus"}, []string{"modelos", "--bogus"}},
		{[]string{"builder", "profile"}, []string{"builder", "perfil"}},
		{[]string{"ticket", "check", "--capabilities", falta}, []string{"ticket", "check", "--capacidades", falta}},
	}
	for _, c := range casos {
		t.Run(strings.Join(c.en[:2], " "), func(t *testing.T) {
			if got := enEspanol(c.en); !slices.Equal(got, c.es) {
				t.Fatalf("enEspanol(%q) = %q, want %q", c.en, got, c.es)
			}
			outEn, errEn, codeEn := run(t, c.en...)
			outEs, errEs, codeEs := run(t, c.es...)
			if codeEn != codeEs || outEn != outEs || errEn != errEs {
				t.Errorf("%q and %q differ:\n en %d %q %q\n es %d %q %q", c.en, c.es, codeEn, outEn, errEn, codeEs, outEs, errEs)
			}
			if errEn == uso() {
				t.Errorf("%q fell through to the unknown-command usage", c.en)
			}
		})
	}
	if got := enEspanol([]string{"builder", "run", "--", "agy", "--purpose"}); got[4] != "--purpose" {
		t.Errorf("a flag after -- belongs to the boxed command and is never rewritten: %q", got)
	}
	if !strings.Contains(uso(), "life = vida") || !strings.Contains(uso(), "--capabilities = --capacidades") ||
		!strings.Contains(uso(), "dispatch = despachar") || !strings.Contains(uso(), "builder profile = builder perfil") {
		t.Error("the help text does not show the English names")
	}
}

// Only subcommand and flag names are rewritten, never a flag's value, and nothing after `--`.
func TestAliasNoReescribeValores(t *testing.T) {
	casos := []struct{ en, es []string }{
		{[]string{"vida", "registrar", "X", "--proposito", "--purpose"}, []string{"vida", "registrar", "X", "--proposito", "--purpose"}},
		{[]string{"life", "register", "X", "--purpose", "--for-owner", "--for-owner", "--purpose"},
			[]string{"vida", "registrar", "X", "--proposito", "--for-owner", "--para-owner", "--purpose"}},
		{[]string{"learn", "add", "x", "--evidence", "--evidence"}, []string{"aprender", "add", "x", "--evidencia", "--evidence"}},
		{[]string{"ticket", "check", "--repo", "--capabilities", "t.md"}, []string{"ticket", "check", "--repo", "--capabilities", "t.md"}},
		{[]string{"life", "register", "X", "--purpose", "p", "--", "--for-owner", "--purpose"},
			[]string{"vida", "registrar", "X", "--proposito", "p", "--", "--for-owner", "--purpose"}},
		{[]string{"life", "register", "X", "--purpose=--for-owner"}, []string{"vida", "registrar", "X", "--proposito=--for-owner"}},
	}
	for _, c := range casos {
		if got := enEspanol(c.en); !slices.Equal(got, c.es) {
			t.Errorf("enEspanol(%q) = %q, want %q", c.en, got, c.es)
		}
	}
}
