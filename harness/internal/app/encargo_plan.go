package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"orq/internal/diario"
	"orq/internal/gitx"
	"orq/internal/identidad"
	"orq/internal/orqdir"
)

// Un plan son de una a cinco tarjetas que salen de la misma necesidad. Se guardan juntas y se
// aprueban una por una. La que depende de otra solo vale sobre un commit que ya la contiene: como
// la base forma parte de lo aprobado, basta comprobarlo antes del sí.

const maxPlan = 5

// OrigenTarjeta dice de dónde sale la propuesta. Va en la tarjeta para que el responsable lo vea.
type OrigenTarjeta struct {
	Hoy    string         `json:"hoy,omitempty"`   // qué existe ya
	Citas  []string       `json:"citas,omitempty"` // ruta:línea en el commit de partida
	Fuente *FuenteTarjeta `json:"fuente,omitempty"`
	// Funcion nombra la parte del producto a la que pertenece, como la llama su mapa.
	Funcion string `json:"funcion,omitempty"`

	Habilidades      []string           `json:"habilidades,omitempty"`       // nombres que pide quien propone
	HabilidadesFijas []HabilidadTarjeta `json:"habilidades_fijas,omitempty"` // la versión exacta, puesta por Go
}

// LugarPlan lo pone Go, nunca quien propone.
type LugarPlan struct {
	Plan    string   `json:"plan,omitempty"`
	Orden   int      `json:"orden,omitempty"`
	Total   int      `json:"total,omitempty"`
	Motivo  string   `json:"motivo_orden,omitempty"`
	Despues []Previa `json:"despues_de,omitempty"`
	Renueva string   `json:"renueva,omitempty"`
}

type Previa struct {
	ID     string `json:"id"`
	Titulo string `json:"titulo"`
}

func lineaVisible(v string) bool {
	return strings.TrimSpace(v) != "" && strings.IndexFunc(v, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) }) < 0
}

var citaCodigo = regexp.MustCompile(`^(.+):([1-9][0-9]{0,6})$`)

func partirCita(c string) (string, int, error) {
	m := citaCodigo.FindStringSubmatch(c)
	if m == nil || !lineaVisible(c) || !filepath.IsLocal(m[1]) || filepath.Clean(m[1]) != m[1] {
		return "", 0, fmt.Errorf("cita inválida %q, usa ruta:línea", c)
	}
	n, err := strconv.Atoi(m[2])
	return m[1], n, err
}

func (o OrigenTarjeta) validar() error {
	if o.Hoy != "" && !lineaVisible(o.Hoy) {
		return errors.New("hoy: escribe una sola línea sin caracteres de control")
	}
	if (o.Hoy == "") != (len(o.Citas) == 0) || len(o.Citas) > 8 {
		return errors.New("hoy (qué existe ya) y citas (de 1 a 8 ruta:línea) van juntos")
	}
	if o.Funcion != "" && (!lineaVisible(o.Funcion) || strings.TrimSpace(o.Funcion) != o.Funcion || len([]rune(o.Funcion)) > 80) {
		return errors.New("funcion: el nombre de una función del producto, en una línea de hasta 80 caracteres")
	}
	for _, c := range o.Citas {
		if _, _, err := partirCita(c); err != nil {
			return err
		}
	}
	if o.Fuente != nil {
		return o.Fuente.validar()
	}
	return nil
}

func (p propuestaEncargo) origen() string {
	var b strings.Builder
	if p.Hoy != "" {
		fmt.Fprintf(&b, "🔎 Hoy: %s (%s)\n", p.Hoy, strings.Join(p.Citas, " · "))
	}
	if p.Funcion != "" {
		fmt.Fprintf(&b, "🗺️ Función del producto: %s\n", p.Funcion)
	}
	if p.Plan != "" {
		fmt.Fprintf(&b, "🧭 Plan %s: %d de %d. %s\n", p.Plan, p.Orden, p.Total, p.Motivo)
	}
	for _, d := range p.Despues {
		fmt.Fprintf(&b, "🔗 Después de integrar: %s, %s\n", d.ID, d.Titulo)
	}
	if p.Fuente != nil {
		b.WriteString(p.Fuente.linea())
	}
	b.WriteString(p.lineaHabilidades())
	return b.String()
}

