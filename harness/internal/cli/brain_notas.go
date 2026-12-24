package cli

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"orq/internal/app"
	"orq/internal/identidad"
	"orq/internal/orqdir"
	"orq/internal/state"
)

const usoBrain = `  orq2 brain crear ID [DIR] | anotar < nota.json | ver [NOTA] | buscar 'NECESIDAD'
  orq2 brain adoptar NOTA [--reemplaza OTRA] | retirar NOTA      los decide el responsable, en su terminal
`

// notaBrain es lo que se guarda de una decisión. El lector solo comparte la línea context.
type notaBrain struct {
	Nota       string   `json:"nota"` // nombre del archivo, sin .md
	Titulo     string   `json:"titulo"`
	Decision   string   `json:"decision"`
	Motivo     string   `json:"motivo"`
	Fuente     string   `json:"fuente"`
	Etiquetas  []string `json:"etiquetas"`
	Vence      string   `json:"vigente_hasta"`
	Obligacion string   `json:"obligacion"`
}

func runBrain(args []string, in io.Reader, out, errs io.Writer) int {
	if err := brain(args, in, out); err != nil {
		fmt.Fprintln(errs, identidad.Comando()+" brain:", err)
		return 1
	}
	return 0
}

func brain(args []string, in io.Reader, out io.Writer) error {
	uso := errors.New(strings.TrimSpace(usoBrain))
	if len(args) == 0 {
		return uso
	}
	cmd, args := args[0], args[1:]
	// Ni un worker ni un orquestador escriben la memoria del proyecto.
	if cmd != "ver" && cmd != "buscar" {
		if err := noEsResponsable(); err != nil {
			return err
		}
	}
	switch {
	case cmd == "crear" && (len(args) == 1 || len(args) == 2):
		return crearBrain(args, out)
	case cmd == "buscar" && len(args) == 1:
		sel, err := brainForNeed(args[0])
		if err == nil && !sel.Bound {
			err = errSinBrain()
		}
		if err != nil {
			return err
		}
		fmt.Fprint(out, sel.Render())
		return nil
	}
	b, err := abrirBrain()
	if err != nil {
		return err
	}
	defer b.root.Close()
	switch {
	case cmd == "anotar" && len(args) == 0:
		return b.anotar(in, out)
	case cmd == "ver" && len(args) == 0:
		return b.listar(out)
	case cmd == "ver" && len(args) == 1:
		raw, err := b.leer(args[0])
		if err == nil {
			_, err = out.Write(raw)
		}
		return err
	case cmd == "adoptar" && len(args) == 1:
		return b.cambiar(args[0], "", "adopted", in, out)
	case cmd == "adoptar" && len(args) == 3 && args[1] == "--reemplaza" && args[2] != args[0]:
		return b.cambiar(args[0], args[2], "adopted", in, out)
	case cmd == "retirar" && len(args) == 1:
		return b.cambiar(args[0], "", "superseded", in, out)
	}
	return uso
}

func errSinBrain() error {
	return errors.New("este proyecto no tiene Brain. Créalo con " + identidad.Comando() + " brain crear ID")
}

// Las notas viven fuera del repositorio, que puede ser público.
func crearBrain(args []string, out io.Writer) error {
	id := args[0]
	if !brainSlug.MatchString(id) {
		return errors.New("ID inválido: usa minúsculas, números y guiones")
	}
	previo, err := brainArgs("brain")
	if err != nil {
		return err
	}
	if len(previo) > 0 {
		return fmt.Errorf("este proyecto ya usa el Brain %s, en %s", previo[3], previo[1])
	}
	dir := filepath.Join(state.Dir(), "brains", id)
	if len(args) == 2 {
		dir = args[1]
	}
	if dir, err = filepath.Abs(dir); err != nil {
		return err
	}
	common, err := app.WorkflowGitDir()
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(dir), 0o700); err != nil {
		return err
	}
	real, err := filepath.EvalSymlinks(filepath.Dir(dir))
	if err != nil {
		return err
	}
	if rel, err := filepath.Rel(filepath.Dir(common), real); err == nil && rel != ".." && !strings.HasPrefix(rel, "../") {
		return errors.New("el Brain va fuera del repositorio, para no publicar sus notas")
	}
	// Mkdir falla si ya existe: nunca se mezcla con las notas de otro proyecto.
	if err = os.Mkdir(dir, 0o700); err != nil {
		return fmt.Errorf("%w. Para usar uno existente: %s workflow brain DIR ID", err, identidad.Comando())
	}
	if err = os.Mkdir(filepath.Join(dir, "notes"), 0o700); err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(dir, "README.md"), []byte("---\nid: "+id+"\ntype: project\n---\n\n# "+id+"\n"), 0o600); err != nil {
		return err
	}
	return configureBrain([]string{dir, id}, out)
}

type brainAbierto struct {
	root         *os.Root
	dir, project string
}

