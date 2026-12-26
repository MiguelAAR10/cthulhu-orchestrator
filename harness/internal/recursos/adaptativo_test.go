package recursos

import (
	"strings"
	"testing"

	"orq/internal/config"
	"orq/internal/sysinfo"
)

// 8 núcleos y carga_max 1,5: alto 12 de carga total, bajo 12·0,85 = 10,2.
var adaptativas = config.Recursos{RAMPorAgenteGB: 2, ReservaRAMGB: 2, CPUPorAgente: 1, ReservaCPUs: 1, CargaMax: 1.5, CargaReanudar: 0.85, PSIMemoriaMax: 10}

func maquina8(carga float64) sysinfo.Maquina {
	return sysinfo.Maquina{MemTotalGB: 64, MemDisponibleGB: 30, CPUs: 8, Carga1: carga}
}

// Sin histéresis, 11,5 (bajo el alto) volvía a admitir justo después de frenar con 12,1.
func TestHisteresisNoOscila(t *testing.T) {
	frenado := Freno{}
	for _, paso := range []struct {
		carga float64
		cabe  bool
	}{{11.9, true}, {12.1, false}, {11.5, false}, {10, true}} {
		c := CalcularDesde(adaptativas, SinTope, 2, maquina8(paso.carga), frenado)
		if c.Cabe() != paso.cabe {
			t.Fatalf("carga %.1f (frenado antes %v): cabe %v, quiero %v (%s)", paso.carga, frenado, c.Cabe(), paso.cabe, c.Motivo())
		}
		frenado = c.Freno
	}
}

func TestHisteresisDiceCuandoVuelve(t *testing.T) {
	c := CalcularDesde(adaptativas, SinTope, 2, maquina8(11.5), Freno{Carga: true})
	if c.Limita != LimitaCarga || !c.Freno.Carga || c.Freno.PSI {
		t.Fatalf("limita %q freno %+v", c.Limita, c.Freno)
	}
	for _, want := range []string{"histéresis", "baje de 10.2", "carga_reanudar"} {
		if !strings.Contains(c.Motivo(), want) {
			t.Errorf("el motivo no dice %q: %s", want, c.Motivo())
		}
	}
}

func TestPresionDeMemoriaFrenaConCargaBaja(t *testing.T) {
	m := maquina8(3)
	m.Presion = sysinfo.Presion{Disponible: true, Memoria: 25}
	c := Calcular(adaptativas, SinTope, 2, m)
	if c.Cabe() || c.Limita != LimitaPSI {
		t.Fatalf("PSI memoria 25%% > 10%%: cabe %v limita %q", c.Cabe(), c.Limita)
	}
	if !strings.Contains(c.Motivo(), "presión de memoria") || !strings.Contains(c.Motivo(), "baje de 8.5%") {
		t.Errorf("motivo: %s", c.Motivo())
	}
	// Sin PSI en el kernel, la misma máquina admite y lo dice.
	m.Presion = sysinfo.Presion{}
	c = Calcular(adaptativas, SinTope, 2, m)
	if !c.Cabe() || !strings.Contains(c.Resumen(), "PSI no disponible") {
		t.Fatalf("sin PSI: cabe %v · %s", c.Cabe(), c.Resumen())
	}
}

func TestMotivosDicenCuandoSeVuelveAAdmitir(t *testing.T) {
	for _, c := range []Capacidad{
		Calcular(adaptativas, SinTope, 2, sysinfo.Maquina{MemTotalGB: 8, MemDisponibleGB: 3, CPUs: 8}),
		Calcular(adaptativas, SinTope, 7, maquina8(0)),
		Calcular(adaptativas, 2, 2, maquina8(0)),
	} {
		if c.Cabe() || !strings.Contains(c.Motivo(), "Se volverá a admitir") {
			t.Errorf("limita %s: %s", c.Limita, c.Motivo())
		}
	}
}

// En la igualdad con el umbral bajo el freno sigue echado: «se suelta al bajar de», no «al llegar a».
func TestIgualdadConElUmbralBajoNoSuelta(t *testing.T) {
	r := adaptativas
	bajoCarga := float64(8) * r.CargaMax * r.CargaReanudar // mismas operaciones que el código
	if c := CalcularDesde(r, SinTope, 2, maquina8(bajoCarga), Freno{Carga: true}); c.Cabe() || !c.Freno.Carga {
		t.Errorf("carga = umbral bajo %v con freno echado: debe seguir frenado (%s)", bajoCarga, c.Motivo())
	}
	m := maquina8(0)
	m.Presion = sysinfo.Presion{Disponible: true, Memoria: r.PSIMemoriaMax * r.CargaReanudar}
	if c := CalcularDesde(r, SinTope, 2, m, Freno{PSI: true}); c.Cabe() || !c.Freno.PSI {
		t.Errorf("PSI = umbral bajo %v con freno echado: debe seguir frenado (%s)", m.Presion.Memoria, c.Motivo())
	}
}

// Cada señal lleva su histéresis: un freno previo por PSI no mantiene frenada la carga, y con las dos
// a la vez el motivo explica las dos.
func TestHisteresisPorSenal(t *testing.T) {
	m := maquina8(11.5) // entre bajo (10,2) y alto (12)
	m.Presion = sysinfo.Presion{Disponible: true, Memoria: 0}
	if c := CalcularDesde(adaptativas, SinTope, 2, m, Freno{PSI: true}); !c.Cabe() {
		t.Fatalf("la PSI bajó a 0 y la carga nunca pasó el alto: debe admitir (%s)", c.Motivo())
	}
	m.Presion.Memoria = 25
	c := CalcularDesde(adaptativas, SinTope, 2, m, Freno{Carga: true})
	if c.Cabe() || c.Limita != LimitaCargaPSI || c.Freno != (Freno{Carga: true, PSI: true}) {
		t.Fatalf("carga en histéresis y PSI 25%%: limita %q freno %+v", c.Limita, c.Freno)
	}
	for _, want := range []string{"histéresis: el freno sigue echado", "baje de 10.2", "25.0%", "por encima de 10.0%", "baje de 8.5%"} {
		if !strings.Contains(c.Motivo(), want) {
			t.Errorf("el motivo no dice %q: %s", want, c.Motivo())
		}
	}
	if strings.Contains(c.Motivo(), "supera el umbral alto") {
		t.Errorf("la carga 11,5 no supera el alto 12: %s", c.Motivo())
	}
}

// La promesa de readmisión cuenta cuántos deben terminar y reconoce la capacidad cero.
func TestReadmisionCuentaAgentes(t *testing.T) {
	if c := Calcular(adaptativas, 2, 5, maquina8(0)); !strings.Contains(c.Motivo(), "cuando terminen 4 agentes") {
		t.Errorf("5 vivos y tope 2: %s", c.Motivo())
	}
	uno := sysinfo.Maquina{MemTotalGB: 64, MemDisponibleGB: 30, CPUs: 1}
	if c := Calcular(adaptativas, SinTope, 0, uno); c.Cabe() || !strings.Contains(c.Motivo(), "capacidad efectiva es 0") {
		t.Errorf("un núcleo y reserva de uno: %s", c.Motivo())
	}
	if c := Calcular(adaptativas, 0, 0, maquina8(0)); !strings.Contains(c.Motivo(), "capacidad efectiva es 0") {
		t.Errorf("max_workers 0: %s", c.Motivo())
	}
	if c := Calcular(adaptativas, SinTope, 7, maquina8(0)); !strings.Contains(c.Motivo(), "cuando termine 1 agente") {
		t.Errorf("7 vivos y CPU 7: %s", c.Motivo())
	}
}
