package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"orq/internal/app"
	"orq/internal/identidad"
)

const usoMedir = `  orq2 medir [ID] [--json]                                      tiempo, esperas, intentos y tus minutos, por misión y en total
  orq2 medir ID --minutos N | --a-mano N [--tarea T] | --aceptar   corrige tus minutos, compara con hacerlo a mano, acepta
`

func runMedir(args []string, in io.Reader, out, errs io.Writer) int {
	if err := medir(args, in, out); err != nil {
		fmt.Fprintln(errs, identidad.Comando()+" medir:", err)
		return 1
	}
	return 0
}

func medir(args []string, in io.Reader, out io.Writer) error {
	uso := errors.New(strings.ReplaceAll(strings.TrimSpace(usoMedir), "orq2", identidad.Comando()))
	id := ""
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		id, args = args[0], args[1:]
	}
	fs := flag.NewFlagSet("medir", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	enJSON := fs.Bool("json", false, "")
	aceptar := fs.Bool("aceptar", false, "")
	minutos := fs.Int("minutos", 0, "")
	aMano := fs.Int("a-mano", 0, "")
	tarea := fs.String("tarea", "", "")
	if fs.Parse(args) != nil || fs.NArg() > 0 {
		return uso
	}
	puesto := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { puesto[f.Name] = true })
	cambia := puesto["minutos"] || puesto["a-mano"] || *aceptar
	if cambia && id == "" || puesto["tarea"] && !puesto["a-mano"] {
		return uso
	}
	// Quién habla se mira antes de pasar a la carpeta del proyecto.
	if cambia {
		if err := noEsResponsable(); err != nil {
			return err
		}
	}
	if *aceptar {
		if err := soloOwner(in); err != nil {
			return err
		}
	}
	s, err := app.AbrirEncargosDe(id)
	if err != nil {
		return err
	}
	terminal := esTerminal(in)
	if puesto["minutos"] {
		if err = s.CorregirMinutos(id, *minutos, terminal); err != nil {
			return err
		}
	}
	if puesto["a-mano"] {
		if err = s.AnotarAMano(id, *aMano, *tarea, terminal); err != nil {
			return err
		}
	}
	if *aceptar {
		if err = s.Aceptar(id); err != nil {
			return err
		}
	}
	var v any
	if id != "" {
		m, err := s.MedirMision(id)
		if err != nil {
			return err
		}
		if v = m; !*enJSON {
			mostrarMedicion(out, m)
			fmt.Fprintln(out, "\nRegla de la estimación:", app.ReglaMinutos+".")
		}
	} else {
		p, err := s.Medicion()
		if err != nil {
			return err
		}
		if v = p; !*enJSON {
			mostrarResumen(out, p)
		}
	}
	if *enJSON {
		enc := json.NewEncoder(out)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		return enc.Encode(v)
	}
	return nil
}

const desconocido = "desconocido"

func entero(v *int) string {
	if v == nil {
		return desconocido
	}
	return strconv.Itoa(*v)
}

func enTiempo(v *float64) string {
	if v == nil {
		return desconocido
	}
	d := time.Duration(*v * float64(time.Minute)).Round(time.Second)
	if d >= time.Hour {
		return fmt.Sprintf("%d h %02d min", int(d.Hours()), int(d.Minutes())%60)
	}
	if d < time.Minute {
		return fmt.Sprintf("%d s", int(d.Seconds()))
	}
	return fmt.Sprintf("%.0f min", d.Minutes())
}

func tusMinutos(m app.MedicionMision) string {
	estimados := desconocido
	if m.MinutosEstimados != nil {
		estimados = fmt.Sprintf("%d estimados, por %d mensajes", *m.MinutosEstimados, *m.Mensajes)
	}
	if m.MinutosCorregidos != nil {
		return fmt.Sprintf("%d corregidos por %s (antes: %s)", *m.MinutosCorregidos, m.CorregidosPor, estimados)
	}
	return estimados
}

