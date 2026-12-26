// Package equipo elige quién hace cada papel en un proyecto: cruza las cuentas de la máquina con el
// perfil del cliente y la tabla de capacidades de la configuración. Detectar → proponer → aprobar:
// nada se usa hasta que el Owner aprueba, y no hay revisor por defecto global.
package equipo

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"orq/internal/config"
	"orq/internal/cuentas"
	"orq/internal/state"
)

// Criterios con los que un perfil ordena sus prioridades.
var Criterios = []string{"calidad", "velocidad", "coste"}

// Perfil es lo que el cliente quiere de su equipo, en .orq/perfil.json.
type Perfil struct {
	Prioridad      []string `json:"prioridad"`                 // calidad, velocidad y coste en orden
	Vetados        []string `json:"vetados,omitempty"`         // proveedores que no quiere
	PresupuestoUSD float64  `json:"presupuesto_usd,omitempty"` // tope por misión; 0 sin tope
	Etapa          string   `json:"etapa,omitempty"`           // idea, mvp, crecimiento o escala
}

// EjemploPerfil es el perfil que se enseña cuando falta: el de un cliente que prima la calidad.
const EjemploPerfil = `{"prioridad":["calidad","velocidad","coste"],"vetados":[],"presupuesto_usd":5,"etapa":"mvp"}`

// ErrSinPerfil: el proyecto aún no dice qué quiere.
var ErrSinPerfil = errors.New("este proyecto no tiene perfil")

func rutaOrq(root, nombre string) string { return filepath.Join(root, ".orq", nombre) }

// RutaPerfil, RutaPropuesta y RutaEquipo viven en el proyecto, fuera de Git (.orq).
func RutaPerfil(root string) string    { return rutaOrq(root, "perfil.json") }
func RutaPropuesta(root string) string { return rutaOrq(root, "equipo.propuesta.json") }
func RutaEquipo(root string) string    { return rutaOrq(root, "equipo.json") }

// LeerPerfil lee y valida el perfil del proyecto.
func LeerPerfil(root string) (Perfil, error) {
	var p Perfil
	raw, err := os.ReadFile(RutaPerfil(root))
	if errors.Is(err, os.ErrNotExist) {
		return p, fmt.Errorf("%w: escribe %s, por ejemplo:\n  %s", ErrSinPerfil, RutaPerfil(root), EjemploPerfil)
	}
	if err != nil {
		return p, err
	}
	if err = estricto(raw, &p); err != nil {
		return p, fmt.Errorf("%s: %w", RutaPerfil(root), err)
	}
	return p, p.validar()
}

func estricto(raw []byte, dest any) error {
	d := json.NewDecoder(strings.NewReader(string(raw)))
	d.DisallowUnknownFields()
	if err := d.Decode(dest); err != nil {
		return err
	}
	if d.More() {
		return errors.New("sobra contenido después del objeto")
	}
	return nil
}

func (p Perfil) validar() error {
	if len(p.Prioridad) == 0 {
		return errors.New("perfil: prioridad vacía; ordena " + strings.Join(Criterios, ", "))
	}
	for i, c := range p.Prioridad {
		if !slices.Contains(Criterios, c) || slices.Contains(p.Prioridad[:i], c) {
			return fmt.Errorf("perfil: prioridad %q; usa %s, cada uno una vez", c, strings.Join(Criterios, ", "))
		}
	}
	if p.PresupuestoUSD < 0 {
		return errors.New("perfil: presupuesto_usd no puede ser negativo")
	}
	if p.Etapa != "" && !slices.Contains(config.EtapasProducto, p.Etapa) {
		return fmt.Errorf("perfil: etapa %q; usa %s", p.Etapa, strings.Join(config.EtapasProducto, ", "))
	}
	return nil
}

