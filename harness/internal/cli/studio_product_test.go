package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestStudioProduct(t *testing.T) {
	t.Setenv("ORQ_NOMBRE", "orq2")
	t.Setenv("ORQ_ROOT", "")
	t.Setenv("ORQ_ROL", "")
	t.Setenv("ORQ_STATE", t.TempDir())
	t.Setenv("CTHULHU_STUDIO_MODEL", "")
	t.Chdir(t.TempDir())
	git := func(args ...string) {
		if b, e := exec.Command("git", args...).CombinedOutput(); e != nil {
			t.Fatal(string(b), e)
		}
	}
	git("init", "-q")
	for _, f := range []string{"README.md", "desk.py", "test_desk.py"} {
		if err := os.WriteFile(f, []byte("PRIVATE_BODY\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	git("add", ".")
	commit := func() {
		git("-c", "user.name=test", "-c", "user.email=test@example.org", "commit", "--allow-empty", "-qm", "test")
	}
	commit()
	report, err := productReport(nil, "")
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "private.json")
	write := func(project string) {
		data := fmt.Sprintf(`{"schema":1,"project":%q,"revision":%q,"claims":[
   {"id":"api","kind":"component","state":"hypothesis","text":"Módulo de avisos","sources":[{"path":"desk.py","kind":"code","line":1}]},
   {"id":"desk","kind":"capability","state":"implemented","text":"Atención <script>x</script>","sources":[{"path":"desk.py","kind":"code","line":1},{"path":"test_desk.py","kind":"test","line":1}]},
   {"id":"mismatch","kind":"conflict","state":"conflicting","text":"Promesa sin aviso","sources":[{"path":"README.md","kind":"doc","line":1},{"path":"desk.py","kind":"code","line":1}],"related":["desk"]},
   {"id":"resolve","kind":"recommendation","state":"hypothesis","text":"Contrastar avisos","sources":[{"path":"README.md","kind":"doc","line":1}],"related":["mismatch"]}
  ]}`, project, report.Revision)
		if err := os.WriteFile(file, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	page := func(args ...string) string {
		t.Helper()
		out, errs, rc := run(t, append([]string{"workflow", "studio"}, args...)...)
		if rc != 0 || strings.Contains(out, "PRIVATE_BODY") || strings.Contains(out, file) || strings.Contains(out, "<script>") {
			t.Fatalf("invalid capture rc=%d err=%s", rc, errs)
		}
		return out
	}
	if body := page(); !strings.Contains(body, "Inventario de fuentes") || !strings.Contains(body, "README.md") || !strings.Contains(body, "Supervisor") {
		t.Error("missing committed sources or history without tickets")
	}
	write(report.Project)
	t.Setenv("CTHULHU_STUDIO_MODEL", file)
	for _, body := range []string{page("--modelo", file), page()} {
		intro, _, _ := strings.Cut(body, "</header>")
		if !strings.Contains(intro, `href="#group-recommendation"`) || strings.Contains(intro, "<h1>"+report.Project) || !strings.Contains(intro, report.Revision[:8]+"</code>") {
			t.Error("missing short identity or recommendation shortcut")
		}
		for _, want := range []string{"Atención &lt;script&gt;", `href="#claim-desk"`, `id="claim-desk"`, "Promesa sin aviso", "Código y prueba citados", "desk.py:1", "Supervisor"} {
			if !strings.Contains(body, want) {
				t.Errorf("missing %s", want)
			}
		}
	}
	checkHidden := func() {
		t.Helper()
		if body := page(); strings.Contains(body, "Promesa sin aviso") || !strings.Contains(body, "Modelo omitido") || !strings.Contains(body, "Supervisor") {
			t.Error("stale or foreign model leaked or warning missing")
		}
		if out, _, rc := run(t, "workflow", "studio", "--modelo", file); rc != 2 || out != "" {
			t.Error("explicit invalid model accepted")
		}
	}
	write("foreign")
	checkHidden()
	write(report.Project)
	t.Setenv("CTHULHU_STUDIO_MODEL", "private.json")
	if body := page(); !strings.Contains(body, "Modelo omitido") {
		t.Error("relative environment path accepted")
	}
	t.Setenv("CTHULHU_STUDIO_MODEL", file)
	if _, errs, rc := run(t, "producto", "--guardar", "--modelo", file); rc != 0 {
		t.Fatal(errs)
	}
	commit()
	checkHidden()
	if _, _, rc := run(t, "workflow", "studio", "--retomar", "--modelo", file); rc != 2 {
		t.Error("ambiguous model")
	}
	if err := os.WriteFile("README.md", []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	git("add", "README.md")
	commit()
	body := page("--retomar")
	for _, want := range []string{"Mapa parcial", "Componentes", "Módulo de avisos", "mismatch", "resolve", "Lectura guardada"} {
		if !strings.Contains(body, want) {
			t.Error(want)
		}
	}
	if strings.Contains(body, "Promesa sin aviso") || strings.Contains(body, "Contrastar avisos") || strings.Contains(body, "Modelo omitido") {
		t.Error("stale claim or inherited model")
	}
	if strings.Contains(page(), "Módulo de avisos") {
		t.Error("implicit reuse")
	}
	t.Setenv("ORQ_ROOT", t.TempDir())
	if body, _, rc := run(t, "workflow", "studio"); rc != 2 || body != "" {
		t.Error("activity from another project root accepted")
	}
}

func TestStudioOversizedInventory(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("ORQ_ROOT", "")
	t.Setenv("ORQ_NOMBRE", "orq2")
	t.Setenv("ORQ_ROL", "")
	t.Setenv("ORQ_STATE", t.TempDir())
	t.Setenv("CTHULHU_STUDIO_MODEL", "")
	git := func(input string, args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Stdin = strings.NewReader(input)
		b, e := cmd.CombinedOutput()
		if e != nil {
			t.Fatal(string(b), e)
		}
		return strings.TrimSpace(string(b))
	}
	git("", "init", "-q")
	// Reuse one subtree. The 4 MiB listing limit is reached without
	// materializing thousands of files or running a fake Git.
	tree := func(kind, object string) string {
		var buf strings.Builder
		for i := 0; i < 256; i++ {
			fmt.Fprintf(&buf, "%s %s\tcomponent-%03d\n", kind, object, i)
		}
		return git(buf.String(), "mktree")
	}
	blob := git("x", "hash-object", "-w", "--stdin")
	root := tree("040000 tree", tree("100644 blob", blob))
	sha := git("test", "-c", "user.name=test", "-c", "user.email=t@example.org", "commit-tree", root)
	git("", "update-ref", "HEAD", sha)
	if err := os.Mkdir(".orq", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(".orq/diario.jsonl", []byte(`{"tipo":"lanzamiento","paso":"inicio","op":"a","intento":2,"datos":{"ticket":"07","role":"exam"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	out, errs, rc := run(t, "workflow", "studio")
	if rc != 0 || !strings.Contains(out, "Inventario no disponible") || !strings.Contains(out, "07 · Verificación · intento 2") || !strings.Contains(out, sha) {
		t.Fatalf("lost history rc=%d err=%s", rc, errs)
	}
}
