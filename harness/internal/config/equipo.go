package config

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"orq/internal/cuentas"
)

// Equipo es la tabla con la que `cthulhu equipo proponer` elige quién hace cada papel en un proyecto.
// Solo dice qué proveedores consultar y qué sabe hacer cada uno: cómo se detecta una cuenta
// (ejecutable, argumentos, rutas y cómo se lee su salida) es un catálogo cerrado del paquete cuentas
// y ninguna capa de configuración lo puede cambiar. No hay revisor por defecto: cada proyecto aprueba
// el suyo. Los nombres de modelo viven solo aquí (TestNingunModeloFueraDeConfig).
type Equipo struct {
	Proveedores map[string]ProveedorEquipo `json:"proveedores"`
}

// ProveedorEquipo es lo que un proveedor sabe hacer. Papeles: constructor, revisor, investigador,
// escriba; un papel ausente es que no lo hace.
type ProveedorEquipo struct {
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
		"claude": {Papeles: map[string]Capacidad{
			// El motor solo lanza a claude como constructor.
			"constructor":  {Modelo: "opus", Calidad: 5, Velocidad: 3, Coste: 4, Nota: "construye; el único que el motor lanza como constructor"},
			"revisor":      {Modelo: "opus", Calidad: 5, Velocidad: 3, Coste: 4, Nota: "revisa en una sesión nueva de solo lectura"},
			"investigador": {Modelo: "sonnet", Calidad: 4, Velocidad: 4, Coste: 2, Nota: "explora y resume"},
			"escriba":      {Modelo: "haiku", Calidad: 2, Velocidad: 5, Coste: 1, Nota: "el más barato, para resúmenes y relevos"},
		}},
		"codex": {Papeles: map[string]Capacidad{
			"revisor":      {Calidad: 5, Velocidad: 3, Coste: 3, Nota: "revisor de otro proveedor, en solo lectura"},
			"investigador": {Calidad: 4, Velocidad: 3, Coste: 3, Nota: "investiga en solo lectura"},
		}},
		"grok": {Papeles: map[string]Capacidad{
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

func (e Equipo) validar(cat Modelos) error {
	for _, n := range e.Nombres() {
		p, donde := e.Proveedores[n], "equipo.proveedores."+n
		if !cuentas.Conocido(n) {
			return fmt.Errorf("%s: proveedor desconocido; Cthulhu sabe detectar %s", donde, strings.Join(cuentas.Proveedores(), ", "))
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
			if _, ok := cat.Suscripciones[n].Modelos[c.Modelo]; c.Modelo != "" && !ok {
				return fmt.Errorf("%s.modelo %q no está en el catálogo modelos.suscripciones.%s", dp, c.Modelo, n)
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

// ModelosConocidos son, por proveedor, los modelos de su suscripción en el catálogo: lo único que
// se enseña de lo que lista una CLI.
func (c Config) ModelosConocidos() map[string][]string {
	out := map[string][]string{}
	for n, s := range c.Modelos.Suscripciones {
		for m := range s.Modelos {
			out[n] = append(out[n], m)
		}
		sort.Strings(out[n])
	}
	return out
}
