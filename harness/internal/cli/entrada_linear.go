package cli

import (
	"errors"

	"orq/internal/app"
	"orq/internal/identidad"
)

func entradaLinear(args []string) (any, error) {
	id, ok := "", true
	if len(args) == 1 {
		id, ok = app.ClaveLinear(args[0])
	}
	if len(args) > 1 || !ok {
		return nil, errors.New("uso: " + identidad.Comando() + " entrada linear [ID], con un ID como ENG-12")
	}
	s, err := app.AbrirEncargos()
	if err != nil {
		return nil, err
	}
	if id != "" {
		return s.LeerLinear(id)
	}
	return s.ListarLinear()
}
