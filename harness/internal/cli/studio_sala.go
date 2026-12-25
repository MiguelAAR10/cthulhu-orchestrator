package cli

import (
	"cmp"
	"context"
	_ "embed"
	"html/template"
	"slices"
	"strconv"
	"strings"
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
	Cola         []app.MisionStudio // aprobadas que esperan su turno
	Ultima       *app.MisionStudio
	Paradas      int
	Esperando    int                // en la cola o a mitad de camino, sin hueco en la máquina
	Quietas      []app.MisionStudio // paradas, en una fila: su cinta no se mueve
	Juntas       bool               // hay mucho a la vez: se enseña compacto
	Varias       bool               // comparte pantalla con otras salas
	Activa       bool
}

// cerradaStudio es una fila de lo terminado; Varios dice si hay que nombrar su proyecto.
type cerradaStudio struct {
	app.MisionStudio
	Varios bool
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
	p.ordenarSalas()
	slices.SortStableFunc(p.Cerradas, func(a, b app.MisionStudio) int { return b.Ultimo.Compare(a.Ultimo) })
	p.Cada = max(p.Cada, len(p.Proyectos)) // con muchos proyectos cada lectura cuesta más
}

func sala(x proyectoStudio, ms []app.MisionStudio, sesiones []sesionStudio) salaStudio {
	s := salaStudio{proyectoStudio: x}
	trabajan, paradas, ilegibles := 0, 0, 0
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
		if m.PorTurno && !m.Detenida {
			s.Esperando++
			if puestoCola(m) > 0 { // aún no ha entrado. Quien espera a mitad de camino conserva su cinta
				s.Cola = append(s.Cola, m)
				continue
			}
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
	slices.SortStableFunc(s.Cola, func(a, b app.MisionStudio) int { return puestoCola(a) - puestoCola(b) })
	var partes []string
	pon := func(n int, uno, varios, tono string) {
		if n > 0 {
			partes, s.Tono = append(partes, plural(n, uno, varios)), cmp.Or(s.Tono, tono)
		}
	}
	// La luz es de lo más urgente; el texto lo dice todo.
	pon(paradas, "parada", "paradas", app.EtapaFallida)
	pon(ilegibles, "no se puede leer", "no se pueden leer", app.EtapaFallida)
	pon(trabajan, "agente trabajando", "agentes trabajando", app.EtapaEnCurso)
	if motor && trabajan == 0 {
		partes, s.Tono = append(partes, "Cthulhu está en ello"), cmp.Or(s.Tono, app.EtapaEnCurso)
	}
	pon(s.Esperando, "en espera", "en espera", app.EtapaEnEspera)
	s.Paradas, s.Activa = paradas, trabajan > 0 || motor
	switch {
	case x.Fallo != "":
		s.Estado, s.Tono = "No se pudo leer", app.EtapaFallida
	case len(partes) > 0:
		s.Estado = strings.Join(partes, " · ")
	case len(s.Cintas) > 0:
		s.Estado, s.Tono = "Nadie trabaja en este momento", app.EtapaEnEspera
	default:
		s.Estado, s.Descansa, s.Ultima = "La sala descansa", true, ultima
		if ultima != nil {
			c := cinta(*ultima)
			c.Pasada = true
			s.Cintas = append(s.Cintas, c)
		}
	}
	return s
}

var rangoPrioridad = map[string]int{"alta": -1, "baja": 1}

// puestoCola es el puesto en la cola, o cero si no está en ella.
func puestoCola(m app.MisionStudio) int {
	n, _ := strconv.Atoi(m.Puesto)
	return n
}

// ordenarSalas pone delante lo que se mueve (lo que necesita algo ya está en «Te toca») y encoge lo que descansa si hay más de una sala.
func (p *paginaStudio) ordenarSalas() {
	urge := func(s salaStudio) int {
		switch {
		case s.Activa:
			return 0
		case s.Paradas > 0:
			return 1
		case s.Fallo != "":
			return 3
		}
		return 2 // cola o sesiones abiertas
	}
	slices.SortStableFunc(p.Salas, func(a, b salaStudio) int { return urge(a) - urge(b) })
	activas, paradas, fallos, cola := 0, 0, 0, 0
	todas := p.Salas
	p.Salas = nil
	for _, s := range todas {
		s.Varias = len(todas) > 1
		s.Juntas = s.Varias || len(s.Cintas) > 1
		slices.SortStableFunc(s.Cintas, func(a, b cintaStudio) int {
			return rangoPrioridad[a.Mision.Prioridad] - rangoPrioridad[b.Mision.Prioridad]
		})
		if s.Juntas && !s.Descansa {
			s.Cintas = slices.DeleteFunc(s.Cintas, func(c cintaStudio) bool {
				if c.Mision.Detenida {
					s.Quietas = append(s.Quietas, c.Mision)
				}
				return c.Mision.Detenida
			})
		}
		if s.Activa {
			activas++
		}
		if s.Fallo != "" {
			fallos++
		}
		paradas += s.Paradas
		cola += s.Esperando
		if s.Descansa && len(todas) > 1 {
			p.Reposo = append(p.Reposo, s)
		} else {
			p.Salas = append(p.Salas, s)
		}
	}
	if len(todas) < 2 {
		return
	}
	p.Resumen = []string{plural(activas, "sala trabajando", "salas trabajando")}
	for _, x := range []struct {
		n           int
		uno, varios string
	}{{paradas, "misión parada", "misiones paradas"}, {cola, "misión en espera", "misiones en espera"}, {len(p.Reposo), "sala en reposo", "salas en reposo"}, {fallos, "sala que no se pudo leer", "salas que no se pudieron leer"}} {
		if x.n > 0 {
			p.Resumen = append(p.Resumen, plural(x.n, x.uno, x.varios))
		}
	}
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
	if n := len(c.Viajes); n > 0 && motor.Estado == app.AgenteTrabaja && m.Estado == "En comprobar" && c.Viajes[n-1].A != "cthulhu" {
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
