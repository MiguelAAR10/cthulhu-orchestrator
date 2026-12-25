package cli

import "orq/internal/app"

// Los datos del taller: con qué habla Cthulhu, qué saben hacer los agentes y qué espera al
// responsable. Solo se leen con el turno de Studio, así que la memoria no necesita candado.
var memoriaIntegraciones = integracionesStudio{}

func init() {
	apuntarDato(datoStudio{Nombre: "integraciones", Que: "con qué habla Cthulhu, qué lee, qué escribe y qué falta", UnProyecto: true, Leer: func(c consultaStudio) (any, error) {
		return memoriaIntegraciones.leer(c.Ctx, c.Encargos), nil
	}})
	apuntarDato(datoStudio{Nombre: "skills", Que: "skills en uso, propuestas y con problemas, y quién usó cuáles", UnProyecto: true, Leer: func(c consultaStudio) (any, error) {
		v := c.Pagina.verSkills()
		uso, err := leerUsoSkills(c.Proyecto(), c.Encargos)
		if err != nil {
			v.Errores = append(v.Errores, "Uso de skills: "+err.Error())
		} else {
			v.Uso = &uso
		}
		return v, nil
	}})
	apuntarDato(datoStudio{Nombre: "avisos", Que: "lo que te necesita en todos tus proyectos", Leer: func(consultaStudio) (any, error) {
		return app.Avisos(), nil
	}})
}
