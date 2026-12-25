package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"orq/internal/diario"
	"orq/internal/orqdir"
)

// Con muchos encargos esperando, cada motor que pide sitio no puede releer todos los diarios. Una
// proyección compartida dice quién podría entrar. Es solo un filtro: quien sale candidato lo
// comprueba todo otra vez, leído en ese momento, antes de entrar. Si la proyección está vieja,
// alguien espera una vuelta más; nunca entran dos que chocan.
const vidaProyeccion = 2 * time.Second

type proyeccionCola struct {
	Version    string          `json:"version"`
	Hecha      time.Time       `json:"hecha"`
	ALaVez     int             `json:"a_la_vez"`
	Candidatos map[string]bool `json:"candidatos"` // los que esperan; true si nada les impide entrar
}

func rutaVersionCola(orq string) string { return filepath.Join(orq, "cola-version") }
func (s Encargos) rutaProyeccion() string {
	return filepath.Join(s.root, ".orq", "cola-proyeccion.json")
}

// marcarCola cambia la versión: lo que se proyectó antes ya no vale. La llama quien escribe un diario.
func marcarCola(orq string) {
	_ = orqdir.WriteAtomic(rutaVersionCola(orq), []byte(diario.NuevaOp()))
}

func (s Encargos) versionCola() string {
	raw, err := os.ReadFile(rutaVersionCola(filepath.Join(s.root, ".orq")))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(raw))
}

// candidato dice, con la proyección vigente, si el encargo podría entrar. Si no hay una vigente la
// calcula, una sola vez para todos los que piden sitio en esta vuelta. Se llama con el candado de
// la cola. Devuelve también lo leído si tuvo que leerlo, para no leerlo dos veces.
func (s Encargos) candidato(id string, aLaVez int, ahora time.Time) (bool, []EstadoEncargo, error) {
	version := s.versionCola()
	if raw, err := os.ReadFile(s.rutaProyeccion()); err == nil && version != "" {
		var p proyeccionCola
		if json.Unmarshal(raw, &p) == nil && p.Version == version && p.ALaVez == aLaVez && ahora.Sub(p.Hecha) < vidaProyeccion && !ahora.Before(p.Hecha) {
			if puede, esta := p.Candidatos[id]; esta {
				return puede, nil, nil
			}
		}
	}
	todos, err := s.todos() // la versión se leyó antes: lo que cambie mientras, invalida esta
	if err != nil {
		return false, nil, err
	}
	p := proyeccionCola{Version: version, Hecha: ahora, ALaVez: aLaVez, Candidatos: map[string]bool{}}
	for i, c := range repartir(todos, aLaVez, ahora) {
		p.Candidatos[i] = c.motivo == ""
	}
	if version != "" {
		if raw, err := json.Marshal(p); err == nil {
			_ = orqdir.WriteAtomic(s.rutaProyeccion(), raw)
		}
	}
	return p.Candidatos[id], todos, nil
}

// indiceToca responde en qué encargo de los de delante choca uno nuevo sin recorrerlos todos.
type indiceToca struct {
	exacta   map[string]int // ruta → primer encargo que la toca
	debajo   map[string]int // carpeta → primer encargo que toca algo dentro de ella
	ilegible int            // primer encargo ilegible, -1 si no hay
	n        int
}

func nuevoIndiceToca() *indiceToca {
	return &indiceToca{exacta: map[string]int{}, debajo: map[string]int{}, ilegible: -1}
}

func padres(ruta string) []string {
	var out []string
	for i := strings.LastIndexByte(ruta, '/'); i > 0; i = strings.LastIndexByte(ruta[:i], '/') {
		out = append(out, ruta[:i])
	}
	return out
}

func (x *indiceToca) poner(e EstadoEncargo) {
	i := x.n
	x.n++
	if e.ilegible && x.ilegible < 0 {
		x.ilegible = i
	}
	primero := func(m map[string]int, k string) {
		if _, ok := m[k]; !ok {
			m[k] = i
		}
	}
	for _, r := range e.Propuesta.Toca {
		primero(x.exacta, r)
		for _, p := range padres(r) {
			primero(x.debajo, p)
		}
	}
}

// primero da el índice del primer encargo de delante que choca con e o no se puede leer, o -1.
// Es lo mismo que recorrer delante en orden con incluida, en las dos direcciones.
func (x *indiceToca) primero(e EstadoEncargo) int {
	mejor := x.ilegible
	mira := func(m map[string]int, k string) {
		if i, ok := m[k]; ok && (mejor < 0 || i < mejor) {
			mejor = i
		}
	}
	for _, r := range e.Propuesta.Toca {
		mira(x.exacta, r)
		mira(x.debajo, r)
		for _, p := range padres(r) {
			mira(x.exacta, p)
		}
	}
	return mejor
}
