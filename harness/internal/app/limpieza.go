package app

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"orq/internal/diario"
	"orq/internal/gitx"
	"orq/internal/identidad"
	"orq/internal/orqdir"
	"orq/internal/sysinfo"
)

// La limpieza solo ofrece lo que consta como creado por Cthulhu, terminado, sin nada sin guardar y
// ya contenido en la rama principal. Todo error al comprobarlo es una duda, y la duda conserva.
//
// Una carpeta se borra en dos tiempos: se aparta con otro nombre, se vuelve a comprobar ahí, donde
// ya nadie la busca, y solo entonces se vacía. Así un corte nunca deja una carpeta a medio borrar
// que parezca trabajo sin guardar, y repetir la misma orden termina lo que faltaba.

type ElementoLimpieza struct {
	Tipo     string `json:"tipo"` // carpeta | copia | rama | apartado
	Mision   string `json:"mision,omitempty"`
	Titulo   string `json:"titulo,omitempty"`
	Nombre   string `json:"nombre"` // ruta desde el proyecto, o nombre de la rama
	SHA      string `json:"sha,omitempty"`
	Bytes    *int64 `json:"bytes"` // nulo si no se sabe o no ocupa carpeta
	Borrable bool   `json:"borrable"`
	Motivo   string `json:"motivo"`
}

type Limpieza struct {
	Principal string             `json:"rama_principal"` // vacía si no se sabe
	Huella    string             `json:"huella,omitempty"`
	Elementos []ElementoLimpieza `json:"elementos"`
}

// Borrables es la lista exacta que cubre la huella.
func (l Limpieza) Borrables() []ElementoLimpieza {
	return slices.DeleteFunc(slices.Clone(l.Elementos), func(v ElementoLimpieza) bool { return !v.Borrable })
}

type ResultadoLimpieza struct {
	ElementoLimpieza
	Borrado bool `json:"borrado"`
}

var (
	copiaEncargo   = regexp.MustCompile(`^(?:(?:comprobar|revisar)-\d+|orquestar-\d+-[0-9a-f]{12})$`)
	huellaLimpieza = regexp.MustCompile(`^[0-9a-f]{12}$`)
	puntoLimpieza  = func(string) {} // las pruebas cortan aquí
)

const prefijoApartada = ".limpiar-"

func apartadaDe(dir string) string {
	return filepath.Join(filepath.Dir(dir), prefijoApartada+filepath.Base(dir))
}

// limpiador es lo que se sabe del proyecto en un momento. Se vuelve a leer antes de cada borrado.
type limpiador struct {
	Encargos
	ctx        context.Context
	principal  ramaPrincipal
	fallo      error // no se sabe la rama principal
	runs       []recordedRun
	procesos   []sysinfo.Proc
	worktrees  map[string]string // carpeta → rama
	bloqueados map[string]bool
}

func (s Encargos) limpiador(ctx context.Context) (limpiador, error) {
	l := limpiador{Encargos: s, ctx: ctx, worktrees: map[string]string{}, bloqueados: map[string]bool{}}
	l.principal, l.fallo = buscarPrincipal(ctx, s.root)
	var err error
	if l.runs, err = s.readRuns(); err != nil {
		return l, err
	}
	if l.procesos, err = sysinfo.ListProcs(); err != nil {
		return l, err
	}
	raw, err := gitx.Bytes(ctx, s.root, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return l, err
	}
	dir := ""
	for _, linea := range strings.Split(string(raw), "\x00") {
		clave, valor, _ := strings.Cut(linea, " ")
		switch clave {
		case "worktree":
			dir = valor
			l.worktrees[dir] = ""
		case "branch":
			l.worktrees[dir] = strings.TrimPrefix(valor, "refs/heads/")
		case "locked":
			l.bloqueados[dir] = true
		}
	}
	return l, nil
}

