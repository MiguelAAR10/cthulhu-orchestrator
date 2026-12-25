package app

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"orq/internal/ghx"
	"orq/internal/gitx"
	"orq/internal/identidad"
	"orq/internal/orqdir"
	"orq/internal/state"
)

// Publicar lleva a GitHub la rama de un encargo entregado y abre un PR en borrador. El sí se vincula
// a la tarjeta exacta: antes de subir se vuelve a calcular y, si algo cambió, no vale.

// Publicacion es todo lo que cubre el sí. Su huella identifica la tarjeta.
type Publicacion struct {
	Encargo     string   `json:"encargo"`
	Remoto      string   `json:"remoto"`
	Repositorio string   `json:"repositorio"` // como lo entiende gh --repo
	Visibilidad string   `json:"visibilidad"` // la que dice GitHub: PUBLIC, PRIVATE o INTERNAL
	Rama        string   `json:"rama"`
	Principal   string   `json:"principal"`
	BaseRemota  string   `json:"base_remota"`
	Commit      string   `json:"commit"`
	Commits     []string `json:"commits"`
	DeAntes     int      `json:"de_antes"` // commits anteriores al encargo que GitHub tampoco tiene
	Archivos    []string `json:"archivos"`
	Titulo      string   `json:"titulo"`
	Texto       string   `json:"texto"`
	// Fuera de la huella: nuestra propia subida lo cambia y el mismo sí debe poder repetirse.
	RamaExistia bool `json:"-"`
}

// PRPublicado es lo que queda anotado del sí y del PR que abrió.
type PRPublicado struct {
	Huella  string    `json:"huella"`
	Repo    string    `json:"repositorio"`
	Rama    string    `json:"rama"`
	Commit  string    `json:"commit"`
	Cuando  time.Time `json:"aprobado"`
	Numero  int       `json:"numero,omitempty"`
	URL     string    `json:"url,omitempty"`
	Existia bool      `json:"-"`
}

type prGitHub struct {
	Number            int    `json:"number"`
	URL               string `json:"url"`
	State             string `json:"state"`
	IsDraft           bool   `json:"isDraft"`
	BaseRefName       string `json:"baseRefName"`
	HeadRefOid        string `json:"headRefOid"`
	IsCrossRepository bool   `json:"isCrossRepository"`
}

var (
	huellaPublicacion = regexp.MustCompile(`^[0-9a-f]{64}$`)
	nombreRepo        = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9._-]*/[A-Za-z0-9_.][A-Za-z0-9._-]*$`)
	remotoSSH         = regexp.MustCompile(`^git@github\.com:([^:]+)$`)
	urlPR             = regexp.MustCompile(`^https://[a-zA-Z0-9.-]+/[a-zA-Z0-9._-]+/[a-zA-Z0-9._-]+/pull/[1-9][0-9]*$`)
)

func rutaPublicacion(nombre string) string {
	return filepath.Join(state.Dir(), "publicaciones", nombre+".json")
}

func (p Publicacion) Huella() string {
	raw, _ := json.Marshal(p)
	return fmt.Sprintf("%x", sha256.Sum256(raw))
}

func (p Publicacion) Tarjeta() string {
	var b strings.Builder
	quien := map[string]string{
		"PUBLIC":   "⚠️ PÚBLICO: cualquiera podrá leer este código y este texto",
		"PRIVATE":  "privado",
		"INTERNAL": "interno: lo ve toda la organización",
	}[p.Visibilidad]
	fmt.Fprintf(&b, "Publicar encargo %s\n📦 Repositorio: %s · %s\n   Remoto: %s\n", p.Encargo, p.Repositorio, quien, p.Remoto)
	fmt.Fprintf(&b, "🌿 Rama: %s → PR en borrador hacia %s\n   Commit: %s\n", p.Rama, p.Principal, p.Commit)
	if p.RamaExistia {
		b.WriteString("   Esa rama ya está en GitHub: se le añaden commits, no se reescribe\n")
	}
	fmt.Fprintf(&b, "🧾 Commits que se suben (%d):\n", len(p.Commits))
	for _, c := range p.Commits {
		fmt.Fprintln(&b, "   "+c)
	}
	if p.DeAntes > 0 {
		fmt.Fprintf(&b, "⚠️ %d son anteriores al encargo y GitHub tampoco los tiene: también se publicarían\n", p.DeAntes)
	}
	fmt.Fprintf(&b, "📄 Archivos (%d):\n", len(p.Archivos))
	for _, a := range p.Archivos {
		fmt.Fprintln(&b, "   "+a)
	}
	fmt.Fprintf(&b, "✏️ Título: %s\n✏️ Texto:\n   %s\n", p.Titulo, strings.ReplaceAll(strings.TrimSpace(p.Texto), "\n", "\n   "))
	b.WriteString("🔎 Sin claves reconocibles en lo que se sube. Es una búsqueda sencilla, no una garantía\n")
	b.WriteString("🚫 Sin --force, sin tocar la rama principal, sin merge ni etiquetas\n")
	fmt.Fprintf(&b, "Huella: %s\n", p.Huella())
	return b.String()
}

