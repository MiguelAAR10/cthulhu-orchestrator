package app

import (
	"bytes"
	"cmp"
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
	"time"
	"unicode"
	"unicode/utf8"

	"orq/internal/config"
	"orq/internal/diario"
	"orq/internal/equipo"
	"orq/internal/gitx"
	"orq/internal/identidad"
	"orq/internal/limits"
	"orq/internal/orqdir"
	"orq/internal/state"
)

type TarjetaEncargo struct {
	Titulo        string   `json:"titulo"`
	ParaQue       string   `json:"para_que"`
	Instrucciones string   `json:"instrucciones"`
	Toca          []string `json:"toca"`
	NoToca        []string `json:"no_toca"`
	Fin           string   `json:"termina_cuando"`
	Comando       []string `json:"comando"`
	Clase         string   `json:"clase"`
	Revisor       string   `json:"revisor,omitempty"` // claude, codex o grok. Vacío: encargo.revisor_por_defecto
	Reglas        []string `json:"reglas,omitempty"`  // lo que no se puede romper, lo recibe también el revisor
	Ruta          string   `json:"ruta,omitempty"`
	Prioridad     string   `json:"prioridad,omitempty"` // alta, normal o baja. Vacía es normal
	// Respaldos dice qué obligaciones demuestra cada control, por su texto o su id. Sin él, un
	// control que pasa no respalda ninguna en concreto.
	Respaldos map[string][]string `json:"respaldos,omitempty"`
	OrigenTarjeta
}

// La ruta decide cuánto esfuerzo lleva lo aprobado. Vacía, los pasos son fijos y hay revisor.
const (
	rutaArreglo = "arreglo" // constructor y comprobación
	rutaMision  = "mision"  // un orquestador IA elige los pasos, Go pone los límites
)

type propuestaEncargo struct {
	TarjetaEncargo
	LugarPlan
	Base      string             `json:"base"`
	Config    config.Encargo     `json:"config"`
	Proyecto  *identidadProyecto `json:"proyecto,omitempty"`
	Controles []Control          `json:"controles,omitempty"` // los declarados al proponer, el sí los cubre
	// Equipo dice que el revisor sale del equipo aprobado del proyecto (.orq/equipo.json), con el
	// respaldo que lo sustituye si su cuenta cae al iniciar la revisión.
	Equipo          bool   `json:"equipo,omitempty"`
	RespaldoRevisor string `json:"respaldo_revisor,omitempty"`
}

func (p propuestaEncargo) Tarjeta() string {
	noToca := strings.Join(p.NoToca, " · ")
	if noToca == "" {
		noToca = "nada fuera de lo anterior"
	}
	reglas := ""
	if len(p.Reglas) > 0 {
		reglas = "📏 No se puede romper: " + strings.Join(p.Reglas, " · ") + "\n"
	}
	quien := "Construye claude " + p.Config.Constructor.Modelo
	if p.Ruta == rutaMision {
		quien = "Dirige claude " + p.Config.Orquestador.Modelo + " · " + quien
	}
	if p.Ruta == rutaArreglo {
		quien += " · Sin revisor"
	} else {
		proveedor, revisor := p.revisor()
		quien += " · Revisa " + strings.TrimSpace(proveedor+" "+revisor.Modelo)
		if proveedor == proveedorConstructor {
			quien += " (mismo proveedor que el constructor, aceptado en encargo.revisor_mismo_proveedor)"
		}
		if p.Equipo {
			quien += " (equipo del proyecto)"
		}
		if p.RespaldoRevisor != "" {
			_, r := revisorDe(p.Config, p.RespaldoRevisor)
			quien += " · Respaldo " + strings.TrimSpace(p.RespaldoRevisor+" "+r.Modelo)
		}
	}
	proyecto := ""
	if p.Proyecto != nil {
		proyecto = "🏷️ Proyecto: " + p.Proyecto.Nombre + "\n"
	}
	return proyecto + fmt.Sprintf("🎯 Voy a hacer: %s\n%s\n💡 Para qué: %s\n%s📦 Toca: %s\n🚫 No toca: %s\n%s✅ Termina cuando: %s\n🧪 Se comprueba con: %q (%s)\n%s · Prioridad %s · Base %s\n",
		p.Titulo, p.Instrucciones, p.ParaQue, p.origen(), strings.Join(p.Toca, " · "), noToca, reglas, p.Fin, p.Comando, p.Clase, p.lineaControles()+p.lineaRespaldos()+quien, cmp.Or(p.Prioridad, "normal"), p.Base)
}