// Limpieza solo lee.
func (s Encargos) Limpieza() (Limpieza, error) {
	ctx, cancel := context.WithTimeout(context.Background(), plazoGit)
	defer cancel()
	out := Limpieza{Elementos: []ElementoLimpieza{}}
	l, err := s.limpiador(ctx)
	if err != nil {
		return out, err
	}
	out.Principal = l.principal.Nombre
	conocidas := map[string]bool{}
	ds, err := os.ReadDir(s.dir(""))
	if err != nil && !os.IsNotExist(err) {
		return out, err
	}
	for _, d := range ds {
		if !d.IsDir() || !idEncargo.MatchString(d.Name()) {
			continue
		}
		id := d.Name()
		conocidas["encargo/"+id] = true
		vs, err := l.mision(id)
		if err != nil {
			return out, err
		}
		out.Elementos = append(out.Elementos, vs...)
	}
	refs, err := gitx.Principal(ctx, s.root, "for-each-ref", "--format=%(refname) %(objectname)", "refs/heads/encargo/", "refs/encargo/")
	if err != nil {
		return out, err
	}
	for _, linea := range strings.Split(refs, "\n") {
		ref, sha, _ := strings.Cut(linea, " ")
		if rama, ok := strings.CutPrefix(ref, "refs/heads/"); ok && !conocidas[rama] {
			out.Elementos = append(out.Elementos, ElementoLimpieza{Tipo: "rama", Nombre: rama, SHA: sha, Motivo: "no consta en el registro de Cthulhu, es de otro"})
		} else if !ok && ref != "" {
			out.Elementos = append(out.Elementos, ElementoLimpieza{Tipo: "apartado", Nombre: ref, SHA: sha, Motivo: "trabajo interrumpido que se guardó aparte, siempre se conserva"})
		}
	}
	if vs := out.Borrables(); len(vs) > 0 {
		h := sha256.New()
		fmt.Fprintf(h, "%s\x00", s.root)
		for _, v := range vs {
			fmt.Fprintf(h, "%s\x00%s\x00%s\x00%s\x00", v.Tipo, v.Mision, v.Nombre, v.SHA)
		}
		out.Huella = fmt.Sprintf("%x", h.Sum(nil))[:12]
	}
	return out, nil
}

// mision describe lo que queda de una: carpeta, copias y rama, en el orden en que se borran.
func (l limpiador) mision(id string) ([]ElementoLimpieza, error) {
	base := l.dir(id)
	ds, err := os.ReadDir(base)
	if err != nil {
		return nil, err
	}
	var out []ElementoLimpieza
	e, errRegistro := l.leer(id)
	for _, d := range ds {
		nombre := strings.TrimPrefix(d.Name(), prefijoApartada)
		tipo := ""
		switch {
		case nombre == "trabajo":
			tipo = "carpeta"
		case copiaEncargo.MatchString(nombre):
			tipo = "copia"
		default:
			continue
		}
		dir := filepath.Join(base, d.Name())
		v := ElementoLimpieza{Tipo: tipo, Mision: id, Titulo: e.Propuesta.Titulo, Nombre: l.relativa(dir)}
		if n, err := sysinfo.DirSizeBytes(dir); err == nil {
			v.Bytes = &n
		}
		if nombre != d.Name() {
			v.Motivo = l.comoTerminar(l.relativa(filepath.Join(base, nombre)))
		} else {
			v.SHA, err = l.comprobar(e, errRegistro, v, dir)
			v.marcar(err)
		}
		out = append(out, v)
	}
	slices.SortStableFunc(out, func(a, b ElementoLimpieza) int { return strings.Compare(a.Tipo, b.Tipo) })
	if _, code, err := gitx.Codigo(l.ctx, l.root, "show-ref", "--verify", "--quiet", "refs/heads/encargo/"+id); err != nil {
		return nil, err
	} else if code == 0 {
		v := ElementoLimpieza{Tipo: "rama", Mision: id, Titulo: e.Propuesta.Titulo, Nombre: "encargo/" + id}
		v.SHA, err = l.comprobar(e, errRegistro, v, "")
		// Se borra después de su carpeta: si esa se queda, la rama también.
		for _, c := range out {
			if err == nil && c.Tipo == "carpeta" && !c.Borrable {
				err = errors.New("su carpeta se conserva")
			}
		}
		v.marcar(err)
		out = append(out, v)
	}
	return out, nil
}

