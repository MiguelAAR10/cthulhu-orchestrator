package cli

import (
	"encoding/json"
	"os"
	"slices"
	"time"

	"orq/internal/arquitectura"
)

// planosDatos recuerda la arquitectura leída: mapa, producto y tablero la comparten. Solo se usa
// con el turno de Studio, igual que memoriaIntegraciones.
var planosDatos = &planosStudio{}

func (c consultaStudio) codigo() (arquitectura.Mapa, error) {
	p := planosDatos.leer(c.Ctx, c.Encargos.Raiz(), "")
	if p.Fallo != "" {
		return p.Mapa, falloPlano(p.Fallo)
	}
	return p.Mapa, nil
}

type falloPlano string

func (f falloPlano) Error() string { return string(f) }

// leerMapaDato da el mapa adoptado. Si no hay ninguno pero sí una propuesta, enseña la propuesta
// marcada como tal: es lo que hay que leer para decidir.
func leerMapaDato(c consultaStudio) (any, error) {
	codigo, fallo := c.codigo()
	v, err := LeerMapa(c.Ctx, c.Encargos, codigo, fallo)
	if err != nil || v.Adoptado {
		return v, err
	}
	p, hay, err := c.Encargos.MapaPropuesto(c.Ctx, codigo, fallo, ordenAdoptar)
	if err != nil || !hay {
		return v, err
	}
	return p, nil
}

func leerTableroDato(c consultaStudio) (any, error) {
	codigo, fallo := c.codigo()
	if fallo != nil {
		return c.Encargos.Tablero(nil) // los componentes salen como desconocidos
	}
	return c.Encargos.Tablero(&codigo)
}

// leerFichaDato da el ticket entero, o una de sus seis vistas con lo que la identifica.
func leerFichaDato(c consultaStudio) (any, error) {
	if len(c.Resto) < 1 || len(c.Resto) > 2 || len(c.Resto) == 2 && !slices.Contains(vistasFicha, c.Resto[1]) {
		return nil, os.ErrNotExist
	}
	f, err := c.Encargos.Ficha(c.Ctx, c.Resto[0])
	if err != nil || len(c.Resto) == 1 {
		return f, err
	}
	raw, err := json.Marshal(f)
	if err != nil {
		return nil, err
	}
	var todo map[string]json.RawMessage
	if err = json.Unmarshal(raw, &todo); err != nil {
		return nil, err
	}
	for _, v := range vistasFicha {
		if v != c.Resto[1] {
			delete(todo, v)
		}
	}
	return todo, nil
}

func init() {
	for _, d := range []datoStudio{
		{Nombre: "producto", Que: "qué es el producto y su arquitectura por niveles", UnProyecto: true, Leer: leerMapaDato},
		{Nombre: "mapa", Que: "componentes, reglas y funciones del producto, con su avance", UnProyecto: true, Leer: leerMapaDato},
		{Nombre: "tablero", Que: "tarjetas por prioridad, estado, componente y dependencia", UnProyecto: true, Leer: leerTableroDato},
		{Nombre: "evolucion", Que: "lo integrado, por versiones y con resumen de lo anterior", UnProyecto: true, Leer: leerTableroDato},
		{Nombre: "equipo", Que: "quién hace qué en cada misión, y qué marcó la revisión", Leer: func(c consultaStudio) (any, error) {
			return c.Pagina.leerEjecucion(), nil
		}},
		{Nombre: "respuestas", Que: "preguntas de los agentes y decisiones", UnProyecto: true, Leer: func(c consultaStudio) (any, error) {
			return leerRespuestas(c.Encargos, time.Now()), nil
		}},
		{Nombre: "ficha", Que: "un ticket en seis vistas: ficha/ID o ficha/ID/VISTA", UnProyecto: true, Leer: leerFichaDato},
	} {
		apuntarDato(d)
	}
}