// comprobarOrigen contrasta las citas y la fuente con lo que hay de verdad.
func (s Encargos) comprobarOrigen(p *propuestaEncargo, sustituidas []string) error {
	for _, c := range p.Citas {
		ruta, n, err := partirCita(c)
		if err != nil {
			return err
		}
		raw, err := gitx.Bytes(context.Background(), s.root, "cat-file", "blob", p.Base+":"+ruta)
		if err != nil {
			return fmt.Errorf("la cita %s no existe en %s", c, p.Base[:12])
		}
		lineas := bytes.Count(raw, []byte("\n"))
		if len(raw) > 0 && raw[len(raw)-1] != '\n' {
			lineas++
		}
		if n > lineas {
			return fmt.Errorf("la cita %s no existe: el archivo tiene %d líneas", c, lineas)
		}
	}
	if err := s.comprobarHabilidades(p); err != nil {
		return err
	}
	if p.Fuente != nil {
		return s.comprobarFuente(p.Fuente, sustituidas)
	}
	return nil
}

// repetida solo reconoce el mismo título en algo vivo o entregado sin integrar. Que dos textos
// distintos pidan lo mismo lo juzga quien propone. Lo entregado no estorba: devuelve su ID para que
// la tarjeta nueva lo sustituya.
func (s Encargos) repetida(titulo string) (string, error) {
	lista, err := s.propuestas()
	if err != nil {
		return "", err
	}
	vieja := ""
	for _, e := range lista {
		if !mismoTexto(e.Propuesta.Titulo, titulo) || !e.cuenta() {
			continue
		}
		if e.Resultado == "entregado" {
			if ok, err := integradoEn(context.Background(), s.root, e.Commit, "HEAD"); err == nil && ok {
				continue
			}
			if sustituta(e.ID, lista) == "" {
				vieja = vigenteDe(e.ID, lista)
			}
			continue // si ya tiene sustituta viva, la encuentra este mismo recorrido por su título
		}
		return "", fmt.Errorf("ya existe esa tarjeta: %s (%s). Sigue con ella, o cancélala antes de proponer otra igual", e.ID, e.Resultado)
	}
	return vieja, nil
}

// sustituta da la tarjeta que ocupa el lugar de esta, o vacío. Una cancelada no sustituye a nada:
// lo entregado vuelve a esperar decisión.
func sustituta(id string, lista []EstadoEncargo) string {
	v := vigenteDe(id, lista)
	if i := slices.IndexFunc(lista, func(e EstadoEncargo) bool { return e.ID == v }); v != id && i >= 0 && lista[i].cuenta() {
		return v
	}
	return ""
}

func mismoTexto(a, b string) bool {
	n := func(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }
	return n(a) == n(b)
}

// cuenta dice si la tarjeta sigue viva o dio resultado. Una cancelada o fallida se puede proponer otra vez.
func (e EstadoEncargo) cuenta() bool { return !e.definitivo || e.Resultado == "entregado" }

// propuestas lee todas sin mirar procesos. Una dañada no impide proponer.
func (s Encargos) propuestas() ([]EstadoEncargo, error) {
	ds, err := os.ReadDir(s.dir(""))
	if os.IsNotExist(err) {
		return nil, nil
	}
	var out []EstadoEncargo
	for _, d := range ds {
		if d.IsDir() && idEncargo.MatchString(d.Name()) {
			if e, err := s.leer(d.Name()); err == nil {
				out = append(out, e)
			}
		}
	}
	slices.SortFunc(out, func(a, b EstadoEncargo) int { return a.ultimo.Compare(b.ultimo) })
	return out, err
}

func (s Encargos) candadoPlan() (func(), error) {
	if EsEjemplo(s.root) {
		return nil, errEjemplo
	}
	if err := (Proyecto{Root: s.root}).Excluir(); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(s.dir(""), 0700); err != nil {
		return nil, err
	}
	return orqdir.Candado(filepath.Join(s.dir(""), "plan"))
}

