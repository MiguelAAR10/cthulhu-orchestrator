package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"

	"orq/internal/app"
	"orq/internal/identidad"
)

func runAvisos(args []string, in io.Reader, out, errs io.Writer) int {
	if len(args) > 0 && args[0] == "visto" {
		n, err := 0, error(nil)
		switch {
		case len(args) == 1:
			err = fmt.Errorf("di cuáles: %s avisos visto ID... | --todos", identidad.Comando())
		case len(args) == 2 && args[1] == "--todos":
			n, err = app.VerAvisos(nil, esTerminal(in))
		default:
			n, err = app.VerAvisos(args[1:], esTerminal(in))
		}
		if err != nil {
			fmt.Fprintln(errs, identidad.Comando()+" avisos:", err)
			return 1
		}
		fmt.Fprintf(out, "Marcados como vistos: %d\n", n)
		return 0
	}
	todos, enJSON := false, false
	for _, a := range args {
		switch a {
		case "--todos":
			todos = true
		case "--json":
			enJSON = true
		default:
			fmt.Fprintf(errs, "uso: %s avisos [--todos] [--json] | visto ID... | visto --todos\n", identidad.Comando())
			return 1
		}
	}
	l := app.Avisos()
	vistos := len(l.Avisos) - l.Nuevos
	if !todos {
		l.Avisos = slices.DeleteFunc(l.Avisos, func(a app.Aviso) bool { return a.Visto != nil })
	}
	if enJSON {
		enc := json.NewEncoder(out)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		if err := enc.Encode(l); err != nil {
			fmt.Fprintln(errs, identidad.Comando()+" avisos:", err)
			return 1
		}
	} else {
		for _, a := range l.Avisos {
			fmt.Fprintln(out, a.Linea())
		}
		for _, e := range l.Errores {
			fmt.Fprintln(errs, "⚠️ No se pudo leer "+e)
		}
		if len(l.Avisos) == 0 && len(l.Errores) == 0 {
			fmt.Fprintln(out, "Nada nuevo te necesita.")
		}
		if !todos && vistos > 0 {
			fmt.Fprintf(out, "Ya vistos y aún pendientes: %d. Para verlos: %s avisos --todos\n", vistos, identidad.Comando())
		}
	}
	if len(l.Errores) > 0 {
		return 1
	}
	return 0
}
