package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"orq/internal/config"
	"orq/internal/recursos"
	"orq/internal/sysinfo"
)

var reglasFreno = config.Recursos{RAMPorAgenteGB: 2, ReservaRAMGB: 2, CPUPorAgente: 1, ReservaCPUs: 1, CargaMax: 1.5, CargaReanudar: 0.85}

// paso mide una carga en 8 núcleos (alto 12, bajo 10,2) a la hora t, como un proceso orq nuevo.
func paso(t *testing.T, dir string, cuando time.Time, carga float64) recursos.Capacidad {
	t.Helper()
	m := sysinfo.Maquina{MemTotalGB: 64, MemDisponibleGB: 30, CPUs: 8, Carga1: carga}
	c, err := calcularConFrenoEn(dir, func() time.Time { return cuando }, reglasFreno, recursos.SinTope, 2, func() (sysinfo.Maquina, error) { return m, nil })
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// Cada orq es un proceso nuevo: el freno pasa de uno a otro por el archivo de state.Dir().
func TestFrenoPersisteEntreProcesos(t *testing.T) {
	dir, t0 := t.TempDir(), time.Now()
	for i, p := range []struct {
		carga float64
		cabe  bool
	}{{11.9, true}, {12.1, false}, {11.5, false}, {10, true}} {
		if c := paso(t, dir, t0.Add(time.Duration(i)*10*time.Second), p.carga); c.Cabe() != p.cabe {
			t.Fatalf("carga %.1f: cabe %v, quiero %v", p.carga, c.Cabe(), p.cabe)
		}
	}
}

// Con tiempos crecientes: justo antes de caducar sigue frenado (y eso refresca el archivo); el
// refresco vale otros cinco minutos; pasado ese plazo sin medir, el freno viejo ya no frena.
func TestFrenoCaducaConTiemposCrecientes(t *testing.T) {
	dir, t0 := t.TempDir(), time.Now()
	casi := frenoCaduca - time.Second
	if paso(t, dir, t0, 12.1).Cabe() {
		t.Fatal("12,1 debe frenar")
	}
	t1 := t0.Add(casi)
	if c := paso(t, dir, t1, 11.5); c.Cabe() {
		t.Fatalf("un segundo antes de caducar sigue frenado: %s", c.Motivo())
	}
	t2 := t1.Add(casi)
	if c := paso(t, dir, t2, 11.5); c.Cabe() {
		t.Fatalf("el refresco de t1 debe valer hasta t1+caducidad: %s", c.Motivo())
	}
	if c := paso(t, dir, t2.Add(frenoCaduca+time.Second), 11.5); !c.Cabe() {
		t.Fatalf("un freno caducado no debe frenar: %s", c.Motivo())
	}
}

// Un freno con fecha futura (el reloj retrocedió) no vale: si valiera, duraría la caducidad más el salto.
func TestFrenoConRelojAtrasadoNoVale(t *testing.T) {
	dir, t0 := t.TempDir(), time.Now()
	paso(t, dir, t0, 12.1)
	if c := paso(t, dir, t0.Add(-time.Hour), 11.5); !c.Cabe() {
		t.Fatalf("freno fechado en el futuro: no debe frenar (%s)", c.Motivo())
	}
	// Y no revive cuando el reloj alcanza esa fecha: se reescribió con la hora buena.
	if c := paso(t, dir, t0.Add(time.Minute), 11.5); !c.Cabe() {
		t.Fatalf("el freno futuro revivió al alcanzarlo el reloj: %s", c.Motivo())
	}
}

// La escritura usa un temporal propio: un .tmp con nombre fijo ocupado (otro proceso a medias) no
// impide guardar el freno, y no quedan temporales.
func TestFrenoSeGuardaConTemporalPropio(t *testing.T) {
	dir, t0 := t.TempDir(), time.Now()
	if err := os.Mkdir(filepath.Join(dir, archivoFreno+".tmp"), 0o700); err != nil {
		t.Fatal(err)
	}
	paso(t, dir, t0, 12.1)
	if c := paso(t, dir, t0.Add(10*time.Second), 11.5); c.Cabe() {
		t.Fatal("el freno no se guardó: 11,5 tras 12,1 debe seguir frenado")
	}
	if tmps := temporales(t, dir); len(tmps) != 0 {
		t.Fatalf("quedaron temporales: %v", tmps)
	}
}

// Si renombrar falla, el temporal se borra.
func TestFrenoLimpiaElTemporalSiFalla(t *testing.T) {
	dir := t.TempDir()
	// El destino es un directorio no vacío: rename falla.
	if err := os.MkdirAll(filepath.Join(dir, archivoFreno, "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := guardarFreno(dir, frenoGuardado{Freno: recursos.Freno{Carga: true}, TS: time.Now()}); err == nil {
		t.Fatal("renombrar sobre un directorio no vacío debe fallar")
	}
	if tmps := temporales(t, dir); len(tmps) != 0 {
		t.Fatalf("quedaron temporales: %v", tmps)
	}
}

func temporales(t *testing.T, dir string) []string {
	t.Helper()
	es, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var tmps []string
	for _, e := range es {
		if strings.HasSuffix(e.Name(), ".tmp") && !e.IsDir() {
			tmps = append(tmps, e.Name())
		}
	}
	return tmps
}

// Medir, leer, decidir y escribir van bajo el candado: mientras otro lo tiene, ni siquiera se mide.
func TestFrenoSerializaConCandado(t *testing.T) {
	dir := t.TempDir()
	soltar, err := tomarCandado(dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	midio := make(chan struct{}, 1)
	listo := make(chan struct{})
	go func() {
		defer close(listo)
		calcularConFrenoEn(dir, time.Now, reglasFreno, recursos.SinTope, 2, func() (sysinfo.Maquina, error) {
			midio <- struct{}{}
			return sysinfo.Maquina{MemTotalGB: 64, MemDisponibleGB: 30, CPUs: 8}, nil
		})
	}()
	select {
	case <-midio:
		t.Fatal("midió sin tener el candado")
	case <-time.After(esperaCandado / 2):
	}
	soltar()
	select {
	case <-listo:
	case <-time.After(5 * time.Second):
		t.Fatal("no terminó tras soltar el candado")
	}
}

// Una medición que vuelve a preguntar por la capacidad (lo hace el Studio al mirar una misión que
// espera) no se queda colgada: la llamada interior decide sin histéresis tras la espera acotada.
func TestFrenoReentranteNoSeCuelga(t *testing.T) {
	dir := t.TempDir()
	m := sysinfo.Maquina{MemTotalGB: 64, MemDisponibleGB: 30, CPUs: 8, Carga1: 13}
	plano := func() (sysinfo.Maquina, error) { return m, nil }
	listo := make(chan recursos.Capacidad, 1)
	go func() {
		c, _ := calcularConFrenoEn(dir, time.Now, reglasFreno, recursos.SinTope, 2, func() (sysinfo.Maquina, error) {
			interior, _ := calcularConFrenoEn(dir, time.Now, reglasFreno, recursos.SinTope, 2, plano)
			if interior.Cabe() {
				t.Errorf("la llamada interior, sin histéresis, sigue frenando con 13: %s", interior.Motivo())
			}
			return m, nil
		})
		listo <- c
	}()
	select {
	case c := <-listo:
		if c.Cabe() {
			t.Fatalf("carga 13 debe frenar: %s", c.Motivo())
		}
	case <-time.After(10 * esperaCandado):
		t.Fatal("interbloqueo: la medición reentrante no terminó")
	}
}