// PrepararPublicacion calcula la tarjeta y la guarda. Lee de GitHub, no sube nada.
func (s Encargos) PrepararPublicacion(ctx context.Context, id string) (Publicacion, error) {
	p, err := s.publicacion(ctx, id)
	if err != nil {
		return p, err
	}
	raw, err := json.Marshal(p)
	if err != nil {
		return p, err
	}
	if err = os.MkdirAll(filepath.Dir(rutaPublicacion(id)), 0o700); err != nil {
		return p, err
	}
	return p, orqdir.WriteAtomic(rutaPublicacion(p.Huella()), raw)
}

// LeerPublicacion devuelve la tarjeta de esa huella, solo si nadie la cambió.
func LeerPublicacion(huella string) (Publicacion, error) {
	var p Publicacion
	if !huellaPublicacion.MatchString(huella) {
		return p, errors.New("usa la huella completa que muestra publicar preparar")
	}
	raw, err := os.ReadFile(rutaPublicacion(huella))
	if os.IsNotExist(err) {
		return p, errors.New("no hay ninguna tarjeta de publicación con esa huella")
	}
	if err != nil {
		return p, err
	}
	if json.Unmarshal(raw, &p) != nil || p.Huella() != huella {
		return p, errors.New("la tarjeta guardada no corresponde a su huella: prepara otra")
	}
	return p, nil
}

