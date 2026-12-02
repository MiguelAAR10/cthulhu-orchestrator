package internal_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// scripts/verificar-entrega.sh verifies a delivery for the Orchestrator. The test gives it a fake
// worktree whose orq exits 1 on every call and whose suite has one failing test: the receipt must
// report those exit codes (the command's, never a pipe's), the script must exit 1, and with --atena
// it writes the receipt to the channel without pinging Atena.

func repoRaiz(t *testing.T) string {
	t.Helper()
	_, aqui, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(aqui), "..", "..")
}

func escribir(t *testing.T, ruta, texto string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, []byte(texto), 0o755); err != nil {
		t.Fatal(err)
	}
}

func ejecutar(t *testing.T, dir string, env []string, nombre string, args ...string) (string, int) {
	t.Helper()
	c := exec.Command(nombre, args...)
	c.Dir = dir
	c.Env = append(os.Environ(), env...)
	var b bytes.Buffer
	c.Stdout, c.Stderr = &b, &b
	err := c.Run()
	if ee, ok := err.(*exec.ExitError); ok {
		return b.String(), ee.ExitCode()
	}
	if err != nil {
		t.Fatalf("%s %v: %v", nombre, args, err)
	}
	return b.String(), 0
}

// worktreeFalso is a git repository on branch fake/rama with a Go module "orq" whose cmd/orq exits 1
// and whose suite has one failing test.
func worktreeFalso(t *testing.T) (string, string) {
	t.Helper()
	wt := filepath.Join(t.TempDir(), "wt")
	escribir(t, filepath.Join(wt, "harness/go.mod"), "module orq\n\ngo 1.25\n")
	escribir(t, filepath.Join(wt, "harness/cmd/orq/main.go"), "package main\n\nimport \"os\"\n\nfunc main() { os.Stdout.WriteString(\"fake orq\\n\"); os.Exit(1) }\n")
	escribir(t, filepath.Join(wt, "harness/falla/falla_test.go"), "package falla\n\nimport \"testing\"\n\nfunc TestFalla(t *testing.T) { t.Fatal(\"fails on purpose\") }\n")
	git := []string{"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t"}
	for _, a := range [][]string{{"init", "-q", "-b", "fake/rama"}, {"add", "."}, {"commit", "-q", "-m", "fake delivery"}} {
		if out, code := ejecutar(t, wt, git, "git", a...); code != 0 {
			t.Fatalf("git %v: %s", a, out)
		}
	}
	sha, _ := ejecutar(t, wt, nil, "git", "rev-parse", "--short=7", "HEAD")
	return wt, strings.TrimSpace(sha)
}

