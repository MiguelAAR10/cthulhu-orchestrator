package cli

import (
	"cmp"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"orq/internal/app"
	"orq/internal/proyectos"
)

// proyectoStudio es un proyecto dado de alta, o la carpeta en la que se abrió Studio.
type proyectoStudio struct {
	ID, Nombre, Ruta, Proposito string
	Registrado, Elegido         bool
	Fallo                       string
	Esperan, Vivas              int
	Leido                       bool
	Ejemplo                     bool // la creó «cthulhu demo»
}

type proyectosStudio struct {
	Proyectos  []proyectoStudio
	Sel        proyectoStudio // vacío: todos
	FalloLista string
}

// aqui nombra la carpeta actual cuando nadie la dio de alta. No es un ID del registro.
const aqui = "aqui"

func enlace(ruta string, pares ...string) string {
	q := url.Values{}
	for i := 0; i+1 < len(pares); i += 2 {
		if pares[i+1] != "" {
			q.Set(pares[i], pares[i+1])
		}
	}
	if len(q) == 0 {
		return ruta
	}
	return ruta + "?" + q.Encode()
}

func (p paginaStudio) sitio(ruta string) string { return enlace(ruta, "p", p.Sel.ID) }

// Ir conserva el proyecto elegido al cambiar de vista.
func (p paginaStudio) Ir(ruta string) string { return p.sitio(ruta) }

// Aca cambia de proyecto sin cambiar de vista. Una misión pertenece a uno solo.
func (p paginaStudio) Aca(id string) string {
	return enlace(cmp.Or(map[string]string{"hoy": "/hoy", "agentes": "/agentes", "historia": "/historia", "conocimiento": "/conocimiento", "arquitectura": "/arquitectura", "skills": "/skills", "ayuda": "/ayuda"}[p.Vista], "/sala"), "p", id)
}

// Abrir enseña un componente de la arquitectura.
func (p paginaStudio) Abrir(id string) string {
	return enlace("/arquitectura", "p", p.Sel.ID, "c", id)
}

// elegir reúne los proyectos registrados y la carpeta actual. Falso si piden uno que no existe.
func (p *paginaStudio) elegir(s app.Encargos, nombre, id string) bool {
	lista, err := proyectos.Listar()
	if err != nil {
		p.FalloLista = err.Error()
	}
	actual := s.Raiz() != ""
	for _, r := range lista {
		ruta := r.Ruta
		if real, err := filepath.EvalSymlinks(ruta); err == nil {
			ruta = real
		}
		actual = actual && ruta != s.Raiz()
		p.Proyectos = append(p.Proyectos, proyectoStudio{ID: r.ID, Nombre: cmp.Or(r.Nombre, r.ID), Ruta: ruta, Proposito: r.Proposito, Registrado: true})
	}
	if actual {
		p.Proyectos = append([]proyectoStudio{{ID: aqui, Nombre: nombre, Ruta: s.Raiz(), Ejemplo: app.EsEjemplo(s.Raiz())}}, p.Proyectos...)
		if p.Proyectos[0].Ejemplo {
			p.Proyectos[0].Proposito = app.RotuloEjemplo + ": una tienda pequeña, para enseñar Studio."
		}
	}
	if id == "" && len(p.Proyectos) == 1 {
		id = p.Proyectos[0].ID
	}
	if id == "" {
		p.Nombre = "todos los proyectos"
		return true
	}
	i := slices.IndexFunc(p.Proyectos, func(x proyectoStudio) bool { return x.ID == id })
	if i < 0 {
		return false
	}
	p.Proyectos[i].Elegido = true
	p.Sel, p.Nombre = p.Proyectos[i], p.Proyectos[i].Nombre
	return true
}

