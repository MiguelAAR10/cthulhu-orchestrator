package cli

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"orq/internal/app"
	"orq/internal/identidad"
)

const usoEncargo = `  orq2 encargo proponer ARCHIVO.json | aprobar ID [--chat] | ver [ID] [--json] | esperar ID | continuar ID
  orq2 encargo plan [ID] [--json] | renovar ID [ARCHIVO.json] | descartar ID MOTIVO   cierra lo entregado que ya no quieres
`

func runEncargo(args []string, in io.Reader, out, errs io.Writer) int {
	// Quién aprueba se decide desde donde está, antes de pasar a la carpeta del proyecto.
	chat := len(args) == 3 && args[0] == "aprobar" && args[2] == "--chat"
	if chat {
		args = args[:2]
		if err := noEsResponsable(); err != nil {
			fmt.Fprintln(errs, identidad.Comando()+" encargo:", err)
			return 1
		}
	}
	if len(args) > 0 && args[0] == "descartar" {
		if err := noEsResponsable(); err != nil {
			fmt.Fprintln(errs, identidad.Comando()+" encargo:", err)
			return 1
		}
	}
	id := ""
	if len(args) > 1 && args[0] != "proponer" {
		id = args[1]
	}
	s, err := app.AbrirEncargosDe(id)
	if err == nil && chat {
		err = avisarFuente(s, id, out, true)
	}
	if err == nil && chat {
		if err = s.AprobarChat(id); err == nil {
			fmt.Fprintln(out, "Aprobado con el sí del chat. Sigue el avance con "+identidad.Comando()+" encargo ver", id)
			return 0
		}
	}
	if err == nil {
		err = encargo(s, args, in, out)
	}
	if err != nil {
		fmt.Fprintln(errs, identidad.Comando()+" encargo:", err)
		return 1
	}
	return 0
}

func encargo(s app.Encargos, args []string, in io.Reader, out io.Writer) error {
	uso := errors.New(strings.ReplaceAll(strings.TrimSpace(usoEncargo), "orq2", identidad.Comando()))
	if len(args) == 0 {
		return uso
	}
	cmd, args := args[0], args[1:]
	if suya, err := encargoCola(s, cmd, args, out); suya {
		return err
	}
	formatoJSON := cmd == "ver" && len(args) > 0 && args[len(args)-1] == "--json"
	if formatoJSON {
		args = args[:len(args)-1]
	}
	if cmd == "ver" && len(args) == 0 {
		lista, err := s.Listar()
		if err != nil {
			return err
		}
		if formatoJSON {
			return json.NewEncoder(out).Encode(lista)
		}
		for _, e := range lista {
			mostrarEncargo(out, e)
		}
		return nil
	}
	if hecho, err := encargoPlan(s, cmd, args, out); hecho || err != nil {
		return err
	}
	if cmd == "descartar" && len(args) > 1 {
		if err := s.Descartar(args[0], strings.Join(args[1:], " "), esTerminal(in)); err != nil {
			return err
		}
		fmt.Fprintln(out, "Descartada. Su rama y su carpeta siguen donde estaban.")
		return nil
	}
	if len(args) != 1 || cmd == "descartar" {
		return uso
	}
	id := args[0]
	switch cmd {
	case "proponer":
		e, err := s.Proponer(id)
		if err != nil {
			return err
		}
		fmt.Fprint(out, e.Tarjeta())
	case "aprobar":
		if err := soloOwner(in); err != nil {
			return err
		}
		if err := avisarFuente(s, id, out, false); err != nil {
			return err
		}
		err := s.Aprobar(id, func(e app.EstadoEncargo) error {
			fmt.Fprint(out, e.Tarjeta(), "👉 Escribe «sí» para aprobar y ejecutar: ")
			linea, err := bufio.NewReader(in).ReadString('\n')
			if err != nil || !strings.EqualFold(strings.TrimSpace(linea), "sí") {
				return errors.New("sin aprobación")
			}
			return nil
		})
		if err != nil {
			return err
		}
		fmt.Fprintln(out, "Aprobado. Sigue el avance con "+identidad.Comando()+" encargo ver", id)
	case "continuar":
		if err := s.Continuar(id); err != nil {
			return err
		}
		fmt.Fprintln(out, "Retomado. Sigue el avance con "+identidad.Comando()+" encargo ver", id)
	case "ejecutar": // interno: lo llama la unidad de systemd
		return s.Ejecutar(id)
	case "dirigir": // interno: igual, para las misiones
		return s.Dirigir(id)
	case "ver", "esperar":
		var v vigia
		for {
			e, err := s.Ver(id)
			if err != nil {
				return err
			}
			if formatoJSON {
				return json.NewEncoder(out).Encode(e)
			}
			if e.Resultado == "propuesto" { // para volver a mostrarla y pedir el sí
				fmt.Fprint(out, e.Tarjeta())
				return nil
			}
			if cmd == "esperar" && e.SeRetoma {
				if err := v.retomar(s, id); err != nil {
					return err
				}
				time.Sleep(500 * time.Millisecond)
				continue
			}
			if cmd != "esperar" || e.Resultado == "entregado" || e.Resultado == "bloqueado" || e.Resultado == "cancelado" || e.Resultado == "descartado" {
				mostrarEncargo(out, e)
				if cmd == "esperar" && e.Resultado != "entregado" {
					return errors.New("encargo " + e.Resultado)
				}
				return nil
			}
			time.Sleep(500 * time.Millisecond)
		}
	default:
		return uso
	}
	return nil
}

func mostrarEncargo(out io.Writer, e app.EstadoEncargo) {
	fmt.Fprintf(out, "%s · %s · %s · %s\n", e.ID, e.Propuesta.Titulo, e.Etapa, e.Resultado)
	if e.Puesto > 0 {
		fmt.Fprintf(out, "Puesto en la cola: %d, prioridad %s\n", e.Puesto, e.Prioridad)
	}
	for _, l := range [][2]string{{"Motivo", e.Motivo}, {"Rama", e.Rama}, {"Commit", e.Commit}, {"Carpeta", e.Carpeta}, {"Log", e.Log}} {
		if l[1] != "" {
			fmt.Fprintf(out, "%s: %s\n", l[0], l[1])
		}
	}
	if a := e.AvisoSinComprobar(); a != "" {
		fmt.Fprintln(out, "⚠️", a)
	}
	if e.HuellaInforme != "" {
		fmt.Fprintln(out, "Informe:", e.Informe)
	}
}
