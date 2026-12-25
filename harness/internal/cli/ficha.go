package cli

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"time"

	"orq/internal/app"
	"orq/internal/identidad"
)

func runFicha(args []string, out, errs io.Writer) int {
	if err := ficha(args[0], args[1:], out); err != nil {
		fmt.Fprintln(errs, identidad.Comando()+" "+args[0]+":", err)
		return 1
	}
	return 0
}

func ficha(cmd string, args []string, out io.Writer) error {
	enJSON := len(args) > 0 && args[len(args)-1] == "--json"
	if enJSON {
		args = args[:len(args)-1]
	}
	if cmd == "respuestas" && len(args) == 0 {
		s, err := app.AbrirEncargos()
		if err != nil {
			return err
		}
		l := leerRespuestas(s, time.Now())
		if enJSON {
			return escribirJSON(out, l)
		}
		mostrarRespuestas(out, l)
		return nil
	}
	if cmd != "ficha" || len(args) != 1 {
		return errors.New("uso: " + identidad.Comando() + " ficha ID [--json] | respuestas [--json]")
	}
	s, err := app.AbrirEncargosDe(args[0])
	if err != nil {
		return err
	}
	f, err := s.Ficha(context.Background(), args[0])
	if err != nil {
		return err
	}
	if enJSON {
		return escribirJSON(out, f)
	}
	mostrarFicha(out, f)
	return nil
}