// proveedorConstructor es quien construye: comandoConstructor lanza siempre claude.
const proveedorConstructor = "claude"

var proveedoresRevisor = []string{"claude", "codex", "grok"}

// revisor es el que pide la tarjeta o, si no pide ninguno, el de la configuración.
func (p propuestaEncargo) revisor() (string, config.AgenteEncargo) {
	return revisorDe(p.Config, p.Revisor)
}

// revisor de un encargo en marcha: el respaldo si la cuenta del revisor cayó y así consta en el diario.
func (e EstadoEncargo) revisor() (string, config.AgenteEncargo) {
	if e.RespaldoEnUso != "" {
		return revisorDe(e.Propuesta.Config, e.RespaldoEnUso)
	}
	return e.Propuesta.revisor()
}

func revisorDe(c config.Encargo, pedido string) (string, config.AgenteEncargo) {
	switch cmp.Or(pedido, c.RevisorPorDefecto, "claude") {
	case "grok":
		return "grok", c.Grok
	case "codex":
		return "codex", c.Codex
	}
	return "claude", c.Revisor
}

// revisionIndependiente rechaza que revise el mismo proveedor que construye, salvo que la
// configuración lo acepte a sabiendas. Vale también para el respaldo. Sin equipo aprobado, el
// mensaje lleva a proponerlo: no hay revisor por defecto global.
func (p propuestaEncargo) revisionIndependiente() error {
	if p.Ruta == rutaArreglo {
		return nil // sin revisor
	}
	if p.Config.RevisorMismoProveedor {
		return nil
	}
	if p.RespaldoRevisor == proveedorConstructor {
		return fmt.Errorf("el respaldo del revisor (%s) es del mismo proveedor que el constructor: esa revisión no sería independiente. Vuelve a proponer el equipo con `%s equipo proponer`", p.RespaldoRevisor, identidad.Comando())
	}
	proveedor, _ := p.revisor()
	if proveedor != proveedorConstructor {
		return nil
	}
	if !p.Equipo && p.Revisor == "" {
		return fmt.Errorf("este proyecto no tiene equipo: corre `%s equipo proponer` y apruébalo con `%s equipo aprobar`.\n"+
			"Sin él revisaría %s, el mismo proveedor que construye: esa revisión no es independiente y el encargo no se entrega.\n"+
			"También puedes pedir \"revisor\":\"codex\" o \"revisor\":\"grok\" en la tarjeta. Si solo tienes %s y aceptas a sabiendas que revise el mismo proveedor, añade {\"encargo\":{\"revisor_mismo_proveedor\":true}} a .orq/config.json: la tarjeta lo dirá",
			identidad.Comando(), identidad.Comando(), proveedorConstructor, proveedorConstructor)
	}
	return fmt.Errorf("el revisor (%s) es del mismo proveedor que el constructor (%s): esa revisión no es independiente y el encargo no se entrega.\n"+
		"Pide \"revisor\":\"codex\" o \"revisor\":\"grok\" en la tarjeta, o vuelve a proponer el equipo con `%s equipo proponer`.\n"+
		"Si solo tienes %s y aceptas a sabiendas que revise el mismo proveedor, añade {\"encargo\":{\"revisor_mismo_proveedor\":true}}: la tarjeta lo dirá",
		proveedor, proveedorConstructor, identidad.Comando(), proveedorConstructor)
}

