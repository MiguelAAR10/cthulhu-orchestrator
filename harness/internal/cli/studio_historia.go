package cli

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"orq/internal/app"
)

type filtroStudio struct {
	Clave, Nombre, Enlace string
	Cuantos               int
	Elegido               bool
}

type sucesoStudio struct {
	Clase, Titulo, Texto, Tono string
	Mision                     app.MisionStudio
	Cuando                     time.Time
}

const maxSucesos = 150

// leerHistoria pone en una sola línea lo que pasó en las misiones y por qué se decidió.
func (p *paginaStudio) leerHistoria(ver string) {
	var todo []sucesoStudio
	for _, m := range p.misiones() {
		pon := func(clase, titulo, texto, tono string, t time.Time) {
			if !t.IsZero() {
				todo = append(todo, sucesoStudio{clase, titulo, texto, tono, m, t})
			}
		}
		for _, h := range m.Historia {
			if h.Por != "" {
				pon("decisiones", "Se decidió "+strings.ToLower(h.Nombre), h.Por, "", h.Inicio)
			}
			switch {
			case h.Clave == "aprobar":
				pon("tuyas", "Propuesta", m.ParaQue, app.EtapaEnEspera, h.Inicio)
				if h.Estado == app.EtapaHecha {
					pon("tuyas", "Dijiste sí", "", app.EtapaHecha, h.Fin)
				}
			case h.Clave == "cancelar":
				pon("tuyas", "Cancelada", h.Causa, "", h.Inicio)
			case h.Estado == app.EtapaFallida || h.Estado == app.EtapaInterrumpida:
				t := h.Fin
				if t.IsZero() {
					t = h.Inicio
				}
				pon("fallos", h.Nombre+": "+strings.ToLower(palabraEstado(h.Estado)), h.Causa, h.Estado, t)
			case h.Clave == "entregar" && h.Estado == app.EtapaHecha:
				pon("entregas", "Entregada", "", app.EtapaHecha, h.Fin)
			}
		}
	}
	slices.SortStableFunc(todo, func(a, b sucesoStudio) int { return b.Cuando.Compare(a.Cuando) })
	for _, f := range [][2]string{{"", "Todo"}, {"tuyas", "Lo que decidiste"}, {"decisiones", "Por qué se hizo"}, {"fallos", "Fallos"}, {"entregas", "Entregas"}} {
		n := len(todo)
		if f[0] != "" {
			n = 0
			for _, s := range todo {
				if s.Clase == f[0] {
					n++
				}
			}
		}
		p.Filtros = append(p.Filtros, filtroStudio{f[0], f[1], enlace("/historia", "p", p.Sel.ID, "ver", f[0]), n, f[0] == ver})
	}
	for _, s := range todo {
		if ver == "" || s.Clase == ver {
			p.Sucesos = append(p.Sucesos, s)
		}
	}
	p.Filtro = cmp.Or(ver, "todo")
	if n := len(p.Sucesos) - maxSucesos; n > 0 {
		p.Sucesos, p.Mas = p.Sucesos[:maxSucesos], n
	}
}
