package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"orq/internal/app"
	"orq/internal/vida"
)

const usoVida = "uso: orq vida registrar NOMBRE --panel ID --proposito \"...\" --para-owner \"lo que hace para el Owner\" [--cwd DIR] [--transcripts DIR] | cerrar NOMBRE | ver | arranque [--forzar] | vigilar [--cada 5m]"

func runVida(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		args = []string{"ver"}
	}
	e, err := app.EntornoVida()
	if err != nil {
		fmt.Fprintln(stderr, "orq vida:", err)
		return 1
	}
	switch args[0] {
	case "registrar":
		return vidaRegistrar(e, args[1:], stdout, stderr)
	case "cerrar":
		if len(args) != 2 {
			fmt.Fprintln(stderr, usoVida)
			return 1
		}
		if err := vida.Cerrar(e, args[1]); err != nil {
			fmt.Fprintln(stderr, "orq vida:", err)
			return 1
		}
		fmt.Fprintf(stdout, "closed on purpose: %s (no longer checked)\n", args[1])
		return 0
	case "ver":
		return vidaVer(e, stdout, stderr)
	case "arranque":
		fs := flag.NewFlagSet("vida arranque", flag.ContinueOnError)
		fs.SetOutput(stderr)
		forzar := fs.Bool("forzar", false, "run even if this boot was already checked")
		if fs.Parse(args[1:]) != nil || fs.NArg() != 0 {
			fmt.Fprintln(stderr, usoVida)
			return 1
		}
		return vidaArranque(e, *forzar, stdout, stderr)
	case "vigilar":
		fs := flag.NewFlagSet("vida vigilar", flag.ContinueOnError)
		fs.SetOutput(stderr)
		cada := fs.Duration("cada", 0, "repeat every D (one instance per machine); 0 = one pass")
		if fs.Parse(args[1:]) != nil || fs.NArg() != 0 || *cada < 0 {
			fmt.Fprintln(stderr, usoVida)
			return 1
		}
		return vidaVigilar(e, *cada, stdout, stderr)
	}
	fmt.Fprintln(stderr, usoVida)
	return 1
}

func vidaRegistrar(e vida.Entorno, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "" || args[0][0] == '-' {
		fmt.Fprintln(stderr, usoVida)
		return 1
	}
	nombre := args[0]
	fs := flag.NewFlagSet("vida registrar", flag.ContinueOnError)
	fs.SetOutput(stderr)
	panel := fs.String("panel", "", "the session's Herdr pane id (required)")
	proposito := fs.String("proposito", "", "what the session is for (required)")
	paraOwner := fs.String("para-owner", "", "what the session does for the Owner, a short Spanish phrase his notices name it by (required)")
	cwd := fs.String("cwd", "", "the session's directory (default: the pane's cwd in Herdr)")
	transcripts := fs.String("transcripts", "", "its Claude transcript directory (default: from cwd and CLAUDE_CONFIG_DIR)")
	if fs.Parse(args[1:]) != nil || fs.NArg() != 0 || *panel == "" || *proposito == "" {
		fmt.Fprintln(stderr, usoVida)
		return 1
	}
	// Without it the Owner's notices would name the session by its technical purpose.
	if *paraOwner == "" {
		fmt.Fprintln(stderr, "orq vida: --para-owner is required: what the session does for the Owner, in Spanish (e.g. --para-owner \"la verificación automática\")")
		fmt.Fprintln(stderr, usoVida)
		return 1
	}
	// The pane must exist in Herdr now: a record that is wrong from its first second would cry wolf.
	paneles, err := e.Herdr.Paneles(context.Background())
	if err != nil {
		fmt.Fprintln(stderr, "orq vida: cannot check the pane in Herdr:", err)
		return 1
	}
	var cwdPanel string
	encontrado := false
	for _, p := range paneles {
		if p.ID == *panel {
			encontrado, cwdPanel = true, p.Cwd
		}
	}
	if !encontrado {
		fmt.Fprintf(stderr, "orq vida: Herdr shows no pane %s (herdr pane list)\n", *panel)
		return 1
	}
	if *cwd == "" {
		*cwd = cwdPanel
	}
	if *transcripts == "" {
		cfg := os.Getenv("CLAUDE_CONFIG_DIR")
		if cfg == "" {
			home, _ := os.UserHomeDir()
			cfg = filepath.Join(home, ".claude")
		}
		*transcripts = vida.DirTranscripts(cfg, *cwd)
	}
	r := vida.Registro{Nombre: nombre, Panel: *panel, Cwd: *cwd, Proposito: *proposito, ParaOwner: *paraOwner, Transcripts: *transcripts}
	if err := vida.Registrar(e, r); err != nil {
		fmt.Fprintln(stderr, "orq vida:", err)
		return 1
	}
	fmt.Fprintf(stdout, "recorded %s: pane %s, cwd %s\n  transcripts: %s\n", nombre, *panel, *cwd, *transcripts)
	if _, err := os.Stat(*transcripts); err != nil {
		fmt.Fprintln(stdout, "  (that directory does not exist yet: Claude creates it with the first message; check with orq vida ver)")
	}
	return 0
}