// comoTerminar busca en el diario la huella de la limpieza que se cortó.
func (l limpiador) comoTerminar(nombre string) string {
	eventos, err := diario.Leer(l.journal())
	v, ok := diario.Ultimo(eventos, func(v diario.Evento) bool { return v.Tipo == "limpieza" && dataString(v, "nombre") == nombre })
	if err != nil || !ok {
		return "está apartada y no consta qué limpieza la dejó así"
	}
	return "una limpieza se cortó aquí. Para terminarla, en tu terminal: " + identidad.Comando() + " limpiar aplicar " + v.Op
}

func (v *ElementoLimpieza) marcar(duda error) {
	v.Borrable, v.Motivo = duda == nil, "terminada, sin nada sin guardar y ya está en la rama principal"
	if duda != nil {
		v.Motivo = duda.Error()
	}
}

func (l limpiador) relativa(dir string) string {
	if rel, err := filepath.Rel(l.root, dir); err == nil {
		return rel
	}
	return dir
}

// comprobar devuelve el commit que se perdería de vista y, como error, el motivo para conservar.
// dir puede ser el sitio donde la carpeta quedó apartada.
func (l limpiador) comprobar(e EstadoEncargo, errRegistro error, v ElementoLimpieza, dir string) (string, error) {
	if errRegistro != nil {
		return "", fmt.Errorf("su registro no se puede leer: %w", errRegistro)
	}
	if raw, err := os.ReadFile(rutaRegistro(e.ID)); err != nil || string(raw) != l.root {
		return "", errors.New("no consta en el registro de Cthulhu de este proyecto")
	}
	if !e.definitivo {
		return "", fmt.Errorf("la misión sigue abierta (%s)", e.Resultado)
	}
	eventos, err := diario.Leer(diario.Ruta(e.dir))
	if err != nil {
		return "", err
	}
	if !slices.ContainsFunc(eventos, func(v diario.Evento) bool { return v.De == "preparar" && v.Paso == "fin" && v.Resultado == "ok" }) {
		return "", errors.New("no consta en el registro que Cthulhu terminara de crearla")
	}
	if l.dirigida(e) || l.huerfano(e) {
		return "", errors.New("aún trabaja un proceso: su orquestador")
	}
	for _, r := range l.runs {
		if dataString(r.start, "encargo") == e.Huella && sysinfo.Vivo(r.agent()) {
			return "", fmt.Errorf("aún trabaja un proceso: %d", r.agent().PID)
		}
	}
	if l.fallo != nil {
		return "", l.fallo
	}
	if dentro, err := l.principal.contiene(l.ctx, l.root, e.head()); err != nil {
		return "", err
	} else if !dentro {
		if igual, err := l.principal.integra(l.ctx, l.root, e.head()); err == nil && igual {
			return "", fmt.Errorf("su cambio llegó a %s con otros commits (squash o rebase) y los suyos solo están aquí", l.principal.Nombre)
		}
		return "", fmt.Errorf("su trabajo no está integrado en %s", l.principal.Nombre)
	}
	switch v.Tipo { // cada uno exige además que no haya otro commit que el integrado
	case "carpeta":
		return l.comprobarCarpeta(e, dir)
	case "copia":
		return l.comprobarCopia(e, dir)
	case "rama":
		return l.comprobarRama(e)
	}
	return "", errors.New("tipo desconocido")
}

func (l limpiador) comprobarCarpeta(e EstadoEncargo, dir string) (string, error) {
	if l.worktrees[e.Carpeta] != e.Rama {
		return "", errors.New("Git ya no la reconoce como la carpeta de esta misión")
	}
	if l.bloqueados[e.Carpeta] {
		return "", errors.New("está bloqueada en Git (worktree lock)")
	}
	if err := l.sinPendientes(dir); err != nil {
		return "", err
	}
	if err := e.verificar(l.ctx, dir, false); err != nil {
		return "", err
	}
	return e.head(), l.reflogContenido(e, dir, "HEAD")
}

