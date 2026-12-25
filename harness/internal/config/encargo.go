package config

// Encargo se copia en la propuesta. Cambiar la configuración no cambia lo aprobado.
type Encargo struct {
	Slice       string        `json:"slice"`
	Orquestador AgenteEncargo `json:"orquestador"` // Claude, solo en las misiones
	Constructor AgenteEncargo `json:"constructor"` // Claude
	Revisor     AgenteEncargo `json:"revisor"`     // Claude, en otra sesión y con otro modelo
	Grok        AgenteEncargo `json:"grok"`        // solo si la propuesta lo pide como revisor
	OrquestarS  int           `json:"orquestar_s"`
	ConstruirS  int           `json:"construir_s"`
	ComprobarS  int           `json:"comprobar_s"`
	RevisarS    int           `json:"revisar_s"`
	EsperaS     int           `json:"espera_s"` // tras esperar esto en la cola pasa delante de cualquier prioridad
	ALaVez      int           `json:"a_la_vez"` // encargos en marcha en este proyecto. Se lee al entrar, no de la propuesta
	// Topes por misión, sin tope si faltan. Se leen antes de cada paso, no de la propuesta: subirlos vale para lo ya aprobado.
	TopeUSD float64 `json:"tope_usd,omitempty"`
	TopeMin float64 `json:"tope_min,omitempty"` // minutos de agentes y comprobaciones, sin esperas
}

type AgenteEncargo struct {
	Modelo string   `json:"modelo,omitempty"`
	Args   []string `json:"args,omitempty"`
}

func encargoDefecto() Encargo {
	return Encargo{Slice: "cthulhu.slice", Orquestador: AgenteEncargo{Modelo: "opus"}, Constructor: AgenteEncargo{Modelo: "opus"}, Revisor: AgenteEncargo{Modelo: "sonnet"},
		OrquestarS: 14400, ConstruirS: 1800, ComprobarS: 900, RevisarS: 600, EsperaS: 21600, ALaVez: 2}
}
