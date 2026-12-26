package cli

import (
	"cmp"
	"context"

	"orq/internal/app"
	"orq/internal/config"
	"orq/internal/equipo"
)

// puertoStudio es donde escucha Studio si nadie dice otro.
const puertoStudio = 13150

// Conexiones y agentes del dock: se leen frescos en cada consulta, con plazo en cada pregunta
// externa, para que Studio conteste en menos de 300 ms aunque herdr no responda.
func init() {
	apuntarDato(datoStudio{Nombre: "conexiones", Que: "si responden Herdr, la terminal de Atena y el túnel SSH del Studio", Leer: func(c consultaStudio) (any, error) {
		return app.LeerConexiones(c.Ctx, c.Pagina.raicesConexion(), cmp.Or(c.Pagina.puerto, puertoStudio)), nil
	}})
	apuntarDato(datoStudio{Nombre: "agentes", Que: "los papeles del dock: su modelo, su mascota y qué hacen ahora", Leer: leerAgentesDock})
}

// raicesConexion son las carpetas donde buscar sesiones: la del elegido, o las de todos.
func (p *paginaStudio) raicesConexion() []app.ProyectoConexion {
	var out []app.ProyectoConexion
	for _, x := range p.Proyectos {
		if x.Ruta == "" || p.Sel.ID != "" && x.ID != p.Sel.ID {
			continue
		}
		out = append(out, app.ProyectoConexion{ID: x.ID, Nombre: x.Nombre, Ruta: x.Ruta})
	}
	return out
}

type agentesDock struct {
	Config  string           `json:"config"` // proyecto elegido o, sin elegir, la del usuario
	Agentes []app.AgenteDock `json:"agentes"`
}

func leerAgentesDock(c consultaStudio) (any, error) {
	p := c.Pagina
	sesiones := make(chan struct{})
	pedido := app.PedidoDock{Raices: p.raicesConexion()}
	go func() {
		defer close(sesiones)
		ctx, cancel := context.WithTimeout(c.Ctx, app.PlazoConsulta)
		defer cancel()
		pedido.Sesiones, pedido.ErrSesiones = app.SesionesHerdr(ctx)
	}()
	v := agentesDock{Config: "usuario"}
	raiz := ""
	if p.Sel.ID != "" {
		raiz, v.Config = p.Sel.Ruta, "proyecto "+p.Sel.Nombre
	}
	pedido.Config, pedido.ErrConfig = config.Cargar(raiz)
	if raiz != "" && pedido.ErrConfig == nil {
		if eq, ok, err := equipo.Leer(raiz, pedido.Config); err != nil {
			pedido.ErrEquipo = err
		} else if ok {
			pedido.Equipo = &eq
		}
	}
	ms := p.misiones()
	for _, x := range p.Proyectos {
		if x.Leido && x.Fallo != "" {
			pedido.MisionesMal = true
		}
	}
	pedido.Misiones = ms
	<-sesiones
	v.Agentes = app.AgentesDock(pedido)
	return v, nil
}