func (l limpiador) comprobarCopia(e EstadoEncargo, dir string) (string, error) {
	if err := l.sinPendientes(dir); err != nil {
		return "", err
	}
	if fi, err := os.Lstat(filepath.Join(dir, ".git")); err != nil || !fi.IsDir() {
		return "", errors.New("no es una copia hecha por Cthulhu")
	}
	if origen, err := gitx.Principal(l.ctx, dir, "config", "--get", "remote.origin.url"); err != nil || origen != l.root {
		return "", errors.New("no es una copia de este proyecto")
	}
	sha, err := gitx.Principal(l.ctx, dir, "rev-parse", "HEAD")
	if err != nil {
		return "", err
	}
	// Ni ramas, ni stash, ni commits sueltos que solo estén aquí.
	propios, err := gitx.Principal(l.ctx, dir, append([]string{"rev-list", "--max-count=1", "--all", "--reflog", "HEAD", "--not"}, l.principal.shas...)...)
	if err == nil && propios != "" {
		err = errors.New("tiene commits que no están en " + l.principal.Nombre)
	}
	return sha, err
}

func (l limpiador) comprobarRama(e EstadoEncargo) (string, error) {
	sha, err := gitx.Principal(l.ctx, l.root, "rev-parse", "--verify", "refs/heads/"+e.Rama+"^{commit}")
	if err != nil {
		return "", err
	}
	if sha != e.head() {
		return sha, errors.New("tiene un commit que no hizo Cthulhu")
	}
	for dir, rama := range l.worktrees {
		if rama == e.Rama && dir != e.Carpeta {
			return sha, errors.New("la usa otra carpeta: " + dir)
		}
	}
	return sha, l.reflogContenido(e, l.root, "refs/heads/"+e.Rama)
}

// reflogContenido mira también los commits descartados: al borrar se pierde la única pista que queda.
func (l limpiador) reflogContenido(e EstadoEncargo, dir, ref string) error {
	if _, code, err := gitx.Codigo(l.ctx, dir, "reflog", "exists", ref); err != nil || code != 0 {
		return err
	}
	raw, err := gitx.Principal(l.ctx, dir, "log", "-g", "--format=%H", ref, "--")
	if err != nil {
		return err
	}
	shas := strings.Fields(raw)
	slices.Sort(shas)
	args := append([]string{"rev-list", "--max-count=1"}, slices.Compact(shas)...)
	args = append(append(args, "--not"), l.principal.shas...)
	propios, err := gitx.Principal(l.ctx, l.root, append(args, e.Apartado...)...)
	if err == nil && propios != "" {
		err = errors.New("tiene commits que no están en " + l.principal.Nombre)
	}
	return err
}

func (l limpiador) sinPendientes(dir string) error {
	if fi, err := os.Lstat(dir); err != nil || !fi.IsDir() {
		return errors.New("no es una carpeta normal")
	}
	// Sin esto, una carpeta sin .git respondería por el proyecto entero.
	if top, err := gitx.Principal(l.ctx, dir, "rev-parse", "--show-toplevel"); err != nil || top != dir {
		return errors.New("ya no es una carpeta de Git")
	}
	if ps := sysinfo.Retienen(l.procesos, dir); len(ps) > 0 {
		return errors.New("la usa un proceso: " + describeHolders(ps))
	}
	marcas, err := gitx.Bytes(l.ctx, dir, "ls-files", "-v", "-z")
	if err != nil {
		return err
	}
	for _, m := range strings.Split(string(marcas), "\x00") {
		if m != "" && (m[0] == 'S' || m[0] >= 'a' && m[0] <= 'z') {
			return errors.New("tiene archivos escondidos a Git (assume-unchanged o skip-worktree)")
		}
	}
	raw, err := gitx.Bytes(l.ctx, dir, "status", "--porcelain", "--untracked-files=all", "--ignored=matching", "--ignore-submodules=none")
	if err != nil {
		return err
	}
	if len(raw) == 0 {
		return nil
	}
	lineas := strings.Split(strings.TrimRight(string(raw), "\n"), "\n")
	var nombres []string
	for _, v := range lineas[:min(3, len(lineas))] {
		nombres = append(nombres, strings.TrimSpace(v[min(3, len(v)):]))
	}
	if len(lineas) > 3 {
		nombres = append(nombres, "…")
	}
	return fmt.Errorf("tiene archivos sin guardar (%d): %s", len(lineas), strings.Join(nombres, ", "))
}

