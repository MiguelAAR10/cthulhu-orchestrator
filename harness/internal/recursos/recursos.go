// Package recursos decide cuántos agentes caben en la máquina ahora mismo.
//
//	capacidad = mínimo de: el tope configurado (max_workers), lo que deja la RAM y lo que deja la CPU
//
// La RAM se mira sobre la memoria disponible, que ya descuenta a los agentes que corren; la CPU,
// sobre los núcleos menos la reserva. Además hay un freno: con la máquina cargada o con presión de
// memoria (PSI) no se lanza nada nuevo. El freno tiene histéresis: se echa al cruzar el umbral alto
// y solo se suelta al bajar del bajo (carga_max·carga_reanudar), para que una carga que ronda el
// umbral no cambie la decisión en cada medición.
package recursos

import (
	"fmt"
	"math"

	"orq/internal/config"
	"orq/internal/limits"
	"orq/internal/sysinfo"
)

// Capacidad es el resultado y de dónde sale, para poder explicarlo.
type Capacidad struct {
	Tope      int    // agentes que pueden estar vivos a la vez, ahora
	Vivos     int    // agentes vivos al medir
	PorConfig int    // max_workers
	PorRAM    int    // vivos + los que caben en la memoria disponible menos la reserva
	PorCPU    int    // los que caben en los núcleos menos la reserva
	Limita    string // max_workers | RAM | CPU | carga | psi_memoria | carga y psi_memoria
	Freno     Freno  // qué señales frenan ahora; quien llama lo guarda para la próxima medición
	Maquina   sysinfo.Maquina
	Reglas    config.Recursos
}

// Freno dice qué señal tiene el freno echado. Cada una lleva su propia histéresis: que una se
// echara antes no mantiene frenada a la otra.
type Freno struct {
	Carga bool `json:"carga"`
	PSI   bool `json:"psi"`
}

// Echado dice si alguna señal frena.
func (f Freno) Echado() bool { return f.Carga || f.PSI }

// Limita del freno.
const (
	LimitaCarga    = "carga"
	LimitaPSI      = "psi_memoria"
	LimitaCargaPSI = "carga y psi_memoria"
)

// reanudar es la fracción efectiva: fuera de (0,1] vale la de defecto.
func (c Capacidad) reanudar() float64 {
	if f := c.Reglas.CargaReanudar; f > 0 && f <= 1 {
		return f
	}
	return 0.85
}

// umbrales de carga total (no por núcleo): alto para frenar, bajo para soltar.
func (c Capacidad) umbralesCarga() (alto, bajo float64) {
	alto = float64(c.Maquina.CPUs) * c.Reglas.CargaMax
	return alto, alto * c.reanudar()
}

// umbralesPSI en % de tiempo: alto para frenar, bajo para soltar.
func (c Capacidad) umbralesPSI() (alto, bajo float64) {
	alto = c.Reglas.PSIMemoriaMax
	return alto, alto * c.reanudar()
}

// psiActiva dice si la presión de memoria cuenta: el kernel la da y la regla no está apagada.
func (c Capacidad) psiActiva() bool {
	return c.Maquina.Presion.Disponible && c.Reglas.PSIMemoriaMax > 0
}

// frena aplica la histéresis a una señal: se echa por encima del alto y, echada, se mantiene
// mientras no baje del bajo (en la igualdad sigue echada).
func frena(valor, alto, bajo float64, antes bool) bool {
	return valor > alto || antes && valor >= bajo
}

// Calcular aplica las reglas a una medición.
// SinTope: sin max_workers (orq2), el tope por cabeza no existe y decide la máquina.
const SinTope = limits.SinTope

func Calcular(r config.Recursos, maxWorkers, vivos int, m sysinfo.Maquina) Capacidad {
	return CalcularDesde(r, maxWorkers, vivos, m, Freno{})
}

// CalcularDesde es Calcular sabiendo qué señales frenaban en la medición anterior (histéresis).
func CalcularDesde(r config.Recursos, maxWorkers, vivos int, m sysinfo.Maquina, antes Freno) Capacidad {
	c := Capacidad{Vivos: vivos, PorConfig: maxWorkers, Maquina: m, Reglas: r}
	libres := math.Floor((m.MemDisponibleGB - r.ReservaRAMGB) / r.RAMPorAgenteGB)
	c.PorRAM = vivos + int(math.Max(0, libres))
	c.PorCPU = int(math.Max(0, math.Floor((float64(m.CPUs)-r.ReservaCPUs)/r.CPUPorAgente)))
	c.Tope, c.Limita = c.PorConfig, "max_workers"
	if maxWorkers == SinTope {
		c.Tope, c.Limita = math.MaxInt, ""
	}
	if c.PorRAM < c.Tope {
		c.Tope, c.Limita = c.PorRAM, "RAM"
	}
	if c.PorCPU < c.Tope {
		c.Tope, c.Limita = c.PorCPU, "CPU"
	}
	// Freno: lo que corre se queda, pero no entra nadie más.
	alto, bajo := c.umbralesCarga()
	c.Freno.Carga = frena(m.Carga1, alto, bajo, antes.Carga)
	if c.psiActiva() {
		alto, bajo := c.umbralesPSI()
		c.Freno.PSI = frena(m.Presion.Memoria, alto, bajo, antes.PSI)
	}
	if c.Freno.Echado() && vivos < c.Tope {
		c.Tope = vivos
		switch {
		case c.Freno.Carga && c.Freno.PSI:
			c.Limita = LimitaCargaPSI
		case c.Freno.Carga:
			c.Limita = LimitaCarga
		default:
			c.Limita = LimitaPSI
		}
	}
	if c.Tope < 0 {
		c.Tope = 0
	}
	return c
}

