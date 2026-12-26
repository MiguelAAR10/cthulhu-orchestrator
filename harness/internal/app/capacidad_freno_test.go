package app

import (
	"testing"
	"time"

	"orq/internal/config"
	"orq/internal/recursos"
	"orq/internal/sysinfo"
)

// Cada orq es un proceso nuevo: el freno pasa de uno a otro por el archivo de state.Dir().
func TestFrenoPersisteEntreProcesos(t *testing.T) {
	dir, t0 := t.TempDir(), time.Now()
	r := config.Recursos{RAMPorAgenteGB: 2, ReservaRAMGB: 2, CPUPorAgente: 1, ReservaCPUs: 1, CargaMax: 1.5, CargaReanudar: 0.85}
	for i, paso := range []struct {
		carga float64
		cabe  bool
	}{{11.9, true}, {12.1, false}, {11.5, false}, {10, true}} {
		m := sysinfo.Maquina{MemTotalGB: 64, MemDisponibleGB: 30, CPUs: 8, Carga1: paso.carga}
		if c := calcularConFrenoEn(dir, t0.Add(time.Duration(i)*10*time.Second), r, recursos.SinTope, 2, m); c.Cabe() != paso.cabe {
			t.Fatalf("carga %.1f: cabe %v, quiero %v", paso.carga, c.Cabe(), paso.cabe)
		}
	}
	// Un freno viejo no dice nada de ahora.
	m := sysinfo.Maquina{MemTotalGB: 64, MemDisponibleGB: 30, CPUs: 8, Carga1: 12.1}
	calcularConFrenoEn(dir, t0, r, recursos.SinTope, 2, m)
	m.Carga1 = 11.5
	if c := calcularConFrenoEn(dir, t0.Add(frenoCaduca+time.Second), r, recursos.SinTope, 2, m); !c.Cabe() {
		t.Fatalf("un freno caducado no debe frenar: %s", c.Motivo())
	}
}
