package cli

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"orq/internal/app"
	"orq/internal/identidad"
)

const usoDemo = `  orq2 demo [CARPETA]              proyecto con datos de ejemplo para enseñar Studio, sin gastar tokens
`

func runDemo(args []string, out, errs io.Writer) int {
	cmd := identidad.Comando()
	if len(args) > 1 || len(args) == 1 && strings.HasPrefix(args[0], "-") {
		fmt.Fprint(errs, usoDemo)
		return 2
	}
	carpeta := "cthulhu-ejemplo"
	if len(args) == 1 {
		carpeta = args[0]
	}
	err := noEsResponsable()
	if err == nil && carpeta == "" {
		err = errors.New("falta el nombre de la carpeta")
	}
	if err == nil {
		carpeta, err = app.CrearEjemplo(carpeta)
	}
	if err != nil {
		fmt.Fprintln(errs, cmd+" demo:", err)
		return 1
	}
	fmt.Fprintf(out, `%s, en %s
  Cinco misiones de muestra: propuesta, en curso, retomada, entregada e integrada. Ninguna ocurrió.
  No se pueden aprobar ni ejecutar, y no cuentan en las medidas.

  Para verlo:
    cd %s && %s studio --puerto 13160
  Para quitarlo, borra esa carpeta.
`, app.RotuloEjemplo, carpeta, enComillas(carpeta), cmd)
	return 0
}

// enComillas deja una ruta lista para pegar en la terminal.
func enComillas(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
