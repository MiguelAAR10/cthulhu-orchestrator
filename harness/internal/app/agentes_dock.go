package app

import (
	"cmp"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"orq/internal/config"
	"orq/internal/equipo"
	"orq/internal/terminal/herdr"
)

// El dock enseña siempre los mismos papeles, aunque descansen. El modelo sale de la configuración
// del proyecto; lo que hacen, de los diarios de las misiones abiertas y, si no, de su sesión en herdr.

// Mascotas que Studio sabe dibujar. Cualquier otra cosa es «desconocido».
var mascotas = []string{"claude", "codex", "grok", "deepseek", "kimi", "minimax"}

type MisionDock struct {
	ID       string `json:"id"`
	Titulo   string `json:"titulo"`
	Proyecto string `json:"proyecto"`
}

// AgenteDock es un papel del dock. Lo que no se sabe es «desconocido», nunca vacío.
type AgenteDock struct {
	Clave     string      `json:"clave"` // atena | orquestador | constructor | revisor | investigador
	Rol       string      `json:"rol"`
	Proveedor string      `json:"proveedor"`
	Modelo    string      `json:"modelo"`
	Mascota   string      `json:"mascota"`
	Config    string      `json:"config"` // de dónde sale el modelo: la clave de la configuración y su capa
	Estado    string      `json:"estado"` // trabajando | esperando | descansando | desconocido
	Ahora     string      `json:"ahora"`
	Mision    *MisionDock `json:"mision"`
	Misiones  int         `json:"misiones_abiertas"` // en las que tiene papel ahora
	Desde     *time.Time  `json:"desde"`
	Fuente    string      `json:"fuente"` // diario | herdr | ninguna
	// Equipo es la cuenta que el equipo aprobado del proyecto da a este papel, con su respaldo;
	// vacío si el proyecto no tiene equipo o el papel no se elige por proyecto.
	Equipo string `json:"equipo,omitempty"`
}

// PedidoDock reúne lo ya leído: la configuración, las misiones y las sesiones de herdr.
type PedidoDock struct {
	Config      config.Config
	ErrConfig   error
	Misiones    []MisionStudio
	MisionesMal bool // algún proyecto no se pudo leer: «sin misión» no es seguro
	Sesiones    []herdr.Agente
	ErrSesiones error
	Raices      []ProyectoConexion
	Equipo      *equipo.Propuesta // el aprobado del proyecto elegido; nil si no tiene o se miran todos
	ErrEquipo   error             // el proyecto tiene equipo, pero no se puede usar (cambiado, sin aprobar, inválido)
}

type papelDock struct{ clave, rol, origen string }

var papelesDock = []papelDock{
	{"atena", "Atena", "roles.atena"},
	{"orquestador", "Orquestador", "encargo.orquestador"},
	{"constructor", "Constructor", "encargo.constructor"},
	{"revisor", "Revisor", "encargo.revisor"},
	{"investigador", "Investigador", "roles.scout"},
}

// MascotaDe elige el dibujo por proveedor y, si no basta, por el nombre del modelo.
func MascotaDe(proveedor, modelo string) string {
	p, m := strings.ToLower(proveedor), strings.ToLower(modelo)
	for _, x := range mascotas {
		if p == x {
			return x
		}
	}
	if x := config.FamiliaDeModelo(m); x != "" {
		return x
	}
	return Desconocido
}

// proveedorDe busca el modelo en el catálogo de suscripciones.
func proveedorDe(c config.Config, modelo string) string {
	for nombre, s := range c.Modelos.Suscripciones {
		if _, ok := s.Modelos[strings.ToLower(modelo)]; ok {
			return nombre
		}
	}
	return ""
}

// proveedorPorModelo: primero el catálogo; si no lo tiene, el nombre del modelo.
func proveedorPorModelo(c config.Config, modelo string) string {
	if modelo == "" {
		return ""
	}
	if p := proveedorDe(c, modelo); p != "" {
		return p
	}
	if m := MascotaDe("", modelo); m != Desconocido {
		return m
	}
	return ""
}

// AgentesDock da los cinco papeles, siempre en el mismo orden.
func AgentesDock(p PedidoDock) []AgenteDock {
	out := make([]AgenteDock, 0, len(papelesDock))
	for _, x := range papelesDock {
		a := AgenteDock{Clave: x.clave, Rol: x.rol, Proveedor: Desconocido, Modelo: Desconocido, Config: x.origen, Estado: Desconocido, Fuente: "ninguna"}
		if p.ErrConfig != nil {
			a.Config += " · no se pudo leer la configuración"
		} else {
			kind, modelo := modeloDe(p.Config, x.clave)
			a.Modelo = cmp.Or(modelo, Desconocido)
			a.Proveedor = cmp.Or(kind, proveedorPorModelo(p.Config, modelo), Desconocido)
			a.Config += " · " + capaDe(p.Config.Origen(x.origen+".modelo"))
		}
		delEquipo(&a, p)
		actividadDiario(&a, p)
		if a.Fuente == "ninguna" {
			actividadHerdr(&a, p)
		}
		if a.Fuente == "ninguna" {
			sinActividad(&a, p)
		}
		a.Mascota = MascotaDe(a.Proveedor, a.Modelo)
		out = append(out, a)
	}
	return out
}

// equipoNoValido es lo que ve el panel si el equipo del proyecto no se puede usar. Sin rutas.
const equipoNoValido = "equipo no válido: vuelve a proponerlo"

