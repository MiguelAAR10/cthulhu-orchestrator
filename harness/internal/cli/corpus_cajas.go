package cli

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"orq/internal/sandbox"
)

// runSandboxCorpus: `orq sandbox corpus --bin BIN --corpus DIR --out FILE`. The trusted orq runs every
// row of DIR/corpus.tsv with a candidate's orq (BIN) and writes what it saw to FILE, one line per case:
// file, check exit, check --ready exit, canvas exit, canvas flag (yes/no), must_show seen (yes/no/-).
// Each call of BIN runs in its own box (no network; BIN's folder and DIR read-only; a fresh folder of
// that case writable) with stdout and stderr thrown away; the exits are the boxes' own and the page is
// read here, a regular file only. Nothing of BIN reaches FILE, which is made here with O_EXCL.
// Exit 0 every case ran · 1 a box could not run · 2 a wrong call or a bad corpus.tsv (a duplicate case).
func runSandboxCorpus(args []string, stdout, stderr io.Writer) int {
	op := map[string]string{"--bin": "", "--corpus": "", "--out": ""}
	for i := 0; i < len(args); i++ {
		if _, ok := op[args[i]]; !ok || i+1 >= len(args) || args[i+1] == "" {
			fmt.Fprint(stderr, usoSandbox)
			return 2
		}
		v, err := filepath.Abs(args[i+1])
		if err != nil {
			fmt.Fprintf(stderr, "orq sandbox corpus: %v\n", err)
			return 2
		}
		op[args[i]] = v
		i++
	}
	for k, v := range op {
		if v == "" {
			fmt.Fprintf(stderr, "orq sandbox corpus: %s is required\n%s", k, usoSandbox)
			return 2
		}
	}
	casos, err := casosCorpus(filepath.Join(op["--corpus"], "corpus.tsv"))
	if err != nil {
		fmt.Fprintf(stderr, "orq sandbox corpus: %v\n", err)
		return 2
	}
	f, err := os.OpenFile(op["--out"], os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		fmt.Fprintf(stderr, "orq sandbox corpus: %v\n", err)
		return 2
	}
	defer f.Close()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	raiz, err := os.MkdirTemp("", "orq-corpus-")
	if err != nil {
		fmt.Fprintf(stderr, "orq sandbox corpus: %v\n", err)
		return 1
	}
	defer borrarDeCaja(raiz)
	w := bufio.NewWriter(f)
	for i, c := range casos {
		linea, err := correrCaso(ctx, op["--bin"], op["--corpus"], filepath.Join(raiz, fmt.Sprint(i)), c)
		if err != nil {
			fmt.Fprintf(stderr, "orq sandbox corpus: %s: %v\n", c.archivo, err)
			return 1
		}
		fmt.Fprintln(w, linea)
	}
	if err := w.Flush(); err != nil {
		fmt.Fprintf(stderr, "orq sandbox corpus: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "%d case(s) run\n", len(casos))
	return 0
}

type casoCorpus struct{ archivo, mustShow string }

// casosCorpus reads corpus.tsv the way TestCorpus does: a header, then file, check, ready, canvas_flag,
// must_show separated by tabs; blank lines and # lines are skipped. A file named twice is refused.
func casosCorpus(ruta string) ([]casoCorpus, error) {
	raw, err := os.ReadFile(ruta)
	if err != nil {
		return nil, err
	}
	var casos []casoCorpus
	vistos := map[string]int{}
	cabecera := false
	for n, l := range strings.Split(string(raw), "\n") {
		if strings.TrimSpace(l) == "" || strings.HasPrefix(l, "#") {
			continue
		}
		if !cabecera {
			cabecera = true
			continue
		}
		c := strings.SplitN(l, "\t", 5)
		if len(c) != 5 || c[0] == "" || strings.Contains(c[0], "/") {
			return nil, fmt.Errorf("corpus.tsv:%d: want file, check, ready, canvas_flag, must_show separated by tabs: %q", n+1, l)
		}
		if antes, ok := vistos[c[0]]; ok {
			return nil, fmt.Errorf("corpus.tsv:%d: duplicate case %s (first on line %d)", n+1, c[0], antes)
		}
		vistos[c[0]] = n + 1
		casos = append(casos, casoCorpus{c[0], c[4]})
	}
	if len(casos) == 0 {
		return nil, errors.New("corpus.tsv has no cases")
	}
	return casos, nil
}

// correrCaso runs one case's three calls, each in its own box, and returns its result line.
func correrCaso(ctx context.Context, bin, corpus, dir string, c casoCorpus) (string, error) {
	if err := os.Mkdir(dir, 0o700); err != nil {
		return "", err
	}
	ticket := filepath.Join(corpus, c.archivo)
	pagina := filepath.Join(dir, "p.html")
	var codigos [3]int
	for i, argv := range [][]string{{"ticket", "check", ticket}, {"ticket", "check", "--ready", ticket}, {"ticket", "canvas", ticket, "-o", pagina}} {
		s := sandbox.Spec{RO: []string{filepath.Dir(bin), corpus}, RW: []string{dir}, Cwd: dir, Env: map[string]string{
			"LANG": "C.UTF-8", "ORQ_STATE": filepath.Join(dir, ".estado"), "ORQ_LIMITS": filepath.Join(dir, ".limits.json"),
			"ORQ_WORKTREES": filepath.Join(dir, ".wt"), "ORQ_CONFIG": filepath.Join(dir, ".config.json"), "ORQ_SIN_DOC": "1"}}
		if i == 2 {
			// Only the canvas call may produce the page: drop whatever an earlier call left there.
			if err := os.RemoveAll(pagina); err != nil {
				return "", err
			}
		}
		cmd, err := sandbox.Command(ctx, s, append([]string{bin}, argv...)...)
		if err != nil {
			return "", err
		}
		if codigos[i], err = codigoSalida(cmd.Run()); err != nil {
			return "", err
		}
	}
	flag, vis := "no", "-"
	var html []byte
	if fi, err := os.Lstat(pagina); err == nil && fi.Mode().IsRegular() && fi.Size() <= 20<<20 {
		html, _ = os.ReadFile(pagina)
	}
	if bytes.Contains(html, []byte(marcaSuelto)) {
		flag = "yes"
	}
	if c.mustShow != "-" {
		vis = "no"
		if bytes.Contains(html, []byte(c.mustShow)) {
			vis = "yes"
		}
	}
	return fmt.Sprintf("%s\t%d\t%d\t%d\t%s\t%s", c.archivo, codigos[0], codigos[1], codigos[2], flag, vis), nil
}

// marcaSuelto is the box the page opens with when it holds text it could not place ("no supo ubicar").
const marcaSuelto = `<div class="suelto">`

// codigoSalida is the exit code of a finished box: its command's own, 128+N when killed by signal N.
func codigoSalida(err error) (int, error) {
	var ee *exec.ExitError
	switch {
	case err == nil:
		return 0, nil
	case errors.As(err, &ee):
		if st, ok := ee.Sys().(syscall.WaitStatus); ok && st.Signaled() {
			return 128 + int(st.Signal()), nil
		}
		return ee.ExitCode(), nil
	default:
		return 0, err
	}
}

// borrarDeCaja removes a folder boxes wrote in, after making its folders writable (a box can leave
// read-only ones). WalkDir never follows a link, and only real folders are chmodded.
func borrarDeCaja(raiz string) {
	filepath.WalkDir(raiz, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() {
			os.Chmod(p, 0o700)
		}
		return nil
	})
	os.RemoveAll(raiz)
}