// conEquipo toma del equipo aprobado del proyecto el revisor, su respaldo y el modelo de cada uno.
// Lo que pide la tarjeta manda; sin equipo no cambia nada y la regla de independencia lo explica.
func (p *propuestaEncargo) conEquipo(root string, cfg config.Config) error {
	eq, ok, err := equipo.Leer(root, cfg)
	if err != nil || !ok {
		return err
	}
	c := eq.Papeles["constructor"]
	if c.Proveedor != proveedorConstructor {
		return fmt.Errorf("el equipo del proyecto pone de constructor a %s, pero el motor solo lanza %s como constructor: vuelve a proponerlo", c.Proveedor, proveedorConstructor)
	}
	if c.Modelo != "" {
		p.Config.Constructor.Modelo = c.Modelo
	}
	if p.Revisor != "" {
		return nil // lo que pide la tarjeta manda
	}
	r := eq.Papeles["revisor"]
	for _, m := range []*equipo.Miembro{&r.Miembro, r.Respaldo} {
		if m != nil && !slices.Contains(proveedoresRevisor, m.Proveedor) {
			return fmt.Errorf("el equipo del proyecto pone de revisor a %s, que el motor no sabe lanzar (sabe %s): vuelve a proponerlo", m.Proveedor, strings.Join(proveedoresRevisor, ", "))
		}
	}
	p.Equipo, p.Config.RevisorPorDefecto = true, r.Proveedor
	ponerModelo(&p.Config, r.Proveedor, r.Modelo)
	if r.Respaldo != nil {
		p.RespaldoRevisor = r.Respaldo.Proveedor
		ponerModelo(&p.Config, r.Respaldo.Proveedor, r.Respaldo.Modelo)
	}
	return nil
}

// ponerModelo fija el modelo del revisor de ese proveedor. Vacío deja el de la configuración.
func ponerModelo(c *config.Encargo, proveedor, modelo string) {
	if modelo == "" {
		return
	}
	switch proveedor {
	case "codex":
		c.Codex.Modelo = modelo
	case "grok":
		c.Grok.Modelo = modelo
	default:
		c.Revisor.Modelo = modelo
	}
}

// Entrada y veredicto son objetos planos. No aceptar claves repetidas,
// ni dos documentos seguidos, aunque el último diga «aprobar».
func objetoEncargo(raw []byte, dest any) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	if !utf8.Valid(raw) || !json.Valid(raw) {
		return errors.New("JSON inválido")
	}
	if t, _ := d.Token(); t != json.Delim('{') {
		return errors.New("se esperaba un objeto JSON")
	}
	vistos := map[string]bool{}
	for d.More() {
		k, _ := d.Token()
		name := k.(string)
		if vistos[name] || name != strings.ToLower(name) {
			return fmt.Errorf("clave repetida o inválida %q", name)
		}
		vistos[name] = true
		var v json.RawMessage
		if err := d.Decode(&v); err != nil {
			return err
		}
	}
	d = json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	return d.Decode(dest)
}

