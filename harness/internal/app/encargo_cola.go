package app

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"orq/internal/config"
	"orq/internal/diario"
	"orq/internal/identidad"
	"orq/internal/limits"
	"orq/internal/orqdir"
	"orq/internal/sysinfo"
)

// La cola no se guarda en ningún sitio: se calcula con los diarios de los encargos. Cada encargo
// aprobado tiene su motor, que pide sitio cada pocos segundos. El sitio es suyo hasta que termina
// o se detiene, también si el motor muere y otro lo releva.
const (
	enCola    = "en cola"
	maxCaidas = 3 // muertes seguidas, sin terminar ninguna etapa en medio
	maxALaVez = 8
)

var prioridades = []string{"alta", "normal", "baja"}

func errPrioridad(p string) error {
	if p != "" && !slices.Contains(prioridades, p) {
		return fmt.Errorf("prioridad %q inválida, usa %s", p, strings.Join(prioridades, ", "))
	}
	return nil
}

// alMargen son los eventos que no cambian por dónde va el encargo. No invalidan lo que un motor
// o quien decide ya habían leído.
func alMargen(paso string) bool { return paso == "prioridad" || paso == "relevo" || paso == "respaldo" }

type cupo struct {
	puesto int
	motivo string // vacío: es su turno
}

// rango ordena la cola. Quien ya esperó demasiado va por delante de cualquier prioridad.
func (e EstadoEncargo) rango(ahora time.Time) int {
	if ahora.Sub(e.espera) >= time.Duration(e.Propuesta.Config.EsperaS)*time.Second {
		return -1
	}
	return slices.Index(prioridades, e.Prioridad)
}

// repartir dice quién espera, en qué puesto y por qué. Un encargo también espera a los que van
// delante en la cola si cambian lo mismo: si no, uno que choca con varios no entraría nunca.
func repartir(todos []EstadoEncargo, aLaVez int, ahora time.Time) map[string]cupo {
	var delante, cola []EstadoEncargo
	for _, e := range todos {
		switch {
		case e.turno:
			delante = append(delante, e)
		case !e.espera.IsZero():
			cola = append(cola, e)
		}
	}
	slices.SortFunc(cola, func(a, b EstadoEncargo) int {
		return cmp.Or(a.rango(ahora)-b.rango(ahora), a.espera.Compare(b.espera), strings.Compare(a.ID, b.ID))
	})
	dentro := len(delante)
	out := map[string]cupo{}
	indice := nuevoIndiceToca()
	for _, d := range delante {
		indice.poner(d)
	}
	for i, e := range cola {
		c := cupo{puesto: i + 1}
		if j := indice.primero(e); j >= 0 {
			c.motivo = choque(e, delante[j:j+1])
		}
		if c.motivo == "" {
			if dentro++; dentro > aLaVez {
				c.motivo = fmt.Sprintf("caben %d a la vez y hay %d por delante", aLaVez, len(delante))
			}
		}
		out[e.ID] = c
		delante = append(delante, e)
		indice.poner(e)
	}
	return out
}

func choque(e EstadoEncargo, delante []EstadoEncargo) string {
	for _, d := range delante {
		if d.ilegible {
			return "el encargo " + d.ID + " está trabajando y no se puede leer qué toca"
		}
		for _, ruta := range e.Propuesta.Toca {
			if incluida(ruta, d.Propuesta.Toca) || slices.ContainsFunc(d.Propuesta.Toca, func(v string) bool { return incluida(v, []string{ruta}) }) {
				estado := "que va delante en la cola"
				if d.turno {
					estado = "que está en marcha"
				}
				return fmt.Sprintf("cambia %s, igual que «%s» (%s), %s", ruta, d.Propuesta.Titulo, d.ID, estado)
			}
		}
	}
	return ""
}

func (s Encargos) aLaVez() (int, error) {
	cfg, err := config.Cargar(s.root)
	if err != nil {
		return 0, err
	}
	if n := cfg.Encargo.ALaVez; n < 1 || n > maxALaVez {
		return 0, fmt.Errorf("encargo.a_la_vez es %d y debe estar entre 1 y %d", n, maxALaVez)
	}
	return cfg.Encargo.ALaVez, nil
}

// lecturasCola cuenta las veces que se leen todos los diarios: con muchos encargos es lo caro.
var lecturasCola atomic.Int64