// LimpiarAplicar borra la lista exacta de esa huella. Si se cortó, repetirla con la misma huella
// termina lo que faltaba. Lo que ya no cumpla se conserva y se explica.
func (s Encargos) LimpiarAplicar(huella string, confirmar func(Limpieza) error) ([]ResultadoLimpieza, error) {
	if !huellaLimpieza.MatchString(huella) {
		return nil, errors.New("huella inválida, cópiala de «limpiar»")
	}
	soltar, err := orqdir.Candado(filepath.Join(s.root, ".orq", "limpieza"))
	if err != nil {
		return nil, err
	}
	defer soltar()
	lista, hechos, err := s.limpiezaAMedias(huella)
	if err != nil {
		return nil, err
	}
	nueva := lista == nil
	if nueva {
		l, err := s.Limpieza()
		if err != nil {
			return nil, err
		}
		if l.Huella != huella {
			return nil, errors.New("la lista cambió o ya se aplicó. Vuelve a mirarla con «limpiar»")
		}
		lista = l.Borrables()
	}
	if err = confirmar(Limpieza{Huella: huella, Elementos: lista}); err != nil {
		return nil, err
	}
	anotar := func(paso, resultado string, v *ElementoLimpieza, datos map[string]any) error {
		ev := diario.Evento{Tipo: "limpieza", Op: huella, Paso: paso, Resultado: resultado, Datos: datos}
		if v != nil {
			ev.Detalle = v.Motivo
			ev.Datos = map[string]any{"tipo": v.Tipo, "mision": v.Mision, "nombre": v.Nombre, "sha": v.SHA}
		}
		return diario.Anotar(s.journal(), ev)
	}
	if nueva {
		if err = anotar("inicio", "", nil, map[string]any{"lista": lista}); err != nil {
			return nil, err
		}
	}
	var out []ResultadoLimpieza
	for _, v := range lista {
		if fin, ok := hechos[v.Nombre]; ok && (fin == "borrado" || fin == "conservado") {
			if fin == "borrado" {
				out = append(out, ResultadoLimpieza{v, true})
			}
			continue
		}
		duda, err := s.borrar(v, hechos[v.Nombre] != "", hechos[v.Nombre] == "comprobado", func(paso string) error { return anotar("elemento", paso, &v, nil) })
		if err != nil {
			return out, fmt.Errorf("%s: %w. Repite la misma orden para terminar", v.Nombre, err)
		}
		resultado := "borrado"
		if duda != nil {
			resultado, v.Motivo, v.Borrable = "conservado", duda.Error(), false
		}
		if err = anotar("elemento", resultado, &v, nil); err != nil {
			return out, err
		}
		out = append(out, ResultadoLimpieza{v, duda == nil})
	}
	return out, anotar("fin", "ok", nil, nil)
}

// limpiezaAMedias recupera del diario una lista ya aprobada que no llegó al final, y hasta dónde
// llegó cada elemento.
func (s Encargos) limpiezaAMedias(huella string) ([]ElementoLimpieza, map[string]string, error) {
	eventos, err := diario.Leer(s.journal())
	if err != nil {
		return nil, nil, err
	}
	var lista []ElementoLimpieza
	hechos := map[string]string{}
	for _, v := range eventos {
		if v.Tipo != "limpieza" || v.Op != huella {
			continue
		}
		switch v.Paso {
		case "inicio":
			raw, _ := json.Marshal(v.Datos["lista"])
			lista, hechos = nil, map[string]string{}
			if err = json.Unmarshal(raw, &lista); err != nil {
				return nil, nil, err
			}
		case "elemento":
			hechos[dataString(v, "nombre")] = v.Resultado
		case "fin":
			lista, hechos = nil, map[string]string{}
		}
	}
	return lista, hechos, nil
}

