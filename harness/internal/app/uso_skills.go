package app

import (
	"slices"
	"strings"
	"time"

	"orq/internal/config"
	"orq/internal/habilidades"
)

// AgenteHerramientas es lo que un papel tiene permitido. Sale de la misma orden con la que el motor
// lo arranca. Qué herramienta usó de verdad en cada paso no se registra.
type AgenteHerramientas struct {
	Rol          string   `json:"rol"`
	Proveedor    string   `json:"proveedor"`
	Modelo       string   `json:"modelo"`
	Herramientas []string `json:"herramientas"`
	Limite       string   `json:"limite"`
	RecibeSkills bool     `json:"recibe_skills"`
}

type SkillMision struct {
	Nombre  string `json:"nombre"`
	Version int    `json:"version"`
	Huella  string `json:"huella"`
	Entrega string `json:"entrega"` // recibida, todavía no, no recibida o desconocido
}

type MisionSkills struct {
	ID     string               `json:"id"`
	Titulo string               `json:"titulo"`
	Estado string               `json:"estado"`
	Toca   []string             `json:"toca"`
	Skills []SkillMision        `json:"skills"`
	Papel  []AgenteHerramientas `json:"agentes"`
	Ultimo time.Time            `json:"ultimo"`
}

func herramientasPermitidas(orden []string) []string {
	i := slices.Index(orden, "--tools")
	if i < 0 || i+1 >= len(orden) {
		return nil // sin lista no se sabe
	}
	return strings.Split(orden[i+1], ",")
}

func agentesDe(c config.Encargo, proveedor string, mision bool) []AgenteHerramientas {
	revisor := c.Revisor
	if proveedor == "grok" {
		revisor = c.Grok
	}
	out := []AgenteHerramientas{
		{"Constructor", "claude", c.Constructor.Modelo, herramientasPermitidas(comandoConstructor(c.Constructor)), "Edita solo lo que la tarjeta permite. Sin terminal ni Git", true},
		{"Revisor", proveedor, revisor.Modelo, herramientasPermitidas(comandoRevisor(proveedor, revisor)), "Solo lee", false},
	}
	if mision {
		o := AgenteHerramientas{"Orquestador", "claude", c.Orquestador.Modelo, herramientasPermitidas(comandoOrquestador("cthulhu", c.Orquestador)), "Su terminal solo admite las órdenes de misión. No edita ni aprueba", false}
		out = append([]AgenteHerramientas{o}, out...)
	}
	return out
}

// AgentesConfigurados son los papeles que tendrá la próxima misión de este proyecto.
func (s Encargos) AgentesConfigurados() ([]AgenteHerramientas, error) {
	c, err := config.Cargar(s.root)
	if err != nil {
		return nil, err
	}
	return agentesDe(c.Encargo, "claude", true), nil
}

// UsoSkills dice, por misión, qué skills llevaba su tarjeta y si llegaron al constructor.
func (s Encargos) UsoSkills() ([]MisionSkills, error) {
	lista, err := s.propuestas()
	usos, sabido := habilidades.UsosPorEncargo(s.root)
	out := []MisionSkills{}
	for _, e := range lista {
		proveedor, _ := e.Propuesta.revisor()
		m := MisionSkills{ID: e.ID, Titulo: e.Propuesta.Titulo, Estado: e.Resultado, Toca: e.Propuesta.Toca, Skills: []SkillMision{},
			Papel: agentesDe(e.Propuesta.Config, proveedor, e.mision()), Ultimo: e.ultimo}
		for _, h := range e.Propuesta.HabilidadesFijas {
			v := SkillMision{h.Nombre, h.Version, h.Huella, Desconocido}
			if sabido {
				v.Entrega = "no recibida"
				if usos[e.ID][h.Huella] {
					v.Entrega = "recibida"
				} else if !e.definitivo && e.Commit == "" {
					v.Entrega = "todavía no" // el constructor aún no ha entregado nada
				}
			}
			m.Skills = append(m.Skills, v)
		}
		out = append(out, m)
	}
	slices.SortStableFunc(out, func(a, b MisionSkills) int { return b.Ultimo.Compare(a.Ultimo) })
	return out, err
}
