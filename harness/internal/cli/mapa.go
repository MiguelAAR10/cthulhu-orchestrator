package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"orq/internal/app"
	"orq/internal/arquitectura"
	"orq/internal/identidad"
	"orq/internal/mapa"
	"orq/internal/orqdir"
)

const usoMapa = `  orq2 mapa [--json] | c4 | proponer ARCHIVO.json | ver HUELLA   qué es el producto, sus componentes, reglas y funciones
  orq2 mapa adoptar HUELLA | vincular MISION FUNCION   lo decide el responsable, en su terminal
`

func runMapa(args []string, in io.Reader, out, errs io.Writer) int {
	if err := ordenMapa(args, in, out); err != nil {
		fmt.Fprintln(errs, identidad.Comando()+" mapa:", err)
		return 1
	}
	return 0
}

// LeerMapa es lo que usa Studio: junta el mapa adoptado con las misiones y el código leído.
func LeerMapa(ctx context.Context, s app.Encargos, codigo arquitectura.Mapa, fallo error) (app.VistaMapa, error) {
	return s.MapaProducto(ctx, codigo, fallo, ordenAdoptar)
}

func ordenAdoptar(h string) string { return identidad.Comando() + " mapa adoptar " + h }

func ordenMapa(args []string, in io.Reader, out io.Writer) error {
	uso := errors.New(strings.ReplaceAll(strings.TrimSpace(usoMapa), "orq2", identidad.Comando()))
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := ""
	if len(args) > 0 {
		cmd = args[0]
	}
	switch {
	case len(args) == 0 || len(args) == 1 && (cmd == "--json" || cmd == "c4"):
		s, err := app.AbrirEncargos()
		if err != nil {
			return err
		}
		codigo, fallo := arquitectura.Leer(ctx, s.Raiz())
		v, err := LeerMapa(ctx, s, codigo, fallo)
		if err != nil {
			return err
		}
		switch cmd {
		case "--json":
			return enJSON(out, v)
		case "c4":
			mostrarC4(out, v)
		default:
			mostrarMapa(out, v)
		}
		return nil
	case cmd == "vincular" && len(args) == 3:
		return vincularMision(ctx, args[1], args[2], in, out)
	case len(args) != 2:
		return uso
	}
	raiz, err := orqdir.Root()
	if err != nil {
		return err
	}
	switch cmd {
	case "proponer":
		if err := noEsResponsable(); err != nil {
			return err
		}
		if app.EsEjemplo(raiz) {
			return errors.New("esta carpeta es de ejemplo: aquí no se propone nada")
		}
		v, err := mapa.Proponer(ctx, raiz, args[1])
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "Mapa v%d propuesto. Las citas existen en %s; que digan la verdad lo decides tú.\n", v.Numero, v.Revision[:12])
		for _, r := range v.Resumen {
			fmt.Fprintln(out, "  ·", r)
		}
		fmt.Fprintf(out, "No cuenta hasta que el responsable ejecute en su terminal: %s mapa adoptar %s\n", identidad.Comando(), v.Huella[:12])
		return nil
	case "ver": // el JSON exacto, para editarlo y volver a proponerlo
		_, m, err := mapa.Ver(raiz, args[1])
		if err != nil {
			return err
		}
		return enJSON(out, m)
	case "adoptar":
		if err := soloOwner(in); err != nil {
			return err
		}
		v, m, err := mapa.Ver(raiz, args[1])
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "Mapa v%d de «%s»: %s\n", v.Numero, m.Producto.Nombre, m.Producto.Que)
		for _, r := range v.Resumen {
			fmt.Fprintln(out, "  ·", r)
		}
		fmt.Fprint(out, "¿Lo adoptas? Escribe sí: ")
		r, err := bufio.NewReader(in).ReadString('\n')
		if err != nil && err != io.EOF {
			return err
		}
		if r = strings.ToLower(strings.TrimSpace(r)); r != "sí" && r != "si" {
			return errors.New("no se adoptó nada")
		}
		if v, err = mapa.Adoptar(raiz, v.Huella); err == nil {
			fmt.Fprintf(out, "Mapa v%d vigente\n", v.Numero)
		}
		return err
	}
	return uso
}