// borrar devuelve primero el motivo para conservar y después el fallo que obliga a parar.
func (s Encargos) borrar(v ElementoLimpieza, intentado, comprobado bool, anotar func(string) error) (error, error) {
	ctx, cancel := context.WithTimeout(context.Background(), plazoGit)
	defer cancel()
	e, err := s.leer(v.Mision)
	if err != nil {
		return err, nil
	}
	f, err := e.candado(20)
	if err != nil {
		return err, nil
	}
	defer f.Close()
	comprobar := func(dir string) error {
		l, err := s.limpiador(ctx)
		if err != nil {
			return err
		}
		if v.Tipo == "rama" {
			if _, ok := l.worktrees[e.Carpeta]; ok {
				return errors.New("su carpeta se conserva")
			}
		}
		sha, err := l.comprobar(e, nil, v, dir)
		if err == nil && sha != v.SHA {
			err = errors.New("cambió de commit desde que se aprobó")
		}
		return err
	}
	if v.Tipo == "rama" {
		ref := "refs/heads/" + v.Nombre
		if v.Nombre != e.Rama {
			return errors.New("no es la rama de esta misión"), nil
		}
		if _, code, err := gitx.Codigo(ctx, s.root, "show-ref", "--verify", "--quiet", ref); err != nil {
			return nil, err
		} else if code != 0 && intentado {
			return nil, nil // el corte llegó entre el borrado y su anotación
		}
		if err = comprobar(""); err != nil {
			return err, nil
		}
		if err = anotar("intento"); err != nil {
			return nil, err
		}
		puntoLimpieza("intento")
		// Solo si sigue en ese commit: Git lo compara y borra en un paso.
		if _, err = gitx.Principal(ctx, s.root, "update-ref", "-d", ref, v.SHA); err != nil {
			return err, nil
		}
		puntoLimpieza("vaciada")
		return nil, nil
	}

	dir := filepath.Join(s.root, v.Nombre)
	base := filepath.Base(dir)
	if filepath.Dir(dir) != e.dir || (v.Tipo == "carpeta") != (dir == e.Carpeta) || v.Tipo == "copia" && !copiaEncargo.MatchString(base) {
		return errors.New("no es una carpeta de esta misión"), nil
	}
	apartada := apartadaDe(dir)
	if !comprobado {
		_, errApartada := os.Lstat(apartada)
		if errApartada != nil {
			if err = comprobar(dir); err != nil {
				return err, nil
			}
			if err = anotar("intento"); err != nil {
				return nil, err
			}
			puntoLimpieza("intento")
			if err = os.Rename(dir, apartada); err != nil {
				return err, nil
			}
		} else if _, err = os.Lstat(dir); err == nil || !intentado {
			return errors.New("ya había otra carpeta apartada con ese nombre"), nil
		}
		puntoLimpieza("movida")
		if err = comprobar(apartada); err != nil {
			if vuelta := os.Rename(apartada, dir); vuelta != nil {
				return nil, errors.Join(err, vuelta)
			}
			return err, nil
		}
		if err = anotar("comprobado"); err != nil {
			return nil, err
		}
		puntoLimpieza("comprobada")
	}
	if v.Tipo == "carpeta" {
		l, err := s.limpiador(ctx)
		if err != nil {
			return nil, err
		}
		if _, ok := l.worktrees[dir]; ok {
			// La carpeta ya está apartada: Git solo olvida que existía.
			if _, err = os.Lstat(dir); err == nil {
				return errors.New("alguien volvió a crear esa carpeta"), nil
			}
			if _, err = gitx.Principal(ctx, s.root, "worktree", "remove", dir); err != nil {
				return nil, err
			}
		}
		puntoLimpieza("soltada")
	}
	if err = os.RemoveAll(apartada); err != nil {
		return nil, err
	}
	puntoLimpieza("vaciada")
	return nil, nil
}

// Recuperar dice cómo volver a tener lo borrado.
func (v ElementoLimpieza) Recuperar() string {
	if v.Tipo == "rama" {
		return "git branch " + v.Nombre + " " + v.SHA
	}
	return "git worktree add --detach CARPETA " + v.SHA
}