func (s Encargos) publicacion(ctx context.Context, id string) (Publicacion, error) {
	p := Publicacion{Encargo: id}
	e, err := s.ver(id)
	if err != nil {
		return p, err
	}
	if e.Resultado != "entregado" || e.Commit == "" {
		return p, fmt.Errorf("solo se publica lo entregado, este está en «%s»", e.Resultado)
	}
	lista, err := s.propuestas()
	if err != nil {
		return p, err
	}
	if nueva := sustituta(id, lista); nueva != "" {
		return p, fmt.Errorf("no se publica: la sustituye la tarjeta %s", nueva)
	}
	if err = s.mismoProyecto(e); err != nil {
		return p, err
	}
	git := func(args ...string) (string, error) { return gitx.Principal(ctx, s.root, args...) }
	p.Rama, p.Commit = e.Rama, e.Commit
	if _, err = git("check-ref-format", "--branch", p.Rama); err != nil || strings.HasPrefix(p.Rama, "-") {
		return p, errors.New("el nombre de la rama no es válido")
	}
	if punta, err := git("rev-parse", "--verify", "refs/heads/"+p.Rama); err != nil || punta != p.Commit {
		return p, errors.New("la rama ya no está en el commit entregado")
	}
	if _, err = os.Stat(e.Carpeta); err == nil {
		if err = e.verificar(ctx, e.Carpeta, true); err != nil {
			return p, err
		}
	} else if !os.IsNotExist(err) {
		return p, err
	}

	var repo string
	if p.Remoto, repo, err = s.remotoPublicar(ctx); err != nil {
		return p, err
	}
	p.Repositorio = repo
	raw, err := ghx.Salida(ctx, s.root, 0, "repo", "view", repo, "--json", "nameWithOwner,visibility,defaultBranchRef")
	if err != nil {
		return p, fmt.Errorf("no se pudo leer el repositorio en GitHub, revisa gh auth status (%w)", err)
	}
	var datos struct {
		NameWithOwner    string `json:"nameWithOwner"`
		Visibility       string `json:"visibility"`
		DefaultBranchRef struct {
			Name string `json:"name"`
		} `json:"defaultBranchRef"`
	}
	if err = json.Unmarshal(raw, &datos); err != nil {
		return p, errors.New("GitHub respondió algo que no se entiende")
	}
	if !strings.EqualFold(datos.NameWithOwner, strings.TrimPrefix(repo, "github.com/")) {
		return p, errors.New("el repositorio de GitHub no es el del remoto origin: quizá cambió de nombre")
	}
	p.Visibilidad, p.Principal = strings.ToUpper(datos.Visibility), datos.DefaultBranchRef.Name
	if !slices.Contains([]string{"PUBLIC", "PRIVATE", "INTERNAL"}, p.Visibilidad) {
		return p, errors.New("no se sabe si el repositorio es público o privado")
	}
	if _, err = git("check-ref-format", "--branch", p.Principal); err != nil || p.Principal == "" || strings.HasPrefix(p.Principal, "-") {
		return p, errors.New("no se sabe cuál es la rama principal del repositorio")
	}
	if slices.Contains([]string{p.Principal, "main", "master"}, p.Rama) {
		return p, errors.New("nunca se publica sobre la rama principal")
	}

	if p.BaseRemota, err = s.ramaRemota(ctx, p.Remoto, p.Principal); err != nil {
		return p, err
	}
	if p.BaseRemota == "" {
		return p, errors.New("la rama principal no está en el remoto")
	}
	if err = s.traer(ctx, p.Remoto, p.Principal, p.BaseRemota); err != nil {
		return p, err
	}
	remota, err := s.ramaRemota(ctx, p.Remoto, p.Rama)
	if err != nil {
		return p, err
	}
	// Una rama ya igual es nuestra propia subida: no cambia la tarjeta y deja repetir el sí.
	if remota != "" && remota != p.Commit {
		if err = s.traer(ctx, p.Remoto, p.Rama, remota); err != nil {
			return p, err
		}
		if _, err = git("merge-base", "--is-ancestor", remota, p.Commit); err != nil {
			return p, errors.New("esa rama ya existe en GitHub con otro contenido, y no se reescribe")
		}
		p.RamaExistia = true
	}

	rango := p.BaseRemota + ".." + p.Commit
	comun, err := git("merge-base", p.BaseRemota, p.Commit)
	if err != nil {
		return p, errors.New("la rama no comparte historia con la principal de GitHub")
	}
	subidos, err := git("log", "--reverse", "--no-show-signature", "--no-color", "--format=%H %s", rango)
	if err != nil {
		return p, err
	}
	if subidos == "" {
		return p, errors.New("nada que publicar: GitHub ya tiene esos commits en la principal")
	}
	for _, l := range strings.Split(subidos, "\n") {
		sha, asunto, _ := strings.Cut(l, " ")
		l, _ = visible(sha[:12]+" "+asunto, 300)
		p.Commits = append(p.Commits, l)
	}
	propios, err := git("rev-list", "--count", rango, "^"+e.Propuesta.Base)
	if err != nil {
		return p, err
	}
	n, err := strconv.Atoi(propios)
	if err != nil {
		return p, err
	}
	p.DeAntes = len(p.Commits) - n
	archivos, err := git("diff", "--no-ext-diff", "--no-color", "--no-renames", "--name-status", comun, p.Commit)
	if err != nil {
		return p, err
	}
	if archivos != "" {
		p.Archivos = strings.Split(strings.ReplaceAll(archivos, "\t", " "), "\n")
	}

	p.Titulo, _ = visible(e.Propuesta.Titulo, 200)
	p.Texto = textoPR(e)
	if hay := clavesEnTexto("título o texto del PR", p.Titulo+"\n"+p.Texto); len(hay) > 0 {
		return p, errClaves(hay)
	}
	hay, err := s.clavesEnRango(ctx, rango)
	if err != nil {
		return p, err
	}
	if len(hay) > 0 {
		return p, errClaves(hay)
	}
	return p, nil
}

