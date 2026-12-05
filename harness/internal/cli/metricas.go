package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"time"

	"orq/internal/app"
	"orq/internal/identidad"
	"orq/internal/slice"
)

func runMetricas(args []string, stdout, stderr io.Writer) int {
	p, err := app.OpenMetrics()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	var desde time.Time
	jsonOut := false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--json":
			jsonOut = true
		case "--desde":
			if i+1 < len(args) {
				desde, _ = time.Parse("2006-01-02", args[i+1])
				i++
			}
		}
	}
	m := p.Slices().Metricas(desde, time.Now())
	if jsonOut {
		raw, _ := json.MarshalIndent(m, "", "  ")
		fmt.Fprintln(stdout, string(raw))
		return 0
	}
	code := 0
	if identidad.EsOrq2() {
		code = printRecapMetrics(p, stdout, stderr)
	}
	cerrados := m.Aceptados + m.Rechazados
	fmt.Fprintf(stdout, "slices aceptados e integrados: %d · rechazados: %d\n", m.Aceptados, m.Rechazados)
	if cerrados >= 5 {
		fmt.Fprintf(stdout, "aceptados al primer intento: %.0f %%\n", 100*float64(m.VerdesALaPrimera)/float64(max(m.Aceptados, 1)))
	} else {
		fmt.Fprintf(stdout, "aceptados al primer intento: %d (con menos de 5 slices no se dan porcentajes)\n", m.VerdesALaPrimera)
	}
	fmt.Fprintf(stdout, "intentos: %d · verificaciones: %d · fallos sin progreso: %d\n", m.Intentos, m.Verificaciones, m.FallosSinProgreso)
	fmt.Fprintf(stdout, "horas de punta a punta (media, aceptados): %.1f\n", m.HorasMedias)
	for _, ruta := range []string{slice.RutaFix, slice.RutaSlice} {
		mr := m.PorRuta[ruta]
		primero := fmt.Sprintf("%d al primer intento", mr.VerdesALaPrimera)
		if mr.Aceptados >= 5 {
			primero = fmt.Sprintf("%.0f %% al primer intento", 100*float64(mr.VerdesALaPrimera)/float64(mr.Aceptados))
		}
		fmt.Fprintf(stdout, "ruta %s: %d aceptados · %s · %.1f h de media\n", ruta, mr.Aceptados, primero, mr.HorasMedias)
	}
	if m.Decididos > 0 {
		fmt.Fprintf(stdout, "verificado → decisión: mediana %.0f min (%d decididos)\n", m.DecisionMinMediana, m.Decididos)
	} else {
		fmt.Fprintln(stdout, "verificado → decisión: sin decisiones medidas todavía")
	}
	fmt.Fprintf(stdout, "sin decidir tras 24 h: %d\n", m.SinDecidir24h)
	fmt.Fprintf(stdout, "intentos nuevos por causa: worker %d · examen %d\n", m.IntentosPorCausa[slice.CausaWorker], m.IntentosPorCausa[slice.CausaExamen])
	if m.TarjetasAprobadas > 0 {
		fmt.Fprintf(stdout, "tarjeta lista → aprobada: mediana %.0f min (%d aprobadas)\n", m.TarjetaMinMediana, m.TarjetasAprobadas)
	} else {
		fmt.Fprintln(stdout, "tarjeta lista → aprobada: sin tarjetas aprobadas todavía")
	}
	fmt.Fprintf(stdout, "exámenes corregidos tras abrir: %d en %d slices cerrados (%.1f por 10)\n", m.CorreccionesExamen, cerrados, m.CorreccionesPor10)
	fmt.Fprintf(stdout, "fixes que subieron a slice: %d (cuentan en slice, donde terminaron)\n", m.Ascendidos)
	fmt.Fprintf(stdout, "en cuarentena: %d · recursos sobrantes: `orq doctor`\n", m.Cuarentena)
	fmt.Fprintln(stdout, "costo por slice y tiempo humano: n/d (orq no los registra todavía)")
	return code
}
