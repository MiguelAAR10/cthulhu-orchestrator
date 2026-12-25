package cli

import (
	"path/filepath"

	"orq/internal/app"
)

type misionEvidencia struct {
	app.EvidenciaStudio
	Proyecto, DeProyecto string
}

// evidenciasStudio junta lo comprobado y lo que espera al responsable. Las dos cosas se calculan de
// los diarios en cada lectura.
type evidenciasStudio struct {
	Misiones                           []misionEvidencia
	Avisos                             []avisoStudio
	Vistos, Criterios, Respaldados     int
	ControlesBien, ControlesMal, Falla int
	Errores                            []string
}

type avisoStudio struct {
	app.Aviso
	DeProyecto string
}

func (v evidenciasStudio) SinComprobar() int { return v.Criterios - v.Respaldados }

func (p *paginaStudio) leerEvidencias() evidenciasStudio {
	var v evidenciasStudio
	p.cada(func(x *proyectoStudio, s app.Encargos) error {
		es, malas, err := s.Evidencias()
		v.Falla += malas
		for _, e := range es {
			v.Misiones = append(v.Misiones, misionEvidencia{e, x.Nombre, x.ID})
			v.Criterios += len(e.Criterios)
			v.Respaldados += e.Respaldados
			for _, c := range e.Controles {
				if c.Paso {
					v.ControlesBien++
				} else {
					v.ControlesMal++
				}
			}
		}
		return err
	})
	for _, x := range p.Proyectos {
		if x.Leido && x.Fallo != "" {
			v.Errores = append(v.Errores, x.Nombre+": "+x.Fallo)
		}
	}
	// Avisos mira los proyectos dados de alta y la carpeta actual: hay que estar en la que no lo está.
	for _, x := range p.Proyectos {
		if !x.Registrado {
			_, _ = x.abrir()
		}
	}
	l := app.Avisos()
	for _, a := range l.Avisos {
		ruta, err := filepath.EvalSymlinks(a.Ruta)
		if err != nil {
			continue
		}
		for _, x := range p.Proyectos {
			if x.Ruta != ruta || p.Sel.ID != "" && p.Sel.ID != x.ID {
				continue
			}
			if a.Visto != nil {
				v.Vistos++
				continue
			}
			v.Avisos = append(v.Avisos, avisoStudio{a, x.ID})
		}
	}
	return v
}
