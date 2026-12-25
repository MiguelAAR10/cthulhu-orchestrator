package app

import (
	"context"

	"orq/internal/terminal/herdr"
)

// SesionesHerdr lista nombre, estado y carpeta de las sesiones abiertas. Nunca lee su terminal.
func SesionesHerdr(ctx context.Context) ([]herdr.Agente, error) { return herdr.Nuevo().Agentes(ctx) }