type entradaPlan struct {
	Necesidad string            `json:"necesidad"`
	Tarjetas  []json.RawMessage `json:"tarjetas"`
}

type tarjetaDePlan struct {
	Clave   string   `json:"clave"`
	Motivo  string   `json:"motivo"`
	Depende []string `json:"depende_de,omitempty"`
	TarjetaEncargo
}

type planGuardado struct {
	ID        string    `json:"id"`
	Necesidad string    `json:"necesidad"`
	Cuando    time.Time `json:"cuando"`
	Tarjetas  []string  `json:"tarjetas"`
}

// EsPlan distingue un archivo con varias tarjetas del de una sola.
func EsPlan(archivo string) bool {
	raw, err := os.ReadFile(archivo)
	var claves map[string]json.RawMessage
	return err == nil && json.Unmarshal(raw, &claves) == nil && claves["tarjetas"] != nil
}

// Una tarjeta por capa no deja a nadie con nada útil hasta la última. Dos títulos así bastan para
// devolver el plan. Lo que no se nota en el título lo juzga quien propone.
var tituloDeCapa = regexp.MustCompile(`(?i)^(?:(?:crear|hacer|implementar|añadir|preparar|construir)\s+)?(?:(?:el|la|los|las|un|una)\s+)?(?:capa|back-?end|front-?end|base de datos|esquema|tablas?|modelo de datos|migraci[oó]n|migraciones|api|endpoints?|interfaz|ui|pantallas?|tests?|pruebas)(?:[\s:·,.]|$)`)

func (s Encargos) ProponerPlan(archivo string) (PlanEncargo, error) {
	var nada PlanEncargo
	raw, err := os.ReadFile(archivo)
	if err != nil {
		return nada, err
	}
	var in entradaPlan
	if err = objetoEncargo(raw, &in); err != nil {
		return nada, err
	}
	if !lineaVisible(in.Necesidad) || len(in.Tarjetas) < 1 || len(in.Tarjetas) > maxPlan {
		return nada, fmt.Errorf("un plan lleva la necesidad en una línea y de 1 a %d tarjetas", maxPlan)
	}
	soltar, err := s.candadoPlan()
	if err != nil {
		return nada, err
	}
	defer soltar()

	g := planGuardado{ID: diario.NuevaOp(), Necesidad: in.Necesidad, Cuando: time.Now().UTC()}
	previas := map[string]Previa{}
	var ps []propuestaEncargo
	var capas []string
	for i, raw := range in.Tarjetas {
		var t tarjetaDePlan
		if err = objetoEncargo(raw, &t); err != nil {
			return nada, fmt.Errorf("tarjeta %d: %w", i+1, err)
		}
		if !productID.MatchString(t.Clave) || previas[t.Clave].ID != "" || !lineaVisible(t.Motivo) {
			return nada, fmt.Errorf("tarjeta %d: pon una clave corta y única, y el motivo de su orden en una línea", i+1)
		}
		if t.Hoy == "" {
			return nada, fmt.Errorf("tarjeta %s: di en «hoy» qué existe ya, con citas ruta:línea", t.Clave)
		}
		for _, p := range ps {
			if mismoTexto(p.Titulo, t.Titulo) || mismoTexto(p.ParaQue, t.ParaQue) {
				return nada, fmt.Errorf("tarjeta %s: repite el título o el para_que de otra. Cada una necesita su propio valor", t.Clave)
			}
		}
		vieja, err := s.repetida(t.Titulo)
		if err != nil {
			return nada, fmt.Errorf("tarjeta %s: %w", t.Clave, err)
		}
		p, err := s.preparar(t.TarjetaEncargo, []string{vieja})
		if err != nil {
			return nada, fmt.Errorf("tarjeta %s: %w", t.Clave, err)
		}
		if len(ps) > 0 && p.Base != ps[0].Base {
			return nada, errors.New("el proyecto cambió de commit mientras se guardaba el plan, repítelo")
		}
		p.LugarPlan = LugarPlan{Plan: g.ID, Orden: i + 1, Total: len(in.Tarjetas), Motivo: t.Motivo, Renueva: vieja}
		for _, clave := range t.Depende {
			d, ok := previas[clave]
			if !ok || slices.Contains(p.Despues, d) {
				return nada, fmt.Errorf("tarjeta %s: depende_de nombra %q, que no va antes en el plan", t.Clave, clave)
			}
			p.Despues = append(p.Despues, d)
		}
		if tituloDeCapa.MatchString(strings.TrimSpace(t.Titulo)) {
			capas = append(capas, t.Titulo)
		}
		id := diario.NuevaOp()
		previas[t.Clave] = Previa{id, t.Titulo}
		g.Tarjetas = append(g.Tarjetas, id)
		ps = append(ps, p)
	}
	if len(capas) > 1 {
		return nada, fmt.Errorf("el plan se divide por capas (%s). Cada tarjeta debe dejar a alguien consiguiendo algo por sí sola", strings.Join(capas, " · "))
	}
	// El archivo del plan va al final: sin él, una tarjeta suya no se puede aprobar.
	for i, p := range ps {
		if _, err = s.guardar(g.Tarjetas[i], p); err != nil {
			break
		}
	}
	if err == nil {
		raw, _ = json.MarshalIndent(g, "", "  ")
		err = orqdir.WriteAtomic(s.rutaPlan(g.ID), raw)
	}
	if err != nil { // nada de esto llegó a mostrarse
		for _, id := range g.Tarjetas {
			_ = os.RemoveAll(s.dir(id))
			_ = os.Remove(rutaRegistro(id))
		}
		return nada, err
	}
	return s.Plan(g.ID)
}

