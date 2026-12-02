package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"orq/internal/config"
	"orq/internal/orqdir"
	"orq/internal/ticket"
)

const usoCanvas = `usage: orq ticket canvas TICKET.md [-o OUT.html]
         one local HTML page in Spanish for the Owner, generated from the ticket (never edited by hand)
         exit 0 written (to OUT.html, or stdout) · 1 the ceremony gets no canvas (a fix, an answer) · 2 unreadable input or a wrong call
         SOURCE_DATE_EPOCH, when set, is the generation time the footer shows (same ticket and time: same bytes)`

// runCanvas projects a ticket into the Owner's page. It reads the ticket and the Owner from the config,
// runs the same check as `orq ticket check`, and writes only OUT.html.
func runCanvas(args []string, stdout, stderr io.Writer) int {
	ruta, salida := "", ""
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "-o" && i+1 < len(args) && salida == "":
			i++
			salida = args[i]
		case len(a) > 0 && a[0] == '-' || ruta != "":
			fmt.Fprintln(stderr, usoCanvas)
			return 2
		default:
			ruta = a
		}
	}
	if ruta == "" {
		fmt.Fprintln(stderr, usoCanvas)
		return 2
	}
	ahora, err := horaCanvas()
	if err != nil {
		fmt.Fprintf(stderr, "orq ticket canvas: %v\n", err)
		return 2
	}
	raw, err := leerTicket(ruta)
	if err != nil {
		fmt.Fprintf(stderr, "orq ticket canvas: %v\n", err)
		return 2
	}
	root, _ := orqdir.Root()
	owner, errOwner := config.Owner(root)
	r := ticket.Check(string(raw), ticket.Opciones{Owner: owner})
	if r.Estado == "approved" && errOwner != nil {
		fmt.Fprintf(stderr, "orq ticket canvas: cannot read who the Owner is, so --ready cannot be told: %v\n", errOwner)
		return 2
	}
	pagina, err := ticket.Canvas(string(raw), r, ruta, ahora)
	switch {
	case errors.Is(err, ticket.ErrSinCanvas):
		fmt.Fprintf(stderr, "orq ticket canvas: %s: %v\n", ruta, err)
		return 1
	case err != nil:
		fmt.Fprintf(stderr, "orq ticket canvas: %v\n", err)
		return 2
	}
	if salida == "" {
		stdout.Write(pagina)
		return 0
	}
	if err := escribirAtomico(salida, pagina); err != nil {
		fmt.Fprintf(stderr, "orq ticket canvas: %v\n", err)
		return 2
	}
	fmt.Fprintf(stdout, "canvas: %s · status %s · revision %s\n", salida, r.Estado, r.Revision)
	return 0
}

// horaCanvas is the generation time: SOURCE_DATE_EPOCH when set (reproducible pages), else now.
func horaCanvas() (time.Time, error) {
	v, ok := os.LookupEnv("SOURCE_DATE_EPOCH")
	if !ok || v == "" {
		return time.Now(), nil
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return time.Time{}, fmt.Errorf("SOURCE_DATE_EPOCH %q is not a Unix time in seconds", v)
	}
	return time.Unix(n, 0).UTC(), nil
}

// escribirAtomico writes a temp file next to ruta and renames it over ruta: a reader never sees half a page.
func escribirAtomico(ruta string, b []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(ruta), "."+filepath.Base(ruta)+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), ruta)
}
