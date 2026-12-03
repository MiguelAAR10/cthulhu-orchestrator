package cli

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"orq/internal/sandbox"
)

const usoBuilder = "uso: orq builder run --clone DIR (--tickets-ro DIR | --sin-tickets) -- CMD ARGS...\n"

// runBuilder runs a builder (agy) in its box: see sandbox.Builder.
func runBuilder(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	sub := ""
	if len(args) > 0 {
		sub = args[0]
	}
	switch sub {
	case "run":
	default:
		fmt.Fprint(stderr, usoBuilder)
		return 1
	}
	clon, tickets, argv, err := parseBuilderRun(args[1:])
	if err == nil {
		var s sandbox.Spec
		if s, argv, err = sandbox.Builder(clon, tickets, argv); err == nil {
			return correrEnCaja(s, argv, stdin, stdout, stderr)
		}
	}
	fmt.Fprintf(stderr, "orq builder run: %v\n%s", err, usoBuilder)
	return 1
}

// parseBuilderRun requires --tickets-ro DIR, or --sin-tickets for a repo with no tickets. The safer
// default is to refuse: a builder run without the bind would leave <clone>/tickets writable, and a
// forgotten flag must not be the way that happens (Atena's condition 4).
func parseBuilderRun(args []string) (clon, tickets string, argv []string, err error) {
	sinTickets := false
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			if clon == "" || i+1 >= len(args) {
				return "", "", nil, errors.New("--clone DIR and a command after -- are required")
			}
			switch {
			case tickets != "" && sinTickets:
				return "", "", nil, errors.New("--tickets-ro and --sin-tickets contradict each other")
			case tickets == "" && !sinTickets:
				return "", "", nil, errors.New("--tickets-ro DIR (the Owner's tickets, mounted read-only on the clone's tickets/) is required; pass --sin-tickets only for a repo with no tickets")
			}
			return clon, tickets, args[i+1:], nil
		}
		if a == "--sin-tickets" {
			sinTickets = true
			continue
		}
		nombre, v, conIgual := strings.Cut(a, "=")
		if nombre != "--clone" && nombre != "--tickets-ro" {
			return "", "", nil, fmt.Errorf("unknown option %q (the command goes after --)", a)
		}
		if !conIgual {
			if i+1 >= len(args) {
				return "", "", nil, fmt.Errorf("%s without a value", a)
			}
			i++
			v = args[i]
		}
		if v == "" {
			return "", "", nil, fmt.Errorf("%s: empty path", nombre)
		}
		if v, err = filepath.Abs(v); err != nil {
			return "", "", nil, err
		}
		if nombre == "--clone" {
			clon = v
		} else {
			tickets = v
		}
	}
	return "", "", nil, errors.New("missing -- and the command")
}
