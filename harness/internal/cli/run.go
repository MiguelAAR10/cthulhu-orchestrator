package cli

import (
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"time"

	"orq/internal/app"
	"orq/internal/identidad"
	"orq/internal/vida"
)

const usoRun = `uso: orq2 run --ticket NN --attempt K --role build|review|exam|scout|plan --provider codex|agy|grok|claude --worktree DIR --log RUTA [--box] [--heavy test|build|browser [--critical]] -- ORDEN ARGS...
     orq2 run list
     orq2 run cancel OP
     orq2 run answer OP --by planner|owner --file RUTA
Heavy runs share one slot per life root and wait up to 10 minutes. Critical waiters go first.
Admission, budget and branch locks cover only runs started through orq2 run. Other launches are neither counted nor stopped. The gate hook is not installed.
`

const resumenRun = "  orq2 run --help                supervise, list, cancel or answer a headless run\n"

// commandRouter contains the existing commands and their worker guard.
type commandRouter struct{}

// Run dispatches headless commands and delegates the other commands to commandRouter.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if identidad.EsOrq2() && len(args) > 0 {
		switch args[0] {
		case "run":
			return runHeadless(args[1:], stdin, stdout, stderr)
		}
		if (args[0] == "life" || args[0] == "vida") && (len(args) == 1 || (len(args) == 2 && args[1] == "ver")) {
			return runLifeView(stdout, stderr)
		}
	}
	return (commandRouter{}).Run(args, stdin, stdout, stderr)
}

func runHeadless(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 1 && slices.Contains([]string{"--help", "-h"}, args[0]) {
		fmt.Fprint(stdout, usoRun)
		return 0
	}
	if len(args) == 0 {
		fmt.Fprint(stderr, usoRun)
		return 2
	}
	if args[0] != "list" {
		if who := comoWorker(); who != "" {
			return runError(stderr, fmt.Errorf("refused checkout: orq2 run cannot change state %s", who))
		}
	}
	switch args[0] {
	case "list":
		if len(args) == 1 {
			return listHeadless(stdout, stderr)
		}
	case "cancel":
		if len(args) == 2 && args[1] != "" {
			result, err := app.CancelRun(args[1])
			if err != nil {
				return runError(stderr, err)
			}
			fmt.Fprintln(stdout, result)
			return 0
		}
	case "answer":
		return answerHeadless(args[1:], stderr)
	default:
		spec, ok := parseRun(args)
		if ok {
			spec.Resolve = resolveBuildContext
			code, err := app.RunAgent(spec, stdin, stdout, stderr)
			if err != nil {
				fmt.Fprintln(stderr, err)
				if code == 0 {
					return 1
				}
			}
			return code
		}
	}
	fmt.Fprint(stderr, usoRun)
	return 2
}

func runError(stderr io.Writer, err error) int {
	fmt.Fprintln(stderr, err)
	return 1
}

func parseRun(args []string) (app.RunSpec, bool) {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var spec app.RunSpec
	fs.StringVar(&spec.Ticket, "ticket", "", "")
	fs.IntVar(&spec.Attempt, "attempt", 0, "")
	fs.StringVar(&spec.Role, "role", "", "")
	fs.StringVar(&spec.Provider, "provider", "", "")
	fs.StringVar(&spec.Worktree, "worktree", "", "")
	fs.StringVar(&spec.Log, "log", "", "")
	fs.BoolVar(&spec.Box, "box", false, "")
	fs.Func("heavy", "", func(kind string) error {
		if !slices.Contains([]string{"test", "build", "browser"}, kind) {
			return fmt.Errorf("unknown heavy operation %q", kind)
		}
		spec.Heavy = kind
		return nil
	})
	fs.BoolVar(&spec.Critical, "critical", false, "")
	cut := slices.Index(args, "--")
	if cut == -1 || fs.Parse(args[:cut]) != nil || fs.NArg() != 0 || cut+1 >= len(args) || args[cut+1] == "" {
		return spec, false
	}
	spec.Command = args[cut+1:]
	return spec, validRun(spec)
}

func validRun(spec app.RunSpec) bool {
	nn := spec.Ticket
	return (!spec.Critical || spec.Heavy != "") &&
		len(nn) == 2 && nn[0] >= '0' && nn[0] <= '9' && nn[1] >= '0' && nn[1] <= '9' &&
		spec.Attempt > 0 && spec.Worktree != "" && spec.Log != "" &&
		slices.Contains([]string{"build", "review", "exam", "scout", "plan"}, spec.Role) &&
		slices.Contains([]string{"codex", "agy", "grok", "claude"}, spec.Provider)
}

func listHeadless(stdout, stderr io.Writer) int {
	rows, err := app.ListRuns()
	if err != nil {
		return runError(stderr, err)
	}
	for _, row := range rows {
		fmt.Fprintf(stdout, "%s %s %d %s %s %s %s", row.Op, row.Ticket, row.Attempt, row.Role, row.Provider, row.Branch, row.State)
		if row.Result != "" {
			fmt.Fprintf(stdout, " %s", row.Result)
		}
		if row.Code != "" {
			fmt.Fprintf(stdout, " %s", row.Code)
		}
		fmt.Fprintln(stdout)
	}
	return 0
}

func answerHeadless(args []string, stderr io.Writer) int {
	fs := flag.NewFlagSet("run answer", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	by := fs.String("by", "", "")
	path := fs.String("file", "", "")
	if len(args) == 0 || args[0] == "" || fs.Parse(args[1:]) != nil || fs.NArg() != 0 ||
		(*by != "planner" && *by != "owner") || *path == "" {
		fmt.Fprint(stderr, usoRun)
		return 2
	}
	if err := app.AnswerRun(args[0], *by, *path); err != nil {
		return runError(stderr, err)
	}
	return 0
}

func runLifeView(stdout, stderr io.Writer) int {
	e, err := app.EntornoVida()
	if err != nil {
		return runError(stderr, err)
	}
	vs, errH, err := vida.Mirar(e)
	if err != nil {
		return runError(stderr, err)
	}
	if errH != nil {
		fmt.Fprintln(stdout, "Herdr could not be read:", errH)
	}
	fmt.Fprintf(stdout, "records: %s (%d)\n", filepath.Join(e.Raiz, vida.DirVivos), len(vs))
	now := e.Ahora()
	for _, v := range vs {
		if v.Registro.PID == 0 {
			printLifePane(stdout, now, v, errH)
			continue
		}
		state := "dead"
		if v.Vivo {
			state = "alive"
		}
		fmt.Fprintf(stdout, "  %-24s pid %-6d %-10s log: %s · %s\n", v.Registro.Nombre, v.Registro.PID, state, v.Registro.Log, v.Registro.Proposito)
	}
	return 0
}

func printLifePane(out io.Writer, now time.Time, v vida.Vista, errH error) {
	state := "pane gone"
	switch {
	case errH != nil:
		state = "unknown"
	case v.Panel != nil && v.Panel.Agente == "":
		state = "no agent"
	case v.Panel != nil:
		state = v.Panel.Estado
	}
	transcript := "transcript: none yet"
	if !v.Ultima.IsZero() {
		transcript = fmt.Sprintf("transcript: %s ago", now.Sub(v.Ultima).Round(time.Second))
	}
	fmt.Fprintf(out, "  %-24s %-10s %-10s %s · %s\n", v.Registro.Nombre, v.Registro.Panel, state, transcript, v.Registro.Proposito)
}
