package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"orq/internal/app"
	"orq/internal/identidad"
)

const usoEjecucion = `  orq2 ejecucion [ID | --todos] [--json]                        quién trabaja en cada misión, cuánto lleva, qué marcó la revisión y cómo van las pruebas
`

// EjecucionProyecto es lo que pinta la vista de equipo.
type EjecucionProyecto struct {
	Proyecto   string        `json:"proyecto"`
	DeProyecto string        `json:"id_proyecto"`
	Error      string        `json:"error,omitempty"`
	Ejecucion  app.Ejecucion `json:"ejecucion"`
}

// leerEjecucion recorre lo que eligió la página: un proyecto o todos. Solo lee.
func (p *paginaStudio) leerEjecucion() []EjecucionProyecto {
	sesiones := app.SesionesParaEjecucion()
	out := []EjecucionProyecto{}
	p.cada(func(x *proyectoStudio, s app.Encargos) error {
		e, err := s.Ejecucion(sesiones)
		out = append(out, EjecucionProyecto{Proyecto: x.Nombre, DeProyecto: x.ID, Ejecucion: e})
		return err
	})
	for _, x := range p.Proyectos {
		if x.Fallo == "" {
			continue
		}
		if i := slices.IndexFunc(out, func(e EjecucionProyecto) bool { return e.DeProyecto == x.ID }); i >= 0 {
			out[i].Error = x.Fallo
		} else {
			out = append(out, EjecucionProyecto{Proyecto: x.Nombre, DeProyecto: x.ID, Error: x.Fallo, Ejecucion: app.Ejecucion{Misiones: []app.EjecucionMision{}, Avisos: []string{}, Sesiones: []app.SesionEjecucion{}}})
		}
	}
	return out
}

func runEjecucion(args []string, out, errs io.Writer) int {
	if err := ejecucion(args, out); err != nil {
		fmt.Fprintln(errs, identidad.Comando()+" ejecucion:", err)
		return 1
	}
	return 0
}

func ejecucion(args []string, out io.Writer) error {
	enJSON, todos, id := false, false, ""
	for _, a := range args {
		switch {
		case a == "--json":
			enJSON = true
		case a == "--todos":
			todos = true
		case id == "" && !strings.HasPrefix(a, "-"):
			id = a
		default:
			return errors.New(strings.ReplaceAll(strings.TrimSpace(usoEjecucion), "orq2", identidad.Comando()))
		}
	}
	if todos && id != "" {
		return errors.New("elige una misión o --todos")
	}
	escribir := func(v any) error {
		enc := json.NewEncoder(out)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		return enc.Encode(v)
	}
	if todos {
		if err := noEsResponsable(); err != nil { // un agente no sabe de otros proyectos
			return err
		}
		var p paginaStudio
		p.elegir(app.Encargos{}, "", "")
		es := p.leerEjecucion()
		if enJSON {
			return escribir(es)
		}
		for _, e := range es {
			fmt.Fprintf(out, "== %s\n", e.Proyecto)
			if e.Error != "" {
				fmt.Fprintln(out, "No se pudo leer:", e.Error)
				continue
			}
			mostrarEjecucion(out, e.Ejecucion)
		}
		return nil
	}
	s, err := app.AbrirEncargosDe(id)
	if err != nil {
		return err
	}
	sesiones := app.SesionesParaEjecucion()
	if id != "" {
		m, err := s.EjecucionMisionDe(id, sesiones)
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("no hay ninguna misión %q en este proyecto", id)
		}
		if err != nil {
			return err
		}
		if enJSON {
			return escribir(m)
		}
		mostrarEjecucionMision(out, m)
		return nil
	}
	e, err := s.Ejecucion(sesiones)
	if err != nil {
		return err
	}
	if enJSON {
		return escribir(e)
	}
	mostrarEjecucion(out, e)
	return nil
}

func mostrarEjecucion(out io.Writer, e app.Ejecucion) {
	if e.Ejemplo {
		fmt.Fprintln(out, app.RotuloEjemplo)
	}
	fmt.Fprintf(out, "Agentes activos: %d · misiones en marcha: %d\n", e.Activos, e.EnMarcha)
	for _, a := range e.Avisos {
		fmt.Fprintln(out, "Desconocido:", a)
	}
	for _, m := range e.Misiones {
		fmt.Fprintln(out)
		mostrarEjecucionMision(out, m)
	}
}

func mostrarEjecucionMision(out io.Writer, m app.EjecucionMision) {
	fmt.Fprintf(out, "%s · %s · %s · pasos %d de %d\n", m.ID, m.Titulo, m.Estado, m.PasosHechos, m.PasosTotal)
	for _, r := range m.Equipo {
		tiempo := desconocido
		if r.Segundos != nil {
			tiempo = (time.Duration(*r.Segundos * float64(time.Second))).Round(time.Second).String()
		}
		if r.SinMedir > 0 && r.Segundos != nil {
			tiempo = "al menos " + tiempo
		}
		fmt.Fprintf(out, "  %-12s %-13s %s · %s · veces %d", r.Rol, r.Estado, r.Ahora, tiempo, r.Veces)
		if r.Contexto != nil {
			fmt.Fprint(out, " · ", r.Contexto.Texto())
		}
		if r.Renovaciones > 0 {
			fmt.Fprintf(out, " · renovaciones por contexto %d", r.Renovaciones)
		}
		fmt.Fprintln(out)
	}
	fmt.Fprintf(out, "  Agentes a la vez, como mucho: %d\n", m.ALaVez)
	fmt.Fprintf(out, "  Revisión: %s · veces %d · errores marcados: %s\n", m.Revision.Veredicto, m.Revision.Veces, entero(m.Revision.Errores))
	fmt.Fprintf(out, "  Pruebas: %s · pasaron %d veces, fallaron %d\n", m.Pruebas.Ultima, m.Pruebas.Pasadas, m.Pruebas.Fallidas)
}
