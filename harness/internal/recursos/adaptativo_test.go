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
	frenado := false
	for _, paso := range []struct {
		carga float64
		cabe  bool
	}{{11.9, true}, {12.1, false}, {11.5, false}, {10, true}} {
		c := CalcularDesde(adaptativas, SinTope, 2, maquina8(paso.carga), frenado)
		if c.Cabe() != paso.cabe {
			t.Fatalf("carga %.1f (frenado antes %v): cabe %v, quiero %v (%s)", paso.carga, frenado, c.Cabe(), paso.cabe, c.Motivo())
		}
		frenado = c.Frenado
	}
}

func TestHisteresisDiceCuandoVuelve(t *testing.T) {
	c := CalcularDesde(adaptativas, SinTope, 2, maquina8(11.5), true)
	if c.Limita != LimitaCarga || !c.Histeresis {
		t.Fatalf("limita %q histéresis %v", c.Limita, c.Histeresis)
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