func abrirBrain() (brainAbierto, error) {
	args, err := brainArgs("brain")
	if err != nil {
		return brainAbierto{}, err
	}
	if len(args) == 0 {
		return brainAbierto{}, errSinBrain()
	}
	b := brainAbierto{dir: args[1], project: args[3]}
	if b.root, err = os.OpenRoot(b.dir); err != nil {
		return b, err
	}
	info, err := b.root.Lstat("notes")
	if m := brainHeader(b.root, "README.md"); m["id"] != b.project || m["type"] != "project" || err != nil || !info.IsDir() {
		b.root.Close()
		return b, fmt.Errorf("la carpeta vinculada no es el Brain de %q", b.project)
	}
	return b, nil
}

func (b brainAbierto) leer(nota string) ([]byte, error) {
	if !brainSlug.MatchString(nota) {
		return nil, errors.New("nombre de nota inválido")
	}
	path := "notes/" + nota + ".md"
	info, err := b.root.Lstat(path)
	if err != nil {
		return nil, fmt.Errorf("no existe la nota %s", nota)
	}
	if !info.Mode().IsRegular() || info.Size() > 256<<10 {
		return nil, fmt.Errorf("la nota %s no es un archivo normal o es demasiado grande", nota)
	}
	raw, err := b.root.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if m := parseBrainHeader(bytes.NewReader(raw)); m == nil || m["id"] != b.project+"-"+nota {
		return nil, fmt.Errorf("la nota %s es ilegible o de otro proyecto", nota)
	}
	return raw, nil
}

func (b brainAbierto) anotar(in io.Reader, out io.Writer) error {
	raw, err := io.ReadAll(io.LimitReader(in, 64<<10+1))
	if err != nil {
		return err
	}
	var n notaBrain
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if len(raw) > 64<<10 || d.Decode(&n) != nil || d.Decode(new(any)) != io.EOF {
		return errors.New(`nota JSON inválida. Campos: nota, titulo, decision, motivo, fuente, etiquetas, vigente_hasta (AAAA-MM-DD) y, si es una regla, obligacion`)
	}
	texto, err := n.texto(b.project, time.Now().Format(time.DateOnly))
	if err != nil {
		return err
	}
	// O_EXCL: una nota existente no se pisa.
	f, err := b.root.OpenFile("notes/"+n.Nota+".md", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("no se guardó %s: %w", n.Nota, err)
	}
	_, err = f.Write(texto)
	if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
		return errors.Join(err, b.root.Remove("notes/"+n.Nota+".md"))
	}
	fmt.Fprintf(out, "Propuesta guardada: %s. No cuenta como decisión hasta que el responsable ejecute en su terminal: %s brain adoptar %s\n", n.Nota, identidad.Comando(), n.Nota)
	return nil
}

func (n notaBrain) texto(project, hoy string) ([]byte, error) {
	if !brainSlug.MatchString(n.Nota) || len(n.Nota) > 80 {
		return nil, errors.New("nota: usa un nombre en minúsculas, números y guiones")
	}
	contexto := strings.TrimSuffix(strings.TrimSpace(n.Decision), ".") + ". Motivo: " + strings.TrimSpace(n.Motivo)
	for _, c := range [][2]string{{"titulo", n.Titulo}, {"decision", n.Decision}, {"motivo", n.Motivo}, {"fuente", n.Fuente}, {"decision y motivo", contexto}} {
		if strings.TrimSpace(c[1]) == "" || len(c[1]) > 1024 || strings.ContainsFunc(c[1], func(r rune) bool { return unicode.IsControl(r) || r == '\\' || r == '\u2028' || r == '\u2029' }) {
			return nil, fmt.Errorf("%s: escribe una sola línea, sin barras invertidas y de hasta 1024 bytes", c[0])
		}
	}
	for _, e := range n.Etiquetas {
		if !brainSlug.MatchString(e) {
			return nil, fmt.Errorf("etiqueta inválida %q", e)
		}
	}
	if n.Obligacion != "" && (!brainSlug.MatchString(n.Obligacion) || len(n.Obligacion) > 64) {
		return nil, errors.New("obligacion: usa un nombre en minúsculas, números y guiones")
	}
	v := func(s string) string { return `"` + strings.ReplaceAll(strings.TrimSpace(s), `"`, "'") + `"` }
	var s strings.Builder
	fmt.Fprintf(&s, "---\nid: %s-%s\ntype: decision\ntitle: %s\nstatus: proposed\ncaptured: %s\nsource: %s\nevidence_level: relayed\nverified: null\nstale_after: %s\ntags: [%s]\n",
		project, n.Nota, v(n.Titulo), hoy, v(n.Fuente), n.Vence, strings.Join(n.Etiquetas, ", "))
	if n.Obligacion != "" {
		fmt.Fprintf(&s, "obligation: %s\n", n.Obligacion)
	}
	fmt.Fprintf(&s, "context: %s\n---\n\n# %s\n\n**Decisión.** %s\n\n**Motivo.** %s\n", v(contexto), n.Titulo, n.Decision, n.Motivo)
	raw := []byte(s.String())
	// El propio lector dice si, una vez adoptada, la aceptaría.
	if adoptada, err := conEstado(raw, "adopted", hoy); err != nil || !currentCard(parseBrainHeader(bytes.NewReader(adoptada)), "", hoy) {
		return nil, errors.New("faltan etiquetas o vigente_hasta no es una fecha futura AAAA-MM-DD")
	}
	return raw, nil
}

