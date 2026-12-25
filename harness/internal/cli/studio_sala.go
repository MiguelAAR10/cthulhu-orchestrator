package cli

import (
	"cmp"
	"context"
	_ "embed"
	"html/template"
	"slices"
	"time"

	"orq/internal/app"
)

//go:embed studio_sala.html.tmpl
var salaPage string

var _ = template.Must(pantallaTemplate.Parse(salaPage))

// puestoStudio es un sitio de la cinta. Clave une cada puesto con las entregas del diario.
type puestoStudio struct {
	app.AgenteStudio
	Clave   string
	Persona bool
	Paquete bool // aquí está el trabajo: es quien lo recibió el último
}

type viajeStudio struct{ De, A, Texto string }

// cintaStudio es una misión sobre el suelo de la sala.
type cintaStudio struct {
	Mision  app.MisionStudio
	Puestos []puestoStudio
	Viajes  []viajeStudio
	Ultimo  string
	Pasada  bool // ya terminó: se enseña para recordar cómo se hizo
}

type salaStudio struct {
	proyectoStudio
	Estado, Tono string
	Cintas       []cintaStudio
	Mesa         []app.MisionStudio // lo que espera al responsable sin nadie trabajando en ello
	Sesiones     []sesionStudio
	Descansa     bool
}

var clavePuesto = map[string]string{"Tú": "tu", "Orquestador": "orquestador", "Constructor": "constructor", "Revisor": "revisor", "Cthulhu": "cthulhu", "Comprobación": "cthulhu"}

// leerSalas agrupa por proyecto lo que ya se leyó. No añade ningún dato que no esté en el diario o en Herdr.
func (p *paginaStudio) leerSalas(ctx context.Context, ms []app.MisionStudio) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	p.leerSesiones(ctx)
	for _, x := range p.Proyectos {
		if p.Sel.ID != "" && !x.Elegido {
			continue
		}
		p.Salas = append(p.Salas, sala(x, ms, p.Sesiones))
	}
}

func sala(x proyectoStudio, ms []app.MisionStudio, sesiones []sesionStudio) salaStudio {
	s := salaStudio{proyectoStudio: x}
	trabajan, paradas, turno, ilegibles := 0, 0, 0, 0
	motor := false // Cthulhu trabaja sin modelo: no cuenta como agente
	var ultima *app.MisionStudio
	for i, m := range ms {
		if m.DeProyecto != x.ID {
			continue
		}
		if m.Ilegible {
			ilegibles++
			continue
		}
		if m.TuTurno && !m.Detenida {
			s.Mesa = append(s.Mesa, m)
		}
		if m.Terminada {
			if m.Commit != "" && (ultima == nil || m.Ultimo.After(ultima.Ultimo)) {
				ultima = &ms[i]
			}
			continue
		}
		if m.TuTurno && !m.Detenida {
			continue
		}
		if m.Detenida {
			paradas++
		}
		if m.PorTurno {
			turno++
		}
		for _, a := range m.Agentes {
			if a.Estado == app.AgenteTrabaja && a.Rol == "Cthulhu" {
				motor = true
			} else if a.Estado == app.AgenteTrabaja {
				trabajan++
			}
		}
		s.Cintas = append(s.Cintas, cinta(m))
	}
	for _, h := range sesiones {
		if h.id == x.ID {
			s.Sesiones = append(s.Sesiones, h)
			if h.Tono == app.EtapaEnCurso {
				trabajan++
			}
		}
	}
	switch {
	case x.Fallo != "":
		s.Estado, s.Tono = "No se pudo leer", app.EtapaFallida
	case trabajan > 0:
		s.Estado, s.Tono = plural(trabajan, "agente trabajando", "agentes trabajando"), app.EtapaEnCurso
	case motor:
		s.Estado, s.Tono = "Cthulhu está en ello", app.EtapaEnCurso
	case paradas > 0:
		s.Estado, s.Tono = plural(paradas, "misión parada: te necesita", "misiones paradas: te necesitan"), app.EtapaFallida
	case turno > 0:
		s.Estado, s.Tono = plural(turno, "misión espera turno", "misiones esperan turno"), app.EtapaEnEspera
	case ilegibles > 0:
		s.Estado, s.Tono = plural(ilegibles, "misión no se puede leer", "misiones no se pueden leer"), app.EtapaFallida
	case len(s.Cintas) > 0:
		s.Estado, s.Tono = "Nadie trabaja en este momento", app.EtapaEnEspera
	default:
		s.Estado, s.Descansa = "La sala descansa", true
		if ultima != nil {
			c := cinta(*ultima)
			c.Pasada = true
			s.Cintas = append(s.Cintas, c)
		}
	}
	return s
}

