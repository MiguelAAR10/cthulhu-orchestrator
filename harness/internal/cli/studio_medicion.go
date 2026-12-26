package cli

import "orq/internal/app"

// medicionStudio son los minutos tuyos por misión aceptada. Sin cifra, Studio dice «desconocido».
type medicionStudio struct {
	Aceptadas  int      `json:"aceptadas"`
	Propios    *float64 `json:"minutos_propios_por_aceptada"`
	Totales    *float64 `json:"minutos_totales_por_aceptada"`
	SinAsignar int      `json:"mensajes_sin_asignar"`
	SinSaber   int      `json:"sin_saber"` // misiones cuya aceptación no se pudo leer: la cifra es «al menos»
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
			return medicionDe(p.Resumen), nil
		}})
}

// medicionDe pasa el resumen a lo que lee Studio, sin perder las misiones que no se pudieron leer.
func medicionDe(r app.ResumenMedicion) medicionStudio {
	return medicionStudio{r.Aceptadas, r.MinutosPropiosPorAceptada, r.MinutosTotalesPorAceptada, r.SinAsignar, r.SinSaber, false}
}
