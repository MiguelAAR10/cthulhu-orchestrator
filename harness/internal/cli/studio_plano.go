package cli

import (
	"context"
	"slices"
	"time"

	"orq/internal/app"
	"orq/internal/arquitectura"
	"orq/internal/habilidades"
)

type cajaStudio struct {
	arquitectura.Componente
	X, Y           int
	Corto          string
	Elegida, Cerca bool
}

type lineaStudio struct {
	X1, Y1, X2, Y2 int
	Viva           bool
}

type capaStudio struct {
	Nombre string
	Y      int
	Cajas  []cajaStudio
}

type planoStudio struct {
	arquitectura.Mapa
	Fallo       string
	Leido       string
	Ancho, Alto int
	Capas       []capaStudio
	Lineas      []lineaStudio
	Una         *arquitectura.Componente
	Usa, LaUsan []arquitectura.Componente
}

// planosStudio recuerda el último mapa: leer el código en cada refresco cargaría la máquina.
type planosStudio struct {
	ruta string
	hora time.Time
	mapa arquitectura.Mapa
	err  error
}

const (
	cajaAncho, cajaAlto = 176, 54
	porFila             = 5
)

func (g *planosStudio) leer(ctx context.Context, ruta, elegida string) planoStudio {
	if g.ruta != ruta || time.Since(g.hora) > time.Minute {
		ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		mapa, err := arquitectura.Leer(ctx, ruta)
		if ctx.Err() != nil && err != nil { // se fue quien lo pidió, o tardó de más: no se recuerda
			return planoStudio{Fallo: "tardó demasiado en leerse: " + err.Error()}
		}
		g.ruta, g.hora, g.mapa, g.err = ruta, time.Now(), mapa, err
	}
	if g.err != nil {
		return planoStudio{Fallo: g.err.Error()}
	}
	v := dibujar(g.mapa, elegida)
	v.Leido = g.hora.Format("15:04:05")
	return v
}

// dibujar coloca los componentes por capas, en el orden en que los da el lector.
func dibujar(m arquitectura.Mapa, elegida string) planoStudio {
	v := planoStudio{Mapa: m, Ancho: porFila*(cajaAncho+20) + 4}
	porID := map[string]arquitectura.Componente{}
	vecino := map[string]bool{}
	for _, c := range m.Componentes {
		porID[c.ID] = c
	}
	if c, ok := porID[elegida]; ok {
		v.Una = &c
		for _, r := range m.Relaciones {
			if otro, ok := porID[r.A]; ok && r.De == elegida && r.A != elegida {
				v.Usa, vecino[r.A] = append(v.Usa, otro), true
			}
			if otro, ok := porID[r.De]; ok && r.A == elegida && r.De != elegida {
				v.LaUsan, vecino[r.De] = append(v.LaUsan, otro), true
			}
		}
	}
	var capas []string
	for _, c := range m.Componentes {
		if !slices.Contains(capas, c.Capa) {
			capas = append(capas, c.Capa)
		}
	}
	sitio := map[string][2]int{}
	y := 4
	for _, nombre := range capas {
		capa := capaStudio{Nombre: nombre, Y: y + 14}
		if nombre == "" {
			capa.Nombre = "Sin capa"
		}
		y += 26
		n := 0
		for _, c := range m.Componentes {
			if c.Capa != nombre {
				continue
			}
			if n > 0 && n%porFila == 0 {
				y += cajaAlto + 22
			}
			caja := cajaStudio{Componente: c, X: 4 + n%porFila*(cajaAncho+20), Y: y, Corto: recorta(c.Nombre, 19), Elegida: v.Una != nil && c.ID == elegida, Cerca: vecino[c.ID]}
			sitio[c.ID] = [2]int{caja.X, caja.Y}
			capa.Cajas = append(capa.Cajas, caja)
			n++
		}
		y += cajaAlto + 34
		v.Capas = append(v.Capas, capa)
	}
	v.Alto = y
	for _, r := range m.Relaciones {
		a, ok := sitio[r.De]
		b, ok2 := sitio[r.A]
		if !ok || !ok2 || r.De == r.A {
			continue
		}
		l := lineaStudio{a[0] + cajaAncho/2, a[1] + cajaAlto, b[0] + cajaAncho/2, b[1], v.Una != nil && (r.De == elegida || r.A == elegida)}
		if a[1] > b[1] {
			l.Y1, l.Y2 = a[1], b[1]+cajaAlto
		} else if a[1] == b[1] {
			l.Y2 = b[1] + cajaAlto
		}
		v.Lineas = append(v.Lineas, l)
	}
	// Las que importan, al final: en SVG lo último queda encima.
	slices.SortStableFunc(v.Lineas, func(a, b lineaStudio) int {
		switch {
		case a.Viva == b.Viva:
			return 0
		case a.Viva:
			return 1
		}
		return -1
	})
	return v
}

func recorta(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

type skillsStudio struct {
	Proyecto, ID, Fallo                   string
	Activas, Propuestas, Problemas, Fuera []habilidades.Habilidad
}

func (p *paginaStudio) leerSkills() {
	p.cada(func(x *proyectoStudio, _ app.Encargos) error {
		g := skillsStudio{Proyecto: x.Nombre, ID: x.ID}
		lista, err := habilidades.Listar(x.Ruta)
		if err != nil {
			g.Fallo = err.Error()
		}
		for _, h := range lista {
			if h.Origen == "personal" { // no son del proyecto: se enseñan una vez y aparte
				if !slices.ContainsFunc(p.Personales, func(o habilidades.Habilidad) bool { return o.Ruta == h.Ruta }) {
					p.Personales = append(p.Personales, h)
					if h.Estado == habilidades.Problemas {
						p.PersonalesMal++
					}
				}
				continue
			}
			switch h.Estado {
			case habilidades.Activa:
				g.Activas = append(g.Activas, h)
			case habilidades.Propuesta:
				g.Propuestas = append(g.Propuestas, h)
			case habilidades.Retirada:
				g.Fuera = append(g.Fuera, h)
			default: // un estado que no se conoce no se presenta como bueno
				g.Problemas = append(g.Problemas, h)
			}
		}
		p.Skills = append(p.Skills, g)
		return nil
	})
}
