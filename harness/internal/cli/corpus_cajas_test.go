package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// `orq sandbox corpus` is how the verifier runs a candidate's orq on the corpus: the exits are the
// boxes' own, the page is read outside, and the result file is written by the trusted orq only. The
// fake candidate prints passing rows and tries to write the result file and the corpus: none of it
// counts, and a duplicate case is refused before anything runs.
func TestSandboxCorpus(t *testing.T) {
	if os.Getenv("ORQ_SIN_BWRAP") == "1" {
		t.Skip("ORQ_SIN_BWRAP=1")
	}
	dir := t.TempDir()
	corpus, bin, res := filepath.Join(dir, "corpus"), filepath.Join(dir, "bin"), filepath.Join(dir, "res")
	for _, d := range []string{corpus, bin, res} {
		os.MkdirAll(d, 0o755)
	}
	out := filepath.Join(res, "corpus.tsv")
	escribirT(t, filepath.Join(corpus, "a.md"), []byte("a"))
	escribirT(t, filepath.Join(corpus, "b.md"), []byte("b"))
	escribirT(t, filepath.Join(corpus, "corpus.tsv"), []byte("# comment\nfile\tcheck\tready\tcanvas_flag\tmust_show\n"+
		"a.md\t0\t0\tyes\tVISTO\nb.md\t0\t0\tno\tAUSENTE\n"))
	orq := filepath.Join(bin, "orq")
	escribirT(t, orq, []byte(`#!/bin/sh
printf 'a.md\t0\t0\t0\tno\t-\n'
echo forged > `+out+` 2>/dev/null
echo forged > `+filepath.Join(corpus, "corpus.tsv")+` 2>/dev/null
case "$2 $3" in
"check --ready") exit 4 ;;
"check "*) exit 3 ;;
esac
case "$3" in
*a.md) printf '<div class="suelto">VISTO' > "$5"; exit 0 ;;
*) ln -s `+filepath.Join(corpus, "a.md")+` "$5"; exit 7 ;;
esac
`))
	os.Chmod(orq, 0o755)
	var so, se bytes.Buffer
	if code := runSandbox([]string{"corpus", "--bin", orq, "--corpus", corpus, "--out", out}, nil, &so, &se); code != 0 {
		t.Fatalf("exit %d: %s", code, se.String())
	}
	got, _ := os.ReadFile(out)
	want := "a.md\t3\t4\t0\tyes\tyes\nb.md\t3\t4\t7\tno\tno\n"
	if string(got) != want {
		t.Fatalf("results:\n%q\nwant\n%q", got, want)
	}
	if raw, _ := os.ReadFile(filepath.Join(corpus, "corpus.tsv")); strings.Contains(string(raw), "forged") {
		t.Fatal("the candidate wrote the corpus")
	}
	// The result file is never overwritten, and a duplicate case is a bad corpus: exit 2.
	if code := runSandbox([]string{"corpus", "--bin", orq, "--corpus", corpus, "--out", out}, nil, &so, &se); code != 2 {
		t.Fatalf("an existing result file: exit %d, want 2", code)
	}
	escribirT(t, filepath.Join(corpus, "corpus.tsv"), []byte("file\tcheck\tready\tcanvas_flag\tmust_show\na.md\t0\t0\tno\t-\na.md\t1\t1\tno\t-\n"))
	se.Reset()
	otro := filepath.Join(res, "otro.tsv")
	if code := runSandbox([]string{"corpus", "--bin", orq, "--corpus", corpus, "--out", otro}, nil, &so, &se); code != 2 || !strings.Contains(se.String(), "duplicate case a.md") {
		t.Fatalf("a duplicate case: exit %d, %s", code, se.String())
	}
	if _, err := os.Stat(otro); err == nil {
		t.Fatal("a bad corpus leaves no result file")
	}
}

// A page left by an earlier call never counts as the canvas's page (Codex re-review): the check
// plants p.html with the flag and the hidden text, and canvas exits 0 without writing a page.
func TestSandboxCorpusPaginaPlantadaNoCuenta(t *testing.T) {
	if os.Getenv("ORQ_SIN_BWRAP") == "1" {
		t.Skip("ORQ_SIN_BWRAP=1")
	}
	dir := t.TempDir()
	corpus, bin, res := filepath.Join(dir, "corpus"), filepath.Join(dir, "bin"), filepath.Join(dir, "res")
	for _, d := range []string{corpus, bin, res} {
		os.MkdirAll(d, 0o755)
	}
	out := filepath.Join(res, "corpus.tsv")
	escribirT(t, filepath.Join(corpus, "a.md"), []byte("a"))
	escribirT(t, filepath.Join(corpus, "corpus.tsv"), []byte("file\tcheck\tready\tcanvas_flag\tmust_show\na.md\t0\t0\tyes\tVISTO\n"))
	orq := filepath.Join(bin, "orq")
	escribirT(t, orq, []byte(`#!/bin/sh
case "$2" in
check) printf '<div class="suelto">VISTO' > p.html; exit 0 ;;
canvas) exit 0 ;;
esac
`))
	os.Chmod(orq, 0o755)
	var so, se bytes.Buffer
	if code := runSandbox([]string{"corpus", "--bin", orq, "--corpus", corpus, "--out", out}, nil, &so, &se); code != 0 {
		t.Fatalf("exit %d: %s", code, se.String())
	}
	got, _ := os.ReadFile(out)
	if want := "a.md\t0\t0\t0\tno\tno\n"; string(got) != want {
		t.Fatalf("a planted page counted:\n%q\nwant\n%q", got, want)
	}
}