// conEstado cambia solo la cabecera. Adoptar convierte lo propuesto en palabra del responsable.
func conEstado(raw []byte, estado, hoy string) ([]byte, error) {
	campos := map[string]string{"status": estado}
	if estado == "adopted" {
		campos["evidence_level"], campos["verified"] = "owner-direction", hoy
	}
	lineas := strings.SplitAfter(string(raw), "\n")
	for i := 1; i < len(lineas) && strings.TrimSpace(lineas[i]) != "---"; i++ {
		key, _, _ := strings.Cut(lineas[i], ":")
		if val, ok := campos[key]; ok {
			lineas[i] = key + ": " + val + "\n"
			delete(campos, key)
		}
	}
	if len(campos) > 0 {
		return nil, errors.New("a la cabecera de la nota le faltan campos")
	}
	return []byte(strings.Join(lineas, "")), nil
}

// cambiar muestra la nota y guarda lo mostrado: si alguien la edita durante la pregunta, no vale.
func (b brainAbierto) cambiar(nota, reemplaza, estado string, in io.Reader, out io.Writer) error {
	if err := soloOwner(in); err != nil {
		return err
	}
	hoy := time.Now().Format(time.DateOnly)
	type cambio struct {
		nota         string
		antes, luego []byte
	}
	var cambios []cambio
	preparar := func(nota, estado string) error {
		raw, err := b.leer(nota)
		if err != nil {
			return err
		}
		m := parseBrainHeader(bytes.NewReader(raw))
		if m["status"] == estado || estado == "adopted" && m["status"] != "proposed" {
			return fmt.Errorf("la nota %s está en %s", nota, m["status"])
		}
		nuevo, err := conEstado(raw, estado, hoy)
		if err != nil {
			return err
		}
		if estado == "adopted" && !currentCard(parseBrainHeader(bytes.NewReader(nuevo)), "", hoy) {
			return fmt.Errorf("la nota %s venció o le faltan datos", nota)
		}
		cambios = append(cambios, cambio{nota, raw, nuevo})
		fmt.Fprintf(out, "%s · pasa de %s a %s\n%s\n", nota, m["status"], estado, raw)
		return nil
	}
	// La vieja se retira antes: un corte deja un hueco visible, nunca dos reglas vigentes.
	if reemplaza != "" {
		if err := preparar(reemplaza, "superseded"); err != nil {
			return err
		}
	}
	if err := preparar(nota, estado); err != nil {
		return err
	}
	fmt.Fprint(out, "👉 Escribe «sí» para confirmar: ")
	linea, err := bufio.NewReader(in).ReadString('\n')
	if err != nil || !strings.EqualFold(strings.TrimSpace(linea), "sí") {
		return errors.New("sin confirmación, no cambió nada")
	}
	soltar, err := orqdir.Candado(filepath.Join(b.dir, "notes", ".notas"))
	if err != nil {
		return err
	}
	defer soltar()
	for _, c := range cambios {
		if actual, err := b.leer(c.nota); err != nil || !bytes.Equal(actual, c.antes) {
			return fmt.Errorf("la nota %s cambió mientras respondías, no se guardó nada", c.nota)
		}
	}
	for _, c := range cambios {
		if err := orqdir.WriteAtomic(filepath.Join(b.dir, "notes", c.nota+".md"), c.luego); err != nil {
			return err
		}
	}
	fmt.Fprintln(out, "Guardado.")
	return nil
}

func (b brainAbierto) listar(out io.Writer) error {
	f, err := b.root.Open("notes")
	if err != nil {
		return err
	}
	defer f.Close()
	nombres, err := f.Readdirnames(-1)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Brain %s · %s\n", b.project, b.dir)
	hoy := time.Now().Format(time.DateOnly)
	for _, estado := range []string{"proposed", "adopted", "superseded"} {
		for _, nombre := range nombres {
			nota, md := strings.CutSuffix(nombre, ".md")
			raw, err := b.leer(nota)
			if !md || err != nil {
				continue
			}
			m := parseBrainHeader(bytes.NewReader(raw))
			if m["status"] != estado {
				continue
			}
			vence := "vigente hasta " + m["stale_after"]
			if m["stale_after"] <= hoy {
				vence = "venció el " + m["stale_after"]
			}
			fmt.Fprintf(out, "%s · %s · %s · %s\n", estado, nota, m["title"], vence)
		}
	}
	return nil
}
