package cli

import (
	"cmp"
	"context"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"orq/internal/app"
)

type sesionStudio struct{ Nombre, Tipo, Estado, Tono, Carpeta, Proyecto, id string }

// eslabonStudio es una persona o un agente, y Llega lo último que recibió del anterior.
type eslabonStudio struct {
	app.AgenteStudio
	Persona bool
}

type entregaStudio struct {
	De, A, Texto, Tono string
	Cuando             time.Time
}

type equipoStudio struct {
	Mision   app.MisionStudio
	Cadena   []eslabonStudio
	Entregas []entregaStudio
	Antes    int
}

var estadoSesion = map[string][2]string{"working": {"Trabajando", app.EtapaEnCurso}, "idle": {"En reposo", ""}, "done": {"Terminó su turno", app.EtapaHecha}, "blocked": {"Espera una respuesta", app.EtapaEnEspera}}

const maxEntregas = 12

func (p *paginaStudio) leerAgentes(ctx context.Context) {
	ms := p.misiones()
	p.leerSesiones(ctx)
	// Primero lo abierto. De lo cerrado, solo lo último de cada proyecto: enseña cómo se trabajó.
	visto := map[string]bool{}
	for _, cerradas := range []bool{false, true} {
		for _, m := range ms {
			if m.Terminada != cerradas || m.Ilegible || cerradas && visto[m.DeProyecto] {
				continue
			}
			if cerradas {
				visto[m.DeProyecto] = true
			}
			p.Equipos = append(p.Equipos, p.equipo(m))
		}
	}
}

// leerSesiones trae las sesiones abiertas de los proyectos dados de alta.
func (p *paginaStudio) leerSesiones(ctx context.Context) {
	hay := slices.ContainsFunc(p.Proyectos, func(x proyectoStudio) bool { return x.Registrado })
	if hay {
		lista, err := app.SesionesHerdr(ctx)
		if err != nil {
			p.SinHerdr = "Ahora no se pueden leer las sesiones de Herdr."
		}
		for _, a := range lista {
			x, ok := dentro(p.Proyectos, a.Carpeta)
			if !ok || p.Sel.ID != "" && x.ID != p.Sel.ID {
				continue
			}
			e, sabe := estadoSesion[a.Estado]
			if !sabe {
				e[0] = app.Desconocido
			}
			p.Sesiones = append(p.Sesiones, sesionStudio{Nombre: cmp.Or(a.Nombre, "sin nombre"), Tipo: a.Tipo, Estado: e[0], Tono: e[1], Carpeta: filepath.Base(a.Carpeta), Proyecto: x.Nombre, id: x.ID})
		}
	} else {
		p.SinHerdr = "Las sesiones de Herdr aparecen cuando das de alta el proyecto."
	}
}

func (p *paginaStudio) equipo(m app.MisionStudio) equipoStudio {
	e := equipoStudio{Mision: m}
	tu := app.AgenteStudio{Rol: "Tú", Estado: app.AgenteDescansa, Haciendo: "Nada pendiente"}
	if m.TuTurno {
		tu.Estado, tu.Haciendo = app.AgenteEspera, "Te toca: "+strings.ToLower(palabra(m))
	}
	atena := app.AgenteStudio{Rol: "Atena", Modelo: app.Desconocido, Estado: app.AgenteDescansa, Haciendo: "Su sesión no está a la vista"}
	for _, s := range p.Sesiones {
		if s.id == m.DeProyecto && strings.HasPrefix(strings.ToLower(s.Nombre), "atena") {
			atena.Haciendo = s.Estado + " en Herdr"
			if s.Tono == app.EtapaEnCurso {
				atena.Estado = app.AgenteTrabaja
			}
		}
	}
	e.Cadena = []eslabonStudio{{tu, true}, {atena, false}}
	jefe := "Cthulhu"
	for _, a := range m.Agentes {
		if a.Rol == "Orquestador" {
			jefe = a.Rol
		}
		e.Cadena = append(e.Cadena, eslabonStudio{a, false})
	}
	e.Entregas = entregas(m, jefe)
	if n := len(e.Entregas) - maxEntregas; n > 0 {
		e.Entregas, e.Antes = e.Entregas[n:], n
	}
	return e
}

// entregas cuenta quién le pasó qué a quién. Todo sale del diario de la misión.
func entregas(m app.MisionStudio, jefe string) []entregaStudio {
	var out []entregaStudio
	for _, h := range m.Historia {
		quien := map[string]string{"construir": "Constructor", "reparar": "Constructor", "revisar": "Revisor"}[h.Clave]
		switch {
		case h.Clave == "aprobar":
			out = append(out, entregaStudio{"Propuesta", "Tú", "Quedó esperando tu sí", app.EtapaEnEspera, h.Inicio})
			if h.Estado == app.EtapaHecha {
				out = append(out, entregaStudio{"Tú", jefe, "Dijiste sí", app.EtapaHecha, h.Fin})
			}
			continue
		case h.Clave == "cancelar":
			out = append(out, entregaStudio{"Tú", jefe, h.Nombre + ". " + h.Causa, "", h.Inicio})
			continue
		case h.Clave == "entregar" && h.Estado == app.EtapaHecha:
			out = append(out, entregaStudio{jefe, "Tú", "Entregó el trabajo", app.EtapaHecha, h.Fin})
			continue
		case h.Clave == "comprobar" && h.Estado != app.EtapaEnCurso && h.Estado != app.EtapaEnEspera:
			quien = "Comprobación"
		case quien == "":
			continue
		default:
			out = append(out, entregaStudio{jefe, quien, cmp.Or(h.Por, "Le encargó "+strings.ToLower(h.Nombre)), "", h.Inicio})
		}
		if h.Fin.IsZero() {
			continue
		}
		texto := cmp.Or(h.Causa, map[string]string{"Constructor": "Entregó el cambio", "Revisor": "Aprobó el cambio", "Comprobación": "Pasó"}[quien])
		out = append(out, entregaStudio{quien, jefe, texto, h.Estado, h.Fin})
	}
	return out
}
