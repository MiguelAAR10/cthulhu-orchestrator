// Package proyectos es una copia mínima del contrato. La pieza que guarda el registro la sustituye.
package proyectos

import "time"

type Proyecto struct {
	ID, Nombre, Ruta, Proposito string
	Alta                        time.Time
}

// Listar no conoce ninguno: sin registro, Studio enseña solo la carpeta en la que se abrió.
func Listar() ([]Proyecto, error) { return nil, nil }