// todos lee cada encargo una vez. Del que no se puede leer solo se sabe si alguien trabaja en él.
func (s Encargos) todos() ([]EstadoEncargo, error) {
	lecturasCola.Add(1)
	ds, err := os.ReadDir(s.dir(""))
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	var out []EstadoEncargo
	for _, d := range ds {
		if !d.IsDir() || !idEncargo.MatchString(d.Name()) {
			continue
		}
		e, err := s.leer(d.Name())
		if err != nil {
			e = s.danado(d.Name(), err)
		}
		out = append(out, e)
	}
	return out, nil
}

func (s Encargos) danado(id string, motivo error) EstadoEncargo {
	e := EstadoEncargo{ID: id, dir: s.dir(id), Resultado: "bloqueado", Motivo: motivo.Error(), ilegible: true}
	f, err := e.candado(1)
	if err != nil {
		e.turno = true
		return e
	}
	f.Close()
	return e
}

// cabe pregunta a la máquina, sin reservar nada. Devuelve el motivo si ahora no admite otro agente.
func (s Encargos) cabe(e EstadoEncargo) (string, error) {
	var err error
	if s.limits, err = limits.Load(limits.DefaultPath()); err != nil {
		return "", err
	}
	rol := "build"
	if e.mision() && !e.aMano {
		rol = rolOrquestador
	}
	err = s.capacity(RunSpec{Role: rol})
	var lleno sinCupo
	if errors.As(err, &lleno) {
		return "la máquina está ocupada: " + strings.TrimPrefix(lleno.Error(), "refused capacity: "), nil
	}
	return "", err
}

// ponerCola completa lo que ve una persona: el puesto y por qué espera, de todos o de uno solo.
func (s Encargos) ponerCola(lista []EstadoEncargo, solo string) {
	if !slices.ContainsFunc(lista, func(e EstadoEncargo) bool { return !e.espera.IsZero() }) {
		return
	}
	n, errConfig := s.aLaVez()
	cupos := repartir(lista, n, time.Now())
	for i := range lista {
		e := &lista[i]
		c, espera := cupos[e.ID]
		if !espera || solo != "" && solo != e.ID {
			continue
		}
		e.Puesto = c.puesto
		if e.SeRetoma { // su motor cayó: eso es lo primero que hay que saber
			continue
		}
		motivo, err := c.motivo, errConfig
		if motivo == "" && err == nil {
			if motivo, err = s.cabe(*e); motivo == "" && err == nil {
				motivo = s.cede(*e, enMarcha(lista))
			}
		}
		if err != nil {
			motivo = "motivo desconocido, no se pudo calcular: " + err.Error()
		}
		e.Resultado, e.Motivo = enCola, cmp.Or(motivo, "es su turno, entra en unos segundos")
	}
}

// entrar da sitio al encargo si le toca. Un solo candado para todo el proyecto: dos motores no
// pueden ver el mismo hueco.
func (s Encargos) entrar(e *EstadoEncargo) (bool, error) {
	soltar, err := orqdir.Candado(filepath.Join(s.root, ".orq", "cola"))
	if err != nil {
		return false, err
	}
	defer soltar()
	// Primero lo barato: su propio diario y la proyección de la vuelta. Solo quien puede entrar
	// lee todos los diarios otra vez y calcula los choques al momento.
	yo, err := s.leer(e.ID)
	if err != nil {
		return false, fmt.Errorf("no se pudo leer el encargo %s", e.ID)
	}
	*e = yo
	switch {
	case e.definitivo:
		return false, errors.New("encargo cerrado (" + e.Resultado + ") mientras esperaba")
	case e.turno:
		return true, nil
	case e.espera.IsZero():
		return false, errors.New("el encargo no está en la cola")
	}
	n, err := s.aLaVez()
	if err != nil {
		return false, err
	}
	puede, todos, err := s.candidato(e.ID, n, time.Now())
	if err != nil || !puede {
		return false, err
	}
	if todos == nil {
		if todos, err = s.todos(); err != nil {
			return false, err
		}
	}
	i := slices.IndexFunc(todos, func(v EstadoEncargo) bool { return v.ID == e.ID })
	if i < 0 || todos[i].ilegible {
		return false, fmt.Errorf("no se pudo leer el encargo %s", e.ID)
	}
	*e = todos[i]
	if e.definitivo || e.turno || e.espera.IsZero() || repartir(todos, n, time.Now())[e.ID].motivo != "" {
		return e.turno, nil
	}
	if ocupada, err := s.cabe(*e); err != nil || ocupada != "" {
		return false, err
	}
	if s.cede(*e, enMarcha(todos)) != "" {
		return false, nil
	}
	err = e.anotar(diario.Evento{Paso: "entrar"})
	return err == nil, err
}