func textoPR(e EstadoEncargo) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## Para qué\n%s\n\n## Termina cuando\n%s\n", e.Propuesta.ParaQue, e.Propuesta.Fin)
	if len(e.Propuesta.Reglas) > 0 {
		fmt.Fprintf(&b, "\n## Reglas\n- %s\n", strings.Join(e.Propuesta.Reglas, "\n- "))
	}
	if len(e.Propuesta.Comando) > 0 {
		fmt.Fprintf(&b, "\n## Comprobación\n`%s` sobre %s, antes de entregar.\n", strings.Join(e.Propuesta.Comando, " "), e.Commit[:12])
	}
	t, _ := visible(b.String(), 32<<10)
	return t
}

// remotoPublicar da el destino de origin y su nombre en GitHub. Subir y leer usan el mismo.
func (s Encargos) remotoPublicar(ctx context.Context) (remoto, repo string, err error) {
	remoto, err = gitx.Principal(ctx, s.root, "remote", "get-url", "--push", "--all", "origin")
	if err != nil {
		return "", "", errors.New("este proyecto no tiene remoto origin")
	}
	if remoto == "" || strings.ContainsAny(remoto, "\n\r\t ") {
		return "", "", errors.New("origin tiene que tener un solo destino")
	}
	if m := remotoSSH.FindStringSubmatch(remoto); m != nil {
		repo = strings.TrimSuffix(m[1], ".git")
	} else {
		u, err := url.Parse(remoto)
		if err != nil {
			return "", "", errors.New("no se entiende la dirección de origin")
		}
		_, conClave := u.User.Password()
		if conClave || u.Scheme == "https" && u.User != nil {
			return "", "", errors.New("la dirección de origin lleva una credencial: quítala antes de publicar")
		}
		ruta := strings.TrimSuffix(strings.Trim(u.Path, "/"), ".git")
		switch {
		case (u.Scheme == "https" || u.Scheme == "ssh") && u.Hostname() == "github.com":
			repo = ruta
		case u.Scheme == "file": // un remoto local, para ensayar
			partes := strings.Split(ruta, "/")
			repo = strings.Join(partes[max(0, len(partes)-2):], "/")
		default:
			return "", "", errors.New("origin no apunta a github.com")
		}
	}
	if !nombreRepo.MatchString(repo) {
		return "", "", errors.New("la dirección de origin no nombra un repositorio de GitHub")
	}
	return remoto, "github.com/" + repo, nil
}

func (s Encargos) ramaRemota(ctx context.Context, remoto, rama string) (string, error) {
	out, err := gitx.Principal(ctx, s.root, "ls-remote", "--", remoto, "refs/heads/"+rama)
	if err != nil {
		return "", errors.New("no se pudo leer el remoto")
	}
	for _, l := range strings.Split(out, "\n") {
		if sha, ref, ok := strings.Cut(l, "\t"); ok && ref == "refs/heads/"+rama {
			return sha, nil
		}
	}
	return "", nil
}

// traer deja en local los objetos de una rama remota, sin mover ninguna referencia.
func (s Encargos) traer(ctx context.Context, remoto, rama, sha string) error {
	if _, err := gitx.Principal(ctx, s.root, "cat-file", "-e", sha+"^{commit}"); err == nil {
		return nil
	}
	if _, err := gitx.Principal(ctx, s.root, "fetch", "--no-tags", "--no-write-fetch-head", "--recurse-submodules=no", "--", remoto, "refs/heads/"+rama); err != nil {
		return errors.New("no se pudo traer la rama " + rama + " del remoto")
	}
	return nil
}

