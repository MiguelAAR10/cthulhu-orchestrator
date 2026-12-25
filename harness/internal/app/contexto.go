package app

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"sync/atomic"
	"syscall"
	"time"

	"orq/internal/config"
	"orq/internal/sysinfo"
)

// Contexto es lo que ocupa una sesión de Claude. Un puntero nulo es «desconocido», nunca cero.
type Contexto struct {
	Tokens  *int64 `json:"tokens"`
	Ventana *int64 `json:"ventana"`
	Limite  *int64 `json:"limite"` // desde el que se renueva
	Pasado  bool   `json:"pasado"`
	Modelo  string `json:"modelo,omitempty"`
}

type usoTokens struct {
	Entrada  *int64 `json:"input_tokens"`
	Leida    *int64 `json:"cache_read_input_tokens"`
	Guardada *int64 `json:"cache_creation_input_tokens"`
}

func (u *usoTokens) total() *int64 {
	if u == nil || u.Entrada == nil || u.Leida == nil || u.Guardada == nil {
		return nil
	}
	n := *u.Entrada + *u.Leida + *u.Guardada
	if n <= 0 {
		return nil
	}
	return &n
}

// contextoDeLinea entiende la conversación guardada, `--output-format stream-json` y el resultado final
// de `json`. El segundo valor dice si la línea habla del contexto de la sesión principal.
func contextoDeLinea(linea []byte) (Contexto, bool) {
	var f struct {
		Tipo    string `json:"type"`
		Subtipo string `json:"subtype"`
		Lateral bool   `json:"isSidechain"`
		Padre   string `json:"parent_tool_use_id"`
		Mensaje struct {
			Modelo string     `json:"model"`
			Uso    *usoTokens `json:"usage"`
		} `json:"message"`
		Uso struct {
			Peticiones []usoTokens `json:"iterations"` // el total de fuera suma todas las de la sesión
		} `json:"usage"`
		Modelos map[string]struct {
			Ventana int64 `json:"contextWindow"`
		} `json:"modelUsage"`
	}
	if !bytes.Contains(linea, []byte(`"usage"`)) && !bytes.Contains(linea, []byte(`compact_boundary`)) || json.Unmarshal(linea, &f) != nil {
		return Contexto{}, false
	}
	switch {
	case f.Tipo == "system" && f.Subtipo == "compact_boundary":
		return Contexto{}, true // se resumió: lo anterior ya no vale y lo nuevo aún no se sabe
	case f.Tipo == "assistant" && !f.Lateral && f.Padre == "" && f.Mensaje.Modelo != "<synthetic>": // ese es un aviso de Claude Code
		return Contexto{Tokens: f.Mensaje.Uso.total(), Modelo: f.Mensaje.Modelo}, true
	case f.Tipo == "result" && len(f.Uso.Peticiones) > 0:
		c := Contexto{Tokens: f.Uso.Peticiones[len(f.Uso.Peticiones)-1].total()}
		if len(f.Modelos) == 1 { // con varios no se sabe cuál fue el último
			for modelo, m := range f.Modelos {
				c.Modelo = modelo
				if m.Ventana > 0 {
					c.Ventana = &m.Ventana
				}
			}
		}
		return c, true
	}
	return Contexto{}, false
}

// ultimoContexto lee desde el final: una conversación puede pesar cientos de megas.
func ultimoContexto(path string) Contexto {
	f, err := os.Open(path)
	if err != nil {
		return Contexto{}
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return Contexto{}
	}
	for n := int64(1 << 20); ; n *= 8 {
		n = min(n, fi.Size())
		cola := make([]byte, n)
		if _, err = io.ReadFull(io.NewSectionReader(f, fi.Size()-n, n), cola); err != nil {
			return Contexto{}
		}
		lineas := bytes.Split(cola, []byte("\n"))
		for i := len(lineas) - 1; i >= 0; i-- { // la primera puede venir cortada: entonces no es JSON
			if c, ok := contextoDeLinea(lineas[i]); ok {
				return c
			}
		}
		if n == fi.Size() {
			return Contexto{}
		}
	}
}

func reglaContexto(raiz string) config.Contexto {
	cfg, err := config.Cargar(raiz)
	if err != nil { // una configuración rota no quita el límite
		return config.Defecto().Contexto
	}
	return cfg.Contexto
}

// medirContexto aplica la regla del proyecto a la última cifra que conste en ese archivo.
func (s runStore) medirContexto(path string) Contexto {
	return medirContexto(reglaContexto(s.root), path)
}

