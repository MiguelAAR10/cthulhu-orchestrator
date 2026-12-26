package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"orq/internal/config"
	"orq/internal/gate"
	"orq/internal/identidad"
	"orq/internal/limits"
	"orq/internal/recursos"
	"orq/internal/state"
	"orq/internal/sysinfo"
)

// Medir son las dos lecturas del sistema que deciden un lanzamiento. Se reemplazan en pruebas.
type Medir struct {
	Maquina func() (sysinfo.Maquina, error)
	Vivos   func(l limits.Limits) ([]sysinfo.Proc, error)
}

// MedirReal lee /proc.
func MedirReal() Medir {
	return Medir{
		Maquina: sysinfo.LeerMaquina,
		Vivos: func(l limits.Limits) ([]sysinfo.Proc, error) {
			procs, err := sysinfo.ListProcs()
			return sysinfo.Workers(procs, l.WorkerProcessName, EsWorkerContable()), err
		},
	}
}

// EsWorkerContable is the predicate that counts workers for max_workers. orq2 counts only its own
// clones (gate.EsWorkerPropio); orq keeps the 1.0.0 rule (gate.IsWorker: any linked worktree).
func EsWorkerContable() func(cwd string) bool {
	if identidad.EsOrq2() {
		return gate.EsWorkerPropio
	}
	return gate.IsWorker
}

// Capacidad mide la máquina y aplica las reglas de recursos de la configuración.
// Sin medición no hay número: el error lo decide quien llama (un lanzamiento se niega).
func Capacidad(cfg config.Config, l limits.Limits, m Medir) (recursos.Capacidad, []sysinfo.Proc, error) {
	vivos, err := m.Vivos(l)
	if err != nil {
		return recursos.Capacidad{}, nil, fmt.Errorf("no se pudo contar workers: %w", err)
	}
	c, err := calcularConFreno(cfg.Recursos, l.TopeWorkers(), len(vivos), m.Maquina)
	return c, vivos, err
}

// CapacidadPara es la consulta del gate: con vivos ya contados, ¿cabe uno más en el proyecto de root?
// Devuelve "" si cabe o el motivo si no.
func CapacidadPara(root string, l limits.Limits, vivos int, m Medir) (string, error) {
	cfg, err := config.Cargar(root)
	if err != nil {
		return "", err
	}
	c, err := calcularConFreno(cfg.Recursos, l.TopeWorkers(), vivos, m.Maquina)
	if err != nil {
		return "", err
	}
	if !c.Cabe() {
		return c.Motivo(), nil
	}
	return "", nil
}

// El freno de carga/PSI tiene histéresis y cada orq es un proceso nuevo: el estado anterior vive en un
// archivo pequeño en state.Dir(). Se escribe solo al cambiar (o para refrescarlo mientras sigue echado)
// y caduca: un freno de hace más de frenoCaduca, o con fecha futura (reloj atrasado), no dice nada de
// la carga de ahora. Un candado (flock) sobre un archivo estable serializa medir, leer, decidir y
// escribir, para que un proceso con una medición vieja no pise la decisión de otro.
const (
	archivoFreno  = "recursos-freno.json"
	candadoFreno  = "recursos-freno.lock"
	frenoCaduca   = 5 * time.Minute
	frenoRefresca = time.Minute
	esperaCandado = time.Second // medir /proc tarda milisegundos; más es un candado retenido
)

type frenoGuardado struct {
	recursos.Freno
	TS time.Time `json:"ts"`
}

func leerFreno(dir string) (frenoGuardado, bool) {
	var f frenoGuardado
	raw, err := os.ReadFile(filepath.Join(dir, archivoFreno))
	if err != nil || json.Unmarshal(raw, &f) != nil {
		return f, false
	}
	return f, true
}

// guardarFreno publica el estado de forma atómica: temporal propio en el mismo directorio, cerrar y
// renombrar. Si algo falla, el temporal se borra.
func guardarFreno(dir string, f frenoGuardado) error {
	raw, err := json.Marshal(f)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, archivoFreno+".*.tmp")
	if err != nil {
		return err
	}
	_, err = tmp.Write(raw)
	if errC := tmp.Close(); err == nil {
		err = errC
	}
	if err == nil {
		err = os.Rename(tmp.Name(), filepath.Join(dir, archivoFreno))
	}
	if err != nil {
		os.Remove(tmp.Name())
	}
	return err
}

// tomarCandado espera hasta `espera` por el flock exclusivo del freno. La espera es acotada: si el
// candado ya lo tiene este mismo proceso más arriba en la pila (una medición que vuelve a preguntar
// por la capacidad), esperar sin límite sería un interbloqueo.
func tomarCandado(dir string, espera time.Duration) (func(), error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(dir, candadoFreno), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	limite := time.Now().Add(espera)
	for {
		err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			break
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) || time.Now().After(limite) {
			f.Close()
			return nil, fmt.Errorf("candado del freno: %w", err)
		}
		time.Sleep(10 * time.Millisecond)
	}
	return func() { syscall.Flock(int(f.Fd()), syscall.LOCK_UN); f.Close() }, nil
}

// calcularConFreno mide la máquina y aplica las reglas sabiendo qué frenaba antes, y guarda el nuevo
// estado. Sin candado o sin poder guardar no se niega ni concede nada: se decide sin histéresis.
func calcularConFreno(r config.Recursos, tope, vivos int, medir func() (sysinfo.Maquina, error)) (recursos.Capacidad, error) {
	return calcularConFrenoEn(state.Dir(), time.Now, r, tope, vivos, medir)
}

func calcularConFrenoEn(dir string, ahora func() time.Time, r config.Recursos, tope, vivos int, medir func() (sysinfo.Maquina, error)) (recursos.Capacidad, error) {
	soltar, errCandado := tomarCandado(dir, esperaCandado)
	if errCandado == nil {
		defer soltar()
	}
	m, err := medir()
	if err != nil {
		return recursos.Capacidad{}, err
	}
	if errCandado != nil {
		return recursos.Calcular(r, tope, vivos, m), nil
	}
	t := ahora()
	f, hay := leerFreno(dir)
	edad := t.Sub(f.TS)
	vigente := hay && edad >= 0 && edad < frenoCaduca
	var antes recursos.Freno
	if vigente {
		antes = f.Freno
	}
	c := recursos.CalcularDesde(r, tope, vivos, m, antes)
	// Un archivo caducado o con fecha futura se reescribe: si no, volvería a valer cuando el reloj lo alcance.
	if c.Freno != antes || c.Freno.Echado() && edad > frenoRefresca || hay && !vigente {
		_ = guardarFreno(dir, frenoGuardado{Freno: c.Freno, TS: t})
	}
	return c, nil
}