// abrir se coloca en la carpeta del proyecto. Quien lo llama tiene el turno: solo hay una lectura
// a la vez. Si la carpeta resulta ser de otro proyecto, no se lee nada.
func (x proyectoStudio) abrir() (app.Encargos, error) {
	if err := os.Chdir(x.Ruta); err != nil {
		return app.Encargos{}, errors.New("su carpeta no existe o no se puede abrir")
	}
	s, err := app.AbrirEncargos()
	if err != nil {
		return app.Encargos{}, errors.New("su carpeta no es la principal de un repositorio de Git")
	}
	if s.Raiz() != x.Ruta {
		return app.Encargos{}, errors.New("su carpeta pertenece a otro proyecto")
	}
	return s, nil
}

// cada recorre el proyecto elegido, o todos. Uno que no se puede leer no oculta a los demás.
func (p *paginaStudio) cada(leer func(*proyectoStudio, app.Encargos) error) {
	for i := range p.Proyectos {
		x := &p.Proyectos[i]
		if p.Sel.ID != "" && !x.Elegido {
			continue
		}
		x.Leido = true
		s, err := x.abrir()
		if err == nil {
			err = leer(x, s)
		}
		if err != nil {
			x.Fallo = err.Error()
		}
	}
}

// uno abre el proyecto elegido. Falso si hay varios y falta elegir, o si no se puede abrir.
func (p *paginaStudio) uno() bool {
	if p.Sel.ID == "" {
		return false
	}
	if _, err := p.Sel.abrir(); err != nil {
		p.Error = err.Error()
		return false
	}
	return true
}

func (p *paginaStudio) misiones() []app.MisionStudio {
	var out []app.MisionStudio
	p.cada(func(x *proyectoStudio, s app.Encargos) error {
		ms, omitidas, err := s.Studio()
		if x.Ejemplo && x.Elegido { // nunca junto a las misiones reales de otros proyectos
			ms = append(app.MisionesEjemplo(), ms...)
		}
		p.Omitidas += omitidas
		for _, m := range ms {
			m.Proyecto, m.DeProyecto = x.Nombre, x.ID
			if m.TuTurno {
				x.Esperan++
			} else if !m.Terminada {
				x.Vivas++
			}
			out = append(out, m)
		}
		return err
	})
	if p.Sel.ID != "" {
		for _, x := range p.Proyectos {
			if x.Elegido {
				p.Error = x.Fallo
			}
		}
	}
	return out
}

func (p *paginaStudio) mision(id string) bool {
	hay := false
	p.cada(func(x *proyectoStudio, s app.Encargos) error {
		if hay {
			return nil
		}
		m, err := s.StudioDe(id)
		if i := slices.IndexFunc(ejemplos(x), func(m app.MisionStudio) bool { return m.ID == id }); i >= 0 {
			m, err = ejemplos(x)[i], nil
		}
		if err != nil {
			return nil
		}
		m.Proyecto, m.DeProyecto = x.Nombre, x.ID
		p.M, p.Titulo, hay = m, m.Titulo, true
		return nil
	})
	return hay
}

// Varios dice si hace falta nombrar el proyecto de cada cosa.
func (p paginaStudio) Varios() bool { return len(p.Proyectos) > 1 }

// dentro dice a qué proyecto registrado pertenece una carpeta. Gana el más concreto.
func dentro(ps []proyectoStudio, carpeta string) (proyectoStudio, bool) {
	real, err := filepath.EvalSymlinks(carpeta)
	if err != nil {
		return proyectoStudio{}, false
	}
	var mejor proyectoStudio
	for _, x := range ps {
		if x.Registrado && x.Ruta != "" && (real == x.Ruta || strings.HasPrefix(real, x.Ruta+string(filepath.Separator))) && len(x.Ruta) > len(mejor.Ruta) {
			mejor = x
		}
	}
	return mejor, mejor.ID != ""
}

func ejemplos(x *proyectoStudio) []app.MisionStudio {
	if !x.Ejemplo || !x.Elegido {
		return nil
	}
	return app.MisionesEjemplo()
}
