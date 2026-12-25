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

func TestProductoRetomar(t *testing.T) {
	t.Setenv("ORQ_NOMBRE", "orq2")
	t.Setenv("ORQ_ROL", "")
	t.Setenv("ORQ_STATE", t.TempDir())
	repo := t.TempDir()
	t.Chdir(repo)
	gitT(t, ".", "init", "-q")
	write := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(name, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	commit := func() {
		gitT(t, ".", "add", ".")
		gitT(t, ".", "-c", "user.name=t", "-c", "user.email=t@example.org", "commit", "-qm", "cambio")
	}
	write("README.md", "Ventas")
	write("sales.go", "package sales")
	commit()
	request := func(input string, want int, args ...string) string {
		t.Helper()
		var out, errs bytes.Buffer
		rc := Run(append([]string{"producto"}, args...), strings.NewReader(input), &out, &errs)
		if rc != want || (want != 0 && out.Len() != 0) {
			t.Fatalf("%v, status %d, %s %s", args, rc, errs.String(), out.String())
		}
		return out.String()
	}
	inv, err := productReport(nil, "")
	if err != nil {
		t.Fatal(err)
	}
	model := fmt.Sprintf(`{"schema":1,"project":%q,"revision":%q,"claims":[
{"id":"seller","kind":"actor","state":"documented","text":"Sales desk","sources":[{"path":"README.md","kind":"doc","line":1}]},
{"id":"check","kind":"recommendation","state":"hypothesis","text":"Check transfer","sources":[{"path":"README.md","kind":"doc","line":1}],"related":["sales"]},
{"id":"sales","kind":"component","state":"unknown","text":"Unconfirmed","sources":[{"path":"sales.go","kind":"code","line":1}]}
]}`, inv.Project, inv.Revision)
	request(model, 0, "--modelo", "-", "--guardar")
	request(model, 2, "--modelo", "-", "--retomar")
	request("", 2, "--guardar")
	if out := request("", 0, "--retomar"); !strings.Contains(out, "Check transfer") || !strings.Contains(out, `"status":"reviewed"`) {
		t.Fatal(out)
	}
	if out := request("", 0); strings.Contains(out, "Sales desk") {
		t.Fatal("implicit replay")
	}
	clone := filepath.Join(t.TempDir(), "copy")
	gitT(t, ".", "clone", "-q", repo, clone)
	t.Chdir(clone)
	if out := request("", 0, "--retomar"); strings.Contains(out, "Sales desk") {
		t.Fatal("foreign replay")
	}
	t.Chdir(repo)
	write("other.md", "new")
	commit()
	if out := request("", 0, "--retomar"); !strings.Contains(out, "Check transfer") {
		t.Fatal(out)
	}
	write("sales.go", "package transfers")
	commit()
	if out := request("", 0, "--retomar"); !strings.Contains(out, "Sales desk") || !strings.Contains(out, `"pending":["check","sales"]`) || strings.Contains(out, "Check transfer") || strings.Contains(out, "Unconfirmed") {
		t.Fatal(out)
	}
	request(model, 2, "--modelo", "-", "--guardar")
	// Para releer solo lo que cambió hace falta saber qué decía y qué archivo la dejó en duda.
	if out := request("", 0, "--retomar", "--pendientes"); !strings.Contains(out, `"id":"sales","kind":"component","text":"Unconfirmed","sources":[{"path":"sales.go","kind":"code","line":1}],"changed":["sales.go"]`) ||
		!strings.Contains(out, `"text":"Check transfer"`) || !strings.Contains(out, `"depends_on":["sales"]`) || strings.Count(out, "Sales desk") != 1 {
		t.Fatal(out)
	}
	request("", 2, "--pendientes")

	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "notes"), 0700); err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(dir, "README.md"), "---\nid: demo\ntype: project\n---")
	metadata := "---\nid: demo-policy\nstatus: adopted\nevidence_level: owner-direction\ntitle: Transfer\nsource: Owner\ncaptured: 2020-01-01\nstale_after: 2099-01-01\ntags: [sales]\n---\n"
	path := filepath.Join(dir, "notes", "policy.md")
	write(path, metadata+"PRIVATE")
	if err := configureBrain([]string{dir, "demo"}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	var topic struct {
		Digest string `json:"brain_digest"`
	}
	out := request("", 0, "--retomar", "--topic", "sales")
	if err := json.Unmarshal([]byte(out), &topic); err != nil || len(topic.Digest) != 64 || strings.Contains(out, "PRIVATE") {
		t.Fatal(out)
	}
	model = strings.Replace(model, inv.Revision, gitT(t, ".", "rev-parse", "HEAD"), 1)
	model = strings.Replace(model, "Sales desk", "With knowledge", 1)
	// Solo "sales" se apoya en la ficha: si cambia, cae ella y lo que depende de ella por related.
	model = strings.Replace(model, `"line":1}]}
]}`, `"line":1},{"path":"notes/policy.md","kind":"brain","line":1}]}
]}`, 1)
	save := []string{"--guardar", "--modelo", "-", "--topic", "sales", "--contexto", topic.Digest}
	request(model, 0, save...)
	if out := request("", 0, "--retomar", "--topic", "sales"); !strings.Contains(out, "With knowledge") {
		t.Fatal(out)
	}
	write(path, metadata+"DIFFERENT")
	request(model, 2, save...)
	if out := request("", 0, "--retomar", "--pendientes", "--topic", "sales"); !strings.Contains(out, `"status":"partial"`) || !strings.Contains(out, "With knowledge") ||
		!strings.Contains(out, `"pending":["check","sales"]`) || !strings.Contains(out, `"changed":["brain:notes/policy.md"]`) || !strings.Contains(out, `"brain_changed":["notes/policy.md"]`) || strings.Contains(out, "DIFFERENT") {
		t.Fatal(out)
	}
	if err := configureBrain([]string{"off"}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	request("", 2, "--retomar", "--topic", "sales")
	if out := request("", 0, "--retomar"); strings.Contains(out, "With knowledge") || !strings.Contains(out, "Sales desk") {
		t.Fatal(out)
	}
}
