package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"orq/internal/config"
	"orq/internal/identidad"
)

// Texto dice el consumo de un modelo en una línea, igual en la terminal y en Studio.
func (c ConsumoModelo) Texto() string {
	usd := "coste desconocido"
	if c.USD != nil {
		usd = fmt.Sprintf("%.4f USD", *c.USD)
	}
	return fmt.Sprintf("%s: %d tokens de entrada, %d de salida, %s", c.Modelo, c.Entrada, c.Salida, usd)
}

// consumoTexto es lo que enseña Studio. Vacío significa que nadie lo dejó escrito.
func consumoTexto(cs []ConsumoModelo, parcial bool) []string {
	var out []string
	for _, c := range cs {
		out = append(out, c.Texto())
	}
	if parcial && len(out) > 0 {
		out = append(out, "Es parcial: falta el de algún agente, cortado o aún sin terminar.")
	}
	return out
}

// dentroDelTope para la misión antes de un paso si ya llegó al tope de gasto o de tiempo. No corta
// a quien trabaja. Solo cuenta lo que consta: un agente cortado o aún abierto no dejó su gasto.
func (s Encargos) dentroDelTope(e EstadoEncargo) error {
	if e.Etapa == "preparar" || e.Etapa == "entregar" || e.Etapa == "aprobar" || slices.Equal(e.opciones(), []string{"entregar"}) {
		return nil // no gastan: lo ya terminado se entrega
	}
	cfg, err := config.Cargar(s.root)
	if err != nil {
		return err
	}
	usd, minutos := cfg.Encargo.TopeUSD, cfg.Encargo.TopeMin
	if !(usd >= 0 && minutos >= 0) || math.IsInf(usd, 0) || math.IsInf(minutos, 0) {
		return errors.New("encargo.tope_usd y encargo.tope_min deben ser números desde 0, sin tope si son 0")
	}
	if usd == 0 && minutos == 0 {
		return nil
	}
	seguir := fmt.Sprintf("Para seguir, sube encargo.%%s en %s y usa %s encargo continuar %s", config.RutaProyecto(s.root), identidad.Comando(), e.ID)
	if usd > 0 {
		gastado := gastoConocido(e.dir)
		if gastado >= usd {
			return fmt.Errorf("tope de gasto: van al menos %.4g USD de %.4g. No se empezó el siguiente paso. "+seguir, gastado, usd, "tope_usd")
		}
	}
	if minutos > 0 {
		var m MedicionMision
		if err = (medidor{Encargos: s, ahora: time.Now()}).tiempos(&m, e); err != nil {
			return err
		}
		van := 0.0
		for _, v := range []*float64{m.AgentesMin, m.ComprobarMin} {
			if v != nil {
				van += *v
			}
		}
		if van >= minutos {
			return fmt.Errorf("tope de tiempo: van al menos %.3g minutos de trabajo de %.3g. No se empezó el siguiente paso. "+seguir, van, minutos, "tope_min")
		}
	}
	return nil
}

func gastoConocido(dir string) float64 {
	cs, _ := consumo(dir, 0)
	total := 0.0
	for _, c := range cs {
		if c.USD != nil {
			total += *c.USD
		}
	}
	return total
}

// conPresupuesto limita la sesión del orquestador a lo que queda del tope. Dura toda la misión y su
// gasto no se sabe hasta que acaba: sin esto, el tope no lo vería. Si lo agota, Dirigir para la misión.
func (s Encargos) conPresupuesto(e EstadoEncargo, comando []string) ([]string, error) {
	cfg, err := config.Cargar(s.root)
	if err != nil || cfg.Encargo.TopeUSD <= 0 || slices.Equal(e.opciones(), []string{"entregar"}) {
		return comando, err
	}
	queda := max(cfg.Encargo.TopeUSD-gastoConocido(e.dir), 0.0001)
	const opcion = "--max-budget-usd="
	comando = slices.Clone(comando)
	for i, arg := range comando {
		if v, ok := strings.CutPrefix(arg, opcion); ok {
			if propio, err := strconv.ParseFloat(v, 64); err != nil || propio > queda {
				comando[i] = opcion + strconv.FormatFloat(queda, 'f', 4, 64)
			}
			return comando, nil
		}
	}
	return append(comando, opcion+strconv.FormatFloat(queda, 'f', 4, 64)), nil
}

// respuestaLog da el final legible del log de un agente: su respuesta si terminó en JSON.
func respuestaLog(path string) string {
	cola := colaLog(path)
	raw, err := os.ReadFile(path)
	if err != nil || len(raw) > 8<<20 {
		return cola
	}
	raw = bytes.TrimSpace(raw)
	raw = raw[bytes.LastIndexByte(raw, '\n')+1:]
	var sobre struct {
		Tipo  string `json:"type"`
		Texto string `json:"result"`
	}
	if json.Unmarshal(raw, &sobre) == nil && sobre.Tipo == "result" && strings.TrimSpace(sobre.Texto) != "" {
		return strings.TrimSpace(sobre.Texto)
	}
	return cola
}