func escribirJSON(out io.Writer, v any) error {
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// leerRespuestas suma a lo del motor las decisiones del Brain del proyecto de la carpeta actual,
// como «hoy». Studio la llama con su turno, porque depende de la carpeta.
func leerRespuestas(s app.Encargos, ahora time.Time) app.ListaRespuestas {
	l := s.Respuestas()
	notas, malas, err := notasActuales()
	if err != nil {
		l.Desconocido = append(l.Desconocido, "decisiones del Brain: "+err.Error())
		return l
	}
	for _, n := range malas {
		l.Desconocido = append(l.Desconocido, "la nota de Brain "+n+" es ilegible")
	}
	hoy := ahora.Format(time.DateOnly)
	for _, nombre := range slices.Sorted(maps.Keys(notas)) {
		m := notas[nombre]
		r := app.Respuesta{ID: "nota:" + nombre, Tipo: "decision", De: "Atena", Para: "responsable", Que: cmp.Or(m["title"], nombre), Motivo: m["context"], Orden: identidad.Comando() + " brain ver " + nombre}
		if t, err := time.ParseInLocation(time.DateOnly, cmp.Or(m["verified"], m["captured"]), time.Local); err == nil {
			r.Cuando = &t
		} else if t, err := time.ParseInLocation(time.DateOnly, m["captured"], time.Local); err == nil {
			r.Cuando = &t
		}
		_, sinFecha := time.Parse(time.DateOnly, m["stale_after"])
		switch m["status"] {
		case "proposed":
			r.Estado, r.Orden = app.RespuestaPropuesta, identidad.Comando()+" brain adoptar "+nombre
		case "adopt", "adopted":
			r.Estado, r.De, r.Para = app.RespuestaDada, "responsable", ""
		case "superseded":
			r.Estado = app.RespuestaRetirada
		default:
			l.Desconocido = append(l.Desconocido, "la nota de Brain "+nombre+" no dice su estado")
			continue
		}
		if r.Estado != app.RespuestaRetirada && sinFecha == nil && m["stale_after"] <= hoy {
			r.Estado = app.RespuestaVencida
		}
		l.Respuestas = append(l.Respuestas, r)
	}
	l.Anadir()
	return l
}

func notasActuales() (map[string]map[string]string, []string, error) {
	b, err := abrirBrain()
	if err != nil {
		return nil, nil, err
	}
	defer b.root.Close()
	return b.notas()
}

func mostrarRespuestas(out io.Writer, l app.ListaRespuestas) {
	fmt.Fprintf(out, "%d te esperan · %d en total\n", l.Pendientes, len(l.Respuestas))
	for _, r := range l.Respuestas {
		cuando := app.Desconocido
		if r.Cuando != nil {
			cuando = r.Cuando.Local().Format("02/01/2006 15:04")
		}
		fmt.Fprintf(out, "\n%s · %s · %s · %s\n  %s\n", r.Estado, r.Tipo, cmp.Or(r.De, app.Desconocido), cuando, sangrar(r.Que))
		if r.Motivo != "" {
			fmt.Fprintln(out, "  Por qué:", sangrar(r.Motivo))
		}
		if r.Respuesta != "" {
			fmt.Fprintln(out, "  Respuesta:", sangrar(r.Respuesta))
		}
		if r.Orden != "" {
			fmt.Fprintln(out, "  →", r.Orden)
		}
	}
	mostrarDesconocido(out, l.Desconocido)
}

func sangrar(s string) string { return strings.ReplaceAll(s, "\n", "\n  ") }

func mostrarDesconocido(out io.Writer, vs []string) {
	if len(vs) > 0 {
		fmt.Fprintln(out, "\nDesconocido:")
	}
	for _, v := range vs {
		fmt.Fprintln(out, "  -", v)
	}
}

func mostrarFicha(out io.Writer, f app.FichaTicket) {
	p := func(format string, a ...any) { fmt.Fprintf(out, format+"\n", a...) }
	lista := func(nombre string, vs []string) {
		if len(vs) > 0 {
			p("  %s: %s", nombre, sangrar(strings.Join(vs, " · ")))
		}
	}
	p("%s · %s · %s", f.ID, f.Titulo, f.Estado)
	if f.Rotulo != "" {
		p("⚠️ %s", f.Rotulo)
	}
	p("\n💼 Negocio\n  Para qué: %s\n  Qué: %s", sangrar(f.Negocio.ParaQue), sangrar(f.Negocio.Que))
	lista("Hoy", nada(f.Negocio.Hoy))
	lista("Termina cuando", f.Negocio.Criterios)
	lista("No se puede romper", f.Negocio.Reglas)
	p("\n📐 Arquitectura")
	lista("Toca", f.Arquitectura.Toca)
	lista("No toca", f.Arquitectura.NoToca)
	for _, c := range f.Arquitectura.Componentes {
		p("  - %s (%s) · %s · %s", c.Ruta, c.Capa, c.Papel, cmp.Or(c.Proposito, "propósito desconocido"))
	}
	lista("Fuera de los componentes leídos", f.Arquitectura.Nuevas)
	p("\n🐙 Ejecución")
	for _, a := range f.Ejecucion.Agentes {
		p("  - %s · %s · %s %s", a.Rol, a.Modelo, a.Estado, a.Haciendo)
	}
	for _, e := range f.Ejecucion.Etapas {
		p("  %s: %s %s", e.Nombre, e.Estado, sangrar(e.Causa))
	}
	p("  Construcciones: %d · fallos: %d · trabajo: %s · espera: %s", f.Ejecucion.Construcciones, f.Ejecucion.Fallos,
		time.Duration(f.Ejecucion.TrabajoS)*time.Second, time.Duration(f.Ejecucion.EsperaS)*time.Second)
	p("\n📦 Entrega")
	for _, c := range f.Entrega.Criterios {
		p("  - %s: %s → %s", c.Clase, c.Texto, cmp.Or(strings.Join(c.Pruebas, " · "), "sin comprobar"))
	}
	for _, c := range f.Entrega.Controles {
		p("  Control %s: %s", c.Nombre, c.Resultado)
	}
	for _, a := range f.Entrega.Archivos {
		p("  %s %s", a.Estado, a.Ruta)
	}
	lista("Capturas", f.Entrega.Capturas)
	p("\n🧪 Validar\n  %s", f.Validar.Aviso)
	for i, g := range f.Validar.Pasos {
		p("  %d. %s %s", i+1, g.Texto, g.Orden)
	}
	for _, c := range f.Validar.Casos {
		p("  - %s %s (agentes: %s)", c.Caso, c.Pregunta, c.Agentes)
	}
	p("\n🕰️ Historia")
	lista("Antes", nada(f.Historia.Antes))
	for _, v := range f.Historia.Versiones {
		p("  - %s · %s · cambia: %s", v.ID, v.Resultado, cmp.Or(strings.Join(v.Cambia, ", "), "nada o es la primera"))
	}
	mostrarDesconocido(out, f.Desconocido)
}

func nada(s string) []string {
	if s == "" {
		return nil
	}
	return []string{s}
}