func (s Encargos) esperarSitio(e *EstadoEncargo) error {
	for !e.turno {
		dentro, err := s.entrar(e)
		if err != nil && !errors.Is(err, errCambio) {
			return err
		}
		if !dentro {
			time.Sleep(s.pausa / 5)
		}
	}
	return nil
}

// alMargenDe anota sin molestar a quien esté trabajando en el encargo.
func (s Encargos) alMargenDe(id string, v diario.Evento) (EstadoEncargo, error) {
	for i := 0; ; i++ {
		e, err := s.leer(id)
		if err == nil {
			err = e.anotar(v)
		}
		if !errors.Is(err, errCambio) || i == 20 {
			return e, err
		}
	}
}

func (s Encargos) CambiarPrioridad(id, prioridad string) error {
	if prioridad == "" {
		return errors.New("falta la prioridad: " + strings.Join(prioridades, ", "))
	}
	if err := errPrioridad(prioridad); err != nil {
		return err
	}
	e, err := s.leer(id)
	if err != nil {
		return err
	}
	if e.definitivo {
		return fmt.Errorf("ya está cerrado (%s)", e.Resultado)
	}
	_, err = s.alMargenDe(id, diario.Evento{Paso: "prioridad", A: prioridad})
	return err
}

// Cola es lo que ocupa sitio ahora y lo que espera, por orden.
type Cola struct {
	ALaVez     int             `json:"a_la_vez"`
	EnMarcha   []EstadoEncargo `json:"en_marcha"`
	Esperan    []EstadoEncargo `json:"esperan"`
	Ilegibles  []string        `json:"ilegibles,omitempty"`
	Detenidos  int             `json:"detenidos"` // esperan al responsable, no a la cola
	SinAprobar int             `json:"sin_aprobar"`
}

func (s Encargos) Cola() (Cola, error) {
	c := Cola{EnMarcha: []EstadoEncargo{}, Esperan: []EstadoEncargo{}}
	var err error
	if c.ALaVez, err = s.aLaVez(); err != nil {
		return c, err
	}
	lista, err := s.Listar()
	if err != nil {
		return c, err
	}
	for _, e := range lista {
		switch {
		case e.ilegible:
			c.Ilegibles = append(c.Ilegibles, e.ID)
		case e.turno:
			c.EnMarcha = append(c.EnMarcha, e)
		case e.Puesto > 0:
			c.Esperan = append(c.Esperan, e)
		case e.Resultado == "propuesto":
			c.SinAprobar++
		case e.Resultado == "bloqueado" && !e.definitivo:
			c.Detenidos++
		}
	}
	slices.SortFunc(c.Esperan, func(a, b EstadoEncargo) int { return a.Puesto - b.Puesto })
	return c, nil
}

// sinMotor dice qué hay que volver a lanzar de un encargo aprobado que tiene sitio o lo espera.
// Un motor muerto suelta su candado al instante, y uno lento lo conserva: no hay plazo que adivinar.
func (s Encargos) sinMotor(e EstadoEncargo) []string {
	if e.ilegible || e.definitivo || !e.turno && e.espera.IsZero() {
		return nil
	}
	enPaso := e.Resultado == "en_curso" || e.Resultado == esperandoTurno
	if !enPaso && time.Since(e.ultimo) < s.pausa {
		return nil // está por arrancar
	}
	var faltan []string
	dirigida := e.mision() && !e.aMano
	if dirigida && !s.dirigida(e) {
		faltan = append(faltan, "dirigir")
	}
	if e.Etapa == "decidir" || e.Etapa == "preparar" && dirigida {
		return faltan // eso lo hace el propio motor del orquestador
	}
	if f, err := e.candado(1); err == nil {
		f.Close()
		faltan = append(faltan, "ejecutar")
	}
	return faltan
}