func cinta(m app.MisionStudio) cintaStudio {
	c := cintaStudio{Mision: m}
	tu := app.AgenteStudio{Rol: "Tú", Estado: app.AgenteDescansa, Haciendo: "Nada pendiente"}
	if m.TuTurno {
		tu.Estado, tu.Haciendo = app.AgenteEspera, "Te toca"
	}
	motor := app.AgenteStudio{Rol: "Cthulhu", Modelo: "sin modelo", Estado: app.AgenteDescansa, Haciendo: "Comprueba y entrega"}
	c.Puestos = []puestoStudio{{AgenteStudio: tu, Clave: "tu", Persona: true}}
	jefe := "Cthulhu"
	var otros []app.AgenteStudio
	for _, a := range m.Agentes {
		switch a.Rol {
		case "Cthulhu":
			motor = a
		case "Orquestador":
			jefe = a.Rol
			c.Puestos = append(c.Puestos, puestoStudio{AgenteStudio: a, Clave: clavePuesto[a.Rol]})
		default:
			otros = append(otros, a)
		}
	}
	// Sin orquestador reparte Cthulhu. Con él, Cthulhu solo comprueba, justo después de construir.
	sitio := 0
	if jefe == "Orquestador" {
		sitio = min(1, len(otros))
	}
	for _, a := range slices.Insert(otros, sitio, motor) {
		c.Puestos = append(c.Puestos, puestoStudio{AgenteStudio: a, Clave: clavePuesto[a.Rol]})
	}
	for _, e := range entregas(m, jefe) {
		de, a := clavePuesto[e.De], clavePuesto[e.A]
		// El diario apunta cuándo empieza a comprobar, pero no como entrega: sin esto el trabajo saltaría.
		if n := len(c.Viajes); n > 0 && de == "cthulhu" && c.Viajes[n-1].A != de {
			c.Viajes = append(c.Viajes, aComprobar(c.Viajes[n-1].A, jefe))
		}
		c.Ultimo = e.De + " → " + e.A + ". " + e.Texto
		c.Viajes = append(c.Viajes, viajeStudio{cmp.Or(de, a), a, c.Ultimo})
	}
	if n, h := len(c.Viajes), len(m.Historia); n > 0 && h > 0 && m.Historia[h-1].Clave == "comprobar" && m.Historia[h-1].Fin.IsZero() && c.Viajes[n-1].A != "cthulhu" {
		c.Viajes = append(c.Viajes, aComprobar(c.Viajes[n-1].A, jefe))
		c.Ultimo = c.Viajes[n].Texto
	}
	if n := len(c.Viajes); n > 0 {
		for i := range c.Puestos {
			c.Puestos[i].Paquete = c.Puestos[i].Clave == c.Viajes[n-1].A
		}
	}
	return c
}

func aComprobar(de, jefe string) viajeStudio {
	return viajeStudio{de, "cthulhu", jefe + " → Comprobación. Le toca comprobar"}
}

// contarPendientes deja «te toca» a la vista en todas las pantallas. Trabaja sobre una copia: no toca lo que muestra la vista.
func (p *paginaStudio) contarPendientes() {
	c := *p
	c.Proyectos = slices.Clone(p.Proyectos)
	for _, m := range c.misiones() {
		if m.TuTurno {
			p.Pendientes++
		}
	}
	for _, x := range c.Proyectos {
		if x.Leido && x.Fallo != "" {
			p.SinContar = true
		}
	}
}
