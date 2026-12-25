package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"orq/internal/app"
	"orq/internal/identidad"
	"orq/internal/proyectos"
)

const usoProyecto = `  orq2 proyecto alta [CARPETA] --nombre N --proposito P | lista [--json] | ver [ID] | baja ID
  orq2 cola [--todos] [--json]      la cola de este proyecto, o la de todos los dados de alta
`

func runProyecto(args []string, in io.Reader, out, errs io.Writer) int {
	if err := ordenProyecto(args, in, out); err != nil {
		fmt.Fprintln(errs, identidad.Comando()+" proyecto:", err)
		return 1
	}
	return 0
}

func ordenProyecto(args []string, in io.Reader, out io.Writer) error {
	uso := errors.New(strings.ReplaceAll(strings.TrimSpace(usoProyecto), "orq2", identidad.Comando()))
	if len(args) == 0 {
		return uso
	}
	// Un agente trabaja en un solo proyecto y no tiene por qué saber de los demás.
	if err := noEsResponsable(); err != nil {
		return err
	}
	cmd, args := args[0], args[1:]
	switch cmd {
	case "alta":
		carpeta := "."
		if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
			carpeta, args = args[0], args[1:]
		}
		fs := flag.NewFlagSet("alta", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		nombre, proposito := fs.String("nombre", "", ""), fs.String("proposito", "", "")
		if fs.Parse(args) != nil || fs.NArg() > 0 {
			return uso
		}
		if err := soloOwner(in); err != nil {
			return err
		}
		if app.EsEjemplo(carpeta) {
			return errors.New("es una carpeta de ejemplo: no se da de alta entre tus proyectos")
		}
		p, err := proyectos.Alta(carpeta, *nombre, *proposito)
		if err != nil {
			return err
		}
		fmt.Fprintln(out, "Dado de alta:")
		mostrarProyecto(out, p)
	case "lista":
		ps, err := proyectos.Listar()
		if len(args) == 1 && args[0] == "--json" {
			return errors.Join(err, json.NewEncoder(out).Encode(ps))
		}
		if len(args) > 0 {
			return uso
		}
		if len(ps) == 0 && err == nil {
			fmt.Fprintln(out, "Ninguno. Da de alta el primero desde su carpeta: "+identidad.Comando()+" proyecto alta --nombre N --proposito P")
		}
		for _, p := range ps {
			mostrarProyecto(out, p)
		}
		return err
	case "ver":
		p, err := proyectoDe(args)
		if err != nil {
			return err
		}
		mostrarProyecto(out, p)
		c, err := app.ColaDe(p)
		if err != nil {
			return fmt.Errorf("cola desconocida: %w", err)
		}
		mostrarCola(out, c)
	case "baja":
		if len(args) != 1 {
			return uso
		}
		if err := soloOwner(in); err != nil {
			return err
		}
		p, err := proyectoDe(args)
		if err != nil {
			return err
		}
		// Sin registro sus encargos se detendrían. Si no se pueden leer, la carpeta ya no está.
		if c, err := app.ColaDe(p); err == nil && len(c.EnMarcha)+len(c.Esperan) > 0 {
			return fmt.Errorf("%s tiene %d encargos en marcha o en cola. Espera a que acaben o cancélalos", p.ID, len(c.EnMarcha)+len(c.Esperan))
		}
		if _, err = proyectos.Baja(p.ID); err != nil {
			return err
		}
		fmt.Fprintf(out, "Olvidado %s. Sus archivos siguen intactos en %s\n", p.ID, p.Ruta)
	default:
		return uso
	}
	return nil
}

func proyectoDe(args []string) (proyectos.Proyecto, error) {
	if len(args) == 1 {
		return proyectos.Buscar(args[0])
	}
	if len(args) > 1 {
		return proyectos.Proyecto{}, errors.New("un solo ID")
	}
	raiz, err := proyectos.Raiz(".")
	if err != nil {
		return proyectos.Proyecto{}, err
	}
	p, err := proyectos.De(raiz)
	if err != nil {
		return proyectos.Proyecto{}, err
	}
	if p == nil {
		return proyectos.Proyecto{}, errors.New("esta carpeta no está dada de alta")
	}
	return *p, nil
}

func mostrarProyecto(out io.Writer, p proyectos.Proyecto) {
	fmt.Fprintf(out, "%s · %s\n  Para qué: %s\n  Carpeta: %s · desde %s\n", p.ID, p.Nombre, p.Proposito, p.Ruta, p.Alta.Local().Format("02/01/2006"))
}

func runCola(args []string, out, errs io.Writer) int {
	todos, formato := false, []string{}
	for _, a := range args {
		if a == "--todos" {
			todos = true
		} else {
			formato = append(formato, a)
		}
	}
	if !todos {
		return runEncargo(append([]string{"cola"}, formato...), nil, out, errs)
	}
	err := noEsResponsable()
	if err == nil && len(formato) > 0 && (len(formato) > 1 || formato[0] != "--json") {
		err = errors.New(strings.ReplaceAll(strings.TrimSpace(usoProyecto), "orq2", identidad.Comando()))
	}
	if err == nil {
		var colas []app.ColaProyecto
		colas, err = app.ColaTodos()
		switch {
		case len(formato) > 0:
			err = errors.Join(err, json.NewEncoder(out).Encode(colas))
		case len(colas) == 0 && err == nil:
			fmt.Fprintln(out, "No hay proyectos dados de alta")
		default:
			for _, c := range colas {
				fmt.Fprintf(out, "== %s (%s)\n", c.Proyecto.Nombre, c.Proyecto.ID)
				if c.Error != "" {
					fmt.Fprintln(out, "Estado desconocido: "+c.Error)
					continue
				}
				mostrarCola(out, *c.Cola)
			}
		}
	}
	if err != nil {
		fmt.Fprintln(errs, identidad.Comando()+" cola:", err)
		return 1
	}
	return 0
}