// vincularMision adopta un vínculo misión–función por el ID estable de la función.
func vincularMision(ctx context.Context, mision, funcion string, in io.Reader, out io.Writer) error {
	if err := soloOwner(in); err != nil {
		return err
	}
	s, err := app.AbrirEncargos()
	if err != nil {
		return err
	}
	v, m, _, err := mapa.Actual(ctx, s.Raiz())
	if err != nil {
		return err
	}
	i := slices.IndexFunc(m.Funciones, func(f mapa.Funcion) bool { return f.ID == funcion })
	if v.Huella == "" || i < 0 {
		return fmt.Errorf("la función %q no está en el mapa adoptado", funcion)
	}
	x, err := s.StudioDe(mision)
	if err != nil {
		return fmt.Errorf("no consta la misión %s en este proyecto", mision)
	}
	fmt.Fprintf(out, "Misión %s «%s» · %s\nFunción %s «%s»\n¿Cuenta para esa función? Escribe sí: ", x.ID, x.Titulo, x.Estado, funcion, m.Funciones[i].Nombre)
	r, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && err != io.EOF {
		return err
	}
	if r = strings.ToLower(strings.TrimSpace(r)); r != "sí" && r != "si" {
		return errors.New("no se vinculó nada")
	}
	if err = mapa.AdoptarVinculo(s.Raiz(), x.ID, funcion); err == nil {
		fmt.Fprintln(out, "Vinculada: ya cuenta en el avance de la función.")
	}
	return err
}

