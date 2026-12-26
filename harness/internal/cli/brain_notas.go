package cli

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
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
` + usoDiscovery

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
	if cmd != "ver" && cmd != "buscar" && cmd != "impacto" && cmd != "resumen" {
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
	if es, err := b.discoveryOrden(cmd, args, in, out); es {
		return err
	}
	switch {
	case cmd == "anotar" && len(args) == 0:
		return b.anotar(in, out)
	case cmd == "ver" && len(args) == 0:
		if err := b.listar(out); err != nil {
			return err
		}
		b.verDiscovery(out)
		return nil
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
	// Se mira la primera carpeta que ya existe, antes de crear nada.
	real := filepath.Dir(dir)
	for _, err := os.Stat(real); err != nil && real != filepath.Dir(real); _, err = os.Stat(real) {
		real = filepath.Dir(real)
	}
	if real, err = filepath.EvalSymlinks(real); err != nil {
		return err
	}
	rel, err := filepath.Rel(filepath.Dir(common), real)
	dentro := err == nil && rel != ".." && !strings.HasPrefix(rel, "../")
	if suyo, err := app.GitDirDe(real); dentro || err == nil && suyo == common { // también un worktree enlazado
		return errors.New("el Brain va fuera del repositorio, para no publicar sus notas")
	}
	if err = os.MkdirAll(filepath.Dir(dir), 0o700); err != nil {
		return err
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

func abrirBrain() (brainAbierto, error) { return abrirBrainDe(".") }

// abrirBrainDe abre el Brain vinculado al repositorio que contiene dir.
func abrirBrainDe(dir string) (brainAbierto, error) {
	args, err := brainArgsDe(dir, "brain")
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
	// Puede haberse editado a mano, y esto se enseña en la terminal del responsable.
	if strings.ContainsFunc(string(raw), func(r rune) bool { return raro(r) && r != '\n' && r != '\t' }) {
		return nil, fmt.Errorf("la nota %s contiene caracteres de control", nota)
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
	err = errors.Join(err, f.Sync(), f.Close())
	if guardada, e := b.leer(n.Nota); err == nil && (e != nil || !bytes.Equal(guardada, texto)) {
		err = errors.Join(errors.New("lo guardado no se vuelve a leer igual"), e)
	}
	if err != nil {
		return errors.Join(err, b.root.Remove("notes/"+n.Nota+".md"))
	}
	fmt.Fprintf(out, "Propuesta guardada: %s. No cuenta como decisión hasta que el responsable ejecute en su terminal: %s brain adoptar %s\n", n.Nota, identidad.Comando(), n.Nota)
	return nil
}

// raro dice si un carácter puede romper la línea, mover la terminal o cambiar el orden de lectura.
func raro(r rune) bool {
	return unicode.IsControl(r) || r == '\u2028' || r == '\u2029' || unicode.Is(unicode.Bidi_Control, r)
}

// validar es la única entrada de una nota: cada campo pasa por aquí.
func (n notaBrain) validar(hoy string) error {
	for _, c := range [][2]string{{"titulo", n.Titulo}, {"decision", n.Decision}, {"motivo", n.Motivo}, {"fuente", n.Fuente}, {"decision y motivo", n.contexto()}} {
		if strings.TrimSpace(c[1]) == "" || len(c[1]) > 1024 || strings.ContainsFunc(c[1], func(r rune) bool { return raro(r) || r == '\\' }) {
			return fmt.Errorf("%s: escribe una sola línea, sin barras invertidas y de hasta 1024 bytes", c[0])
		}
	}
	if !brainSlug.MatchString(n.Nota) || len(n.Nota) > 80 {
		return errors.New("nota: usa un nombre en minúsculas, números y guiones")
	}
	if n.Obligacion != "" && (!brainSlug.MatchString(n.Obligacion) || len(n.Obligacion) > 64) {
		return errors.New("obligacion: usa un nombre en minúsculas, números y guiones")
	}
	if len(n.Etiquetas) == 0 {
		return errors.New("faltan etiquetas")
	}
	for _, e := range n.Etiquetas {
		if !brainSlug.MatchString(e) {
			return fmt.Errorf("etiqueta inválida %q", e)
		}
	}
	if _, err := time.Parse(time.DateOnly, n.Vence); err != nil || n.Vence <= hoy {
		return errors.New("vigente_hasta: usa una fecha futura AAAA-MM-DD")
	}
	return nil
}

func (n notaBrain) contexto() string {
	return strings.TrimSuffix(strings.TrimSpace(n.Decision), ".") + ". Motivo: " + strings.TrimSpace(n.Motivo)
}

func (n notaBrain) texto(project, hoy string) ([]byte, error) {
	if err := n.validar(hoy); err != nil {
		return nil, err
	}
	leido := func(s string) string { return strings.ReplaceAll(strings.TrimSpace(s), `"`, "'") }
	v := func(s string) string { return `"` + leido(s) + `"` }
	var s strings.Builder
	fmt.Fprintf(&s, "---\nid: %s-%s\ntype: decision\ntitle: %s\nstatus: proposed\ncaptured: %s\nsource: %s\nevidence_level: relayed\nverified: null\nstale_after: %s\ntags: [%s]\n",
		project, n.Nota, v(n.Titulo), hoy, v(n.Fuente), n.Vence, strings.Join(n.Etiquetas, ", "))
	if n.Obligacion != "" {
		fmt.Fprintf(&s, "obligation: %s\n", n.Obligacion)
	}
	fmt.Fprintf(&s, "context: %s\n---\n\n# %s\n\n**Decisión.** %s\n\n**Motivo.** %s\n", v(n.contexto()), n.Titulo, n.Decision, n.Motivo)
	raw := []byte(s.String())
	// Se da por buena solo si, una vez adoptada, el lector la acepta y devuelve lo mismo.
	adoptada, err := conEstado(raw, "adopted", hoy)
	m := parseBrainHeader(bytes.NewReader(adoptada))
	if err != nil || !currentCard(m, "", hoy) || m["title"] != leido(n.Titulo) || m["source"] != leido(n.Fuente) || m["context"] != leido(n.contexto()) {
		return nil, errors.New("la nota no se volvería a leer igual, escríbela con otras palabras")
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
	if err := b.choque(nota, reemplaza, estado, hoy); err != nil {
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
	if err := b.choque(nota, reemplaza, estado, hoy); err != nil {
		return err
	}
	for _, c := range cambios {
		if err := orqdir.WriteAtomic(filepath.Join(b.dir, "notes", c.nota+".md"), c.luego); err != nil {
			return err
		}
	}
	fmt.Fprintln(out, "Guardado.")
	return nil
}

// choque impide dos reglas vigentes para la misma obligación: el lector no presentaría ninguna.
func (b brainAbierto) choque(nota, reemplaza, estado, hoy string) error {
	raw, err := b.leer(nota)
	if err != nil {
		return err
	}
	regla := parseBrainHeader(bytes.NewReader(raw))["obligation"]
	if estado != "adopted" || regla == "" {
		return nil
	}
	notas, _, err := b.notas()
	if err != nil {
		return err
	}
	for otra, m := range notas {
		if otra != nota && otra != reemplaza && m["obligation"] == regla && (m["status"] == "adopted" || m["status"] == "adopt") && m["stale_after"] > hoy {
			return fmt.Errorf("%s ya es la decisión vigente sobre %s. Para cambiarla: %s brain adoptar %s --reemplaza %s", otra, regla, identidad.Comando(), nota, otra)
		}
	}
	return nil
}

// notas da la cabecera de cada nota, y los nombres de las que no se pueden leer.
func (b brainAbierto) notas() (map[string]map[string]string, []string, error) {
	f, err := b.root.Open("notes")
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	nombres, err := f.Readdirnames(-1)
	if err != nil {
		return nil, nil, err
	}
	notas, malas := map[string]map[string]string{}, []string{}
	for _, nombre := range nombres {
		nota, md := strings.CutSuffix(nombre, ".md")
		if !md {
			continue
		}
		if raw, err := b.leer(nota); err == nil {
			notas[nota] = parseBrainHeader(bytes.NewReader(raw))
		} else {
			malas = append(malas, nota)
		}
	}
	slices.Sort(malas)
	return notas, malas, nil
}

func (b brainAbierto) listar(out io.Writer) error {
	notas, malas, err := b.notas()
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Brain %s · %s\n", b.project, b.dir)
	hoy := time.Now().Format(time.DateOnly)
	for _, estado := range []string{"proposed", "adopted", "superseded"} {
		for _, nota := range slices.Sorted(maps.Keys(notas)) {
			m := notas[nota]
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
	for _, nota := range malas {
		fmt.Fprintf(out, "ilegible · %q · revisa el archivo\n", nota)
	}
	return nil
}
