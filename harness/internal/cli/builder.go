package cli

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"orq/internal/sandbox"
)

const usoBuilder = "uso: orq builder run --clone DIR [--tickets-ro DIR] -- CMD ARGS...\n"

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

func parseBuilderRun(args []string) (clon, tickets string, argv []string, err error) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			if clon == "" || i+1 >= len(args) {
				return "", "", nil, errors.New("--clone DIR and a command after -- are required")
			}
			return clon, tickets, args[i+1:], nil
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
