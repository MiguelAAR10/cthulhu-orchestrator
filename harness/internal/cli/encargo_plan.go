package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"orq/internal/app"
	"orq/internal/identidad"
)

const usoEntrada = `  orq2 entrada github [N]        issues abiertos, o uno entero con su huella, en JSON. Solo lee
`

// encargoPlan atiende lo que trata de varias tarjetas. Dice si la orden era suya.
func encargoPlan(s app.Encargos, cmd string, args []string, out io.Writer) (bool, error) {
	switch {
	case cmd == "proponer" && len(args) == 1 && app.EsPlan(args[0]):
		p, err := s.ProponerPlan(args[0])
		if err == nil {
			mostrarTarjetas(out, p)
		}
		return true, err
	case cmd == "renovar" && (len(args) == 1 || len(args) == 2):
		archivo := ""
		if len(args) == 2 {
			archivo = args[1]
		}
		e, err := s.Renovar(args[0], archivo)
		if err == nil {
			fmt.Fprint(out, e.Tarjeta())
		}
		return true, err
	case cmd == "plan":
		formatoJSON := len(args) > 0 && args[len(args)-1] == "--json"
		if formatoJSON {
			args = args[:len(args)-1]
		}
		var ps []app.PlanEncargo
		var malos []string
		var err error
		switch len(args) {
		case 0:
			ps, malos, err = s.Planes()
		case 1:
			var p app.PlanEncargo
			p, err = s.Plan(args[0])
			ps = append(ps, p)
		default:
			err = errors.New(strings.ReplaceAll(strings.TrimSpace(usoEncargo), "orq2", identidad.Comando()))
		}
		if err != nil {
			return true, err
		}
		if formatoJSON {
			enc := json.NewEncoder(out)
			enc.SetEscapeHTML(false)
			return true, enc.Encode(map[string]any{"planes": ps, "ilegibles": append([]string{}, malos...)})
		}
		for _, p := range ps {
			mostrarTarjetas(out, p)
		}
		for _, id := range malos {
			fmt.Fprintf(out, "Plan %s · ilegible o a medias\n", id)
		}
		if len(ps)+len(malos) == 0 {
			fmt.Fprintln(out, "Ningún plan guardado")
		}
		return true, nil
	}
	return false, nil
}

func mostrarTarjetas(out io.Writer, p app.PlanEncargo) {
	fmt.Fprintf(out, "Plan %s · %s\n", p.ID, p.Necesidad)
	for _, t := range p.Tarjetas {
		fmt.Fprintf(out, "%d. %s · %s · %s\n   Para qué: %s\n   Por qué en este orden: %s\n", t.Orden, t.ID, t.Titulo, t.Estado, t.ParaQue, t.Motivo)
		if t.Espera != "" {
			fmt.Fprintf(out, "   Todavía no se puede aprobar: %s\n", t.Espera)
		}
	}
	fmt.Fprintf(out, "Cada tarjeta lleva su propio sí. Para mostrar una: %s encargo ver ID\n", identidad.Comando())
}

// avisarFuente cuenta si el issue de origen cambió. Desde el chat, el sí no vale sobre una petición
// que ya no es la misma; en la terminal, el responsable lo lee antes de decidir.
func avisarFuente(s app.Encargos, id string, out io.Writer, chat bool) error {
	cambio, aviso := s.CambioFuente(id)
	if cambio && chat {
		c := identidad.Comando()
		return fmt.Errorf("%s. Sin aprobación: vuelve a leerlo con %s entrada github N, o entrada linear ID, y usa %s encargo renovar %s ARCHIVO.json. Si la tarjeta sigue valiendo, el responsable puede aprobarla en su terminal", aviso, c, c, id)
	}
	if aviso != "" {
		fmt.Fprintln(out, "⚠️ "+aviso)
	}
	return nil
}

func runEntrada(args []string, out, errs io.Writer) int {
	v, err := entrada(args)
	if err == nil {
		enc := json.NewEncoder(out)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		err = enc.Encode(v)
	}
	if err != nil {
		fmt.Fprintln(errs, identidad.Comando()+" entrada:", err)
		return 1
	}
	return 0
}

func entrada(args []string) (any, error) {
	if len(args) > 0 && args[0] == "linear" {
		return entradaLinear(args[1:])
	}
	n := 0
	if len(args) == 2 {
		n, _ = strconv.Atoi(strings.TrimPrefix(args[1], "#"))
	}
	if len(args) < 1 || len(args) > 2 || args[0] != "github" || len(args) == 2 && n < 1 {
		return nil, errors.New("uso: " + identidad.Comando() + " entrada github [N] | linear [ID]")
	}
	s, err := app.AbrirEncargos()
	if err != nil {
		return nil, err
	}
	if n > 0 {
		return s.LeerGitHub(n)
	}
	return s.ListarGitHub()
}
