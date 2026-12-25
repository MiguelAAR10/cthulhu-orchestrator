package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"orq/internal/app"
	"orq/internal/gitx"
	"orq/internal/identidad"
)

const usoCalidad = `uso:
  orq2 calidad detectar [--json]        lee el proyecto y propone controles. No ejecuta ni guarda
  orq2 calidad guardar [ARCHIVO.json]   en tu terminal: declara los detectados, o los del archivo
  orq2 calidad ver [--json]             los declarados, en su orden
Archivo: {"controles":[{"nombre":"lint","comando":["make","lint"],"obligatorio":true}]}`

func runCalidad(args []string, in io.Reader, out, errs io.Writer) int {
	if err := calidad(args, in, out); err != nil {
		fmt.Fprintln(errs, identidad.Comando()+" calidad:", err)
		return 1
	}
	return 0
}

func calidad(args []string, in io.Reader, out io.Writer) error {
	uso := errors.New(strings.ReplaceAll(usoCalidad, "orq2", identidad.Comando()))
	if len(args) == 0 {
		return uso
	}
	cmd, args := args[0], args[1:]
	enJSON := slices.Equal(args, []string{"--json"})
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	raiz, err := gitx.Principal(ctx, ".", "rev-parse", "--show-toplevel")
	if err != nil {
		return err
	}
	if dirs, err := gitx.Principal(ctx, ".", "rev-parse", "--path-format=absolute", "--git-dir", "--git-common-dir"); err != nil {
		return err
	} else if d := strings.Split(dirs, "\n"); len(d) != 2 || d[0] != d[1] {
		return errors.New("usa calidad desde el checkout principal: los controles se declaran una vez por proyecto")
	}
	cs := []app.Control{}
	switch {
	case cmd == "detectar" && (enJSON || len(args) == 0):
		ps, err := app.DetectarControles(raiz)
		if err != nil {
			return err
		}
		if enJSON {
			return calidadJSON(out, "propuestos", ps)
		}
		if len(ps) == 0 {
			fmt.Fprintln(out, "No reconozco ningún control en Makefile, package.json, go.mod ni pyproject.toml.")
			return nil
		}
		fmt.Fprintln(out, "Propuestos, sin ejecutar ni guardar:")
		for i, p := range ps {
			fmt.Fprintf(out, "  %d. %s: %q · de %s\n", i+1, p.Nombre, p.Comando, p.Origen)
		}
		fmt.Fprintf(out, "Para declararlos, en tu terminal: %s calidad guardar\n", identidad.Comando())
		return nil
	case cmd == "ver" && (enJSON || len(args) == 0):
		if cs, err = app.LeerControles(raiz); err != nil {
			return err
		}
		if enJSON {
			return calidadJSON(out, "controles", append([]app.Control{}, cs...))
		}
		if len(cs) == 0 {
			fmt.Fprintf(out, "Sin controles declarados: cada tarjeta corre solo su comando y la búsqueda de claves. Para proponerlos: %s calidad detectar\n", identidad.Comando())
			return nil
		}
		mostrarControles(out, cs)
		return nil
	case cmd == "guardar" && len(args) <= 1 && !enJSON:
		if err = soloOwner(in); err != nil {
			return err
		}
		if len(args) == 1 {
			raw, err := os.ReadFile(args[0])
			if err != nil {
				return err
			}
			if cs, err = app.InterpretarControles(raw); err != nil {
				return err
			}
		} else {
			ps, err := app.DetectarControles(raiz)
			if err != nil {
				return err
			}
			if len(ps) == 0 {
				return errors.New("no hay controles que proponer. Decláralos con un archivo")
			}
			for _, p := range ps {
				cs = append(cs, p.Control)
			}
		}
		mostrarControles(out, cs)
		fmt.Fprint(out, "Sustituyen a los declarados y las tarjetas anteriores tendrán que renovarse.\n👉 Escribe «sí» para guardarlos: ")
		linea, err := bufio.NewReader(in).ReadString('\n')
		if err != nil || !strings.EqualFold(strings.TrimSpace(linea), "sí") {
			return errors.New("no se guardó nada")
		}
		if err = app.GuardarControles(raiz, cs); err != nil {
			return err
		}
		fmt.Fprintln(out, "Guardados. Las próximas tarjetas los muestran y su sí los cubre.")
		return nil
	}
	return uso
}

func mostrarControles(out io.Writer, cs []app.Control) {
	for i, c := range cs {
		tipo := "obligatorio"
		if !c.Obligatorio {
			tipo = "solo informa"
		}
		fmt.Fprintf(out, "  %d. %s: %q (%s)\n", i+1, c.Nombre, c.Comando, tipo)
	}
	fmt.Fprintln(out, "  Siempre: claves en el cambio.")
}

func calidadJSON(out io.Writer, clave string, v any) error {
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(map[string]any{clave: v})
}