// Reanudar vuelve a lanzar lo aprobado que se quedó sin motor, por ejemplo al reiniciar la VM.
// Si systemd se adelanta, el segundo motor encuentra el candado tomado y se va sin hacer nada.
func (s Encargos) Reanudar(ids ...string) ([]string, error) {
	if os.Getenv("ORQ_ROL") != "" && !soyOrquestador() {
		return nil, nil
	}
	todos, err := s.todos()
	if err != nil {
		return nil, err
	}
	var hechos []string
	var fallos error
	for _, e := range todos {
		if len(ids) > 0 && !slices.Contains(ids, e.ID) {
			continue
		}
		modos := s.sinMotor(e)
		if len(modos) == 0 {
			continue
		}
		err := limitesListos()
		for _, modo := range modos {
			if err == nil {
				err = s.lanzar(e, modo)
			}
		}
		if err != nil {
			fallos = errors.Join(fallos, fmt.Errorf("%s: %w", e.ID, err))
			continue
		}
		hechos = append(hechos, e.ID)
	}
	return hechos, fallos
}

// recuperar sigue donde murió el motor anterior. Quien llama tiene el candado, así que ya no existe.
func (s Encargos) recuperar(e *EstadoEncargo) error {
	if e.caidas+1 >= maxCaidas {
		return s.parar(e, fmt.Errorf("el motor se interrumpió %d veces seguidas en %s", maxCaidas, e.Etapa))
	}
	if err := s.retomar(e.ID, porMotor); err != nil {
		return s.parar(e, fmt.Errorf("el motor se interrumpió en %s y no se puede retomar solo: %w", e.Etapa, err))
	}
	var err error
	*e, err = s.leer(e.ID)
	return err
}

// parar deja el encargo detenido, con su motivo, y libera el sitio. No borra nada.
func (s Encargos) parar(e *EstadoEncargo, motivo error) error {
	actual, err := s.leer(e.ID)
	if err != nil {
		return errors.Join(motivo, err)
	}
	if !actual.definitivo && actual.Resultado != "bloqueado" {
		err = actual.anotar(diario.Evento{Paso: "detener", Detalle: motivo.Error()})
	}
	*e = actual
	return errors.Join(motivo, err)
}

// corrida es el lanzamiento de la etapa actual.
func (s Encargos) corrida(e EstadoEncargo) (recordedRun, bool) {
	runs, err := s.readRuns()
	if err != nil {
		return recordedRun{}, false
	}
	i := slices.IndexFunc(runs, func(r recordedRun) bool { return e.esPaso(r) && r.start.Intento == e.intento })
	if i < 0 {
		return recordedRun{}, false
	}
	return runs[i], true
}

// murio dice si al agente lo mató algo de fuera. En la comprobación solo cuentan SIGKILL y SIGTERM: las
// demás señales pueden ser un fallo del propio programa, y eso hay que corregirlo.
func (s Encargos) murio(e EstadoEncargo, rol string, code int) bool {
	r, ok := s.corrida(e)
	if !ok || r.end == nil {
		return false
	}
	if signal := dataInt(r.end.Datos, "signal"); rol == "exam" {
		return signal == 9 || signal == 15
	}
	return code > 128
}

func apagado(err error) bool {
	return errors.Is(err, errRunInterrupted) || errors.Is(err, errHeavyInterrupted)
}

// soltarHuerfanos detiene lo que quede de una etapa cuyo motor murió: nadie recogería su resultado.
func (s Encargos) soltarHuerfanos(e EstadoEncargo, runs []recordedRun) error {
	for _, r := range runs {
		if !e.esPaso(r) || r.end != nil || sysinfo.Vivo(r.supervisor()) {
			continue
		}
		if sysinfo.Vivo(r.agent()) {
			if err := s.stopRecorded(r); err != nil {
				return err
			}
			continue
		}
		if r.scope() == "" {
			continue
		}
		quedan, err := sysinfo.MiembrosCgroup(r.scope())
		if err == nil && len(quedan) > 0 {
			err = stopRunTree(r.agent(), r.scope(), 9)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func avisoRetoma() string {
	return "Se retoma solo en segundos o, si se reinició la VM, al escribir a Claude en el proyecto. Para hacerlo ya, " + identidad.Comando() + " encargo reanudar"
}