// delEquipo pone en el papel la cuenta que le dio el equipo aprobado del proyecto, con el modelo
// efectivo según el proveedor elegido. Si el equipo no vale, lo dice en vez de callarlo.
func delEquipo(a *AgenteDock, p PedidoDock) {
	if !slices.Contains(config.Papeles, a.Clave) {
		return
	}
	if p.ErrEquipo != nil {
		a.Equipo = equipoNoValido
		a.Config += " · " + equipoNoValido
		return
	}
	if p.Equipo == nil {
		return
	}
	e, ok := p.Equipo.Papeles[a.Clave]
	if !ok {
		return
	}
	a.Proveedor, a.Config, a.Modelo = e.Proveedor, "equipo del proyecto", cmp.Or(e.Modelo, modeloEfectivo(p.Config, a.Clave, e.Proveedor))
	a.Equipo = e.Proveedor
	if e.Respaldo != nil {
		a.Equipo += " · respaldo " + e.Respaldo.Proveedor
	}
}

// modeloEfectivo es el que lanzará el motor para ese proveedor cuando el equipo no fija uno.
func modeloEfectivo(c config.Config, clave, proveedor string) string {
	if clave == "revisor" {
		switch proveedor {
		case "codex":
			return cmp.Or(c.Encargo.Codex.Modelo, "predeterminado de codex")
		case "grok":
			return cmp.Or(c.Encargo.Grok.Modelo, "predeterminado de grok")
		}
	}
	return Desconocido
}

// capaDe nombra la capa sin enseñar la ruta de su archivo.
func capaDe(origen string) string {
	switch {
	case origen == config.OrigenDefecto:
		return "por defecto"
	case strings.HasSuffix(filepath.ToSlash(origen), "/.orq/config.json"):
		return "proyecto"
	}
	return "usuario"
}

// modeloDe lee el agente y el modelo de un papel. Los de la misión no tienen agente propio: lo dice su modelo.
func modeloDe(c config.Config, clave string) (string, string) {
	switch clave {
	case "atena":
		r := c.Rol("atena")
		return r.Kind, r.Modelo
	case "investigador":
		r := c.Rol("scout")
		return r.Kind, r.Modelo
	case "orquestador":
		return "", c.Encargo.Orquestador.Modelo
	case "constructor":
		return "", c.Encargo.Constructor.Modelo
	case "revisor":
		return "", c.Encargo.Revisor.Modelo
	}
	return "", ""
}

var trabajoDiario = map[string]string{AgenteTrabaja: "trabajando", AgenteEspera: "esperando", AgenteDescansa: "descansando", AgenteTermino: "descansando"}

var pesoTrabajo = map[string]int{"trabajando": 3, "esperando": 2, "descansando": 1}

// actividadDiario toma, de las misiones abiertas, la que más ocupa al papel.
func actividadDiario(a *AgenteDock, p PedidoDock) {
	for _, m := range p.Misiones {
		if m.Terminada || m.Ilegible {
			continue
		}
		for _, x := range m.Agentes {
			if !strings.EqualFold(x.Rol, a.Rol) {
				continue
			}
			a.Misiones++
			t := cmp.Or(trabajoDiario[x.Estado], Desconocido)
			if a.Fuente == "diario" && pesoTrabajo[t] <= pesoTrabajo[a.Estado] {
				continue
			}
			a.Estado, a.Ahora, a.Fuente = t, cmp.Or(x.Haciendo, "Tiene papel en la misión"), "diario"
			a.Mision = &MisionDock{ID: m.ID, Titulo: m.Titulo, Proyecto: cmp.Or(m.Proyecto, m.DeProyecto)}
			a.Desde = nil
			if !x.Desde.IsZero() {
				d := x.Desde
				a.Desde = &d
			}
			// Una misión puede pedir otro revisor: manda lo que dice su diario.
			if x.Modelo != "" && x.Modelo != Desconocido && x.Modelo != a.Modelo {
				a.Modelo, a.Proveedor = x.Modelo, cmp.Or(proveedorPorModelo(p.Config, x.Modelo), Desconocido)
			}
		}
	}
}

// actividadHerdr busca una sesión del proyecto que se llame como el papel («constructor», «atena-…»).
func actividadHerdr(a *AgenteDock, p PedidoDock) {
	if p.ErrSesiones != nil {
		return
	}
	for _, s := range p.Sesiones {
		if _, _, ok := deProyecto(p.Raices, s.Carpeta); !ok || !strings.HasPrefix(strings.ToLower(s.Nombre), a.Clave) {
			continue
		}
		t := TrabajoHerdr(s.Estado)
		if a.Fuente == "herdr" && pesoTrabajo[t] <= pesoTrabajo[a.Estado] {
			continue
		}
		a.Estado, a.Fuente = t, "herdr"
		a.Ahora = "Su sesión «" + s.Nombre + "» está abierta en Herdr"
		if s.Tipo != "" && a.Clave != "atena" && a.Clave != "investigador" {
			a.Proveedor = s.Tipo // quien abrió la sesión eligió la CLI
		}
	}
}

// sinActividad explica por qué no hace nada, o por qué no se sabe.
func sinActividad(a *AgenteDock, p PedidoDock) {
	switch {
	case a.Clave == "atena" && p.ErrSesiones != nil:
		a.Ahora = "Herdr no responde: no se sabe si su sesión está abierta"
	case a.Clave == "atena":
		a.Estado, a.Ahora = "descansando", "Su sesión no está abierta en Herdr"
	case a.Clave == "investigador":
		a.Ahora = "Los diarios no registran todavía al investigador"
		if p.ErrSesiones == nil {
			a.Estado, a.Ahora = "descansando", "Ninguna sesión del proyecto se llama investigador, y los diarios no lo registran"
		}
	case p.MisionesMal:
		a.Ahora = "Algún proyecto no se pudo leer: no se sabe si tiene misión"
	default:
		a.Estado, a.Ahora = "descansando", "Sin misión abierta"
	}
}
