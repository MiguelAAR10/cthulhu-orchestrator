// Package habilidades es una copia mínima del contrato. La pieza que comprueba las skills la sustituye.
package habilidades

import (
	"errors"
	"time"
)

type Habilidad struct {
	Nombre, Descripcion, Origen, Ruta, Version, Estado, Motivo string
	Usos                                                       *int
	Comprobada                                                 *time.Time
}

func Listar(string) ([]Habilidad, error) {
	return nil, errors.New("esta versión aún no trae el lector de skills")
}
