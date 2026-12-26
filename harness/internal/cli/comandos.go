package cli

// comandos es la tabla de lo que orq despacha: cada comando con sus subcomandos (nil si no tiene).
// No cambia ningún comportamiento: la usan las pruebas para que guías y skills solo nombren lo que existe.
var comandos = map[string][]string{
	"gate": nil, "watch": nil, "status": nil, "halt": nil, "init": nil, "check": nil, "fase": nil,
	"contexto": nil, "doc": nil, "doctor": nil, "up": nil, "relevo": nil, "alinear": nil, "metricas": nil,
	"pausar": nil, "reanudar": nil, "version": nil, "--skill": nil,
	"update":     nil,                   // orq2 only; under orq it stays an unknown command
	"pendientes": nil, "despachar": nil, // orq2 only; under orq they stay unknown commands
	"producto":      nil,
	"workflow":      {"route", "business", "start", "brain", "studio", "next", "drive"},
	"modelos":       nil,
	"encargo":       {"proponer", "aprobar", "ver", "esperar", "continuar", "cola", "prioridad", "reanudar", "plan", "renovar", "descartar"}, // orq2 only
	"entrada":       {"github", "linear"},                                                                                                    // orq2 only
	"mision":        {"lanzar", "comprobar", "ver", "esperar", "retomar", "cancelar"},                                                        // orq2 only
	"publicar":      {"preparar", "aprobar", "ver"},                                                                                          // orq2 only
	"proyecto":      {"alta", "lista", "ver", "baja"},                                                                                        // orq2 only
	"cola":          nil,                                                                                                                     // orq2 only
	"hook":          {"prompt", "instalar"},                                                                                                  // orq2 only
	"brain":         {"crear", "anotar", "ver", "buscar", "adoptar", "retirar", "subir", "extraer", "resumen", "impacto", "vincular"},        // orq2 only
	"studio":        nil,                                                                                                                     // orq2 only
	"calidad":       {"detectar", "guardar", "ver"},                                                                                          // orq2 only
	"arquitectura":  nil,                                                                                                                     // orq2 only
	"tablero":       nil,                                                                                                                     // orq2 only
	"hoy":           nil,                                                                                                                     // orq2 only
	"diagnostico":   nil,                                                                                                                     // orq2 only
	"medir":         nil,                                                                                                                     // orq2 only
	"limpiar":       {"aplicar"},                                                                                                             // orq2 only
	"ejecucion":     nil,                                                                                                                     // orq2 only
	"servicio":      {"instalar", "ver", "quitar", "reanudar"},                                                                               // orq2 only
	"retomar":       nil,                                                                                                                     // orq2 only
	"avisos":        {"visto"},                                                                                                               // orq2 only
	"ticket":        {"check", "canvas"},
	"historia":      {"abrir", "pausar", "reanudar"},
	"config":        {"ver"},
	"skills":        {"fijar", "verificar", "lista", "comprobar", "ver", "proponer", "adoptar", "retirar", "uso"},
	"msg":           {"send", "reconciliar", "leer"},
	"mem":           {"add", "ver", "compactar"},
	"integraciones": nil,
	"cuentas":       nil,                            // orq2 only
	"equipo":        {"proponer", "aprobar", "ver"}, // orq2 only
	"ficha":         nil, "respuestas": nil,         // orq2 only
	"slice": {"abrir", "tomar", "alcance", "verificar", "ruta", "rehuella", "reabrir", "reintentar", "cerrar",
		"lanzar", "examen", "podar", "juntar", "contrato", "decidir", "tarjeta", "aprobar", "recibo", "estado"},
	"sesion":   {"ver", "abrir", "cerrar", "reenviar"},
	"plan":     {"cargar", "ver", "hecha", "soltar", "revisar", "debatido"},
	"aprender": {"ver", "add", "confirmar", "refutar", "promover"},
	"sandbox":  {"selftest", "exec", "corpus"},
	"vida":     {"registrar", "cerrar", "ver", "arranque", "vigilar"},
	"builder":  {"run", "perfil"}, // orq2 only
	"deliver":  nil,               // orq2 only
	"run":      {"list", "cancel", "answer"},
	"skill":    {"eval", "notas", "comparar", "atena", "orquestador", "planificador", "astra", "scout", "worker", "verificador"},

	"demo":                nil,                                              // orq2 only
	"revisar-instalacion": nil,                                              // orq2 only
	"mapa":                {"c4", "proponer", "ver", "adoptar", "vincular"}, // orq2 only
	"codigo":              {"quien-llama", "pruebas"},                       // orq2 only
}

// removidos son flags que ya no existen: ninguna guía ni skill de orq2 los ofrece.
var removidos = []string{"--en-sitio", "--aislado"}
