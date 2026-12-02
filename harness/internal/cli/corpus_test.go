package cli

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The regression corpus, harness/testdata/corpus: one ticket per attack or control case found so far
// (Atena's evaluations and the Orchestrator's own verifications), and corpus.tsv with what each must
// do today. Every row runs through the same code paths as `orq ticket check`, `orq ticket check
// --ready` and `orq ticket canvas`. A new attack is one file plus one row; see scripts/README-verificar.md.

// marcaSuelto is the box the page opens with when it holds text it could not place ("no supo ubicar").
const marcaSuelto = `<div class="suelto">`

type filaCorpus struct {
	linea      int
	archivo    string
	check      int
	ready      int
	canvasFlag string // yes, no, or - when the ceremony gets no page (canvas exits 1)
	mustShow   string // a substring of the page's HTML (as escaped there), or -
}

func dirCorpus(t *testing.T) string {
	t.Helper()
	return fuente(t, "../../testdata/corpus")
}

// leerCorpus parses corpus.tsv: a header line, then file, check, ready, canvas_flag, must_show,
// separated by tabs. Blank lines and lines starting with # are skipped.
func leerCorpus(t *testing.T, dir string) []filaCorpus {
	t.Helper()
	f, err := os.Open(filepath.Join(dir, "corpus.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var filas []filaCorpus
	sc := bufio.NewScanner(f)
	n, cabecera := 0, false
	for sc.Scan() {
		n++
		l := sc.Text()
		if strings.TrimSpace(l) == "" || strings.HasPrefix(l, "#") {
			continue
		}
		c := strings.Split(l, "\t")
		if !cabecera {
			if l != "file\tcheck\tready\tcanvas_flag\tmust_show" {
				t.Fatalf("corpus.tsv:%d: header %q, want file, check, ready, canvas_flag, must_show (tabs)", n, l)
			}
			cabecera = true
			continue
		}
		if len(c) != 5 {
			t.Fatalf("corpus.tsv:%d: %d columns, want 5 separated by tabs: %q", n, len(c), l)
		}
		check, err1 := strconv.Atoi(c[1])
		ready, err2 := strconv.Atoi(c[2])
		if err1 != nil || err2 != nil {
			t.Fatalf("corpus.tsv:%d: check and ready are exit codes: %q", n, l)
		}
		if c[3] != "yes" && c[3] != "no" && c[3] != "-" {
			t.Fatalf("corpus.tsv:%d: canvas_flag is yes, no or -: %q", n, c[3])
		}
		if c[4] == "" {
			t.Fatalf("corpus.tsv:%d: must_show is a substring or -", n)
		}
		filas = append(filas, filaCorpus{n, c[0], check, ready, c[3], c[4]})
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if len(filas) == 0 {
		t.Fatal("corpus.tsv has no rows")
	}
	return filas
}

// comprobarFila runs one row and returns what differs from its expectation, empty when it holds.
func comprobarFila(t *testing.T, dir string, f filaCorpus) []string {
	t.Helper()
	ruta := filepath.Join(dir, f.archivo)
	var malo []string
	if _, _, code := run(t, "ticket", "check", ruta); code != f.check {
		malo = append(malo, fmt.Sprintf("check: exit %d, want %d", code, f.check))
	}
	if _, _, code := run(t, "ticket", "check", "--ready", ruta); code != f.ready {
		malo = append(malo, fmt.Sprintf("check --ready: exit %d, want %d", code, f.ready))
	}
	pagina := filepath.Join(t.TempDir(), "canvas.html")
	_, errs, code := run(t, "ticket", "canvas", ruta, "-o", pagina)
	if f.canvasFlag == "-" {
		if code != 1 {
			malo = append(malo, fmt.Sprintf("canvas: exit %d, want 1 (no page for this ceremony)", code))
		}
		return malo
	}
	if code != 0 {
		return append(malo, fmt.Sprintf("canvas: exit %d, want 0: %s", code, strings.TrimSpace(errs)))
	}
	html, err := os.ReadFile(pagina)
	if err != nil {
		return append(malo, "canvas: "+err.Error())
	}
	if got := bytes.Contains(html, []byte(marcaSuelto)); got != (f.canvasFlag == "yes") {
		malo = append(malo, fmt.Sprintf("canvas_flag: box %q shown=%v, want %s", marcaSuelto, got, f.canvasFlag))
	}
	if f.mustShow != "-" && !bytes.Contains(html, []byte(f.mustShow)) {
		malo = append(malo, fmt.Sprintf("must_show: %q is not on the page", f.mustShow))
	}
	return malo
}

func TestCorpus(t *testing.T) {
	dir := dirCorpus(t)
	filas := leerCorpus(t, dir)
	// The manifest and the folder agree: every ticket has exactly one row and every row a ticket.
	vistos := map[string]bool{}
	for _, f := range filas {
		if vistos[f.archivo] {
			t.Errorf("corpus.tsv:%d: %s has two rows", f.linea, f.archivo)
		}
		vistos[f.archivo] = true
	}
	mds, _ := filepath.Glob(filepath.Join(dir, "*.md"))
	for _, m := range mds {
		if !vistos[filepath.Base(m)] {
			t.Errorf("%s has no row in corpus.tsv", filepath.Base(m))
		}
	}
	// No two cases are the same bytes: a copy tests nothing new and inflates the count.
	porHash := map[[32]byte]string{}
	for _, m := range mds {
		raw, err := os.ReadFile(m)
		if err != nil {
			t.Fatal(err)
		}
		h := sha256.Sum256(raw)
		if otro, ok := porHash[h]; ok {
			t.Errorf("%s is byte-identical to %s: keep one", filepath.Base(m), otro)
		}
		porHash[h] = filepath.Base(m)
	}
	for _, f := range filas {
		t.Run(strings.TrimSuffix(f.archivo, ".md"), func(t *testing.T) {
			if _, err := os.Stat(filepath.Join(dir, f.archivo)); err != nil {
				t.Fatalf("corpus.tsv:%d: %v", f.linea, err)
			}
			for _, m := range comprobarFila(t, dir, f) {
				t.Errorf("corpus.tsv:%d %s: %s", f.linea, f.archivo, m)
			}
		})
	}
}

// A checker that never fails proves nothing: a row with a wrong expectation in each column is caught.
func TestCorpusDetectaExpectativaFalsa(t *testing.T) {
	dir := dirCorpus(t)
	var base *filaCorpus
	for _, f := range leerCorpus(t, dir) {
		if f.canvasFlag != "-" && f.mustShow != "-" {
			base = &f
			break
		}
	}
	if base == nil {
		t.Fatal("the corpus has no row with a page and a must_show")
	}
	if m := comprobarFila(t, dir, *base); len(m) != 0 {
		t.Fatalf("base row %s fails: %v", base.archivo, m)
	}
	opuesto := map[string]string{"yes": "no", "no": "yes"}
	falsas := []struct {
		nombre string
		fila   filaCorpus
		nombra string // what the one mismatch must start with
	}{
		{"check", filaCorpus{archivo: base.archivo, check: base.check + 1, ready: base.ready, canvasFlag: base.canvasFlag, mustShow: base.mustShow}, "check: "},
		{"ready", filaCorpus{archivo: base.archivo, check: base.check, ready: base.ready + 1, canvasFlag: base.canvasFlag, mustShow: base.mustShow}, "check --ready: "},
		{"canvas_flag", filaCorpus{archivo: base.archivo, check: base.check, ready: base.ready, canvasFlag: opuesto[base.canvasFlag], mustShow: base.mustShow}, "canvas_flag: "},
		{"no page", filaCorpus{archivo: base.archivo, check: base.check, ready: base.ready, canvasFlag: "-", mustShow: base.mustShow}, "canvas: exit 0, want 1"},
		{"must_show", filaCorpus{archivo: base.archivo, check: base.check, ready: base.ready, canvasFlag: base.canvasFlag, mustShow: "text that is on no page 7f3a"}, "must_show: "},
	}
	for _, c := range falsas {
		if m := comprobarFila(t, dir, c.fila); len(m) != 1 || !strings.HasPrefix(m[0], c.nombra) {
			t.Errorf("wrong %s: got %q, want exactly one mismatch starting %q", c.nombre, m, c.nombra)
		}
	}
}
