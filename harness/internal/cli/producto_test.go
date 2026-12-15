package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestProducto(t *testing.T) {
	t.Setenv("ORQ_NOMBRE", "orq2")
	t.Setenv("ORQ_ROL", "")
	t.Setenv("ORQ_STATE", t.TempDir())
	root := t.TempDir()
	t.Chdir(root)
	git := func(args ...string) string {
		b, e := exec.Command("git", args...).CombinedOutput()
		if e != nil {
			t.Fatal(e, string(b))
		}
		return strings.TrimSpace(string(b))
	}
	git("init", "-q")
	for file, data := range map[string]string{"README.md": "Entrega automática\n", "desk.py": "def request_person():\n    return None\n", "test_desk.py": "assert request_person() is None\n", ".env": "PRIVATE"} {
		if err := os.WriteFile(file, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("desk.py", "link.py"); err != nil {
		t.Fatal(err)
	}
	git("add", ".")
	commit := func() {
		git("-c", "user.name=Test", "-c", "user.email=test@example.org", "commit", "--allow-empty", "-qm", "PRIVATE")
	}
	commit()
	sha := git("rev-parse", "HEAD")
	if err := os.WriteFile("README.md", []byte("LOCAL\nNEW\n"), 0600); err != nil {
		t.Fatal(err)
	}
	before := git("status", "--porcelain")
	out, errs, code := run(t, "producto")
	if code != 0 {
		t.Fatalf("inventory: %d %.100s", code, errs)
	}
	var inv struct {
		Status, Project, Revision string
		Sources                   []struct{ Kind, Path string }
		Claims                    []any
	}
	if err := json.Unmarshal([]byte(out), &inv); err != nil || inv.Status != "inventory" || inv.Project == "" || inv.Revision != sha || len(inv.Sources) != 4 || len(inv.Claims) > 0 || strings.Contains(out, "PRIVATE") {
		t.Fatal(err, out)
	}
	model := fmt.Sprintf(`{"schema":1,"project":%q,"revision":%q,"claims":[
 {"id":"chat","kind":"capability","state":"implemented","text":"Sin responsable","sources":[{"kind":"code","path":"desk.py","line":2},{"kind":"test","path":"test_desk.py","line":1}]},
 {"id":"auto","kind":"conflict","state":"conflicting","text":"Promesa sin asignación","sources":[{"kind":"doc","path":"README.md","line":1},{"kind":"code","path":"desk.py","line":2}],"related":["chat"]},
 {"id":"check","kind":"recommendation","state":"hypothesis","text":"Probar la toma antes de prometer","sources":[{"kind":"history","path":%q,"line":1}],"related":["auto"]}]}`, inv.Project, sha, sha)
	check := func(data string, ok bool) {
		t.Helper()
		var result, errors bytes.Buffer
		rc := Run([]string{"producto", "--modelo", "-"}, strings.NewReader(data), &result, &errors)
		if ok && (rc != 0 || !strings.Contains(result.String(), `"status":"reviewed"`)) || !ok && (rc != 2 || result.Len() != 0) {
			t.Fatalf("rc=%d out=%s err=%s", rc, &result, &errors)
		}
	}
	check(model, true)
	for from, to := range map[string]string{inv.Project: "otro", "implemented": "verified", "desk.py": "link.py", "README.md": "../README.md", `"README.md","line":1`: `"README.md","line":2`, `"test"`: `"code"`, `["auto"]`: `["nope"]`, `"id":"chat"`: `"id":"auto"`, `"hypothesis"`: `"implemented"`} {
		check(strings.Replace(model, from, to, 1), false)
	}
	check(model+model, false)
	if git("status", "--porcelain") != before {
		t.Fatal("changed working tree")
	}
	commit()
	check(model, false)
	// Only previously bound projects and matching, current references. Never body or directory.
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "notes"), 0700); err != nil {
		t.Fatal(err)
	}
	for name, meta := range map[string]string{"README.md": "id: desk\ntype: project", "notes/current.md": "id: desk-current\nstatus: adopted\nevidence_level: owner-direction\ntitle: Title\nsource: Person\ncaptured: 2020-01-01\nstale_after: 2099-01-01\ntags: [chat]"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("---\n"+meta+"\n---\nPRIVATE"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := configureBrain([]string{dir, "desk"}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	for topic, want := range map[string]bool{"": false, "chat": true, "other": false} {
		args := []string{"producto"}
		if topic != "" {
			args = append(args, "--topic", topic)
		}
		out, errs, code := run(t, args...)
		if code != 0 || strings.Contains(out, "notes/current.md") != want || strings.Contains(out, "PRIVATE") || strings.Contains(out, dir) {
			t.Fatal(code, errs, out)
		}
	}
}
