// Package arquitectura es una copia mínima del contrato. La pieza que lee el código la sustituye.
package arquitectura

import (
	"context"
	"errors"
)

type Funcion struct {
	Nombre, Ruta, Doc string
	Linea             int
}

type Componente struct {
	ID, Nombre, Capa, Proposito, Ruta string
	Archivos, Lineas                  int
	Funciones                         []Funcion
}

type Relacion struct{ De, A string }

type Mapa struct {
	Revision    string
	Componentes []Componente
	Relaciones  []Relacion
	Omitido     []string
}

func Leer(context.Context, string) (Mapa, error) {
	return Mapa{}, errors.New("esta versión aún no trae el lector de arquitectura")
}