// Cabe dice si se puede lanzar un agente más.
func (c Capacidad) Cabe() bool { return c.Vivos < c.Tope }

// cuandoTerminen dice qué hace falta para que quepa uno más bajo un tope fijo: que terminen
// vivos-tope+1 agentes, o nada sirve si el tope es 0.
func (c Capacidad) cuandoTerminen(tope int, ajuste string) string {
	if tope <= 0 {
		return "La capacidad efectiva es 0: no se admitirá a nadie aunque terminen todos; ajusta " + ajuste
	}
	n := c.Vivos - tope + 1
	if n == 1 {
		return "Se volverá a admitir cuando termine 1 agente"
	}
	return fmt.Sprintf("Se volverá a admitir cuando terminen %d agentes", n)
}

// motivoCarga y motivoPSI explican una señal del freno y cuándo se suelta.
func (c Capacidad) motivoCarga() string {
	m, r := c.Maquina, c.Reglas
	alto, bajo := c.umbralesCarga()
	estado := "supera el umbral alto"
	if m.Carga1 <= alto {
		estado = "ya bajó del umbral alto pero no del bajo (histéresis: el freno sigue echado)"
	}
	return fmt.Sprintf("carga %.1f en %d núcleos (%.2f por núcleo) %s de %.2f por núcleo (%.1f en total, recursos.carga_max). Se soltará cuando la carga baje de %.1f (%.2f por núcleo, recursos.carga_reanudar %.2f)",
		m.Carga1, m.CPUs, m.Carga1/float64(m.CPUs), estado, r.CargaMax, alto, bajo, bajo/float64(m.CPUs), c.reanudar())
}

func (c Capacidad) motivoPSI() string {
	alto, bajo := c.umbralesPSI()
	estado := "por encima de"
	if c.Maquina.Presion.Memoria <= alto {
		estado = "ya no por encima, pero sin bajar del umbral bajo (histéresis), de"
	}
	return fmt.Sprintf("las tareas esperaron memoria el %.1f%% del tiempo en los últimos 10 s, %s %.1f%% (recursos.psi_memoria_max). Se soltará cuando baje de %.1f%%",
		c.Maquina.Presion.Memoria, estado, alto, bajo)
}

// Motivo explica por qué no cabe otro agente, con el número que lo decide y cómo cambiarlo.
func (c Capacidad) Motivo() string {
	m, r := c.Maquina, c.Reglas
	switch c.Limita {
	case "RAM":
		cuando := fmt.Sprintf("Se volverá a admitir con %.1f GB disponibles", r.ReservaRAMGB+r.RAMPorAgenteGB)
		if m.MemTotalGB > 0 && m.MemTotalGB < r.ReservaRAMGB+r.RAMPorAgenteGB {
			cuando = "La capacidad efectiva es 0: ni con la máquina vacía cabe un agente"
		}
		return fmt.Sprintf("no cabe otro agente por RAM: hay %.1f GB disponibles de %.1f, se reservan %.1f GB y cada agente presupuesta %.1f GB (caben %d, vivos %d). %s. Cierra sesiones o ajusta recursos.ram_por_agente_gb / recursos.reserva_ram_gb en `orq config ver`",
			m.MemDisponibleGB, m.MemTotalGB, r.ReservaRAMGB, r.RAMPorAgenteGB, c.PorRAM, c.Vivos, cuando)
	case "CPU":
		return fmt.Sprintf("no cabe otro agente por CPU: %d núcleos, se reservan %.1f y cada agente presupuesta %.1f (caben %d, vivos %d). %s. Ajusta recursos.cpu_por_agente / recursos.reserva_cpus en `orq config ver`",
			m.CPUs, r.ReservaCPUs, r.CPUPorAgente, c.PorCPU, c.Vivos, c.cuandoTerminen(c.PorCPU, "recursos.cpu_por_agente / recursos.reserva_cpus"))
	case LimitaCarga:
		return "no se lanza con la máquina cargada: " + c.motivoCarga()
	case LimitaPSI:
		return "no se lanza con presión de memoria (PSI): " + c.motivoPSI()
	case LimitaCargaPSI:
		return "no se lanza con la máquina cargada y con presión de memoria (PSI); hacen falta las dos sueltas. Carga: " + c.motivoCarga() + ". PSI: " + c.motivoPSI()
	}
	return fmt.Sprintf("hay %d worker(s) vivos y el tope es %d (max_workers en limits.json). %s",
		c.Vivos, c.PorConfig, c.cuandoTerminen(c.PorConfig, "max_workers en limits.json"))
}

// Resumen es una línea para `orq status`.
func (c Capacidad) Resumen() string {
	tope := "sin tope"
	if c.PorConfig != SinTope {
		tope = fmt.Sprint(c.PorConfig)
	}
	return fmt.Sprintf("%d agentes a la vez (limita %s): max_workers %s · RAM %d · CPU %d · %s", c.Tope, c.Limita, tope, c.PorRAM, c.PorCPU, c.PSI())
}

// PSI describe la presión de memoria medida, o «PSI no disponible» si el kernel no la da.
func (c Capacidad) PSI() string {
	if !c.Maquina.Presion.Disponible {
		return "PSI no disponible"
	}
	return fmt.Sprintf("PSI memoria %.1f%%", c.Maquina.Presion.Memoria)
}
