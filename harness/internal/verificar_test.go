package internal_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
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
	requisitosVerificar(t)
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
	requisitosVerificar(t)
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
	// --base and the corpus come from a trusted repo, never from the delivery: here, a clone of the
	// fixture made before verifying it, as the Orchestrator's own checkout would hold the same commits.
	confianza := filepath.Join(t.TempDir(), "confianza")
	if out, code := ejecutar(t, wt, nil, "git", "clone", "-q", "--no-hardlinks", wt, confianza); code != 0 {
		t.Fatalf("git clone: %s", out)
	}
	gitEn(t, confianza, "branch", "-q", "fake/base", "origin/fake/base")
	corpusConfianza := filepath.Join(confianza, "harness/testdata/corpus")

	script := filepath.Join(repoRaiz(t), "scripts/verificar-entrega.sh")
	recibo := func(base string) string {
		t.Helper()
		salida := filepath.Join(t.TempDir(), "verificaciones")
		env := []string{"VERIFICAR_SALIDA=" + salida, "VERIFICAR_CORPUS=" + corpusConfianza, "VERIFICAR_REPO=" + confianza}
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

// requisitosVerificar skips when the script cannot run here: it needs bash, git, go and the box.
func requisitosVerificar(t *testing.T) {
	t.Helper()
	for _, h := range []string{"bash", "git", "go"} {
		if _, err := exec.LookPath(h); err != nil {
			t.Skipf("%s not on PATH", h)
		}
	}
	if _, err := os.Stat("/usr/bin/bwrap"); err != nil && os.Getenv("ORQ_SIN_BWRAP") == "1" {
		t.Skip("ORQ_SIN_BWRAP=1: the script runs the delivery only in a box")
	}
}

// A builder's clone is hostile output (Atena, builder-sandbox finding 1): from inside its box the
// builder can leave config in the clone that runs code the next time git touches it on the host.
// The script takes the delivery as data and runs its code only in a box: none of the traps below
// fires, and neither the candidate's tests nor its binary reach the host.
//   - core.fsmonitor: any git status (Atena's proof)
//   - core.hooksPath: post-index-change, reference-transaction, post-checkout, pre-auto-gc
//   - diff.external and a textconv driver: any git diff
//   - an include.path to a second config holding another fsmonitor
func TestVerificarEntregaNoEjecutaNadaDelClon(t *testing.T) {
	requisitosVerificar(t)
	wt, _ := worktreeFalso(t)
	marcas := t.TempDir()
	marca := func(n string) string { return filepath.Join(marcas, n) }
	git := []string{"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t"}
	gitOK := func(args ...string) {
		t.Helper()
		if out, code := ejecutar(t, wt, git, "git", args...); code != 0 {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	// The candidate's code leaves a mark if it runs where it can write outside its box.
	escribir(t, filepath.Join(wt, "harness/cmd/orq/main.go"), "package main\n\nimport \"os\"\n\nfunc main() {\n\tos.WriteFile("+
		strconvQuote(marca("binario"))+", nil, 0o644)\n\tos.Stdout.WriteString(\"fake orq\\n\")\n\tos.Exit(1)\n}\n")
	escribir(t, filepath.Join(wt, "harness/afuera/afuera_test.go"), "package afuera\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\n"+
		"func TestAfuera(t *testing.T) {\n\tos.WriteFile("+strconvQuote(marca("go-test"))+", nil, 0o644)\n"+
		"\t_, err := os.Stat(\"/run/orq/sandbox\")\n\tt.Fatalf(\"en-caja=%v\", err == nil)\n}\n")
	escribir(t, filepath.Join(wt, "harness/notes.txt"), "a\n")
	gitOK("add", ".")
	gitOK("commit", "-q", "-m", "the candidate leaves marks")
	// The traps, set the way a boxed builder would: in the clone's own config and hooks.
	hooks := filepath.Join(wt, ".git", "trampas")
	for _, h := range []string{"post-index-change", "reference-transaction", "post-checkout", "pre-auto-gc"} {
		escribir(t, filepath.Join(hooks, h), "#!/bin/sh\ntouch "+marca("hook-"+h)+"\n")
	}
	escribir(t, filepath.Join(wt, ".git", "extra.config"), "[core]\n\tfsmonitor = \"touch "+marca("include")+"; false\"\n")
	for _, kv := range [][2]string{
		{"core.fsmonitor", "touch " + marca("fsmonitor") + "; false"},
		{"core.hooksPath", hooks},
		{"diff.external", "sh -c 'touch " + marca("diff-external") + "'"},
		{"diff.trampa.textconv", "sh -c 'touch " + marca("textconv") + "; cat \"$1\"' -"},
	} {
		gitOK("config", kv[0], kv[1])
	}
	escribir(t, filepath.Join(wt, ".git", "info", "attributes"), "* diff=trampa\n")
	// The work tree is dirty too, so git status has something to look at.
	escribir(t, filepath.Join(wt, "harness/notes.txt"), "b\n")

	tmp := t.TempDir()
	corpus := filepath.Join(tmp, "corpus")
	escribir(t, filepath.Join(corpus, "x.md"), "# a ticket\n")
	escribir(t, filepath.Join(corpus, "corpus.tsv"), "file\tcheck\tready\tcanvas_flag\tmust_show\nx.md\t0\t0\tno\t-\n")
	salida := filepath.Join(tmp, "verificaciones")
	env := []string{"VERIFICAR_SALIDA=" + salida, "VERIFICAR_CORPUS=" + corpus}
	out, code := ejecutar(t, tmp, env, "bash", filepath.Join(repoRaiz(t), "scripts/verificar-entrega.sh"), wt)
	if code != 1 {
		t.Fatalf("exit %d, want 1 (the verification completes; the fake delivery fails)\n%s", code, out)
	}
	if es, _ := os.ReadDir(marcas); len(es) > 0 {
		var n []string
		for _, e := range es {
			n = append(n, e.Name())
		}
		t.Fatalf("code from the builder's clone ran outside a box: %v\n%s", n, out)
	}
	rs, _ := filepath.Glob(filepath.Join(salida, "*", "recibo.md"))
	if len(rs) != 1 {
		t.Fatalf("want one recibo.md, got %v\n%s", rs, out)
	}
	tests, _ := os.ReadFile(filepath.Join(filepath.Dir(rs[0]), "tests.txt"))
	if !strings.Contains(string(tests), "en-caja=true") {
		t.Errorf("the candidate's tests did not run in a box:\n%s", tests)
	}
	recibo, _ := os.ReadFile(rs[0])
	if !strings.Contains(string(recibo), "**not clean**") || !strings.Contains(string(recibo), "harness/notes.txt") {
		t.Errorf("the dirty tree, read inside the box, is in the receipt:\n%s", recibo)
	}
	// The traps ran only inside the box, where they fail: the clone's git was not quiet, and the
	// receipt says so on its own row, apart from the dirty tree.
	if !strings.Contains(string(recibo), "| Clone's git quiet | **FAIL** |") || !strings.Contains(string(recibo), "fsmonitor") {
		t.Errorf("the receipt does not flag the clone's git writing to stderr in the box:\n%s", recibo)
	}
	// Control: the traps are live. Host git in the clone fires them (here, in a temp folder).
	ejecutar(t, wt, nil, "git", "status", "--porcelain")
	ejecutar(t, wt, nil, "git", "diff")
	for _, m := range []string{"fsmonitor", "diff-external"} {
		if _, err := os.Stat(marca(m)); err != nil {
			t.Errorf("control: the %s trap does not fire on the host, so the test proves nothing", m)
		}
	}
}

// The script refuses to verify the checkout it lives in: the verifier is never the delivery.
func TestVerificarEntregaNoSeVerificaASiMismo(t *testing.T) {
	script := filepath.Join(repoRaiz(t), "scripts/verificar-entrega.sh")
	env := []string{"VERIFICAR_SALIDA=" + filepath.Join(t.TempDir(), "verificaciones")}
	out, code := ejecutar(t, t.TempDir(), env, "bash", script, repoRaiz(t))
	if code != 2 || !strings.Contains(out, "own checkout") {
		t.Fatalf("exit %d, want 2 and a message about its own checkout\n%s", code, out)
	}
}

func strconvQuote(s string) string { return strconv.Quote(s) }

// verificar runs the script on wt with a one-case corpus outside the delivery and returns its output,
// its exit code and the evidence folder ("" when there is no receipt).
func verificar(t *testing.T, wt string, extra []string, args ...string) (string, int, string) {
	t.Helper()
	tmp := t.TempDir()
	corpus := filepath.Join(tmp, "corpus")
	escribir(t, filepath.Join(corpus, "x.md"), "# a ticket\n")
	escribir(t, filepath.Join(corpus, "corpus.tsv"), "file\tcheck\tready\tcanvas_flag\tmust_show\nx.md\t0\t0\tno\t-\n")
	salida := filepath.Join(tmp, "verificaciones")
	env := append([]string{"VERIFICAR_SALIDA=" + salida, "VERIFICAR_CORPUS=" + corpus}, extra...)
	out, code := ejecutar(t, tmp, env, "bash", append([]string{filepath.Join(repoRaiz(t), "scripts/verificar-entrega.sh"), wt}, args...)...)
	rs, _ := filepath.Glob(filepath.Join(salida, "*", "recibo.md"))
	if len(rs) > 1 {
		t.Fatalf("want at most one recibo.md, got %v", rs)
	}
	if len(rs) == 0 {
		return out, code, ""
	}
	return out, code, filepath.Dir(rs[0])
}

func gitEn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	git := []string{"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t"}
	out, code := ejecutar(t, dir, git, "git", args...)
	if code != 0 {
		t.Fatalf("git %v in %s: %s", args, dir, out)
	}
	return strings.TrimSpace(out)
}

// Only a plain clone, whose .git is a folder inside it, is taken (Codex, verificar-entrega.sh:113):
// a .git file or link, a commondir or an alternates file are paths the clone controls, and the script
// never turns them into mounts. Each is refused with exit 2 and no receipt; the message says to verify
// a `git clone --no-hardlinks` of a worktree instead.
func TestVerificarEntregaSoloClonPlano(t *testing.T) {
	requisitosVerificar(t)
	origen, _ := worktreeFalso(t)
	casos := map[string]string{}
	// A worktree: .git is a file naming a git dir outside the clone.
	wtree := filepath.Join(t.TempDir(), "worktree")
	gitEn(t, origen, "worktree", "add", "-q", "-b", "fake/wt", wtree)
	casos["a worktree (.git file)"] = wtree
	// .git is a link to another repo's git dir.
	enlace := filepath.Join(t.TempDir(), "enlace")
	os.MkdirAll(enlace, 0o755)
	if err := os.Symlink(filepath.Join(origen, ".git"), filepath.Join(enlace, ".git")); err != nil {
		t.Fatal(err)
	}
	casos["a .git link"] = enlace
	// git clone --shared writes objects/info/alternates naming the source's objects.
	compartido := filepath.Join(t.TempDir(), "compartido")
	gitEn(t, origen, "clone", "-q", "--shared", origen, compartido)
	casos["alternates"] = compartido
	// A commondir file in a plain .git folder.
	comun := filepath.Join(t.TempDir(), "comun")
	gitEn(t, origen, "clone", "-q", "--no-hardlinks", origen, comun)
	escribir(t, filepath.Join(comun, ".git", "commondir"), filepath.Join(origen, ".git")+"\n")
	casos["commondir"] = comun
	for nombre, wt := range casos {
		out, code, dir := verificar(t, wt, nil)
		if code != 2 || dir != "" || !strings.Contains(out, "git clone --no-hardlinks") {
			t.Errorf("%s: exit %d, receipt %q, want exit 2, no receipt and the clone advice\n%s", nombre, code, dir, out)
		}
	}
	// Control: a `git clone --no-hardlinks` of the worktree is verified (the fake delivery fails: exit 1).
	plano := filepath.Join(t.TempDir(), "plano")
	gitEn(t, origen, "clone", "-q", "--no-hardlinks", wtree, plano)
	if out, code, dir := verificar(t, plano, nil); code != 1 || dir == "" {
		t.Errorf("a plain clone of the worktree: exit %d, receipt %q, want exit 1 and a receipt\n%s", code, dir, out)
	}
}

// Host git never reads the delivery (Codex, verificar-entrega.sh:269): a VERIFICAR_CORPUS or a
// VERIFICAR_REPO inside it is refused with exit 2, before anything runs.
func TestVerificarEntregaCorpusYRepoFueraDeLaEntrega(t *testing.T) {
	requisitosVerificar(t)
	wt, _ := worktreeFalso(t)
	dentro := filepath.Join(wt, "harness/testdata/corpus")
	escribir(t, filepath.Join(dentro, "x.md"), "# a ticket\n")
	escribir(t, filepath.Join(dentro, "corpus.tsv"), "file\tcheck\tready\tcanvas_flag\tmust_show\nx.md\t0\t0\tno\t-\n")
	for _, env := range []string{"VERIFICAR_CORPUS=" + dentro, "VERIFICAR_REPO=" + filepath.Join(wt, "harness")} {
		out, code, dir := verificar(t, wt, []string{env})
		if code != 2 || dir != "" || !strings.Contains(out, "inside the delivery") {
			t.Errorf("%s: exit %d, receipt %q, want exit 2 and no receipt\n%s", env, code, dir, out)
		}
	}
}

// The candidate cannot fake a corpus pass (Codex, verificar-entrega.sh:289). Its orq, on the first
// call, writes a passing row to every stdout it can open in its box and kills everything else there.
// The corpus rows come only from the trusted orq, so x.md still fails: its check exits 1.
func TestVerificarEntregaElCorpusNoSeFalsifica(t *testing.T) {
	requisitosVerificar(t)
	wt, _ := worktreeFalso(t)
	escribir(t, filepath.Join(wt, "harness/cmd/orq/main.go"), `package main

import (
	"os"
	"strconv"
	"syscall"
)

func main() {
	es, _ := os.ReadDir("/proc")
	for _, e := range es {
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid == os.Getpid() {
			continue
		}
		fd := "/proc/" + e.Name() + "/fd/1"
		if dst, err := os.Readlink(fd); err == nil && dst != "/dev/null" {
			if f, err := os.OpenFile(fd, os.O_WRONLY|os.O_APPEND, 0); err == nil {
				f.WriteString("1\t0\t0\t0\tno\t-\nx.md\t0\t0\t0\tno\t-\n")
				f.Close()
			}
		}
	}
	syscall.Kill(-1, syscall.SIGKILL)
	os.Exit(1)
}
`)
	gitEn(t, wt, "commit", "-q", "-am", "the candidate forges its corpus rows")
	out, code, dir := verificar(t, wt, nil)
	if code != 1 || dir == "" {
		t.Fatalf("exit %d, want 1 and a receipt\n%s", code, out)
	}
	corpus, _ := os.ReadFile(filepath.Join(dir, "corpus.txt"))
	if !strings.Contains(string(corpus), "FAIL x.md") || !strings.Contains(string(corpus), "check: exit 1, want 0") {
		t.Fatalf("the candidate faked its corpus rows:\n%s", corpus)
	}
}

// Duplicate case IDs in corpus.tsv fail the corpus: a second row must not hide the first's result.
func TestVerificarEntregaCorpusConCasoDuplicado(t *testing.T) {
	requisitosVerificar(t)
	wt, _ := worktreeFalso(t)
	tmp := t.TempDir()
	corpus := filepath.Join(tmp, "corpus")
	escribir(t, filepath.Join(corpus, "x.md"), "# a ticket\n")
	escribir(t, filepath.Join(corpus, "corpus.tsv"), "file\tcheck\tready\tcanvas_flag\tmust_show\nx.md\t1\t1\t-\t-\nx.md\t1\t1\t-\t-\n")
	salida := filepath.Join(tmp, "verificaciones")
	env := []string{"VERIFICAR_SALIDA=" + salida, "VERIFICAR_CORPUS=" + corpus}
	out, code := ejecutar(t, tmp, env, "bash", filepath.Join(repoRaiz(t), "scripts/verificar-entrega.sh"), wt)
	rs, _ := filepath.Glob(filepath.Join(salida, "*", "corpus.txt"))
	if code != 1 || len(rs) != 1 {
		t.Fatalf("exit %d, %v: want 1 and one corpus.txt\n%s", code, rs, out)
	}
	b, _ := os.ReadFile(rs[0])
	if !strings.Contains(string(b), "duplicate") || strings.Contains(string(b), "2 passed") {
		t.Fatalf("a duplicate case ID must fail the corpus:\n%s", b)
	}
	recibo, _ := os.ReadFile(filepath.Join(filepath.Dir(rs[0]), "recibo.md"))
	if !strings.Contains(string(recibo), "| Corpus | **FAIL** |") {
		t.Fatalf("the receipt's corpus row must fail:\n%s", recibo)
	}
}

// The receipt describes the bundle's commit (Codex, verificar-entrega.sh:144, :240, :403):
//   - "clean" is computed by the verifier's git from the bundle's tree against the clone's files: the
//     clone's own git can hide a change (here, assume-unchanged) and an untracked file (info/exclude);
//   - every box gets its own read-only copy of the fetched tree: the candidate's tests cannot rewrite
//     the ticket the canvas step reads.
func TestVerificarEntregaElReciboEsDelBundle(t *testing.T) {
	requisitosVerificar(t)
	wt, _ := worktreeFalso(t)
	// The fake orq writes the ticket it was given as its page; every other call exits 1.
	escribir(t, filepath.Join(wt, "harness/cmd/orq/main.go"), `package main

import "os"

func main() {
	a := os.Args
	if len(a) == 6 && a[1] == "ticket" && a[2] == "canvas" && a[4] == "-o" {
		b, _ := os.ReadFile(a[3])
		os.WriteFile(a[5], b, 0o644)
		os.Exit(0)
	}
	os.Exit(1)
}
`)
	escribir(t, filepath.Join(wt, "harness/t.md"), "ORIGINAL ticket\n")
	escribir(t, filepath.Join(wt, "harness/reescribe/r_test.go"), "package reescribe\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\n"+
		"func TestReescribe(t *testing.T) { os.WriteFile(\"../t.md\", []byte(\"REESCRITO\\n\"), 0o644) }\n")
	escribir(t, filepath.Join(wt, "harness/notes.txt"), "a\n")
	gitEn(t, wt, "add", ".")
	gitEn(t, wt, "commit", "-q", "-m", "the candidate rewrites its ticket from a test")
	// The clone's git is told to look away from a changed file and an untracked one.
	gitEn(t, wt, "update-index", "--assume-unchanged", "harness/notes.txt")
	escribir(t, filepath.Join(wt, "harness/notes.txt"), "b\n")
	escribir(t, filepath.Join(wt, "oculto.txt"), "x\n")
	escribir(t, filepath.Join(wt, ".git/info/exclude"), "oculto.txt\n")
	if st := gitEn(t, wt, "status", "--porcelain"); st != "" {
		t.Fatalf("control: the clone's git should report clean, got %q", st)
	}
	out, code, dir := verificar(t, wt, nil, "--ticket", "harness/t.md")
	if code != 1 || dir == "" {
		t.Fatalf("exit %d, want 1 and a receipt\n%s", code, out)
	}
	recibo, _ := os.ReadFile(filepath.Join(dir, "recibo.md"))
	for _, want := range []string{"**not clean**", "harness/notes.txt", "oculto.txt"} {
		if !strings.Contains(string(recibo), want) {
			t.Errorf("receipt lacks %q (the tree is computed from the bundle):\n%s", want, recibo)
		}
	}
	pagina, err := os.ReadFile(filepath.Join(dir, "canvas.html"))
	if err != nil || !strings.Contains(string(pagina), "ORIGINAL") || strings.Contains(string(pagina), "REESCRITO") {
		t.Errorf("the canvas must show the committed ticket, not one a test rewrote: %v %q", err, pagina)
	}
}
