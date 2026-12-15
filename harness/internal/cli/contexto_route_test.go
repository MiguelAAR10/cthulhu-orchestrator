package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestContextoRoute(t *testing.T) {
	t.Setenv("ORQ_NOMBRE", "orq2")
	root := t.TempDir()
	t.Setenv("ORQ_ROOT", root)
	conTerminalFalso(t)
	for _, tt := range []struct{ args, want, omit string }{
		{"meeting", "origen", "criteria/"},
		{"learning", "path:line", "criteria/"},
		{"research", "fuentes", "criteria/"},
		{"fix --scope small --risk none --domain ui", "fix → fix", "product.md"},
		{"fix --scope small --risk data,money", "ADR", "frontend-ux.md"},
		{"fix --scope small", "fix → slice", "→ fix"},
		{"fix --risk none", "fix → slice", "→ fix"},
		{"feature --domain backend,ai", "feature → slice", "frontend-ux.md"},
		{"feature --scope greenfield --risk none", "C4", "frontend-ux.md"},
	} {
		out, errs, code := run(t, append([]string{"contexto", "--route"}, strings.Fields(tt.args)...)...)
		if code != 0 || !strings.Contains(out, tt.want) || strings.Contains(out, tt.omit) {
			t.Errorf("%s: %d %s %s", tt.args, code, out, errs)
		}
		for arg, file := range map[string]string{"ui": "frontend-ux", "backend": "backend", ",ai": "ai-agents", "money": "production", "feature": "product", "fix": "quality-testing"} {
			if strings.Contains(tt.args, arg) && !strings.Contains(out, "criteria/"+file+".md") {
				t.Errorf("missing %s: %s", file, out)
			}
		}
	}
	for _, bad := range []string{"deploy", "fix --risk auth,none", "feature --domain typo", "fix --scope tiny", "learning --brain .", "fix --risk money --risk none"} {
		if out, _, code := run(t, append([]string{"contexto", "--route"}, strings.Fields(bad)...)...); code == 0 || out != "" {
			t.Errorf("%s accepted: %s", bad, out)
		}
	}
	if list, err := os.ReadDir(root); err != nil || len(list) != 0 {
		t.Fatalf("session changed: %v %v", list, err)
	}
}

func TestContextoRouteBrain(t *testing.T) {
	t.Setenv("ORQ_NOMBRE", "orq2")
	root := t.TempDir()
	t.Setenv("ORQ_ROOT", root)
	conTerminalFalso(t)
	write := func(name, data string) {
		if err := os.WriteFile(filepath.Join(root, name), []byte("---\n"+data+"\n---\nprivate body"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(root, "notes"), 0700); err != nil {
		t.Fatal(err)
	}
	write("README.md", "id: aer-demo\ntype: project")
	const card = "type: direction\nstatus: adopted\nsource: Owner\ncaptured: 2026-01-01\nevidence_level: owner-direction\nverified: null\nstale_after: 2099-01-01\ntags: [ui, brain]"
	for name, data := range map[string]string{
		"ok":         card,
		"old":        strings.Replace(card, "2099", "2020", 1),
		"unknown":    strings.Replace(card, "2099", "null", 1),
		"other":      strings.Replace(card, "brain", "brains", 1),
		"lead":       strings.Replace(card, "owner-direction", "relayed", 1),
		"null":       strings.Replace(card, "source: Owner", "source: null", 1),
		"unverified": strings.NewReplacer("owner-direction", "relayed", "verified: null", "verified: 2000-01-01").Replace(card),
		"draft":      strings.Replace(card, "adopted", "adapt", 1),
	} {
		write("notes/"+name+".md", "id: aer-demo-"+name+"\ntitle: "+name+"\n"+data)
	}
	write("notes/foreign.md", "id: aer-demo-two-foreign\ntitle: foreign\n"+card)
	if err := os.Symlink("ok.md", filepath.Join(root, "notes/link.md")); err != nil {
		t.Fatal(err)
	}
	args := []string{"contexto", "--route", "meeting", "--topic", "brain", "--brain", root, "--project", "aer-demo"}
	out, errs, code := run(t, args...)
	if code != 0 || strings.Count(out, "notes/") != 1 || !strings.Contains(out, "notes/ok.md") || !strings.Contains(out, "Owner") || strings.Contains(out, "private body") {
		t.Fatalf("%d %s %s", code, out, errs)
	}
	for _, slug := range []string{"a", "b", "c"} {
		write("notes/"+slug+".md", "id: aer-demo-"+slug+"\ntitle: "+slug+"\n"+card)
	}
	if out, _, code := run(t, args...); code != 0 || strings.Count(out, "notes/") != 3 || strings.Contains(out, "notes/ok.md") || !strings.Contains(out, "1 decisión vigente fuera") {
		t.Fatalf("expected three ordered matches: %s", out)
	}
	// More than one page of new, indirectly sourced notes must not crowd
	// out an older owner decision. Ties on capture date use the file name.
	for i := 0; i < 70; i++ {
		name := fmt.Sprintf("a-%02d", i)
		write("notes/"+name+".md", "id: aer-demo-"+name+"\ntitle: "+name+"\n"+strings.Replace(card, "owner-direction", "mixed", 1))
	}
	for name, year := range map[string]string{"a": "2022", "b": "2023", "c": "2023", "ok": "2023", "z": "2024"} {
		write("notes/"+name+".md", "id: aer-demo-"+name+"\ntitle: "+name+"\n"+strings.Replace(card, "2026", year, 1))
	}
	out, errs, code = run(t, args...)
	if code != 0 || strings.Count(out, "notes/") != 3 || strings.Contains(out, "private body") {
		t.Fatalf("%d %s %s", code, out, errs)
	}
	rest := out
	for _, file := range []string{"notes/z.md", "notes/b.md", "notes/c.md"} {
		_, tail, found := strings.Cut(rest, file)
		if !found {
			t.Fatalf("expected %s next in ranked matches: %s", file, out)
		}
		rest = tail
	}
	args[len(args)-1] = "aer-other"
	if out, _, code = run(t, args...); code == 0 || out != "" {
		t.Fatalf("mixed project: %s", out)
	}
}