// Orden es la prioridad entera: lo que el perfil no nombra va detrás, en el orden de Criterios.
func (p Perfil) Orden() []string {
	out := slices.Clone(p.Prioridad)
	for _, c := range Criterios {
		if !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	return out
}

// Detectar consulta las cuentas de los proveedores de la tabla con el catálogo cerrado de sondas.
func Detectar(ctx context.Context, cfg config.Config) []cuentas.Cuenta {
	return cuentas.Detectar(ctx, cfg.Equipo.Nombres(), cfg.ModelosConocidos())
}

// Miembro es quien hace un papel.
type Miembro struct {
	Proveedor string `json:"proveedor"`
	Modelo    string `json:"modelo,omitempty"` // vacío: el predeterminado de su CLI
}

func (m Miembro) String() string {
	if m.Modelo == "" {
		return m.Proveedor + " (modelo de su CLI)"
	}
	return m.Proveedor + " " + m.Modelo
}

// Eleccion es el miembro de un papel, por qué, y quién lo sustituye si su cuenta cae.
type Eleccion struct {
	Miembro
	Porque      []string `json:"porque"`
	Respaldo    *Miembro `json:"respaldo,omitempty"`
	SinRespaldo string   `json:"sin_respaldo,omitempty"` // por qué no hay respaldo
}

// Propuesta es el equipo que se enseña al Owner. Aprobada, se guarda tal cual en .orq/equipo.json.
type Propuesta struct {
	Perfil   Perfil              `json:"perfil"`
	Papeles  map[string]Eleccion `json:"papeles"`
	Vacantes map[string]string   `json:"vacantes,omitempty"` // papel → por qué nadie puede hacerlo
	Avisos   []string            `json:"avisos,omitempty"`
	Cuentas  []cuentas.Cuenta    `json:"cuentas"`
	Hecha    time.Time           `json:"hecha"`
	// Aprobado sale del registro de aprobación (fuera del proyecto), nunca del archivo.
	Aprobado *time.Time `json:"-"`
	Huella   string     `json:"-"`
}

type candidato struct {
	Miembro
	cap config.Capacidad
}

// Proponer elige cada papel con estos criterios, en orden: disponible → permitido por el perfil →
// independiente (el revisor, de otro proveedor que el constructor) → encaja con la etapa y el papel →
// según la prioridad del perfil (calidad, velocidad, coste) → respaldo de otro proveedor.
func Proponer(cs []cuentas.Cuenta, t config.Equipo, p Perfil) Propuesta {
	pr := Propuesta{Perfil: p, Papeles: map[string]Eleccion{}, Vacantes: map[string]string{}, Cuentas: cs, Hecha: time.Now().UTC().Truncate(time.Second)}
	cuenta := map[string]cuentas.Cuenta{}
	for _, c := range cs {
		cuenta[c.Proveedor] = c
	}
	orden := p.Orden()
	for _, papel := range config.Papeles {
		var cands []candidato
		var fuera []string
		for _, n := range t.Nombres() {
			cap, ok := t.Proveedores[n].Papeles[papel]
			if !ok {
				continue
			}
			c, hay := cuenta[n]
			switch {
			case !hay:
				fuera = append(fuera, n+": sin detectar")
			case !c.Disponible():
				fuera = append(fuera, n+": "+c.PorQueNo())
			case slices.Contains(p.Vetados, n):
				fuera = append(fuera, n+": vetado por el perfil")
			case p.Etapa != "" && len(cap.Etapas) > 0 && !slices.Contains(cap.Etapas, p.Etapa):
				fuera = append(fuera, fmt.Sprintf("%s: no encaja con la etapa %s (vale en %s)", n, p.Etapa, strings.Join(cap.Etapas, ", ")))
			default:
				cands = append(cands, candidato{Miembro{n, cap.Modelo}, cap})
			}
		}
		sort.SliceStable(cands, func(i, j int) bool { return mejor(cands[i].cap, cands[j].cap, orden) })
		constructor, hayConstructor := pr.Papeles["constructor"]
		independiente := func(c candidato) bool {
			return papel != "revisor" || !hayConstructor || c.Proveedor != constructor.Proveedor
		}
		var elegido *candidato
		for i := range cands {
			if independiente(cands[i]) {
				elegido = &cands[i]
				break
			}
		}
		e := Eleccion{}
		if elegido == nil && len(cands) > 0 {
			// Solo queda el mismo proveedor: se propone, pero la tarjeta lo dice y el motor exige la excepción.
			elegido = &cands[0]
			pr.Avisos = append(pr.Avisos, fmt.Sprintf("solo hay un proveedor para revisar (%s): la revisión no es independiente; para usarla hace falta {\"encargo\":{\"revisor_mismo_proveedor\":true}}", elegido.Proveedor))
			e.Porque = append(e.Porque, "⚠️ mismo proveedor que el constructor: no hay otro disponible")
		}
		if elegido == nil {
			pr.Vacantes[papel] = "nadie disponible" + listaFuera(fuera)
			continue
		}
		e.Miembro = elegido.Miembro
		e.Porque = append([]string{"disponible y permitido por el perfil"}, e.Porque...)
		if papel == "revisor" && hayConstructor && elegido.Proveedor != constructor.Proveedor {
			e.Porque = append(e.Porque, "independiente: otro proveedor que el constructor ("+constructor.Proveedor+")")
		}
		if p.Etapa != "" {
			e.Porque = append(e.Porque, "encaja con la etapa "+p.Etapa)
		}
		e.Porque = append(e.Porque, fmt.Sprintf("%s (prioridad %s)", notas(elegido.cap), strings.Join(orden, " > ")))
		if elegido.cap.Nota != "" {
			e.Porque = append(e.Porque, elegido.cap.Nota)
		}
		e.Porque = append(e.Porque, "cuota "+cuenta[elegido.Proveedor].Cuota)
		if len(fuera) > 0 {
			e.Porque = append(e.Porque, "descartados"+listaFuera(fuera))
		}
		for _, c := range cands {
			if c.Proveedor != elegido.Proveedor && independiente(c) {
				r := c.Miembro
				e.Respaldo = &r
				break
			}
		}
		if e.Respaldo == nil {
			e.SinRespaldo = "no hay otro proveedor disponible para este papel" + listaFuera(fuera)
		}
		pr.Papeles[papel] = e
	}
	return pr
}

func listaFuera(fuera []string) string {
	if len(fuera) == 0 {
		return ""
	}
	return " (" + strings.Join(fuera, "; ") + ")"
}

func notas(c config.Capacidad) string {
	return fmt.Sprintf("calidad %d · velocidad %d · coste %d", c.Calidad, c.Velocidad, c.Coste)
}

// mejor ordena por la prioridad del perfil: más calidad, más velocidad, menos coste.
func mejor(a, b config.Capacidad, orden []string) bool {
	for _, c := range orden {
		var x, y int
		switch c {
		case "calidad":
			x, y = a.Calidad, b.Calidad
		case "velocidad":
			x, y = a.Velocidad, b.Velocidad
		case "coste":
			x, y = -a.Coste, -b.Coste
		}
		if x != y {
			return x > y
		}
	}
	return false
}

var iconos = map[string]string{"constructor": "🔨", "revisor": "🔍", "investigador": "🧭", "escriba": "✍️"}

// Tarjeta es lo que ve el Owner antes de aprobar.
func (pr Propuesta) Tarjeta() string {
	var b strings.Builder
	p := pr.Perfil
	fmt.Fprintf(&b, "👥 Equipo propuesto · prioridad %s", strings.Join(p.Orden(), " > "))
	if p.Etapa != "" {
		fmt.Fprintf(&b, " · etapa %s", p.Etapa)
	}
	if p.PresupuestoUSD > 0 {
		fmt.Fprintf(&b, " · tope %.2f USD por misión", p.PresupuestoUSD)
	}
	if len(p.Vetados) > 0 {
		fmt.Fprintf(&b, " · vetados: %s", strings.Join(p.Vetados, ", "))
	}
	b.WriteString("\n")
	for _, papel := range config.Papeles {
		e, ok := pr.Papeles[papel]
		if !ok {
			fmt.Fprintf(&b, "%s %s: vacante · %s\n", iconos[papel], papel, pr.Vacantes[papel])
			continue
		}
		fmt.Fprintf(&b, "%s %s: %s\n", iconos[papel], papel, e.Miembro)
		for _, x := range e.Porque {
			fmt.Fprintf(&b, "    · %s\n", x)
		}
		if e.Respaldo != nil {
			fmt.Fprintf(&b, "    ↪ respaldo: %s\n", *e.Respaldo)
		} else {
			fmt.Fprintf(&b, "    ↪ sin respaldo: %s\n", e.SinRespaldo)
		}
	}
	for _, a := range pr.Avisos {
		fmt.Fprintf(&b, "⚠️ %s\n", a)
	}
	return b.String()
}

// Huella es la SHA-256 del contenido exacto: lo que el Owner ve es lo que aprueba.
func Huella(raw []byte) string { return fmt.Sprintf("%x", sha256.Sum256(raw)) }

// GuardarPropuesta deja la propuesta esperando el sí y devuelve su huella.
func GuardarPropuesta(root string, pr Propuesta) (string, error) {
	raw, err := json.MarshalIndent(pr, "", "  ")
	if err != nil {
		return "", err
	}
	raw = append(raw, '\n')
	if err = os.MkdirAll(filepath.Dir(RutaPropuesta(root)), 0o755); err != nil {
		return "", err
	}
	return Huella(raw), cuentas.EscribirPrivado(RutaPropuesta(root), raw)
}

// registro es la aprobación, en el estado de la máquina: el proyecto no la puede escribir sin salir de la caja.
type registro struct {
	Raiz     string    `json:"raiz"`
	Huella   string    `json:"huella"`
	Aprobado time.Time `json:"aprobado"`
}

func rutaRegistro(root string) string {
	return filepath.Join(state.Dir(), "equipos", Huella([]byte(filepath.Clean(root)))[:24]+".json")
}

// Aprobar convierte la propuesta pendiente en el equipo del proyecto, solo si su huella es la que el
// Owner vio y si pasa el validador. Guarda el archivo tal cual y el registro fuera del proyecto.
func Aprobar(root, huella string, cfg config.Config, ahora time.Time) (Propuesta, error) {
	var pr Propuesta
	raw, err := cuentas.LeerPrivado(RutaPropuesta(root))
	if errors.Is(err, os.ErrNotExist) {
		return pr, errors.New("no hay propuesta de equipo: corre `cthulhu equipo proponer` primero")
	}
	if err != nil {
		return pr, err
	}
	if h := Huella(raw); h != huella {
		return pr, fmt.Errorf("la propuesta cambió: su huella es %s, no la que diste. Vuelve a mirarla con `cthulhu equipo proponer`", h[:12])
	}
	if pr, err = interpretar(raw, cfg); err != nil {
		return pr, err
	}
	perfil, err := LeerPerfil(root)
	if err != nil {
		return pr, err
	}
	a, _ := json.Marshal(perfil)
	b, _ := json.Marshal(pr.Perfil)
	if string(a) != string(b) {
		return pr, errors.New("el perfil cambió desde la propuesta: vuelve a correr `cthulhu equipo proponer`")
	}
	if err = os.MkdirAll(filepath.Dir(rutaRegistro(root)), 0o700); err != nil {
		return pr, err
	}
	t := ahora.UTC().Truncate(time.Second)
	reg, _ := json.Marshal(registro{Raiz: filepath.Clean(root), Huella: huella, Aprobado: t})
	if err = cuentas.EscribirPrivado(rutaRegistro(root), reg); err != nil {
		return pr, err
	}
	if err = cuentas.EscribirPrivado(RutaEquipo(root), raw); err != nil {
		return pr, err
	}
	pr.Aprobado, pr.Huella = &t, huella
	return pr, os.Remove(RutaPropuesta(root))
}

// Leer devuelve el equipo aprobado del proyecto; ok es false si no tiene. Un equipo cuyo contenido
// no coincide con la huella registrada al aprobarlo, o que no pasa el validador, es un error.
func Leer(root string, cfg config.Config) (pr Propuesta, ok bool, err error) {
	raw, err := cuentas.LeerPrivado(RutaEquipo(root))
	if errors.Is(err, os.ErrNotExist) {
		return pr, false, nil
	}
	if err != nil {
		return pr, false, err
	}
	var reg registro
	rr, err := cuentas.LeerPrivado(rutaRegistro(root))
	if err != nil || json.Unmarshal(rr, &reg) != nil || reg.Raiz != filepath.Clean(root) {
		return pr, false, errors.New("el equipo del proyecto no tiene aprobación registrada en esta máquina: vuelve a proponerlo y apruébalo")
	}
	if Huella(raw) != reg.Huella {
		return pr, false, errors.New("el equipo del proyecto cambió después de aprobarse: vuelve a proponerlo y apruébalo")
	}
	if pr, err = interpretar(raw, cfg); err != nil {
		return pr, false, err
	}
	t := reg.Aprobado
	pr.Aprobado, pr.Huella = &t, reg.Huella
	return pr, true, nil
}

func interpretar(raw []byte, cfg config.Config) (Propuesta, error) {
	var pr Propuesta
	if err := estricto(raw, &pr); err != nil {
		return pr, fmt.Errorf("equipo ilegible: %w", err)
	}
	return pr, Validar(pr, cfg)
}

// Validar es el único validador del equipo, el mismo al aprobar y al leer: proveedores y modelos
// de la tabla, constructor y revisor presentes, respaldos de otro proveedor, y el revisor (y su
// respaldo) de otro proveedor que el constructor salvo la excepción explícita de la configuración.
func Validar(pr Propuesta, cfg config.Config) error {
	if err := pr.Perfil.validar(); err != nil {
		return err
	}
	for _, papel := range []string{"constructor", "revisor"} {
		if _, ok := pr.Papeles[papel]; !ok {
			return fmt.Errorf("equipo sin %s: %s", papel, cmp.Or(pr.Vacantes[papel], "falta"))
		}
	}
	miembro := func(papel string, m Miembro) error {
		c, ok := cfg.Equipo.Proveedores[m.Proveedor].Papeles[papel]
		if !ok {
			return fmt.Errorf("equipo: %s no puede ser %s según la tabla equipo.proveedores", m.Proveedor, papel)
		}
		if m.Modelo != c.Modelo {
			return fmt.Errorf("equipo: %s de %s con modelo %q; la tabla dice %q", papel, m.Proveedor, m.Modelo, c.Modelo)
		}
		return nil
	}
	constructor := pr.Papeles["constructor"].Proveedor
	for papel, e := range pr.Papeles {
		if !slices.Contains(config.Papeles, papel) {
			return fmt.Errorf("equipo: papel desconocido %q", papel)
		}
		if err := miembro(papel, e.Miembro); err != nil {
			return err
		}
		if e.Respaldo == nil {
			continue
		}
		if err := miembro(papel, *e.Respaldo); err != nil {
			return fmt.Errorf("respaldo: %w", err)
		}
		if e.Respaldo.Proveedor == e.Proveedor {
			return fmt.Errorf("equipo: el respaldo de %s es del mismo proveedor (%s)", papel, e.Proveedor)
		}
		if papel == "revisor" && e.Respaldo.Proveedor == constructor && !cfg.Encargo.RevisorMismoProveedor {
			return fmt.Errorf("equipo: el respaldo del revisor (%s) es del mismo proveedor que el constructor", constructor)
		}
	}
	if pr.Papeles["revisor"].Proveedor == constructor && !cfg.Encargo.RevisorMismoProveedor {
		return fmt.Errorf("equipo: el revisor (%s) es del mismo proveedor que el constructor; solo vale con {\"encargo\":{\"revisor_mismo_proveedor\":true}}", constructor)
	}
	return nil
}
