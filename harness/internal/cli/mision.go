package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"orq/internal/app"
	"orq/internal/identidad"
)

const usoMision = `  orq2 mision ver [ID] | esperar ID | retomar [ID] | cancelar ID [--motivo M]   responden JSON
  orq2 mision lanzar ID construir|comprobar|revisar|entregar --revision N --motivo M [--indicaciones I]
  orq2 mision comprobar ID --revision N --motivo M
`

// La terminal de Claude corta una orden a los 10 minutos.
const esperaMision = 9 * time.Minute

func runMision(args []string, out io.Writer) int {
	id := ""
	if len(args) > 1 {
		id = args[1]
	}
	var v any
	s, err := app.AbrirEncargosDe(id)
	if err == nil {
		v, err = mision(s, args)
	}
	if err != nil {
		v = map[string]string{"error": err.Error()}
	}
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if e := enc.Encode(v); e != nil || err != nil {
		return 1
	}
	return 0
}

func mision(s app.Encargos, args []string) (any, error) {
	uso := errors.New(strings.ReplaceAll(strings.TrimSpace(usoMision), "orq2", identidad.Comando()))
	if len(args) == 0 {
		return nil, uso
	}
	cmd, args := args[0], args[1:]
	id := ""
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		id, args = args[0], args[1:]
	}
	if id == "" {
		if cmd != "ver" && cmd != "retomar" {
			return nil, uso
		}
		abiertas, err := s.Abiertas()
		if err != nil {
			return nil, err
		}
		if cmd == "ver" || len(abiertas) != 1 {
			return map[string]any{"abiertas": abiertas}, nil
		}
		id = abiertas[0].Mision
	}
	paso := ""
	if cmd == "comprobar" {
		cmd, paso = "lanzar", "comprobar"
	} else if cmd == "lanzar" {
		if len(args) == 0 {
			return nil, uso
		}
		paso, args = args[0], args[1:]
	}
	fs := flag.NewFlagSet("mision", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var motivo, indicaciones string
	revision := -1
	if cmd == "lanzar" || cmd == "cancelar" {
		fs.StringVar(&motivo, "motivo", "", "")
	}
	if cmd == "lanzar" {
		fs.StringVar(&indicaciones, "indicaciones", "", "")
		fs.IntVar(&revision, "revision", -1, "")
	}
	if err := fs.Parse(args); err != nil || fs.NArg() > 0 {
		return nil, fmt.Errorf("argumentos inválidos\n%w", uso)
	}
	switch cmd {
	case "lanzar":
		if err := s.LanzarPaso(id, paso, motivo, indicaciones, revision); err != nil {
			return nil, err
		}
	case "cancelar":
		if err := s.Cancelar(id, motivo); err != nil {
			return nil, err
		}
	case "retomar":
		return s.Retomar(id)
	case "esperar":
		var v vigia
		for limite := time.Now().Add(esperaMision); ; time.Sleep(500 * time.Millisecond) {
			r, err := s.Relevo(id)
			if err != nil || !r.EnMarcha() || time.Now().After(limite) {
				return r, err
			}
			if r.SeRetoma {
				if err := v.retomar(s, id); err != nil {
					return nil, err
				}
			}
		}
	case "ver":
	default:
		return nil, uso
	}
	return s.Relevo(id)
}
