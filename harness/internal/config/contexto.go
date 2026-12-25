package config

import (
	"errors"
	"os"
	"strings"
)

// Contexto dice cuándo se renueva una sesión de Claude: al llegar al porcentaje de su ventana o a los
// tokens, lo que ocurra primero. Un 0 quita ese límite.
type Contexto struct {
	Porcentaje float64 `json:"porcentaje"`
	Tokens     int64   `json:"tokens"`
	// Ventanas da o corrige la ventana de un modelo, por su nombre exacto.
	Ventanas map[string]int64 `json:"ventanas,omitempty"`
}

func contextoDefecto() Contexto { return Contexto{Porcentaje: 50, Tokens: 200_000} }

func (c Contexto) validar() error {
	if !(c.Porcentaje >= 0 && c.Porcentaje <= 100) || c.Tokens < 0 {
		return errors.New("contexto: porcentaje va de 0 a 100 y tokens desde 0, sin límite si son 0")
	}
	for m, v := range c.Ventanas {
		if v <= 0 {
			return errors.New("contexto.ventanas." + m + " debe ser mayor que 0")
		}
	}
	return nil
}

// Ventanas según code.claude.com/docs/en/model-config, «Extended context». Faltan a propósito Opus 4.6
// y Sonnet 4.6: tienen dos y la conversación no dice cuál.
var (
	ventanaMillon = []string{"claude-fable-5", "claude-opus-4-7", "claude-opus-4-8", "claude-opus-5", "claude-sonnet-5", "claude-haiku-5-5"}
	ventana200    = []string{"claude-opus-4-5", "claude-sonnet-4-5", "claude-haiku-4-5"}
)

// Ventana es cero si no se conoce.
func (c Contexto) Ventana(modelo string) int64 {
	if v := c.Ventanas[modelo]; v > 0 {
		return v
	}
	es := func(lista []string) bool {
		for _, m := range lista {
			if modelo == m || strings.HasPrefix(modelo, m+"-") {
				return true
			}
		}
		return false
	}
	switch {
	case es(ventana200), es(ventanaMillon) && os.Getenv("CLAUDE_CODE_DISABLE_1M_CONTEXT") == "1":
		return 200_000
	case es(ventanaMillon):
		return 1_000_000
	}
	return 0
}

// Limite es el primero de los dos que se alcanza. Cero: ninguno.
func (c Contexto) Limite(ventana int64) int64 {
	limite := c.Tokens
	if p := int64(float64(ventana) * c.Porcentaje / 100); p > 0 && (limite == 0 || p < limite) {
		limite = p
	}
	return limite
}
