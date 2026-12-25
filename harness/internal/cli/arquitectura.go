package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"orq/internal/arquitectura"
	"orq/internal/identidad"
)

const usoArquitectura = `  orq2 arquitectura [--json]                                    componentes, relaciones y funciones del último commit, con ruta:línea
`

func runArquitectura(args []string, out, errs io.Writer) int {
	enJSON := slices.Equal(args, []string{"--json"})
	if len(args) > 0 && !enJSON {
		fmt.Fprint(errs, strings.ReplaceAll(usoArquitectura, "orq2", identidad.Comando()))
		return 2
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	m, err := arquitectura.Leer(ctx, ".")
	if err != nil {
		fmt.Fprintln(errs, identidad.Comando()+" arquitectura:", err)
		return 1
	}
	if enJSON {
		enc := json.NewEncoder(out)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		if enc.Encode(m) != nil {
			return 1
		}
		return 0
	}
	usa := map[string][]string{}
	for _, r := range m.Relaciones {
		usa[r.De] = append(usa[r.De], r.A)
	}
	fmt.Fprintf(out, "%d componentes y %d relaciones en el commit %s\n", len(m.Componentes), len(m.Relaciones), m.Revision[:12])
	fmt.Fprintln(out, "La capa se deduce del nombre de la carpeta. Lo que no está confirmado en Git no aparece.")
	for _, c := range m.Componentes {
		fmt.Fprintf(out, "\n%s · %s · archivos: %d · líneas: %d\n", c.Ruta, c.Capa, c.Archivos, c.Lineas)
		if c.Proposito != "" {
			fmt.Fprintln(out, "  "+c.Proposito)
		}
		if len(usa[c.ID]) > 0 {
			fmt.Fprintln(out, "  Usa:", strings.Join(usa[c.ID], ", "))
		}
		for _, f := range c.Funciones[:min(5, len(c.Funciones))] {
			fmt.Fprintf(out, "  - %s · %s:%d", f.Nombre, f.Ruta, f.Linea)
			if f.Doc != "" {
				fmt.Fprint(out, " · ", f.Doc)
			}
			fmt.Fprintln(out)
		}
		if n := len(c.Funciones) - 5; n > 0 {
			fmt.Fprintf(out, "  … y %d más con --json\n", n)
		}
	}
	if len(m.Omitido) > 0 {
		fmt.Fprintln(out, "\nOmitido:")
		for _, v := range m.Omitido {
			fmt.Fprintln(out, "  -", v)
		}
	}
	return 0
}
