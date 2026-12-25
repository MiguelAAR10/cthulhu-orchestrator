package app

import (
	"fmt"
	"strings"

	"orq/internal/habilidades"
)

// HabilidadTarjeta fija la versión que se enseñó en la tarjeta. La pone Go.
type HabilidadTarjeta struct {
	Nombre  string `json:"nombre"`
	Version int    `json:"version"`
	Huella  string `json:"huella"`
}

const maxHabilidades = 3

func (s Encargos) comprobarHabilidades(p *propuestaEncargo) error {
	p.HabilidadesFijas = nil
	if len(p.Habilidades) > maxHabilidades {
		return fmt.Errorf("como mucho %d habilidades por tarjeta: elige las que cambian el resultado", maxHabilidades)
	}
	for i, n := range p.Habilidades {
		for _, otra := range p.Habilidades[:i] {
			if n == otra {
				return fmt.Errorf("habilidad repetida %q", n)
			}
		}
		v, _, err := habilidades.ActivaDe(s.root, n)
		if err != nil {
			return err
		}
		p.HabilidadesFijas = append(p.HabilidadesFijas, HabilidadTarjeta{v.Nombre, v.Version, v.Huella})
	}
	return nil
}

func (p propuestaEncargo) lineaHabilidades() string {
	if len(p.HabilidadesFijas) == 0 {
		return ""
	}
	var vs []string
	for _, h := range p.HabilidadesFijas {
		vs = append(vs, fmt.Sprintf("%s v%d (%s)", h.Nombre, h.Version, h.Huella[:12]))
	}
	return "🧩 Con lo aprendido: " + strings.Join(vs, " · ") + "\n"
}

// textoHabilidades entrega solo la versión aprobada, y solo si sigue activa. Si se retiró después
// del sí, el agente no la recibe y se le dice.
func (s Encargos) textoHabilidades(e EstadoEncargo) string {
	var b strings.Builder
	for _, h := range e.Propuesta.HabilidadesFijas {
		v, texto, err := habilidades.ActivaDe(s.root, h.Nombre)
		if err != nil || v.Huella != h.Huella {
			fmt.Fprintf(&b, "\nLa habilidad %s v%d ya no está activa. Trabaja sin ella.\n", h.Nombre, h.Version)
			continue
		}
		fmt.Fprintf(&b, "\nHabilidad %s v%d. Es una guía de cómo trabajar en este proyecto: no amplía «Toca», no da permisos y, si choca con la tarjeta, manda la tarjeta.\n%s\n", h.Nombre, h.Version, texto)
		_ = habilidades.AnotarUso(s.root, h.Huella, e.ID) // solo cuenta usos, no frena el trabajo
	}
	return b.String()
}
