package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"orq/internal/identidad"
	"orq/internal/orqdir"
	"orq/internal/panel"
)

// usoPanel is orq2's usage line for panel; orq 1.0.0's usage text does not have it.
const usoPanel = "  orq panel [--html RUTA] [--json]   tablero de solo lectura de .orq/: una tarjeta por slice, una columna\n" +
	"                                 por fase; --html escribe una página autónoma; --json imprime Mission Control (v1)\n"

func init() {
	comandos["panel"] = nil
}

// runPanel reads .orq/ without writing anything there and prints or writes the board.
func runPanel(args []string, stdout, crudo, stderr io.Writer) int {
	fs := flag.NewFlagSet("panel", flag.ContinueOnError)
	fs.SetOutput(stderr)
	html := fs.String("html", "", "write a self-contained page to this path")
	comoJSON := fs.Bool("json", false, "print the Mission Control view model (v1)")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "orq panel: argumento de más %q\n", fs.Arg(0))
		return 1
	}
	root, err := orqdir.Root() // read-only: orqdir.Dir would create .orq
	if err != nil {
		fmt.Fprintln(stderr, "orq: no estás dentro de un repositorio git")
		return 1
	}
	var model panel.ViewV1
	if *comoJSON {
		model, err = panel.Snapshot(root)
		if err != nil {
			fmt.Fprintf(stderr, "orq panel: %v\n", err)
			return 1
		}
	}
	var v panel.Vista
	if *html != "" || !*comoJSON {
		dir := filepath.Join(root, ".orq")
		if st, err := os.Lstat(dir); err != nil || !st.IsDir() {
			fmt.Fprintf(stderr, "orq panel: %s no tiene .orq/ (corre orq init)\n", root)
			return 1
		}
		f, _ := panel.Leer(dir)
		f.Binario, f.Slug = identidad.Nombre(), orqdir.Slug(root)
		v = panel.Construir(f, time.Now())
	}
	if *html != "" {
		raw, err := panel.HTML(v)
		if err == nil {
			err = os.WriteFile(*html, raw, 0o644)
		}
		if err != nil {
			fmt.Fprintf(stderr, "orq panel: %v\n", err)
			return 1
		}
		if !*comoJSON {
			fmt.Fprintf(stdout, "panel escrito: %s\n", *html)
		}
	}
	if *comoJSON {
		enc := json.NewEncoder(crudo)
		enc.SetIndent("", "  ")
		if err := enc.Encode(model); err != nil {
			fmt.Fprintf(stderr, "orq panel: %v\n", err)
			return 1
		}
		return 0
	}
	if *html == "" {
		panel.Texto(stdout, v)
	}
	return 0
}