func (s Encargos) rutaPlan(id string) string { return filepath.Join(s.dir(""), "plan-"+id+".json") }

func (s Encargos) leerPlan(id string) (planGuardado, error) {
	var g planGuardado
	raw, err := os.ReadFile(s.rutaPlan(id))
	if err == nil {
		err = json.Unmarshal(raw, &g)
	}
	if err != nil {
		return g, fmt.Errorf("el plan %s quedó a medias o es ilegible, propónlo otra vez", id)
	}
	return g, nil
}

// vigenteDe sigue las renovaciones hasta la tarjeta que cuenta hoy.
func vigenteDe(id string, lista []EstadoEncargo) string {
	for range lista {
		i := slices.IndexFunc(lista, func(e EstadoEncargo) bool { return e.Propuesta.Renueva == id })
		if i < 0 {
			break
		}
		id = lista[i].ID
	}
	return id
}

var errRenovar = errors.New("lo anterior ya está integrado y esta tarjeta parte de un commit viejo")

// puedeEmpezar dice qué le falta a una tarjeta para admitir el sí.
func (s Encargos) puedeEmpezar(e EstadoEncargo) error {
	p := e.Propuesta
	if err := s.controlesVigentes(e); err != nil {
		return err
	}
	lista, err := s.propuestas()
	if err != nil {
		return err
	}
	if v := vigenteDe(e.ID, lista); v != e.ID {
		return fmt.Errorf("la sustituye la tarjeta %s", v)
	}
	if p.Plan != "" {
		if _, err := s.leerPlan(p.Plan); err != nil {
			return err
		}
	}
	renovar := false
	for _, d := range p.Despues {
		falta := func(motivo string) error {
			return fmt.Errorf("espera a que se integre %s (%s): %s", d.ID, d.Titulo, motivo)
		}
		previa, err := s.leer(vigenteDe(d.ID, lista))
		switch {
		case err != nil:
			return falta("no se puede leer, " + err.Error())
		case previa.definitivo && previa.Resultado != "entregado":
			return falta(fmt.Sprintf("quedó en «%s». Renuévala con %s encargo renovar %s, o propón esta sin depender de ella", previa.Resultado, identidad.Comando(), previa.ID))
		case previa.Resultado != "entregado":
			return falta("ahora está en «" + previa.Resultado + "»")
		}
		ctx := context.Background()
		// Integrada es que su commit llegó y que su cambio sigue: un revert lo quita.
		vivo := func(destino string) (historia, sigue bool, err error) {
			if historia, err = integradoEn(ctx, s.root, previa.Commit, destino); err != nil || !historia {
				return historia, false, err
			}
			sigue, err = sigueEn(ctx, s.root, previa.Propuesta.Base, previa.Commit, destino)
			return historia, sigue, err
		}
		if _, ok, err := vivo(p.Base); err != nil {
			return falta("no se pudo comprobar en Git, " + err.Error())
		} else if ok {
			continue
		}
		historia, ok, err := vivo("HEAD")
		switch {
		case err != nil:
			return falta("no se pudo comprobar en Git, " + err.Error())
		case historia && !ok:
			return falta("se integró, pero su cambio ya no está en la rama actual (¿se revirtió?). Vuelve a integrarla o propón esta sin depender de ella")
		case !ok:
			return falta("está entregada en la rama " + previa.Rama + ", pero su trabajo no está en la rama actual")
		}
		renovar = true
	}
	if renovar {
		return fmt.Errorf("%w. Ponla al día con %s encargo renovar %s", errRenovar, identidad.Comando(), e.ID)
	}
	return nil
}