func aceptacion(v string) string {
	switch v {
	case "integrada":
		return "integrada en la rama principal"
	case "aceptada":
		return "aceptada por ti"
	case "pendiente":
		return "sin aceptar todavía"
	case "no":
		return "cerrada sin aceptar"
	}
	return "no se sabe si está aceptada"
}

func mostrarMedicion(out io.Writer, m app.MedicionMision) {
	fmt.Fprintf(out, "%s · %s · %s · %s\n", m.ID, m.Titulo, m.Resultado, aceptacion(m.Aceptacion))
	if m.Problema != "" {
		fmt.Fprintln(out, "  Problema:", m.Problema)
	}
	fmt.Fprintln(out, "  Tus minutos:", tusMinutos(m))
	total := enTiempo(m.TotalMin)
	if m.Abierta && m.TotalMin != nil {
		total += " hasta ahora"
	}
	fmt.Fprintf(out, "  Tiempo total: %s · agentes: %s · comprobar: %s · orquestador: %s\n", total, enTiempo(m.AgentesMin), enTiempo(m.ComprobarMin), enTiempo(m.OrquestadorMin))
	fmt.Fprintf(out, "  Esperas: tu sí %s · turno en la máquina %s · detenida %s\n", enTiempo(m.EsperaTuSiMin), enTiempo(m.EsperaTurnoMin), enTiempo(m.DetenidaMin))
	fmt.Fprintf(out, "  Intentos: %s · correcciones del revisor: %s · paradas: %s · preguntas a ti: %s\n", entero(m.Intentos), entero(m.Correcciones), entero(m.Paradas), entero(m.Preguntas))
	if m.Incompleta {
		fmt.Fprintln(out, "  Hubo un corte sin hora de fin: esos tiempos son un mínimo.")
	}
	if len(m.Consumo) == 0 {
		fmt.Fprintln(out, "  Consumo:", desconocido)
	}
	for _, c := range m.Consumo {
		fmt.Fprintln(out, "  Consumo de", c.Texto())
	}
	if m.ConsumoParcial && len(m.Consumo) > 0 {
		fmt.Fprintln(out, "  El consumo es parcial: falta el de algún agente, cortado o aún sin terminar.")
	}
	if m.AManoMin != nil {
		fmt.Fprintf(out, "  A mano: %d min %s\n", *m.AManoMin, m.AManoTarea)
	}
}

func mostrarResumen(out io.Writer, p app.MedicionProyecto) {
	r := p.Resumen
	cifra := func(v *float64) string {
		if v == nil {
			return desconocido
		}
		return strconv.FormatFloat(*v, 'f', -1, 64)
	}
	fmt.Fprintf(out, "Tus minutos totales por cambio aceptado, con lo fallido, cancelado y sin asignar: %s\n", cifra(r.MinutosTotalesPorAceptada))
	fmt.Fprintf(out, "Tus minutos propios por cambio aceptado: %s (casos con minutos: %d de %d aceptados)\n", cifra(r.MinutosPropiosPorAceptada), r.ConMinutos, r.Aceptadas)
	fmt.Fprintln(out, "Tus minutos en lo que no está aceptado:", entero(r.OtrasMin))
	if r.SinAsignar > 0 {
		fmt.Fprintf(out, "Mensajes sin asignar, se referían a varias misiones: %d (%s min)\n", r.SinAsignar, entero(r.SinAsignarMin))
	}
	if r.Comparadas > 0 {
		fmt.Fprintf(out, "Comparadas con hacerlo a mano: %d · con Cthulhu %s min · a mano %s min\n", r.Comparadas, entero(r.ConCthulhuMin), entero(r.AManoMin))
	}
	if r.SinSaber > 0 {
		fmt.Fprintf(out, "De %d no se sabe si se aceptaron.\n", r.SinSaber)
	}
	fmt.Fprintln(out, r.Nota)
	fmt.Fprintln(out, "Los minutos son estimados salvo los que corriges. Regla:", p.Regla+".")
	for _, m := range p.Misiones {
		fmt.Fprintln(out)
		mostrarMedicion(out, m)
	}
}
