package cli

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"orq/internal/app"
	"orq/internal/identidad"
)

const usoLimpiar = `  orq2 limpiar [--json]           carpetas, copias y ramas de Cthulhu: tamaño, motivo y si se pueden borrar. No borra
  orq2 limpiar aplicar HUELLA     borra esa lista exacta, solo desde la terminal del responsable
`

func runLimpiar(args []string, in io.Reader, out, errs io.Writer) int {
	if err := limpiar(args, in, out); err != nil {
		fmt.Fprintln(errs, identidad.Comando()+" limpiar:", err)
		return 1
	}
	return 0
}

func limpiar(args []string, in io.Reader, out io.Writer) error {
	enJSON := len(args) == 1 && args[0] == "--json"
	aplicar := len(args) == 2 && args[0] == "aplicar"
	if len(args) > 0 && !enJSON && !aplicar {
		return errors.New(strings.ReplaceAll(strings.TrimSpace(usoLimpiar), "orq2", identidad.Comando()))
	}
	if aplicar {
		if err := soloOwner(in); err != nil {
			return err
		}
	}
	s, err := app.AbrirEncargos()
	if err != nil {
		return err
	}
	if aplicar {
		return limpiarAplicar(s, args[1], in, out)
	}
	l, err := s.Limpieza()
	if err != nil {
		return err
	}
	if enJSON {
		enc := json.NewEncoder(out)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		return enc.Encode(l)
	}
	borrables := l.Borrables()
	fmt.Fprintf(out, "Se pueden borrar: %d%s\n", len(borrables), enTotal(borrables))
	for _, v := range borrables {
		mostrarElemento(out, v)
	}
	if quedan := len(l.Elementos) - len(borrables); quedan > 0 {
		fmt.Fprintf(out, "\nSe conservan: %d\n", quedan)
		for _, v := range l.Elementos {
			if !v.Borrable {
				mostrarElemento(out, v)
			}
		}
	}
	if l.Huella != "" {
		fmt.Fprintf(out, "\nNo se ha borrado nada. Para borrar esa lista, en tu terminal:\n  %s limpiar aplicar %s\n", identidad.Comando(), l.Huella)
	}
	return nil
}

func limpiarAplicar(s app.Encargos, huella string, in io.Reader, out io.Writer) error {
	hechos, err := s.LimpiarAplicar(huella, func(l app.Limpieza) error {
		fmt.Fprintf(out, "Voy a borrar %d%s:\n", len(l.Elementos), enTotal(l.Elementos))
		for _, v := range l.Elementos {
			mostrarElemento(out, v)
		}
		fmt.Fprint(out, "👉 Escribe «sí» para borrar: ")
		linea, err := bufio.NewReader(in).ReadString('\n')
		if err != nil || !strings.EqualFold(strings.TrimSpace(linea), "sí") {
			return errors.New("sin aprobación, no se borró nada")
		}
		return nil
	})
	for _, v := range hechos {
		if v.Borrado {
			fmt.Fprintf(out, "Borrado %s %s · para recuperarlo: %s\n", v.Tipo, v.Nombre, v.Recuperar())
		} else {
			fmt.Fprintf(out, "Se conserva %s %s: %s\n", v.Tipo, v.Nombre, v.Motivo)
		}
	}
	return err
}

func mostrarElemento(out io.Writer, v app.ElementoLimpieza) {
	fmt.Fprintf(out, "  %s %s", v.Tipo, v.Nombre)
	if v.Tipo != "rama" && v.Tipo != "apartado" {
		fmt.Fprint(out, " · ", tamano(v.Bytes))
	}
	if v.Titulo != "" {
		fmt.Fprint(out, " · ", v.Titulo)
	}
	fmt.Fprintf(out, "\n    %s\n", v.Motivo)
}

func enTotal(vs []app.ElementoLimpieza) string {
	var total int64
	for _, v := range vs {
		if v.Bytes != nil {
			total += *v.Bytes
		}
	}
	if total == 0 {
		return ""
	}
	return " · " + tamano(&total)
}

func tamano(b *int64) string {
	switch {
	case b == nil:
		return "tamaño desconocido"
	case *b >= 1e9:
		return fmt.Sprintf("%.1f GB", float64(*b)/1e9)
	case *b >= 1e6:
		return fmt.Sprintf("%.1f MB", float64(*b)/1e6)
	}
	return fmt.Sprintf("%.1f kB", float64(*b)/1e3)
}
