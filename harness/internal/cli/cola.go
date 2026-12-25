package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"orq/internal/app"
	"orq/internal/identidad"
)

const usoCola = `  orq2 encargo cola [--json] | prioridad ID alta|normal|baja | reanudar   quién va, quién espera y por qué
`

// encargoCola atiende la cola. Devuelve false si la orden no es suya.
func encargoCola(s app.Encargos, cmd string, args []string, out io.Writer) (bool, error) {
	uso := errors.New(strings.ReplaceAll(strings.TrimSpace(usoCola), "orq2", identidad.Comando()))
	switch cmd {
	case "cola":
		c, err := s.Cola()
		if err != nil {
			return true, err
		}
		if len(args) == 1 && args[0] == "--json" {
			return true, json.NewEncoder(out).Encode(c)
		}
		if len(args) != 0 {
			return true, uso
		}
		mostrarCola(out, c)
		return true, nil
	case "prioridad":
		if len(args) != 2 {
			return true, uso
		}
		if err := noEsResponsable(); err != nil {
			return true, err
		}
		if err := s.CambiarPrioridad(args[0], args[1]); err != nil {
			return true, err
		}
		e, err := s.Ver(args[0])
		if err == nil {
			mostrarEncargo(out, e)
		}
		return true, err
	case "reanudar":
		if len(args) != 0 {
			return true, uso
		}
		if err := noEsResponsable(); err != nil {
			return true, err
		}
		ids, err := s.Reanudar()
		if len(ids) > 0 {
			fmt.Fprintln(out, "Retomados:", strings.Join(ids, ", "))
		} else if err == nil {
			fmt.Fprintln(out, "Nada que retomar: lo aprobado ya tiene su motor o está detenido con un motivo")
		}
		return true, err
	}
	return false, nil
}

func mostrarCola(out io.Writer, c app.Cola) {
	fmt.Fprintf(out, "Caben %d a la vez · en marcha %d · esperan %d\n", c.ALaVez, len(c.EnMarcha), len(c.Esperan))
	for _, e := range c.EnMarcha {
		fmt.Fprintf(out, "▶  %s · %s · %s · %s · prioridad %s\n", e.ID, e.Propuesta.Titulo, e.Etapa, e.Resultado, e.Prioridad)
		if e.Motivo != "" {
			fmt.Fprintln(out, "     "+e.Motivo)
		}
	}
	for _, e := range c.Esperan {
		fmt.Fprintf(out, "%d. %s · %s · prioridad %s\n     %s\n", e.Puesto, e.ID, e.Propuesta.Titulo, e.Prioridad, e.Motivo)
	}
	if c.SinAprobar > 0 {
		fmt.Fprintf(out, "%d sin tu sí\n", c.SinAprobar)
	}
	if c.Detenidos > 0 {
		fmt.Fprintf(out, "%d detenidos te esperan a ti: %s encargo ver\n", c.Detenidos, identidad.Comando())
	}
	if len(c.Ilegibles) > 0 {
		fmt.Fprintln(out, "Estado desconocido, no se pueden leer:", strings.Join(c.Ilegibles, ", "))
	}
}

// vigia retoma lo que se quede sin motor mientras alguien lo espera, sin insistir a cada vuelta.
type vigia struct{ ultimo time.Time }

func (v *vigia) retomar(s app.Encargos, id string) error {
	if time.Since(v.ultimo) < 10*time.Second {
		return nil
	}
	v.ultimo = time.Now()
	_, err := s.Reanudar(id)
	return err
}

// reanudarAlHablar cubre el reinicio de la VM: lo aprobado sigue en cuanto alguien vuelve al proyecto.
func reanudarAlHablar(out io.Writer) {
	s, err := app.AbrirEncargosDe("")
	if err != nil {
		return // fuera de un checkout principal no hay encargos
	}
	ids, err := s.Reanudar()
	if len(ids) > 0 {
		fmt.Fprintln(out, "Cthulhu: se habían quedado sin motor y siguen ahora, con el sí que ya tenían: "+strings.Join(ids, ", ")+".")
	}
	if err != nil {
		fmt.Fprintln(out, "Cthulhu: hay encargos aprobados parados y no se pudieron retomar: "+err.Error())
	}
}