func vidaVer(e vida.Entorno, stdout, stderr io.Writer) int {
	vs, errH, err := vida.Mirar(e)
	if err != nil {
		fmt.Fprintln(stderr, "orq vida:", err)
		return 1
	}
	if errH != nil {
		fmt.Fprintln(stdout, "Herdr could not be read:", errH)
	}
	fmt.Fprintf(stdout, "records: %s (%d)\n", filepath.Join(e.Raiz, vida.DirVivos), len(vs))
	ahora := e.Ahora()
	for _, v := range vs {
		estado := "pane gone"
		switch {
		case errH != nil:
			estado = "unknown"
		case v.Panel != nil && v.Panel.Agente == "":
			estado = "no agent"
		case v.Panel != nil:
			estado = v.Panel.Estado
		}
		escrito := "transcript: none yet"
		if !v.Ultima.IsZero() {
			escrito = fmt.Sprintf("transcript: %s ago", ahora.Sub(v.Ultima).Round(time.Second))
		}
		fmt.Fprintf(stdout, "  %-24s %-10s %-10s %s · %s\n", v.Registro.Nombre, v.Registro.Panel, estado, escrito, v.Registro.Proposito)
	}
	return 0
}

func vidaArranque(e vida.Entorno, forzar bool, stdout, stderr io.Writer) int {
	inf, err := vida.RevisarArranque(e, forzar)
	if inf.YaRevisado {
		fmt.Fprintf(stdout, "boot %s already checked (--forzar to run again); report: %s\n", e.ArranqueID, inf.Reporte)
		return 0
	}
	if err == nil || inf.AvisoErr != nil { // the check ran and its report was written
		fmt.Fprintf(stdout, "recorded: %d · did not come back: %d · report: %s\n", inf.Registrados, len(inf.NoVolvieron), inf.Reporte)
		for _, h := range inf.NoVolvieron {
			fmt.Fprintf(stdout, "  %s (pane %s): %s\n", h.Registro.Nombre, h.Registro.Panel, h.Motivo)
		}
	}
	if err != nil {
		fmt.Fprintln(stderr, "orq vida:", err)
		return 1
	}
	if len(inf.NoVolvieron) > 0 {
		return 3
	}
	return 0
}

func vidaVigilar(e vida.Entorno, cada time.Duration, stdout, stderr io.Writer) int {
	pasada := func() int {
		st, err := vida.Vigilar(e)
		for _, h := range st {
			fmt.Fprintf(stdout, "%s %s: %s (pane %s): %s → %s\n", e.Ahora().Format(time.DateTime), h.Tipo, h.Registro.Nombre, h.Registro.Panel, h.Motivo, h.Destino)
		}
		if err != nil {
			fmt.Fprintf(stderr, "%s orq vida: %v\n", e.Ahora().Format(time.DateTime), err)
			return 1
		}
		return 0
	}
	if cada == 0 {
		return pasada()
	}
	// One watcher per machine: every new shell may try to start one.
	if err := os.MkdirAll(e.Raiz, 0o755); err != nil {
		fmt.Fprintln(stderr, "orq vida:", err)
		return 1
	}
	f, err := os.OpenFile(filepath.Join(e.Raiz, "vida-vigilar.lock"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		fmt.Fprintln(stderr, "orq vida:", err)
		return 1
	}
	defer f.Close()
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		fmt.Fprintln(stdout, "a watcher is already running on this machine")
		return 0
	}
	fmt.Fprintf(stdout, "%s watching for deaths, blocks and stalls every %s (pid %d)\n", e.Ahora().Format(time.DateTime), cada, os.Getpid())
	for {
		pasada()
		time.Sleep(cada)
	}
}