// AprobarPublicacion sube la rama y abre el PR en borrador, con el sí de confirmar a esa tarjeta.
func (s Encargos) AprobarPublicacion(ctx context.Context, p Publicacion, confirmar func(Publicacion) error) (PRPublicado, error) {
	huella := p.Huella()
	e, err := s.leer(p.Encargo)
	if err != nil {
		return PRPublicado{}, err
	}
	f, err := e.candado(20)
	if err != nil {
		return PRPublicado{}, err
	}
	defer f.Close()
	if hecho, err := leerPR(p.Encargo); err != nil {
		return hecho, err
	} else if hecho.Huella == huella && hecho.Numero > 0 {
		hecho.Existia = true
		return hecho, nil
	}
	vigente := func() (Publicacion, error) {
		actual, err := s.publicacion(ctx, p.Encargo)
		if err == nil && actual.Huella() != huella {
			err = fmt.Errorf("algo cambió desde esa tarjeta. Pide otra con %s publicar preparar %s", identidad.Comando(), p.Encargo)
		}
		return actual, err
	}
	if p, err = vigente(); err != nil {
		return PRPublicado{}, err
	}
	if err = confirmar(p); err != nil {
		return PRPublicado{}, err
	}
	if _, err = vigente(); err != nil { // pudo cambiar durante la pregunta
		return PRPublicado{}, err
	}
	pr, hay, err := s.buscarPR(ctx, p)
	if err != nil {
		return PRPublicado{}, err
	}
	if hay && (pr.State != "OPEN" || pr.BaseRefName != p.Principal) {
		return PRPublicado{}, fmt.Errorf("esa rama ya tuvo el PR %s, cerrado o hacia otra rama. No se abre otro", pr.URL)
	}
	hecho := PRPublicado{Huella: huella, Repo: p.Repositorio, Rama: p.Rama, Commit: p.Commit, Cuando: time.Now().UTC(), Existia: hay}
	if err = guardarPR(p.Encargo, hecho); err != nil {
		return hecho, err
	}
	// Sin «+» ni --force, el remoto rechaza todo lo que no sea añadir commits.
	if _, err = gitx.Principal(ctx, s.root, "-c", "push.followTags=false", "push", "--no-force", "--no-follow-tags", "--recurse-submodules=no", "--", p.Remoto, p.Commit+":refs/heads/"+p.Rama); err != nil {
		return hecho, errors.New("GitHub no aceptó la rama, o no respondió. No se abrió PR; puedes repetir el mismo sí")
	}
	if subida, err := s.ramaRemota(ctx, p.Remoto, p.Rama); err != nil || subida != p.Commit {
		return hecho, errors.New("no se pudo confirmar la rama subida. No se abrió PR; puedes repetir el mismo sí")
	}
	if !hay {
		if pr, err = s.crearPR(ctx, p); err != nil {
			return hecho, err
		}
	}
	hecho.Numero, hecho.URL = pr.Number, pr.URL
	return hecho, guardarPR(p.Encargo, hecho)
}

func (s Encargos) crearPR(ctx context.Context, p Publicacion) (prGitHub, error) {
	f, err := os.CreateTemp("", "publicar-*.md")
	if err != nil {
		return prGitHub{}, err
	}
	defer os.Remove(f.Name())
	_, err = f.WriteString(p.Texto)
	if err = errors.Join(err, f.Close()); err != nil {
		return prGitHub{}, err
	}
	_, fallo := ghx.Salida(ctx, s.root, 0, "pr", "create", "--repo", p.Repositorio, "--base", p.Principal, "--head", p.Rama, "--draft", "--title", p.Titulo, "--body-file", f.Name())
	// Falle o no, manda lo que diga GitHub: una respuesta perdida pudo crear el PR.
	for i := range 3 {
		if i > 0 {
			time.Sleep(2 * time.Second)
		}
		if pr, hay, err := s.buscarPR(ctx, p); err == nil && hay {
			return pr, nil
		}
		if fallo != nil && !errors.Is(fallo, ghx.ErrSinRespuesta) {
			break
		}
	}
	return prGitHub{}, errors.New("la rama está subida, pero no se pudo confirmar el PR. Repite el mismo sí: si ya existe, no se crea otro")
}

func (s Encargos) buscarPR(ctx context.Context, p Publicacion) (prGitHub, bool, error) {
	raw, err := ghx.Salida(ctx, s.root, 0, "pr", "list", "--repo", p.Repositorio, "--head", p.Rama, "--state", "all", "--limit", "100", "--json", "number,url,state,isDraft,baseRefName,headRefOid,isCrossRepository")
	var prs []prGitHub
	if err != nil || json.Unmarshal(raw, &prs) != nil {
		return prGitHub{}, false, errors.New("no se pudo comprobar en GitHub si ya hay un PR")
	}
	prs = slices.DeleteFunc(prs, func(pr prGitHub) bool { return pr.IsCrossRepository })
	if len(prs) == 0 {
		return prGitHub{}, false, nil
	}
	i := max(0, slices.IndexFunc(prs, func(pr prGitHub) bool { return pr.State == "OPEN" }))
	if prs[i].Number < 1 || !urlPR.MatchString(prs[i].URL) {
		return prGitHub{}, false, errors.New("GitHub respondió un PR que no se entiende")
	}
	return prs[i], true, nil
}

