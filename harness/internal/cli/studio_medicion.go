package cli

import "orq/internal/app"

// medicionStudio son los minutos tuyos por misión aceptada. Sin cifra, Studio dice «desconocido».
type medicionStudio struct {
	Aceptadas  int      `json:"aceptadas"`
	Propios    *float64 `json:"minutos_propios_por_aceptada"`
	Totales    *float64 `json:"minutos_totales_por_aceptada"`
	SinAsignar int      `json:"mensajes_sin_asignar"`
	Ejemplo    bool     `json:"datos_de_ejemplo,omitempty"`
}

func init() {
	apuntarDato(datoStudio{Nombre: "medicion", Que: "minutos tuyos por misión aceptada: solo los suyos y repartiendo también lo fallido y lo sin asignar", UnProyecto: true,
		Leer: func(c consultaStudio) (any, error) {
			if app.EsEjemplo(c.Encargos.Raiz()) { // el ejemplo no se mide: nadie trabajó ahí
				return medicionStudio{Ejemplo: true}, nil
			}
			p, err := c.Encargos.Medicion()
			if err != nil {
				return nil, err
			}
			r := p.Resumen
			return medicionStudio{r.Aceptadas, r.MinutosPropiosPorAceptada, r.MinutosTotalesPorAceptada, r.SinAsignar, false}, nil
		}})
}
