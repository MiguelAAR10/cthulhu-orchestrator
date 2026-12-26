package cli

import (
	"errors"

	"orq/internal/app"
	"orq/internal/discovery"
)

// indiceStudio es el índice del proyecto elegido. En la carpeta de ejemplo, el Brain de muestra.
func indiceStudio(c consultaStudio) (*discovery.Indice, error) {
	if app.EsEjemplo(c.Encargos.Raiz()) {
		return app.BrainEjemplo(), nil
	}
	return indiceProyectoEn(c.Ctx, c.Encargos.Raiz())
}

// Datos de Discovery para Studio. Solo leen: el índice se reconstruye en cada consulta.
func init() {
	apuntarDato(datoStudio{Nombre: "brain", Que: "Discovery: originales por tipo y etiqueta, afirmaciones por horizonte, en disputa y pendientes", UnProyecto: true,
		Leer: func(c consultaStudio) (any, error) {
			ix, err := indiceStudio(c)
			if err != nil {
				return nil, err
			}
			return ix.Panorama(), nil
		}})
	apuntarDato(datoStudio{Nombre: "impacto", Que: "qué capacidades, reglas y componentes quedan afectados si cambia un nodo (?nodo=ID)", UnProyecto: true,
		Leer: func(c consultaStudio) (any, error) {
			if len(c.Resto) != 1 || c.Resto[0] == "" {
				return nil, errors.New("falta el nodo: /api/impacto?nodo=ID")
			}
			ix, err := indiceStudio(c)
			if err != nil {
				return nil, err
			}
			return ix.Impacto(c.Resto[0]), nil
		}})
}