var idEncargo = regexp.MustCompile(`^[0-9a-f]{12}$`)
var modeloEncargo = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._:/-]*$`)

func (p propuestaEncargo) validar() error {
	for _, v := range slices.Concat([]string{p.Titulo, p.ParaQue, p.Instrucciones, p.Fin}, p.Reglas) {
		if strings.TrimSpace(v) == "" || strings.IndexFunc(v, func(r rune) bool {
			return r != '\n' && r != '\t' && (unicode.IsControl(r) || unicode.Is(unicode.Cf, r))
		}) >= 0 {
			return errors.New("completa titulo, para_que, instrucciones, termina_cuando y reglas sin caracteres de control")
		}
	}
	if len(p.Toca) == 0 || p.NoToca == nil {
		return errors.New("indica toca y no_toca como listas de rutas")
	}
	for _, v := range slices.Concat(p.Toca, p.NoToca) {
		if !filepath.IsLocal(v) || filepath.Clean(v) != v || v == "." || strings.TrimSpace(v) != v || strings.IndexFunc(v, unicode.IsControl) >= 0 || strings.ContainsAny(v, "*?[]") || incluida(v, []string{".git", ".orq"}) {
			return fmt.Errorf("ruta de alcance inválida %q", v)
		}
	}
	if len(p.Comando) == 0 || strings.TrimSpace(p.Comando[0]) == "" || slices.ContainsFunc(p.Comando, func(a string) bool { return strings.ContainsRune(a, 0) }) || !slices.Contains([]string{"test", "build", "browser"}, p.Clase) {
		return errors.New("se requiere comando (argv) y clase test, build o browser")
	}
	if p.Revisor != "" && !slices.Contains(proveedoresRevisor, p.Revisor) {
		return errors.New("revisor debe ser claude, codex o grok")
	}
	if p.Config.RevisorPorDefecto != "" && !slices.Contains(proveedoresRevisor, p.Config.RevisorPorDefecto) {
		return errors.New("encargo.revisor_por_defecto debe ser claude, codex o grok")
	}
	if err := p.revisionIndependiente(); err != nil {
		return err
	}
	if !slices.Contains([]string{"", rutaArreglo, rutaMision}, p.Ruta) {
		return errors.New("ruta debe ser arreglo o mision")
	}
	if err := errPrioridad(p.Prioridad); err != nil {
		return err
	}
	if err := p.OrigenTarjeta.validar(); err != nil {
		return err
	}
	if err := p.validarRespaldos(); err != nil {
		return err
	}
	c := p.Config
	if !regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.-]*\.slice$`).MatchString(c.Slice) {
		return errors.New("encargo.slice inválido")
	}
	for _, t := range []int{c.OrquestarS, c.ConstruirS, c.ComprobarS, c.RevisarS, c.EsperaS} {
		if t <= 0 || t > 86400 {
			return errors.New("plazo de encargo fuera de 1..86400 segundos")
		}
	}
	// Solo opciones que no amplían los permisos ni sustituyen el prompt.
	argsClaude := regexp.MustCompile(`^(--effort=(low|medium|high|xhigh|max)|--max-budget-usd=[0-9]+(\.[0-9]+)?)$`)
	argsGrok := regexp.MustCompile(`^(--effort=(low|medium|high)|--max-turns=[1-9][0-9]*)$`)
	argsCodex := regexp.MustCompile(`^--effort=(low|medium|high|xhigh)$`)
	for _, a := range []struct {
		config.AgenteEncargo
		permitidos *regexp.Regexp
	}{{c.Orquestador, argsClaude}, {c.Constructor, argsClaude}, {c.Revisor, argsClaude}, {c.Grok, argsGrok}, {c.Codex, argsCodex}} {
		if a.Modelo != "" && !modeloEncargo.MatchString(a.Modelo) {
			return fmt.Errorf("modelo inválido %q", a.Modelo)
		}
		for _, arg := range a.Args {
			if !a.permitidos.MatchString(arg) {
				return fmt.Errorf("argumento de agente no permitido %q", arg)
			}
		}
	}
	return nil
}

func incluida(ruta string, lista []string) bool {
	return slices.ContainsFunc(lista, func(v string) bool { return ruta == v || strings.HasPrefix(ruta, v+"/") })
}

type Encargos struct {
	runStore
	pausa time.Duration // entre dos intentos de conseguir turno
}

// AbrirEncargosDe encuentra el proyecto por el ID. Quien conversa puede estar en otra carpeta y
// el orquestador trabaja en su copia de lectura.
func AbrirEncargosDe(id string) (Encargos, error) {
	if idEncargo.MatchString(id) {
		if raiz, err := os.ReadFile(rutaRegistro(id)); err == nil {
			// Un agente trabaja en copias dentro de su proyecto: desde ahí no alcanza otro.
			if aqui, err := os.Getwd(); os.Getenv("ORQ_ROL") != "" && (err != nil || !relativeTo(aqui, string(raiz))) {
				return Encargos{}, errors.New("ese encargo no es de este proyecto")
			}
			if err = os.Chdir(string(raiz)); err != nil {
				return Encargos{}, err
			}
		}
	}
	return AbrirEncargos()
}

func rutaRegistro(id string) string { return filepath.Join(state.Dir(), "encargos", id) }

