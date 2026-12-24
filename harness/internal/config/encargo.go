package config

// Encargo se copia en la propuesta. Cambiar la configuración no cambia lo aprobado.
type Encargo struct {
	Slice       string        `json:"slice"`
	Constructor AgenteEncargo `json:"constructor"` // Claude
	Revisor     AgenteEncargo `json:"revisor"`     // Claude, en otra sesión y con otro modelo
	Grok        AgenteEncargo `json:"grok"`        // solo si la propuesta lo pide como revisor
	ConstruirS  int           `json:"construir_s"`
	ComprobarS  int           `json:"comprobar_s"`
	RevisarS    int           `json:"revisar_s"`
	EsperaS     int           `json:"espera_s"` // tope por etapa esperando turno en la máquina
}

type AgenteEncargo struct {
	Modelo string   `json:"modelo,omitempty"`
	Args   []string `json:"args,omitempty"`
}

func encargoDefecto() Encargo {
	return Encargo{Slice: "cthulhu.slice", Constructor: AgenteEncargo{Modelo: "opus"}, Revisor: AgenteEncargo{Modelo: "sonnet"},
		ConstruirS: 1800, ComprobarS: 900, RevisarS: 600, EsperaS: 21600}
}
