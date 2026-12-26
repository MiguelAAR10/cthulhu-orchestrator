// Package equipo elige quién hace cada papel en un proyecto: cruza las cuentas de la máquina con el
// perfil del cliente y la tabla de capacidades de la configuración. Detectar → proponer → aprobar:
// nada se usa hasta que el Owner aprueba, y no hay revisor por defecto global.
package equipo

import (
	"cmp"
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

// Sondas convierte la tabla de la configuración en lo que detecta cuentas.
func Sondas(t config.Equipo) []cuentas.Sonda {
	var out []cuentas.Sonda
	for _, n := range t.Nombres() {
		p := t.Proveedores[n]
		out = append(out, cuentas.Sonda{Nombre: n, CLI: p.CLI, Rutas: p.Rutas, Sesion: p.Sesion, SesionAbierta: p.SesionAbierta,
			SesionCerrada: p.SesionCerrada, Plan: p.Plan, Modelos: p.Modelos, ModeloLinea: p.ModeloLinea})
	}
	return out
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
	Aprobado *time.Time          `json:"aprobado,omitempty"`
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
	for _, c := range cs {
		if c.Disponible() && c.Sesion != cuentas.SesionAbierta {
			pr.Avisos = append(pr.Avisos, fmt.Sprintf("%s: no se pudo saber si tiene sesión (%s); se cuenta como disponible", c.Proveedor, cmp.Or(c.Motivo, cuentas.Desconocido)))
		}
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

func escribir(ruta string, v any) error {
	if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := ruta + ".tmp"
	if err = os.WriteFile(tmp, append(raw, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, ruta)
}

// GuardarPropuesta deja la propuesta esperando el sí.
func GuardarPropuesta(root string, pr Propuesta) error { return escribir(RutaPropuesta(root), pr) }

// Aprobar convierte la propuesta pendiente en el equipo del proyecto. Si el perfil cambió desde
// que se propuso, no: la propuesta ya no responde a lo que el cliente pide.
func Aprobar(root string, ahora time.Time) (Propuesta, error) {
	var pr Propuesta
	raw, err := os.ReadFile(RutaPropuesta(root))
	if errors.Is(err, os.ErrNotExist) {
		return pr, errors.New("no hay propuesta de equipo: corre `cthulhu equipo proponer` primero")
	}
	if err != nil {
		return pr, err
	}
	if err = json.Unmarshal(raw, &pr); err != nil {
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
	if len(pr.Papeles) == 0 {
		return pr, errors.New("la propuesta no tiene a nadie: revisa `cthulhu cuentas`")
	}
	t := ahora.UTC().Truncate(time.Second)
	pr.Aprobado = &t
	if err = escribir(RutaEquipo(root), pr); err != nil {
		return pr, err
	}
	return pr, os.Remove(RutaPropuesta(root))
}

// Leer devuelve el equipo aprobado del proyecto; ok es false si no tiene.
func Leer(root string) (pr Propuesta, ok bool, err error) {
	raw, err := os.ReadFile(RutaEquipo(root))
	if errors.Is(err, os.ErrNotExist) {
		return pr, false, nil
	}
	if err != nil {
		return pr, false, err
	}
	if err = json.Unmarshal(raw, &pr); err != nil {
		return pr, false, fmt.Errorf("%s: %w", RutaEquipo(root), err)
	}
	if pr.Aprobado == nil {
		return pr, false, fmt.Errorf("%s no está aprobado", RutaEquipo(root))
	}
	return pr, true, nil
}
