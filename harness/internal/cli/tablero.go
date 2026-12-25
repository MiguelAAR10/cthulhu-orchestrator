package cli

import (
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
)

const usoTablero = `  orq2 tablero [--json]                                         tarjetas por estado y prioridad, con su función, componentes, dependencias y versiones
`

var nombreColumna = map[string]string{
	app.ColPropuesta: "Esperan tu sí", app.ColCola: "En cola", app.ColCurso: "En curso", app.ColRevision: "En revisión", app.ColParada: "Paradas",
	app.ColEntregada: "Entregadas, sin integrar", app.ColIntegrada: "Integradas", app.ColCerrada: "Cerradas", app.ColDesconocida: "Estado desconocido",
}

func runTablero(args []string, out, errs io.Writer) int {
	enJSON := slices.Equal(args, []string{"--json"})
	err := error(nil)
	if len(args) > 0 && !enJSON {
		err = errors.New("solo admite --json")
	}
	var t app.Tablero
	if err == nil {
		t, err = tableroAqui()
	}
	if err == nil && enJSON {
		enc := json.NewEncoder(out)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		err = enc.Encode(t)
	} else if err == nil {
		mostrarTablero(out, t)
	}
	if err != nil {
		fmt.Fprintln(errs, identidad.Comando()+" tablero:", err)
		return 1
	}
	return 0
}

func tableroAqui() (app.Tablero, error) {
	s, err := app.AbrirEncargos()
	if err != nil {
		return app.Tablero{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	mapa, falla := arquitectura.Leer(ctx, s.Raiz())
	if falla != nil {
		return s.Tablero(nil)
	}
	return s.Tablero(&mapa)
}

func mostrarTablero(out io.Writer, t app.Tablero) {
	if t.Ejemplo {
		fmt.Fprintln(out, app.RotuloEjemplo)
	}
	if len(t.Tarjetas) == 0 {
		fmt.Fprintln(out, "No hay tarjetas")
	}
	antes := ""
	for _, c := range t.Tarjetas {
		if c.Columna != antes {
			fmt.Fprintf(out, "\n%s: %d\n", nombreColumna[c.Columna], t.Cuenta[c.Columna])
			antes = c.Columna
		}
		prioridad := c.Prioridad
		if !c.PrioridadDada {
			prioridad += " por defecto"
		}
		fmt.Fprintf(out, "  %s · %s · %s\n", prioridad, unaLinea(c.Titulo, 90), c.ID)
		partes := app.Desconocido
		if len(c.Componentes) > 0 {
			partes = strings.Join(c.Componentes, ", ")
		}
		fmt.Fprintf(out, "     Función: %s · Componentes: %s\n", unaLinea(c.Funcion, 60), unaLinea(partes, 120))
		if c.Espera != "" {
			fmt.Fprintln(out, "     "+unaLinea(c.Espera, 160))
		}
		for _, d := range c.DependeDe {
			fmt.Fprintf(out, "     Depende de: %s (%s)\n", unaLinea(d.Titulo, 80), strings.ToLower(nombreColumna[d.Columna]))
		}
		if len(c.Bloquea) > 0 {
			fmt.Fprintf(out, "     Frena a: %s\n", plural(len(c.Bloquea), "tarjeta", "tarjetas"))
		}
		if len(c.Versiones) > 1 {
			v := c.Versiones[0]
			fmt.Fprintf(out, "     Versiones: %d. En la última cambió %s\n", len(c.Versiones), strings.Join(v.Cambios, ", "))
		}
	}
	if len(t.Evolucion) > 0 {
		fmt.Fprintln(out, "\nEvolución del producto")
	}
	for _, h := range t.Evolucion[:min(5, len(t.Evolucion))] {
		fmt.Fprintf(out, "  %d. %s\n     %s. %s\n", h.N, unaLinea(h.Titulo, 90), unaLinea(h.ParaQue, 120), unaLinea(h.Antes, 140))
	}
	for _, a := range t.Avisos {
		fmt.Fprintln(out, "\nAviso:", a)
	}
}