func leerPR(id string) (PRPublicado, error) {
	var pr PRPublicado
	raw, err := os.ReadFile(rutaPublicacion("pr-" + id))
	if os.IsNotExist(err) {
		return pr, nil
	}
	if err == nil {
		err = json.Unmarshal(raw, &pr)
	}
	return pr, err
}

func guardarPR(id string, pr PRPublicado) error {
	raw, err := json.Marshal(pr)
	if err != nil {
		return err
	}
	return orqdir.WriteAtomic(rutaPublicacion("pr-"+id), raw)
}

// VerPublicacion pregunta a GitHub por el PR y sus comprobaciones. No cambia nada.
func (s Encargos) VerPublicacion(ctx context.Context, id string) (string, error) {
	if _, err := s.leer(id); err != nil {
		return "", err
	}
	pr, err := leerPR(id)
	if err != nil {
		return "", err
	}
	if pr.Huella == "" {
		return "Sin publicar. Prepara la tarjeta con " + identidad.Comando() + " publicar preparar " + id + "\n", nil
	}
	if pr.Numero == 0 {
		return "Diste el sí, pero no consta el PR. Repite " + identidad.Comando() + " publicar aprobar " + pr.Huella + "\n", nil
	}
	raw, err := ghx.Salida(ctx, s.root, 0, "pr", "view", strconv.Itoa(pr.Numero), "--repo", pr.Repo, "--json", "state,isDraft,headRefOid,reviewDecision,statusCheckRollup")
	if err != nil {
		return "", fmt.Errorf("PR %s, estado desconocido (%w)", pr.URL, err)
	}
	var v struct {
		State          string `json:"state"`
		IsDraft        bool   `json:"isDraft"`
		HeadRefOid     string `json:"headRefOid"`
		ReviewDecision string `json:"reviewDecision"`
		Checks         []struct {
			Name, Context, Status, Conclusion, State string
		} `json:"statusCheckRollup"`
	}
	if err = json.Unmarshal(raw, &v); err != nil {
		return "", errors.New("GitHub respondió algo que no se entiende")
	}
	claro := func(v string, nombres map[string]string) string {
		if n, ok := nombres[v]; ok {
			return n
		}
		return "desconocido"
	}
	var b strings.Builder
	estado := claro(v.State, map[string]string{"OPEN": "abierto", "CLOSED": "cerrado sin integrar", "MERGED": "integrado"})
	if v.IsDraft && v.State == "OPEN" {
		estado += ", en borrador"
	}
	fmt.Fprintf(&b, "PR %s · %s\n", pr.URL, estado)
	if v.HeadRefOid != pr.Commit {
		b.WriteString("⚠️ El PR ya no está en el commit que publicaste\n")
	}
	fmt.Fprintf(&b, "Revisión: %s\n", claro(v.ReviewDecision, map[string]string{"": "sin exigir ni decidir", "APPROVED": "aprobado", "CHANGES_REQUESTED": "piden cambios", "REVIEW_REQUIRED": "pendiente"}))
	if len(v.Checks) == 0 {
		b.WriteString("Comprobaciones: ninguna registrada\n")
	}
	for _, c := range v.Checks {
		valor := c.Conclusion
		if c.State != "" {
			valor = c.State
		} else if c.Status != "COMPLETED" {
			valor = "PENDING"
		}
		nombre, _ := visible(strings.ReplaceAll(c.Name+c.Context, "\n", " "), 200)
		fmt.Fprintf(&b, "  %s: %s\n", nombre, claro(valor, map[string]string{"SUCCESS": "pasa", "FAILURE": "falla", "ERROR": "falla", "TIMED_OUT": "falla por tiempo",
			"STARTUP_FAILURE": "no arrancó", "PENDING": "en curso", "EXPECTED": "en curso", "CANCELLED": "cancelada", "SKIPPED": "saltada", "NEUTRAL": "neutral", "ACTION_REQUIRED": "pide una acción", "STALE": "caducada"}))
	}
	return b.String(), nil
}