func enJSON(out io.Writer, v any) error {
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func textoAvance(a app.Avance) string {
	switch {
	case a.Total == 0:
		return "avance desconocido, sin misiones"
	case a.Porcentaje == nil:
		return fmt.Sprintf("avance desconocido, %d de %d misiones integradas y alguna no consta", a.Integradas, a.Total)
	}
	return fmt.Sprintf("%d %% (%d de %d misiones integradas)", *a.Porcentaje, a.Integradas, a.Total)
}

func mostrarCitas(out io.Writer, que string, cs []mapa.Cita) {
	for _, c := range cs {
		nota := ""
		if c.Estado != mapa.CitaVigente {
			nota = " · " + c.Estado
		}
		fmt.Fprintf(out, "      %s: %s%s\n", que, c, nota)
	}
}

func mostrarMapa(out io.Writer, v app.VistaMapa) {
	fmt.Fprintf(out, "%s: %s\n", v.Producto.Nombre, v.Producto.Que)
	fmt.Fprintln(out, "Para quién:", v.Producto.ParaQuien)
	if v.Adoptado {
		fmt.Fprintf(out, "Mapa v%d, adoptado\n", v.Version)
	}
	reglas := map[string]app.VistaRegla{}
	for _, r := range v.Reglas {
		reglas[r.ID] = r
	}
	funciones := map[string]app.VistaFuncion{}
	for _, f := range v.Funciones {
		funciones[f.ID] = f
	}
	duda := func(si bool) string {
		if si {
			return " · en duda, cambió lo que cita"
		}
		return ""
	}
	visto := map[string]bool{}
	for _, c := range v.Componentes {
		fmt.Fprintf(out, "\n■ %s · %s\n  %s\n", c.Nombre, textoAvance(c.Avance), c.Proposito)
		for _, id := range c.Reglas {
			r := reglas[id]
			fmt.Fprintf(out, "  Regla: %s%s\n", r.Texto, duda(r.EnDuda))
			mostrarCitas(out, "código", r.Codigo)
			mostrarCitas(out, "prueba", r.Pruebas)
		}
		for _, id := range c.Funciones {
			f := funciones[id]
			if visto[id] {
				fmt.Fprintf(out, "  Función: %s (ya descrita arriba)\n", f.Nombre)
				continue
			}
			visto[id] = true
			fmt.Fprintf(out, "  Función: %s · %s · %s%s\n      %s\n", f.Nombre, f.Estado, textoAvance(f.Avance), duda(f.EnDuda), f.Proposito)
			for _, m := range f.Misiones {
				fmt.Fprintf(out, "      misión %s: %s · %s\n", m.ID, m.Titulo, m.Estado)
			}
			if len(f.Agentes) > 0 {
				fmt.Fprintln(out, "      agentes:", strings.Join(f.Agentes, ", "))
			}
			mostrarCitas(out, "código", f.Codigo)
			mostrarCitas(out, "prueba", f.Pruebas)
		}
	}
	if len(v.SinFuncion) > 0 {
		fmt.Fprintf(out, "\nMisiones que ninguna función reclama: %d\n", len(v.SinFuncion))
	}
	mostrarFalta(out, v)
}

func mostrarFalta(out io.Writer, v app.VistaMapa) {
	for _, x := range v.Vinculos {
		fmt.Fprintf(out, "\nMisión %s entregada, propone contar para la función %s (%s). No cuenta hasta: %s\n", x.Mision, x.Funcion, x.Procedencia, x.Orden)
	}
	for _, p := range v.Propuestos {
		fmt.Fprintf(out, "\nMapa v%d propuesto, sin adoptar: %s\n  %s\n", p.Version, strings.Join(p.Resumen, " · "), p.Orden)
	}
	if len(v.Falta) > 0 {
		fmt.Fprintln(out, "\nNo se sabe:")
		for _, f := range v.Falta {
			fmt.Fprintln(out, "  ·", f)
		}
	}
}

func mostrarC4(out io.Writer, v app.VistaMapa) {
	fmt.Fprintf(out, "1 · Contexto: %s, %s\n", v.Producto.Nombre, v.Producto.Que)
	for _, p := range v.C4.Personas {
		fmt.Fprintf(out, "  persona %s: %s\n", p.Nombre, p.Que)
	}
	for _, p := range v.C4.Sistemas {
		fmt.Fprintf(out, "  sistema %s: %s\n", p.Nombre, p.Que)
	}
	fmt.Fprintln(out, "\n2 · Contenedores")
	for _, c := range v.C4.Contenedores {
		tec := ""
		if c.Tecnologia != "" {
			tec = " (" + c.Tecnologia + ")"
		}
		fmt.Fprintf(out, "  %s%s: %s\n", c.Nombre, tec, c.Que)
		if len(c.Usa) > 0 {
			fmt.Fprintln(out, "    usa:", strings.Join(c.Usa, ", "))
		}
	}
	fmt.Fprintln(out, "\n3 · Componentes")
	for _, c := range v.C4.Componentes {
		fmt.Fprintf(out, "  %s: %s, %s\n", c.Nombre, plural(len(c.Modulos), "módulo", "módulos"), plural(c.Lineas, "línea", "líneas"))
		for _, r := range v.C4.Relaciones {
			if r.De == c.ID {
				fmt.Fprintf(out, "    usa %s (%s)\n", r.A, plural(r.Veces, "vez", "veces"))
			}
		}
	}
	fmt.Fprintln(out, "\n4 · Código")
	for _, c := range v.C4.Componentes {
		for _, f := range c.Codigo[:min(3, len(c.Codigo))] {
			fmt.Fprintf(out, "  %s: %s · %s:%d\n", c.Nombre, f.Nombre, f.Ruta, f.Linea)
		}
	}
	if n := len(v.C4.SinSitio); n > 0 {
		fmt.Fprintf(out, "\nFuera del mapa: %s\n", strings.Join(v.C4.SinSitio, ", "))
	}
	mostrarFalta(out, v)
}
