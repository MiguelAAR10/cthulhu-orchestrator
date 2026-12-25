package cli

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"orq/internal/habilidades"
	"orq/internal/identidad"
	"orq/internal/orqdir"
)

const usoHabilidades = `  orq2 skills lista [--json] | comprobar [--json] | uso [--json] | ver HUELLA | proponer ARCHIVO.json
  orq2 skills adoptar HUELLA | retirar NOMBRE      los decide el responsable, en su terminal
`

func init() { habilidades.OrdenesRotas, habilidades.NotaExiste = ordenesRotas, notaExiste }

// notaExiste comprueba en el Brain del proyecto el caso que cita una habilidad.
func notaExiste(nota string) error {
	b, err := abrirBrain()
	if err != nil {
		return fmt.Errorf("no se pudo comprobar la nota %s: %w", nota, err)
	}
	defer b.root.Close()
	notas, _, err := b.notas()
	if err != nil {
		return err
	}
	if _, ok := notas[nota]; !ok {
		return fmt.Errorf("la nota %s no existe en el Brain de este proyecto", nota)
	}
	return nil
}

var (
	enCodigo     = regexp.MustCompile("`[^`\n]+`")
	ordenNuestra = regexp.MustCompile(`(?:^|[\s;|&(])(?:orq2?|cthulhu) ([a-z-]+)(?: ([a-z]+))?`)
)

// ordenesRotas mira solo lo escrito como código: en la prosa, «cthulhu propone» no es una orden.
func ordenesRotas(texto string) []string {
	var malas []string
	for _, c := range enCodigo.FindAllString(texto, -1) {
		for _, m := range ordenNuestra.FindAllStringSubmatch(strings.Trim(c, "`"), -1) {
			es := enEspanol([]string{m[1], m[2]})
			if es[0] == "ayuda" || es[0] == "help" || strings.HasPrefix(es[0], "-") {
				continue
			}
			subs, ok := comandos[es[0]]
			if !ok || subs != nil && m[2] != "" && !slices.Contains(subs, es[1]) {
				malas = append(malas, strings.TrimSpace(m[1]+" "+m[2]))
			}
		}
	}
	return malas
}

var ordenesHabilidades = []string{"lista", "comprobar", "ver", "proponer", "adoptar", "retirar", "uso"}

// esHabilidades dice si la orden es de aquí o de las skills del perfil, que siguen igual.
func esHabilidades(args []string) bool {
	return len(args) > 0 && slices.Contains(ordenesHabilidades, args[0]) && (args[0] != "ver" || len(args) == 2)
}

func runHabilidades(args []string, in io.Reader, out, errs io.Writer) int {
	err := ordenHabilidades(args, in, out)
	if err != nil {
		fmt.Fprintln(errs, identidad.Comando()+" skills:", err)
		return 1
	}
	return 0
}

func ordenHabilidades(args []string, in io.Reader, out io.Writer) error {
	cmd, args := args[0], args[1:]
	raiz, err := orqdir.Root()
	if err != nil {
		return err
	}
	if cmd == "lista" || cmd == "comprobar" {
		if len(args) > 1 || len(args) == 1 && args[0] != "--json" {
			return errors.New(strings.ReplaceAll(strings.TrimSpace(usoHabilidades), "orq2", identidad.Comando()))
		}
		return listarHabilidades(raiz, cmd == "comprobar", len(args) == 1, out)
	}
	if cmd == "uso" {
		return usoDeSkills(args, out)
	}
	if len(args) != 1 {
		return errors.New(strings.ReplaceAll(strings.TrimSpace(usoHabilidades), "orq2", identidad.Comando()))
	}
	switch cmd {
	case "ver":
		_, texto, err := habilidades.Ver(raiz, args[0])
		if err == nil {
			fmt.Fprint(out, texto)
		}
		return err
	case "proponer":
		if err := noEsResponsable(); err != nil {
			return err
		}
		v, err := habilidades.Proponer(raiz, args[0])
		if err == nil {
			fmt.Fprintf(out, "Propuesta %s v%d. Ningún agente la recibe hasta que el responsable ejecute en su terminal: %s skills adoptar %s\n", v.Nombre, v.Version, identidad.Comando(), v.Huella[:12])
		}
		return err
	case "adoptar":
		if err := soloOwner(in); err != nil {
			return err
		}
		v, texto, err := habilidades.Ver(raiz, args[0])
		if err != nil {
			return err
		}
		if v.Estado == habilidades.Activa {
			return fmt.Errorf("%s v%d ya está activa", v.Nombre, v.Version)
		}
		fmt.Fprintf(out, "%s\nHuella %s · hoy está %s\n", texto, v.Huella, v.Estado)
		if err := confirmarSi(in, out); err != nil {
			return err
		}
		if v, err = habilidades.Adoptar(raiz, v.Huella); err == nil { // la huella entera: lo leído es lo activado
			fmt.Fprintf(out, "Activa: %s v%d\n", v.Nombre, v.Version)
		}
		return err
	default: // retirar
		if err := soloOwner(in); err != nil {
			return err
		}
		fmt.Fprintf(out, "Los agentes dejarán de recibir %s. Su texto se conserva.\n", args[0])
		if err := confirmarSi(in, out); err != nil {
			return err
		}
		v, err := habilidades.Retirar(raiz, args[0])
		if err == nil {
			fmt.Fprintf(out, "Retirada: %s v%d. Para volver: %s skills adoptar %s\n", v.Nombre, v.Version, identidad.Comando(), v.Huella[:12])
		}
		return err
	}
}

func confirmarSi(in io.Reader, out io.Writer) error {
	fmt.Fprint(out, "👉 Escribe «sí» para confirmar: ")
	linea, err := bufio.NewReader(in).ReadString('\n')
	if err != nil || !strings.EqualFold(strings.TrimSpace(linea), "sí") {
		return errors.New("sin confirmación, no cambió nada")
	}
	return nil
}

func listarHabilidades(raiz string, soloProblemas, formatoJSON bool, out io.Writer) error {
	hs, err := habilidades.Listar(raiz)
	if err != nil {
		return err
	}
	malas := 0
	vistas := []habilidades.Habilidad{}
	for _, h := range hs {
		if h.Estado == habilidades.Problemas {
			malas++
		} else if soloProblemas {
			continue
		}
		vistas = append(vistas, h)
	}
	if formatoJSON {
		enc := json.NewEncoder(out)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		err = enc.Encode(vistas)
	} else {
		una := func(s string) string { // una descripción ajena no mueve la terminal ni la llena
			r := []rune(strings.Map(func(r rune) rune {
				if raro(r) {
					return ' '
				}
				return r
			}, s))
			if len(r) > 160 {
				r = append(r[:159], '…')
			}
			return string(r)
		}
		for _, h := range vistas {
			usos := ""
			if h.Usos != nil {
				usos = " · " + plural(*h.Usos, "encargo", "encargos")
			}
			fmt.Fprintf(out, "%s · %s · %s · %s%s\n   %s\n", una(h.Nombre), h.Estado, h.Origen, h.Version, usos, una(h.Descripcion))
			if h.Motivo != "" {
				fmt.Fprintf(out, "   → %s\n", strings.Map(func(r rune) rune {
					if raro(r) {
						return ' '
					}
					return r
				}, h.Motivo))
			}
		}
		fmt.Fprintf(out, "%d skills, %d con problemas\n", len(hs), malas)
	}
	if err == nil && soloProblemas && malas > 0 {
		return fmt.Errorf("%d de %d skills tienen algo que arreglar", malas, len(hs))
	}
	return err
}
