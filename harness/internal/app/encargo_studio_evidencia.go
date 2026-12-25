package app

import (
	"cmp"
	"slices"
	"time"
)

// EvidenciaStudio dice, de una misión, qué se comprobó de lo acordado y qué no.
type EvidenciaStudio struct {
	ID, Titulo, Commit, Veredicto string
	Clave                         string // lo que manda en la vista: falta, corregir, curso o completa
	Criterios                     []CriterioStudio
	Controles                     []ControlStudio
	Respaldados                   int
	Entregada                     bool
	Ultimo                        time.Time
}

type CriterioStudio struct {
	Clase, Texto string
	Respaldo     []string // vacío: sin comprobar
}

type ControlStudio struct {
	Nombre, Resultado string
	Obligatorio, Paso bool
}

func (e EvidenciaStudio) SinComprobar() int { return len(e.Criterios) - e.Respaldados }

// Evidencias lee cada misión aprobada con la misma regla que el informe de entrega. Lo cancelado o
// descartado no entra: ya no hay nada que decidir sobre ello. Devuelve también cuántas no se leen.
func (s Encargos) Evidencias() ([]EvidenciaStudio, int, error) {
	lista, err := s.Listar()
	if err != nil {
		return nil, 0, err
	}
	var out []EvidenciaStudio
	ilegibles := 0
	for _, e := range lista {
		if e.ilegible || e.Propuesta.Titulo == "" {
			ilegibles++
			continue
		}
		if e.Aprobacion == nil || e.Resultado == "cancelado" || e.Resultado == descartado {
			continue
		}
		v := EvidenciaStudio{ID: e.ID, Titulo: e.Propuesta.Titulo, Commit: e.Commit, Veredicto: e.Veredicto, Entregada: e.Resultado == "entregado", Ultimo: e.ultimo}
		for _, c := range e.criteriosConEvidencia() {
			v.Criterios = append(v.Criterios, CriterioStudio{c.clase, c.texto, c.respaldo})
			if len(c.respaldo) > 0 {
				v.Respaldados++
			}
		}
		for _, c := range e.Calidad.Controles {
			v.Controles = append(v.Controles, ControlStudio{c.Nombre, c.texto(), c.Obligatorio, c.Exit != nil && *c.Exit == 0})
		}
		switch {
		case e.Veredicto == "corregir" || e.Comprobacion == "falló":
			v.Clave = "corregir"
		case !v.Entregada:
			v.Clave = "curso"
		case v.SinComprobar() > 0:
			v.Clave = "falta"
		default:
			v.Clave = "completa"
		}
		out = append(out, v)
	}
	orden := []string{"corregir", "falta", "curso", "completa"}
	slices.SortStableFunc(out, func(a, b EvidenciaStudio) int {
		return cmp.Or(slices.Index(orden, a.Clave)-slices.Index(orden, b.Clave), b.Ultimo.Compare(a.Ultimo))
	})
	return out, ilegibles, nil
}

// Titulos da el nombre de cada encargo legible, para no enseñar solo su ID.
func (s Encargos) Titulos() map[string]string {
	out := map[string]string{}
	lista, _ := s.propuestas()
	for _, e := range lista {
		out[e.ID] = e.Propuesta.Titulo
	}
	return out
}