// Renovar vuelve a proponer una tarjeta sobre el commit actual, con el mismo lugar en su plan. Es
// otra tarjeta, con otro ID y sin aprobar. Con archivo, también cambia su contenido.
func (s Encargos) Renovar(id, archivo string) (EstadoEncargo, error) {
	soltar, err := s.candadoPlan()
	if err != nil {
		return EstadoEncargo{}, err
	}
	defer soltar()
	return s.renovar(id, archivo)
}

// renovar se llama con el candado de los planes.
func (s Encargos) renovar(id, archivo string) (EstadoEncargo, error) {
	var nada EstadoEncargo
	e, err := s.leer(id)
	if err != nil {
		return nada, err
	}
	switch {
	case e.Resultado == "entregado":
		if ok, err := integradoEn(context.Background(), s.root, e.Commit, "HEAD"); err != nil {
			return nada, err
		} else if ok {
			return nada, fmt.Errorf("%s ya está integrada: propón una tarjeta nueva", id)
		}
	case e.Resultado != "propuesto" && e.cuenta():
		return nada, fmt.Errorf("%s está en «%s»: solo se renueva lo que no se aprobó, se entregó sin integrar, se canceló o falló sin arreglo", id, e.Resultado)
	}
	lista, err := s.propuestas()
	if err != nil {
		return nada, err
	}
	if v := vigenteDe(id, lista); v != id {
		return nada, fmt.Errorf("ya la sustituye la tarjeta %s", v)
	}
	t := e.Propuesta.TarjetaEncargo
	if archivo != "" {
		raw, err := os.ReadFile(archivo)
		if err != nil {
			return nada, err
		}
		t = TarjetaEncargo{}
		if err = objetoEncargo(raw, &t); err != nil {
			return nada, err
		}
	}
	if archivo == "" || t.Prioridad == "" {
		t.Prioridad = e.Prioridad // la que puso el responsable, no la de la propuesta vieja
	}
	sustituidas := []string{id} // las hermanas de su plan pueden compartir la fuente
	for _, v := range lista {
		if v.Propuesta.Plan != "" && v.Propuesta.Plan == e.Propuesta.Plan {
			sustituidas = append(sustituidas, v.ID)
		}
	}
	p, err := s.preparar(t, sustituidas)
	if err != nil {
		return nada, err
	}
	if archivo == "" {
		for _, c := range t.Citas {
			ruta, _, _ := partirCita(c)
			antes, err1 := gitx.Principal(context.Background(), s.root, "rev-parse", e.Propuesta.Base+":"+ruta)
			ahora, err2 := gitx.Principal(context.Background(), s.root, "rev-parse", p.Base+":"+ruta)
			if err1 != nil || err2 != nil || antes != ahora {
				return nada, fmt.Errorf("%s cambió desde la tarjeta. Revisa «hoy» y sus citas, y usa %s encargo renovar %s ARCHIVO.json", ruta, identidad.Comando(), id)
			}
		}
	}
	p.LugarPlan = e.Propuesta.LugarPlan
	p.Renueva = id
	p.Despues = nil
	for _, d := range e.Propuesta.Despues {
		if v, err := s.leer(vigenteDe(d.ID, lista)); err == nil {
			d = Previa{v.ID, v.Propuesta.Titulo}
		}
		p.Despues = append(p.Despues, d)
	}
	nueva, err := s.guardar(diario.NuevaOp(), p)
	if err != nil {
		return nada, err
	}
	if !e.definitivo { // si esto se corta, puedeEmpezar ya rechaza la vieja
		err = s.Cancelar(id, "la sustituye "+nueva.ID)
	}
	return nueva, err
}