func TestVerificarEntregaCapturaElExitDelBinario(t *testing.T) {
	for _, h := range []string{"bash", "git", "go"} {
		if _, err := exec.LookPath(h); err != nil {
			t.Skipf("%s not on PATH", h)
		}
	}
	wt, sha := worktreeFalso(t)
	tmp := t.TempDir()
	corpus := filepath.Join(tmp, "corpus")
	escribir(t, filepath.Join(corpus, "x.md"), "# a ticket\n")
	escribir(t, filepath.Join(corpus, "corpus.tsv"), "file\tcheck\tready\tcanvas_flag\tmust_show\nx.md\t0\t0\tno\t-\n")
	// A fake herdr records any ping: on a failure there must be none.
	bin := filepath.Join(tmp, "bin")
	ping := filepath.Join(tmp, "ping.txt")
	escribir(t, filepath.Join(bin, "herdr"), "#!/bin/sh\necho \"$@\" >> "+ping+"\n")
	salida, canal := filepath.Join(tmp, "verificaciones"), filepath.Join(tmp, "canal")
	env := []string{
		"VERIFICAR_SALIDA=" + salida, "VERIFICAR_CANAL=" + canal, "VERIFICAR_CORPUS=" + corpus,
		"PATH=" + bin + string(os.PathListSeparator) + os.Getenv("PATH"),
	}
	out, code := ejecutar(t, tmp, env, "bash", filepath.Join(repoRaiz(t), "scripts/verificar-entrega.sh"), wt, "--atena")
	if code != 1 {
		t.Fatalf("exit %d, want 1 (something failed)\n%s", code, out)
	}
	dirs, _ := filepath.Glob(filepath.Join(salida, "*-fake-rama-"+sha))
	if len(dirs) != 1 {
		t.Fatalf("want one folder <date>-fake-rama-%s under %s, got %v\n%s", sha, salida, dirs, out)
	}
	leer := func(n string) string {
		b, err := os.ReadFile(filepath.Join(dirs[0], n))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	corpusTxt, tests, recibo := leer("corpus.txt"), leer("tests.txt"), leer("recibo.md")
	for _, want := range []string{"FAIL x.md", "check: exit 1, want 0", "check --ready: exit 1, want 0", "canvas: exit 1, want 0", "1 case(s): 0 passed, 1 failed"} {
		if !strings.Contains(corpusTxt, want) {
			t.Errorf("corpus.txt lacks %q:\n%s", want, corpusTxt)
		}
	}
	for _, want := range []string{"go vet: exit 0", "go test: exit 1", "--- FAIL: TestFalla"} {
		if !strings.Contains(tests, want) {
			t.Errorf("tests.txt lacks %q:\n%s", want, tests)
		}
	}
	for _, want := range []string{"FAIL", "fake/rama", sha, "fake delivery", "go test: exit 1", "1 failed"} {
		if !strings.Contains(recibo, want) {
			t.Errorf("recibo.md lacks %q:\n%s", want, recibo)
		}
	}
	// --atena: the receipt is in the channel, and there is no ping on a failure.
	enCanal, _ := filepath.Glob(filepath.Join(canal, "*-orq-verificacion-fake-rama.md"))
	if len(enCanal) != 1 {
		t.Fatalf("want one receipt in the channel, got %v", enCanal)
	}
	if b, _ := os.ReadFile(enCanal[0]); string(b) != recibo {
		t.Errorf("the channel's receipt differs from recibo.md")
	}
	if b, err := os.ReadFile(ping); err == nil {
		t.Errorf("pinged Atena on a failure: %s", b)
	}
}

func TestVerificarEntregaLlamadaErronea(t *testing.T) {
	script := filepath.Join(repoRaiz(t), "scripts/verificar-entrega.sh")
	for _, args := range [][]string{{}, {"--atena"}, {t.TempDir()}, {"/no/such/dir"}, {"a", "b"}} {
		if out, code := ejecutar(t, t.TempDir(), nil, "bash", append([]string{script}, args...)...); code != 2 {
			t.Errorf("%v: exit %d, want 2 (a wrong call)\n%s", args, code, out)
		}
	}
}

// TestVerificarEntregaNombraElCorpus: the receipt names the corpus it ran by its git tree hash, says
// whether the delivery's own copy (the one TestCorpus runs inside go test) is the same tree, and lists
// every corpus file and corpus.tsv row the delivery changed against its base (Atena, condition 3).
func TestVerificarEntregaNombraElCorpus(t *testing.T) {
	for _, h := range []string{"bash", "git", "go"} {
		if _, err := exec.LookPath(h); err != nil {
			t.Skipf("%s not on PATH", h)
		}
	}
	wt, _ := worktreeFalso(t)
	git := []string{"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t"}
	gitOK := func(args ...string) string {
		t.Helper()
		out, code := ejecutar(t, wt, git, "git", args...)
		if code != 0 {
			t.Fatalf("git %v: %s", args, out)
		}
		return strings.TrimSpace(out)
	}
	dir := filepath.Join(wt, "harness/testdata/corpus")
	escribir(t, filepath.Join(dir, "x.md"), "# a ticket\n")
	escribir(t, filepath.Join(dir, "corpus.tsv"), "file\tcheck\tready\tcanvas_flag\tmust_show\nx.md\t0\t0\tno\t-\n")
	gitOK("add", ".")
	gitOK("commit", "-q", "-m", "the base corpus")
	gitOK("branch", "fake/base")
	// The delivery weakens x.md's expectation and adds a case.
	escribir(t, filepath.Join(dir, "y.md"), "# another ticket\n")
	escribir(t, filepath.Join(dir, "corpus.tsv"), "file\tcheck\tready\tcanvas_flag\tmust_show\nx.md\t1\t1\tno\t-\ny.md\t0\t0\tno\t-\n")
	gitOK("add", ".")
	gitOK("commit", "-q", "-m", "the delivery changes the corpus")
	arbol := gitOK("rev-parse", "HEAD:harness/testdata/corpus")

	script := filepath.Join(repoRaiz(t), "scripts/verificar-entrega.sh")
	recibo := func(base string) string {
		t.Helper()
		salida := filepath.Join(t.TempDir(), "verificaciones")
		env := []string{"VERIFICAR_SALIDA=" + salida, "VERIFICAR_CORPUS=" + dir}
		out, code := ejecutar(t, t.TempDir(), env, "bash", script, wt, "--base", base)
		if code != 1 {
			t.Fatalf("--base %s: exit %d, want 1 (the fake orq fails)\n%s", base, code, out)
		}
		rs, _ := filepath.Glob(filepath.Join(salida, "*", "recibo.md"))
		if len(rs) != 1 {
			t.Fatalf("--base %s: want one recibo.md, got %v\n%s", base, rs, out)
		}
		b, err := os.ReadFile(rs[0])
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}

	r := recibo("fake/base")
	for _, want := range []string{
		"tree `" + arbol + "`",
		"same tree as the corpus this script ran",
		"git diff fake/base...HEAD -- harness/testdata/corpus",
		"M harness/testdata/corpus/corpus.tsv",
		"A harness/testdata/corpus/y.md",
		"-x.md\t0\t0\tno\t-",
		"+x.md\t1\t1\tno\t-",
		"+y.md\t0\t0\tno\t-",
	} {
		if !strings.Contains(r, want) {
			t.Errorf("receipt with --base fake/base lacks %q:\n%s", want, r)
		}
	}

	// Against its own branch the delivery changed nothing in the corpus, and the receipt says so.
	r = recibo("fake/rama")
	if !strings.Contains(r, "tree `"+arbol+"`") || !strings.Contains(r, "The delivery changed nothing in the corpus") {
		t.Errorf("receipt with --base fake/rama lacks the tree or \"changed nothing\":\n%s", r)
	}
	if strings.Contains(r, "+x.md") || strings.Contains(r, "A harness/testdata/corpus/y.md") {
		t.Errorf("receipt with --base fake/rama lists changes:\n%s", r)
	}
}