func medirContexto(regla config.Contexto, path string) Contexto {
	c := ultimoContexto(path)
	var ventana int64
	if v := regla.Ventanas[c.Modelo]; v > 0 {
		ventana = v
	} else if c.Ventana != nil {
		ventana = *c.Ventana
	} else {
		ventana = regla.Ventana(c.Modelo)
	}
	c.Ventana = nil
	if ventana > 0 {
		c.Ventana = &ventana
	}
	if limite := regla.Limite(ventana); limite > 0 {
		c.Limite = &limite
		c.Pasado = c.Tokens != nil && *c.Tokens >= limite
	}
	return c
}

// anotarContexto deja en el registro del lanzamiento cómo terminó la sesión. Lo desconocido no se escribe.
func anotarContexto(datos map[string]any, c Contexto, renovada bool) {
	if c.Tokens != nil {
		datos["contexto"] = c
	}
	if renovada {
		datos["renovada"] = true
	}
}

// contextoDe lee el de un lanzamiento: el que quedó escrito o, si sigue vivo, el de su log.
func (s Encargos) contextoDe(r recordedRun) *Contexto {
	c := Contexto{}
	switch {
	case r.start.Actor != "claude":
		if dataString(r.start, "role") == "exam" {
			return nil // no es un modelo
		}
	case r.end == nil:
		if log := dataString(r.start, "log"); relativeTo(log, s.dir("")) {
			c = s.medirContexto(log)
		}
	default:
		if raw, err := json.Marshal(r.end.Datos["contexto"]); err == nil {
			_ = json.Unmarshal(raw, &c)
		}
	}
	return &c
}

const plazoCierre = 20 * time.Second // para que Claude cierre solo y deje escrito lo que gastó

// puntoSeguro dice si a ese orquestador le toca renovarse ahora. Si es así devuelve cómo soltar el
// candado del encargo: mientras se tenga, nadie puede elegir ni ejecutar un paso.
//
// Solo cuenta entre dos pasos y si esta sesión ya eligió alguno. Así cada renovación deja trabajo
// hecho: una sesión que nace por encima del límite no se cambia por otra igual sin haber avanzado.
func (s Encargos) puntoSeguro(id string, desde time.Time, log string) func() {
	entrePasos := func() (EstadoEncargo, bool) {
		e, err := s.leer(id)
		n := len(e.Decisiones)
		return e, err == nil && !e.definitivo && e.Etapa == "decidir" && e.Resultado == porDecidir && n > 0 && e.Decisiones[n-1].Cuando.After(desde)
	}
	e, ok := entrePasos()
	if !ok || !s.medirContexto(log).Pasado {
		return nil
	}
	f, err := e.candado(1)
	if err != nil {
		return nil
	}
	if _, ok = entrePasos(); !ok { // pudo elegir otro justo antes del candado
		f.Close()
		return nil
	}
	return func() { f.Close() }
}

// vigilarContexto cierra al orquestador cuando se llena. Primero se lo pide con SIGINT, como Ctrl+C.
func (s Encargos) vigilarContexto(id, log string, renovar *atomic.Bool) func(sysinfo.ProcesoID, <-chan struct{}, func()) {
	return func(agente sysinfo.ProcesoID, fin <-chan struct{}, cortar func()) {
		desde := time.Now()
		for {
			select {
			case <-fin:
				return
			case <-time.After(max(s.pausa/5, 20*time.Millisecond)):
			}
			soltar := s.puntoSeguro(id, desde, log)
			if soltar == nil {
				continue
			}
			defer soltar()
			renovar.Store(true)
			_ = sysinfo.Senalar(agente, syscall.SIGINT)
			select {
			case <-fin:
			case <-time.After(plazoCierre):
				cortar()
				<-fin
			}
			return
		}
	}
}

// renovarHuerfano hace lo mismo con uno que perdió a su motor y sigue trabajando.
func (s Encargos) renovarHuerfano(id string, r recordedRun) error {
	log := dataString(r.start, "log")
	soltar := s.puntoSeguro(id, r.start.TS, log)
	if soltar == nil {
		return nil
	}
	defer soltar()
	_ = sysinfo.Senalar(r.agent(), syscall.SIGINT)
	for limite := time.Now().Add(plazoCierre); sysinfo.Vivo(r.agent()) && time.Now().Before(limite); {
		time.Sleep(runPoll)
	}
	if sysinfo.Vivo(r.agent()) {
		if err := s.stopRecorded(r); err != nil {
			return err
		}
	}
	fin := runEvent(r.start, "fin", "ok")
	fin.Datos = map[string]any{"ticket": dataString(r.start, "ticket"), "released": true}
	anotarContexto(fin.Datos, s.medirContexto(log), true)
	return s.noteUnlessRecorded(fin)
}

func (r recordedRun) renovada() bool { return r.end != nil && r.end.Datos["renovada"] == true }