// PlanEncargo es lo que hay que saber de un plan: qué va primero, por qué y qué espera cada una.
type PlanEncargo struct {
	ID        string        `json:"plan"`
	Necesidad string        `json:"necesidad"`
	Cuando    time.Time     `json:"cuando"`
	Tarjetas  []TarjetaPlan `json:"tarjetas"`
}

type TarjetaPlan struct {
	ID      string   `json:"id"`
	Orden   int      `json:"orden"`
	Titulo  string   `json:"titulo"`
	ParaQue string   `json:"para_que"`
	Motivo  string   `json:"motivo_orden"`
	Estado  string   `json:"estado"`
	Despues []string `json:"despues_de"`
	Espera  string   `json:"espera,omitempty"` // qué falta para poder aprobarla
}

// Plan admite el ID del plan o el de una de sus tarjetas.
func (s Encargos) Plan(id string) (PlanEncargo, error) {
	var out PlanEncargo
	if !idEncargo.MatchString(id) {
		return out, errors.New("ID de plan inválido")
	}
	if e, err := s.leer(id); err == nil {
		if e.Propuesta.Plan == "" {
			return out, fmt.Errorf("el encargo %s no pertenece a un plan", id)
		}
		id = e.Propuesta.Plan
	}
	g, err := s.leerPlan(id)
	if err != nil {
		return out, err
	}
	lista, err := s.propuestas()
	if err != nil {
		return out, err
	}
	out = PlanEncargo{g.ID, g.Necesidad, g.Cuando, nil}
	for i, id := range g.Tarjetas {
		v := vigenteDe(id, lista)
		e, err := s.Ver(v)
		if err != nil { // una dañada no oculta a las demás
			out.Tarjetas = append(out.Tarjetas, TarjetaPlan{ID: v, Orden: i + 1, Estado: "desconocido", Espera: err.Error()})
			continue
		}
		p := e.Propuesta
		t := TarjetaPlan{ID: v, Orden: p.Orden, Titulo: p.Titulo, ParaQue: p.ParaQue, Motivo: p.Motivo, Estado: e.Resultado, Despues: []string{}}
		for _, d := range p.Despues {
			t.Despues = append(t.Despues, vigenteDe(d.ID, lista))
		}
		if e.Resultado == "propuesto" {
			if falta := s.puedeEmpezar(e); falta != nil {
				t.Espera = falta.Error()
			}
		}
		out.Tarjetas = append(out.Tarjetas, t)
	}
	return out, nil
}

// Planes son los guardados, del más antiguo al más reciente, y los nombres de los que no se pueden leer.
func (s Encargos) Planes() ([]PlanEncargo, []string, error) {
	rutas, err := filepath.Glob(s.rutaPlan("*"))
	if err != nil {
		return nil, nil, err
	}
	out, malos := []PlanEncargo{}, []string{}
	for _, r := range rutas {
		id := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(r), "plan-"), ".json")
		if p, err := s.Plan(id); err == nil {
			out = append(out, p)
		} else {
			malos = append(malos, id)
		}
	}
	slices.SortFunc(out, func(a, b PlanEncargo) int { return a.Cuando.Compare(b.Cuando) })
	return out, malos, nil
}
