package config

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// Equipo es la tabla con la que `cthulhu cuentas` detecta cada proveedor y `cthulhu equipo proponer`
// elige quién hace cada papel en un proyecto. No hay revisor por defecto: cada proyecto aprueba el suyo.
// Los nombres de modelo viven solo aquí (TestNingunModeloFueraDeConfig).
type Equipo struct {
	Proveedores map[string]ProveedorEquipo `json:"proveedores"`
}

// ProveedorEquipo dice cómo se detecta una cuenta y qué sabe hacer.
type ProveedorEquipo struct {
	CLI   string   `json:"cli"`             // el comando, buscado en el PATH
	Rutas []string `json:"rutas,omitempty"` // dónde más buscarlo; ~/ es la carpeta personal
	// Sesion son los argumentos de una consulta de estado que no cambia nada (nunca login ni logout).
	// De su salida solo se leen los patrones: nunca se guarda ni se muestra.
	Sesion        []string `json:"sesion,omitempty"`
	SesionAbierta string   `json:"sesion_abierta,omitempty"` // patrón: hay sesión
	SesionCerrada string   `json:"sesion_cerrada,omitempty"` // patrón: no la hay; se mira antes que el otro
	Plan          string   `json:"plan,omitempty"`           // patrón con un grupo: el nombre del plan
	// Modelos son los argumentos que listan los modelos, y ModeloLinea el patrón con un grupo por línea.
	Modelos     []string `json:"modelos,omitempty"`
	ModeloLinea string   `json:"modelo_linea,omitempty"`
	// Papeles: constructor, revisor, investigador, escriba. Un papel ausente es que no lo hace.
	Papeles map[string]Capacidad `json:"papeles"`
}

// Capacidad es lo que un proveedor aporta en un papel. Las tres notas van de 1 a 5; en coste, 1 es lo
// más barato. Son el criterio del Owner, se cambian en la configuración.
type Capacidad struct {
	Modelo    string   `json:"modelo,omitempty"` // vacío: el predeterminado de su CLI
	Calidad   int      `json:"calidad"`
	Velocidad int      `json:"velocidad"`
	Coste     int      `json:"coste"`
	Etapas    []string `json:"etapas,omitempty"` // vacío: vale en cualquier etapa del producto
	Nota      string   `json:"nota,omitempty"`
}

// Papeles que se eligen por proyecto.
var Papeles = []string{"constructor", "revisor", "investigador", "escriba"}

// EtapasProducto son las etapas que puede declarar un perfil de proyecto.
var EtapasProducto = []string{"idea", "mvp", "crecimiento", "escala"}

func equipoDefecto() Equipo {
	return Equipo{Proveedores: map[string]ProveedorEquipo{
		"claude": {CLI: "claude", Rutas: []string{"~/.local/bin/claude"},
			Sesion: []string{"auth", "status", "--json"}, SesionAbierta: `"loggedIn":\s*true`, SesionCerrada: `"loggedIn":\s*false`,
			Plan: `"subscriptionType":\s*"([a-z0-9_]+)"`,
			Papeles: map[string]Capacidad{
				// El motor solo lanza a claude como constructor.
				"constructor":  {Modelo: "opus", Calidad: 5, Velocidad: 3, Coste: 4, Nota: "construye; el único que el motor lanza como constructor"},
				"revisor":      {Modelo: "opus", Calidad: 5, Velocidad: 3, Coste: 4, Nota: "revisa en una sesión nueva de solo lectura"},
				"investigador": {Modelo: "sonnet", Calidad: 4, Velocidad: 4, Coste: 2, Nota: "explora y resume"},
				"escriba":      {Modelo: "haiku", Calidad: 2, Velocidad: 5, Coste: 1, Nota: "el más barato, para resúmenes y relevos"},
			}},
		"codex": {CLI: "codex", Rutas: []string{"~/.local/bin/codex"},
			Sesion: []string{"login", "status"}, SesionAbierta: `(?im)^logged in`, SesionCerrada: `(?i)not logged in`,
			Papeles: map[string]Capacidad{
				"revisor":      {Calidad: 5, Velocidad: 3, Coste: 3, Nota: "revisor de otro proveedor, en solo lectura"},
				"investigador": {Calidad: 4, Velocidad: 3, Coste: 3, Nota: "investiga en solo lectura"},
			}},
		"grok": {CLI: "grok", Rutas: []string{"~/.grok/bin/grok"},
			Sesion: []string{"models"}, SesionAbierta: `(?m)^Available models:`, SesionCerrada: `(?i)not authenticated`,
			Modelos: []string{"models"}, ModeloLinea: `(?m)^\s*[*-]\s+([A-Za-z0-9][A-Za-z0-9._:-]*)`,
			Papeles: map[string]Capacidad{
				"revisor":      {Calidad: 4, Velocidad: 4, Coste: 2, Nota: "revisor de otro proveedor, en solo lectura; nunca acepta entrenar con los datos"},
				"investigador": {Calidad: 4, Velocidad: 4, Coste: 2, Nota: "investiga en solo lectura"},
			}},
	}}
}