func AbrirEncargos() (Encargos, error) {
	s, err := openRunStore()
	if err != nil {
		return Encargos{}, err
	}
	top, err := gitx.Principal(context.Background(), ".", "rev-parse", "--show-toplevel")
	if err != nil || top != s.root {
		return Encargos{}, errors.New("ejecuta encargo desde el checkout principal")
	}
	return Encargos{s, 15 * time.Second}, nil
}

// Sin límites ningún agente arranca. Mejor decirlo antes de pedir el sí.
func limitesListos() error {
	if _, err := limits.Load(limits.DefaultPath()); err != nil {
		return fmt.Errorf("los límites de la máquina no están listos, crea %s con min_free_gb, state_max_age_hours y scratch (%w)", limits.DefaultPath(), err)
	}
	return nil
}

func (s Encargos) dir(id string) string { return filepath.Join(s.root, ".orq", "encargos", id) }

func (s Encargos) Proponer(archivo string) (EstadoEncargo, error) {
	raw, err := os.ReadFile(archivo)
	if err != nil {
		return EstadoEncargo{}, err
	}
	var t TarjetaEncargo
	if err = objetoEncargo(raw, &t); err != nil {
		return EstadoEncargo{}, err
	}
	soltar, err := s.candadoPlan()
	if err != nil {
		return EstadoEncargo{}, err
	}
	defer soltar()
	if vieja, err := s.repetida(t.Titulo); err == nil && vieja != "" { // se entregó y se vuelve a pedir
		return s.renovar(vieja, archivo)
	}
	p, err := s.preparar(t, nil)
	if err != nil {
		return EstadoEncargo{}, err
	}
	return s.guardar(diario.NuevaOp(), p)
}

// preparar comprueba una tarjeta contra el commit actual sin guardar nada. Las sustituidas no
// cuentan como repetidas.
func (s Encargos) preparar(t TarjetaEncargo, sustituidas []string) (propuestaEncargo, error) {
	e := propuestaEncargo{TarjetaEncargo: t}
	p := &e
	if err := limitesListos(); err != nil {
		return e, err
	}
	cfg, err := config.Cargar(s.root)
	if err != nil {
		return e, err
	}
	p.Config = cfg.Encargo
	if err = p.conEquipo(s.root, cfg); err != nil {
		return e, err
	}
	if p.Controles, err = LeerControles(s.root); err != nil {
		return e, err
	}
	if p.Proyecto, err = s.identidad(); err != nil {
		return e, err
	}
	if err = p.validar(); err != nil {
		return e, err
	}
	p.Base, err = gitx.Principal(context.Background(), s.root, "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil {
		return e, err
	}
	return e, s.comprobarOrigen(p, sustituidas)
}

func (s Encargos) guardar(id string, p propuestaEncargo) (EstadoEncargo, error) {
	var e EstadoEncargo
	err := (Proyecto{Root: s.root}).Excluir()
	if err != nil {
		return e, err
	}
	dir := s.dir(id)
	if err = os.MkdirAll(filepath.Dir(dir), 0700); err != nil {
		return e, err
	}
	if real, err := filepath.EvalSymlinks(filepath.Dir(dir)); err != nil || real != filepath.Dir(dir) {
		return e, errors.New("directorio de encargos inseguro")
	}
	if err = os.Mkdir(dir, 0700); err != nil {
		return e, err
	}
	raw, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return e, err
	}
	if err = orqdir.WriteAtomic(filepath.Join(dir, "propuesta.json"), raw); err != nil {
		return e, err
	}
	if err = diario.Anotar(diario.Ruta(dir), diario.Evento{Tipo: "encargo", Op: huellaEncargo(id, raw), Paso: "proponer"}); err != nil {
		return e, err
	}
	if err = os.MkdirAll(filepath.Dir(rutaRegistro(id)), 0700); err != nil {
		return e, err
	}
	if err = orqdir.WriteAtomic(rutaRegistro(id), []byte(s.root)); err != nil {
		return e, err
	}
	return s.leer(id)
}

func huellaEncargo(id string, raw []byte) string {
	return fmt.Sprintf("%x", sha256.Sum256(append([]byte(id+"\n"), raw...)))
}