// Nombres son los proveedores en orden alfabético.
func (e Equipo) Nombres() []string {
	ns := make([]string, 0, len(e.Proveedores))
	for n := range e.Proveedores {
		ns = append(ns, n)
	}
	sort.Strings(ns)
	return ns
}

func (e Equipo) validar() error {
	for _, n := range e.Nombres() {
		p, donde := e.Proveedores[n], "equipo.proveedores."+n
		if !nombreCat.MatchString(n) {
			return fmt.Errorf("%s: nombre inválido; usa minúsculas, cifras, puntos y guiones", donde)
		}
		if strings.TrimSpace(p.CLI) == "" || strings.ContainsAny(p.CLI, "/ ") {
			return fmt.Errorf("%s.cli: el nombre del comando, sin ruta ni espacios", donde)
		}
		for _, args := range [][]string{p.Sesion, p.Modelos} {
			if err := soloConsulta(args); err != nil {
				return fmt.Errorf("%s: %w", donde, err)
			}
		}
		for campo, patron := range map[string]string{"sesion_abierta": p.SesionAbierta, "sesion_cerrada": p.SesionCerrada, "plan": p.Plan, "modelo_linea": p.ModeloLinea} {
			if _, err := regexp.Compile(patron); err != nil {
				return fmt.Errorf("%s.%s: %w", donde, campo, err)
			}
		}
		for papel, c := range p.Papeles {
			dp := donde + ".papeles." + papel
			if !slices.Contains(Papeles, papel) {
				return fmt.Errorf("%s: papel desconocido; los papeles son %s", dp, strings.Join(Papeles, ", "))
			}
			for _, nota := range []int{c.Calidad, c.Velocidad, c.Coste} {
				if nota < 1 || nota > 5 {
					return fmt.Errorf("%s: calidad, velocidad y coste van de 1 a 5", dp)
				}
			}
			if c.Modelo != "" && !nombreCat.MatchString(c.Modelo) {
				return fmt.Errorf("%s.modelo inválido %q", dp, c.Modelo)
			}
			for _, et := range c.Etapas {
				if !slices.Contains(EtapasProducto, et) {
					return fmt.Errorf("%s.etapas: %q; las etapas son %s", dp, et, strings.Join(EtapasProducto, ", "))
				}
			}
		}
	}
	return nil
}

// soloConsulta rechaza lo que abre o cierra una sesión: logout siempre, login salvo «login status».
func soloConsulta(args []string) error {
	for i, a := range args {
		if a == "logout" || a == "login" && (i+1 >= len(args) || args[i+1] != "status") {
			return fmt.Errorf("%q no es una consulta de estado; solo se aceptan consultas que no cambian la sesión", strings.Join(args, " "))
		}
	}
	return nil
}
