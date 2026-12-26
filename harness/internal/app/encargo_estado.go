package app

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"orq/internal/diario"
	"orq/internal/identidad"
	"orq/internal/orqdir"
	"orq/internal/sysinfo"
)

const esperandoTurno = "esperando turno"

type EstadoEncargo struct {
	ID            string           `json:"id"`
	Propuesta     propuestaEncargo `json:"propuesta"`
	Huella        string           `json:"huella"`
	Etapa         string           `json:"etapa"`
	Resultado     string           `json:"resultado"`
	Motivo        string           `json:"motivo"`
	Rama          string           `json:"rama"`
	Carpeta       string           `json:"carpeta"`
	Commit        string           `json:"commit"`
	Comprobacion  string           `json:"comprobacion"`
	Veredicto     string           `json:"veredicto"`
	Informe       string           `json:"informe"`
	HuellaInforme string           `json:"huella_informe,omitempty"`
	Log           string           `json:"log,omitempty"`
	Duraciones    []string         `json:"duraciones"`
	Decisiones    []Decision       `json:"decisiones,omitempty"`
	Aprobacion    *Aprobacion      `json:"aprobacion,omitempty"`
	Apartado      []string         `json:"trabajo_apartado,omitempty"`
	Prioridad     string           `json:"prioridad"`
	Puesto        int              `json:"puesto,omitempty"`         // en la cola, desde 1
	SeRetoma      bool             `json:"se_retoma_solo,omitempty"` // se quedó sin motor y Cthulhu lo relanza
	Calidad       calidadEncargo   `json:"calidad"`
	SinComprobar  int              `json:"sin_comprobar,omitempty"` // reglas y criterios entregados sin evidencia
	// RespaldoEnUso es el proveedor que revisa porque la cuenta del revisor del equipo cayó.
	RespaldoEnUso   string `json:"respaldo_en_uso,omitempty"`
	dir, correccion string
	intento         int
	inicio, ultimo  time.Time
	definitivo      bool
	eventos         int            // cuántos lleva el diario, la revisión que ve quien decide
	fallos          map[string]int // seguidos, por etapa de una misión
	pasos           int
	indicaciones    string
	espera          time.Time // desde cuándo pide sitio, cero si no lo pide
	turno           bool      // ocupa sitio
	aMano           bool      // el paso lo eligió una persona, no un orquestador
	caidas, relevos int       // muertes seguidas, de quien ejecuta y de quien dirige
	ilegible        bool
}

// Decision es un paso que eligió el orquestador, con su porqué.
type Decision struct {
	Cuando time.Time `json:"cuando"`
	Paso   string    `json:"paso"`
	Motivo string    `json:"motivo"`
}

// Aprobacion conserva el sí tal como lo dio el responsable.
type Aprobacion struct {
	Cuando  time.Time `json:"cuando"`
	Via     string    `json:"via"`
	Mensaje string    `json:"mensaje,omitempty"`
}

func (e EstadoEncargo) mision() bool { return e.Propuesta.Ruta == rutaMision }

func (e EstadoEncargo) Tarjeta() string {
	return fmt.Sprintf("Encargo %s · %s\n%s", e.ID, e.Huella[:12], e.Propuesta.Tarjeta())
}

func (s Encargos) leer(id string) (EstadoEncargo, error) {
	var e EstadoEncargo
	if !idEncargo.MatchString(id) {
		return e, errors.New("ID de encargo inválido")
	}
	dir := s.dir(id)
	if real, err := filepath.EvalSymlinks(dir); err != nil || real != dir {
		return e, fmt.Errorf("encargo %s ausente o ruta insegura", id)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "propuesta.json"))
	if err != nil {
		return e, err
	}
	e = EstadoEncargo{ID: id, dir: dir, Rama: "encargo/" + id, Carpeta: filepath.Join(dir, "trabajo"), Informe: filepath.Join(dir, "informe.md"), Huella: huellaEncargo(id, raw)}
	if err = json.Unmarshal(raw, &e.Propuesta); err != nil {
		return e, err
	}
	if p := e.Propuesta.Proyecto; p != nil && p.Ruta != s.root {
		// Ni se enseña ni ocupa sitio: su tarjeta es de otro proyecto.
		return EstadoEncargo{ID: id, dir: dir}, errors.New("este encargo se propuso en otra carpeta, no pertenece a este proyecto")
	}
	e.Prioridad = cmp.Or(e.Propuesta.Prioridad, "normal")
	eventos, err := diario.Leer(diario.Ruta(dir))
	if err != nil {
		return e, err
	}
	if len(eventos) == 0 {
		return e, errors.New("sin propuesta registrada")
	}
	for _, v := range eventos {
		if v.Tipo != "encargo" || v.Op != e.Huella {
			return e, errors.New("huella obsoleta, vuelve a proponer el encargo")
		}
		if err = e.aplicar(v); err != nil {
			return e, err
		}
	}
	e.SinComprobar = len(e.sinRespaldo())
	return e, nil
}

// Solo se proyectan transiciones del diario del motor. Una etapa iniciada
// sin fin no equivale a un fallo confirmado ni autoriza otro intento.
func (e *EstadoEncargo) aplicar(v diario.Evento) error {
	if err := e.transicion(v); err != nil {
		return err
	}
	if e.definitivo || e.Resultado == "bloqueado" {
		e.turno, e.espera = false, time.Time{}
	}
	if v.Paso == "fin" && e.aMano && e.Resultado == porDecidir {
		e.turno = false // nadie asegura que haya un siguiente paso
	}
	return nil
}

func (e *EstadoEncargo) transicion(v diario.Evento) error {
	invalido := fmt.Errorf("transición de encargo inválida en %s (%s)", e.Etapa, v.Paso)
	if v.Paso == "descartar" { // lo único que admite algo ya cerrado. La hora de la entrega no cambia
		if v.De != e.Etapa || e.Resultado != "entregado" || strings.TrimSpace(v.Detalle) == "" {
			return invalido
		}
		e.eventos++
		e.Resultado, e.Motivo = descartado, v.Detalle
		return nil
	}
	if v.De != e.Etapa || e.definitivo {
		return invalido
	}
	if alMargen(v.Paso) {
		if e.Etapa == "" || v.Paso == "prioridad" && !slices.Contains(prioridades, v.A) {
			return invalido
		}
		switch v.Paso {
		case "prioridad":
			e.Prioridad = v.A
		case "respaldo":
			if v.A == "" || v.A != e.Propuesta.RespaldoRevisor || e.RespaldoEnUso != "" {
				return invalido
			}
			e.RespaldoEnUso = v.A
		default:
			e.relevos++
		}
		return nil
	}
	e.ultimo = v.TS
	e.eventos++
	if ref := dataString(v, "apartado"); ref != "" {
		e.Apartado = append(e.Apartado, ref)
	}
	switch v.Paso {
	case "proponer":
		if e.Etapa != "" {
			return invalido
		}
		e.Etapa, e.Resultado = "aprobar", "propuesto"
	case "aprobar":
		if e.Resultado != "propuesto" {
			return invalido
		}
		e.Etapa, e.Resultado, e.espera = "preparar", "aprobado", v.TS
		e.Aprobacion = &Aprobacion{v.TS, cmp.Or(dataString(v, "via"), "terminal"), v.Detalle}
	case "entrar":
		if e.turno || e.espera.IsZero() {
			return invalido
		}
		e.Duraciones = append(e.Duraciones, "en cola "+v.TS.Sub(e.espera).Round(time.Millisecond).String())
		e.turno, e.espera = true, time.Time{}
	case "detener":
		if e.Etapa == "" || e.Etapa == "aprobar" || v.Detalle == "" {
			return invalido
		}
		e.inicio, e.Resultado, e.Motivo, e.HuellaInforme = time.Time{}, "bloqueado", v.Detalle, dataString(v, "informe")
	case "elegir":
		if !slices.Contains(e.opciones(), v.A) {
			return invalido
		}
		e.Etapa, e.Resultado, e.Motivo, e.indicaciones = v.A, "aprobado", "", dataString(v, "indicaciones")
		e.pasos++
		e.aMano, e.caidas, e.relevos = v.Datos["a_mano"] == true, 0, 0
		if !e.turno {
			e.espera = v.TS
		}
		e.Decisiones = append(e.Decisiones, Decision{v.TS, v.A, v.Detalle})
	case "cancelar":
		if e.Etapa == "" {
			return invalido
		}
		e.inicio, e.Resultado, e.Motivo, e.definitivo = time.Time{}, "cancelado", v.Detalle, true
	case "inicio":
		if e.Etapa == "aprobar" || e.Etapa == "" || !e.inicio.IsZero() {
			return invalido
		}
		e.inicio, e.espera = v.TS, time.Time{}
		e.intento++
		e.Resultado, e.Motivo, e.HuellaInforme = "en_curso", "", ""
		if v.Ruta != "" {
			e.Log = v.Ruta
		}
	case "espera":
		if e.inicio.IsZero() || e.Resultado != "en_curso" {
			return invalido
		}
		e.Resultado, e.Motivo = esperandoTurno, v.Detalle
	case "turno":
		if e.Resultado != esperandoTurno {
			return invalido
		}
		e.Duraciones = append(e.Duraciones, fmt.Sprintf("turno para %s %s", e.Etapa, v.TS.Sub(e.inicio).Round(time.Millisecond)))
		e.inicio, e.Resultado, e.Motivo = v.TS, "en_curso", ""
	case "continuar":
		if e.Etapa == "aprobar" || e.Etapa == "" {
			return invalido
		}
		interrumpida, motivo := e.Etapa, e.Motivo
		if v.Actor == porMotor && !e.inicio.IsZero() {
			e.Duraciones = append(e.Duraciones, interrumpida+" (interrumpido)")
		}
		e.inicio, e.Resultado, e.Motivo, e.HuellaInforme = time.Time{}, "aprobado", "", ""
		switch v.Actor {
		case porMotor:
			e.caidas++
		case porPersona:
			e.aMano, e.caidas, e.relevos = false, 0, 0
		case porSesion:
			e.turno, e.espera = false, time.Time{}
		}
		if (v.Actor == porMotor || v.Actor == porPersona) && !e.turno {
			e.espera = v.TS
		}
		if interrumpida == "decidir" {
			e.Resultado, e.Motivo = porDecidir, motivo
		} else if e.mision() && e.Etapa != "preparar" && v.Actor != porMotor {
			e.Etapa, e.Resultado, e.Motivo = "decidir", porDecidir, "se interrumpió "+interrumpida
			e.Duraciones = append(e.Duraciones, interrumpida+" (interrumpido)")
		}
	case "fin":
		if e.inicio.IsZero() {
			return invalido
		}
		e.Duraciones = append(e.Duraciones, fmt.Sprintf("%s %s (%s)", e.Etapa, v.TS.Sub(e.inicio).Round(time.Millisecond), v.Resultado))
		e.inicio = time.Time{}
		e.HuellaInforme = dataString(v, "informe")
		e.recogerCalidad(v)
		if v.Resultado == "corregir" || v.Resultado == "bloqueado" {
			switch e.Etapa {
			case "comprobar":
				e.Comprobacion = "falló"
			case "revisar":
				e.Veredicto = "corregir"
			}
		}
		if v.Resultado == "interrumpido" {
			e.Resultado, e.Motivo = "aprobado", v.Detalle
			if e.caidas++; e.caidas >= maxCaidas {
				e.Resultado, e.Motivo = "bloqueado", fmt.Sprintf("%s. Van %d veces seguidas", v.Detalle, e.caidas)
			}
			return nil
		}
		e.caidas = 0
		if e.mision() && e.Etapa != "preparar" && v.Resultado != "ok" {
			return e.tropiezo(v)
		}
		switch v.Resultado {
		case "fallo", "bloqueado":
			e.Resultado, e.Motivo, e.definitivo = "bloqueado", v.Detalle, v.Resultado == "bloqueado"
			return nil
		case "corregir":
			if (e.Etapa != "comprobar" && e.Etapa != "revisar") || e.correccion != "" || v.Detalle == "" {
				return invalido
			}
			e.Etapa, e.correccion = "reparar", v.Detalle
			return nil
		case "ok":
		default:
			return invalido
		}
		delete(e.fallos, e.Etapa)
		switch e.Etapa {
		case "preparar":
			e.Etapa = "construir"
		case "construir", "reparar":
			e.Commit = dataString(v, "commit")
			if !deliverySHA.MatchString(e.Commit) {
				return invalido
			}
			if v.Datos["recuperado"] == true {
				e.Duraciones = append(e.Duraciones, fmt.Sprintf("%s: el commit %s ya estaba hecho al cortarse el motor; se recuperó sin relanzar al constructor", e.Etapa, e.Commit[:12]))
			}
			e.Etapa, e.Comprobacion, e.Veredicto = "comprobar", "", ""
		case "comprobar":
			e.Etapa, e.Comprobacion = "revisar", "exit 0"
			if e.Propuesta.Ruta == rutaArreglo {
				e.Etapa = "entregar"
			}
		case "revisar":
			e.Etapa, e.Veredicto = "entregar", "aprobar"
		case "entregar":
			e.Resultado, e.definitivo = "entregado", true
			return nil
		default:
			return invalido
		}
		if e.mision() {
			if e.Commit != "" && e.Comprobacion == "" {
				e.correccion = "" // el constructor ya la atendió, falta comprobarlo
			}
			e.porDecidir("")
		}
	default:
		return invalido
	}
	return nil
}

// anotar escribe solo si nadie más escribió desde que se leyó este estado. Así dos sesiones, o
// una cancelación a mitad de un paso, no pueden dejar el diario contradictorio.
func (e *EstadoEncargo) anotar(v diario.Evento) error {
	soltar, err := orqdir.Candado(diario.Ruta(e.dir))
	if err != nil {
		return err
	}
	defer soltar()
	previos, err := diario.Leer(diario.Ruta(e.dir))
	if err != nil {
		return err
	}
	previos = slices.DeleteFunc(previos, func(p diario.Evento) bool { return alMargen(p.Paso) })
	if len(previos) != e.eventos {
		return errCambio
	}
	v.Tipo, v.Op, v.De, v.TS = "encargo", e.Huella, e.Etapa, time.Now().UTC().Truncate(time.Millisecond)
	if err := e.aplicar(v); err != nil {
		return err
	}
	if v.Paso == "cancelar" || v.Paso == "detener" || v.Paso == "fin" && (e.definitivo || e.Resultado == "bloqueado") {
		raw := e.informe()
		if err := orqdir.WriteAtomic(e.Informe, raw); err != nil {
			return err
		}
		e.HuellaInforme = fmt.Sprintf("%x", sha256.Sum256(raw))
		if v.Datos == nil {
			v.Datos = map[string]any{}
		}
		v.Datos["informe"] = e.HuellaInforme
	}
	if err := diario.Anotar(diario.Ruta(e.dir), v); err != nil {
		return err
	}
	marcarCola(filepath.Dir(filepath.Dir(e.dir)))
	return nil
}

// candado da el turno de ejecutor único. Quien ejecuta insiste un momento,
// porque una consulta también lo toma un instante para saber si hay alguien.
func (e EstadoEncargo) candado(intentos int) (*os.File, error) {
	f, err := os.Open(e.dir)
	if err != nil {
		return nil, err
	}
	for {
		err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if intentos--; intentos <= 0 || !errors.Is(err, syscall.EWOULDBLOCK) {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if err != nil {
		f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, errors.New("ya hay un ejecutor activo para " + e.ID)
		}
		return nil, err
	}
	return f, nil
}

func (s Encargos) Ver(id string) (EstadoEncargo, error) {
	e, err := s.ver(id)
	if err != nil || e.espera.IsZero() {
		return e, err
	}
	lista, err := s.todos()
	if err != nil {
		return e, err
	}
	i := slices.IndexFunc(lista, func(v EstadoEncargo) bool { return v.ID == id })
	if i < 0 {
		return e, nil
	}
	lista[i] = e
	s.ponerCola(lista, id)
	return lista[i], nil
}

func (s Encargos) ver(id string) (EstadoEncargo, error) {
	e, err := s.leer(id)
	if err != nil {
		return e, err
	}
	if e.HuellaInforme != "" {
		raw, err := os.ReadFile(e.Informe)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != e.HuellaInforme {
			return e, errors.New("informe ausente o con huella distinta")
		}
	}
	if e.Resultado == "en_curso" || e.Resultado == esperandoTurno || (e.Resultado == "aprobado" && time.Since(e.ultimo) > 15*time.Second) {
		if f, err := e.candado(1); err == nil {
			defer f.Close()
			// Pudo terminar entre la lectura y el candado.
			if actual, err := s.leer(id); err != nil || !actual.ultimo.Equal(e.ultimo) || actual.Resultado != e.Resultado {
				return actual, err
			}
			if (e.Etapa == "preparar" || !e.espera.IsZero()) && e.mision() && s.dirigida(e) {
				return e, nil // el orquestador está por arrancar
			}
			f.Close() // sinMotor lo vuelve a mirar
			e.SeRetoma = len(s.sinMotor(e)) > 0
			e.Resultado, e.Motivo = "bloqueado", "el ejecutor se detuvo en "+e.Etapa+". Usa "+identidad.Comando()+" encargo continuar "+e.ID
			if e.SeRetoma {
				e.Motivo = "el ejecutor se detuvo en " + e.Etapa + ". " + avisoRetoma()
			}
		}
	}
	if e.Resultado == porDecidir && time.Since(e.ultimo) > 15*time.Second && !s.dirigida(e) && !s.huerfano(e) {
		e.SeRetoma = len(s.sinMotor(e)) > 0
		seguir := "Usa " + identidad.Comando() + " encargo continuar " + e.ID
		if e.SeRetoma {
			seguir = avisoRetoma()
		}
		e.Resultado, e.Motivo = "bloqueado", strings.TrimPrefix(e.Motivo+". ", ". ")+"Nadie dirige la misión. "+seguir
	}
	return e, nil
}

func (s Encargos) Listar() ([]EstadoEncargo, error) {
	out := []EstadoEncargo{}
	ds, err := os.ReadDir(s.dir(""))
	if os.IsNotExist(err) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	for _, d := range ds {
		if !d.IsDir() || !idEncargo.MatchString(d.Name()) {
			continue
		}
		e, err := s.ver(d.Name())
		if err != nil { // uno dañado no oculta a los demás
			if _, ilegible := s.leer(d.Name()); ilegible != nil {
				e = s.danado(d.Name(), ilegible)
			}
			e.ID, e.Resultado, e.Motivo = d.Name(), "bloqueado", err.Error()
		}
		out = append(out, e)
	}
	s.ponerCola(out, "")
	slices.SortFunc(out, func(a, b EstadoEncargo) int { return a.ultimo.Compare(b.ultimo) })
	return out, nil
}

// El sí se vincula a la copia que se mostró, incluso si la cambian durante la pregunta.
func (s Encargos) Aprobar(id string, confirmar func(EstadoEncargo) error) error {
	return s.aprobar(id, "terminal", func(e EstadoEncargo) (string, error) { return "", confirmar(e) })
}

func (s Encargos) aprobar(id, via string, confirmar func(EstadoEncargo) (string, error)) error {
	if err := limitesListos(); err != nil {
		return err
	}
	e, err := s.leer(id)
	if err != nil {
		return err
	}
	if e.Etapa != "aprobar" {
		return errors.New("ya aprobado, consulta encargo ver " + id)
	}
	if err = s.puedeEmpezar(e); err != nil {
		return err
	}
	mensaje, err := confirmar(e)
	if err != nil {
		return err
	}
	if err = s.anotarSi(&e, via, mensaje); err != nil {
		return err
	}
	return s.lanzar(e, e.modo())
}

// anotarSi guarda el sí con el candado de los planes, que también toma Renovar: o vale el sí, o la
// tarjeta ya está sustituida, nunca las dos cosas. La pregunta queda fuera para no retener a nadie.
func (s Encargos) anotarSi(e *EstadoEncargo, via, mensaje string) error {
	soltar, err := s.candadoPlan()
	if err != nil {
		return err
	}
	defer soltar()
	f, err := e.candado(20)
	if err != nil {
		return err
	}
	defer f.Close()
	actual, err := s.leer(e.ID)
	if err != nil {
		return err
	}
	if actual.Huella != e.Huella || actual.Etapa != "aprobar" {
		return errors.New("propuesta cambiada o ya aprobada")
	}
	if err = s.puedeEmpezar(actual); err != nil {
		return err
	}
	return e.anotar(diario.Evento{Paso: "aprobar", Actor: "owner", Detalle: mensaje, Datos: map[string]any{"via": via}})
}

// Continuar comprueba que nada quede vivo ni en duda y vuelve a lanzar desde la última etapa confirmada.
func (s Encargos) Continuar(id string) error {
	if err := limitesListos(); err != nil {
		return err
	}
	e, err := s.leer(id)
	if err != nil {
		return err
	}
	if e.mision() && s.dirigida(e) {
		return errors.New("ya hay un orquestador dirigiendo " + id + ", espera o cancela la misión")
	}
	f, err := e.candado(20)
	if err != nil {
		return err
	}
	err = s.retomar(id, porPersona)
	f.Close()
	if err == nil && e.mision() {
		err = s.sinOrquestador(e, true)
	}
	if err != nil {
		return err
	}
	return s.lanzar(e, e.modo())
}

// Quién retoma, en el diario. El motor repite la etapa interrumpida. Una persona pide sitio otra vez
// y, en una misión, otro orquestador. Una sesión solo deja la misión lista para que alguien decida.
const (
	porMotor       = "motor"
	porPersona     = "responsable"
	porSesion      = "sesion"
	porOrquestador = "orquestador"
)

func (s Encargos) retomar(id, quien string) error {
	e, err := s.leer(id)
	switch {
	case err != nil:
		return err
	case e.Etapa == "aprobar":
		return errors.New("falta aprobación")
	case e.Resultado == "entregado":
		return errors.New("ya entregado, consulta " + e.Informe)
	case e.Resultado == porDecidir:
		if quien == porPersona && !e.turno && e.espera.IsZero() {
			return e.anotar(diario.Evento{Paso: "continuar", Actor: quien})
		}
		return nil // nada a medias
	case e.definitivo:
		return errors.New(e.Motivo)
	}
	runs, err := s.readRuns()
	if err != nil {
		return err
	}
	if err = s.soltarHuerfanos(e, runs); err != nil {
		return err
	}
	if err = e.sinProcesos(runs); err != nil {
		return err
	}
	datos := map[string]any{}
	if (e.Etapa == "construir" || e.Etapa == "reparar") && !e.inicio.IsZero() {
		// El commit pudo hacerse justo antes del corte: entonces la etapa terminó y no se repite.
		if sha, err := e.commitHecho(context.Background()); err != nil {
			return err
		} else if sha != "" {
			if err = e.anotar(diario.Evento{Paso: "fin", Resultado: "ok", Detalle: "el motor se cortó tras hacer el commit; se recupera sin relanzar al constructor",
				Datos: map[string]any{"commit": sha, "recuperado": true}}); err != nil {
				return err
			}
			if e, err = s.leer(id); err != nil {
				return err
			}
		}
	}
	if (e.Etapa == "construir" || e.Etapa == "reparar") && !e.inicio.IsZero() {
		ref, err := e.apartar(context.Background())
		if err != nil {
			return err
		}
		if ref != "" {
			datos["apartado"] = ref
		}
	}
	if e.Etapa != "preparar" {
		if err = e.verificar(context.Background(), e.Carpeta, true); err != nil {
			return fmt.Errorf("%w. Guarda aparte o descarta ese trabajo y vuelve a continuar", err)
		}
	}
	return e.anotar(diario.Evento{Paso: "continuar", Actor: quien, Datos: datos})
}

// sinProcesos evita un segundo agente mientras uno anterior, aunque haya perdido a su supervisor, siga vivo.
func (e EstadoEncargo) sinProcesos(runs []recordedRun) error {
	ps, err := sysinfo.ListProcs()
	if err != nil {
		return err
	}
	holders := sysinfo.Retienen(ps, e.Carpeta)
	for _, r := range runs {
		if !e.esPaso(r) {
			continue
		}
		if sysinfo.Vivo(r.agent()) {
			return fmt.Errorf("sigue vivo el proceso %d de una ejecución anterior (%s). Espera a que termine o usa %s run cancel %s", r.agent().PID, r.start.Op, identidad.Comando(), r.start.Op)
		}
		more, err := runHolders(ps, dataString(r.start, "worktree"), r.scope())
		if err != nil {
			return err
		}
		holders = append(holders, more...)
	}
	if len(holders) > 0 {
		return fmt.Errorf("hay procesos activos en la carpeta del encargo: %s", describeHolders(holders))
	}
	return nil
}

func (e EstadoEncargo) esPaso(r recordedRun) bool {
	return dataString(r.start, "encargo") == e.Huella && dataString(r.start, "role") != rolOrquestador
}

// modo es el mandato interno que arranca lo aprobado en segundo plano.
func (e EstadoEncargo) modo() string {
	if e.mision() {
		return "dirigir"
	}
	return "ejecutar"
}

func (s Encargos) lanzar(e EstadoEncargo, modo string) error {
	err := s.segundoPlano(e, modo)
	if err == nil {
		return nil
	}
	// systemd puede haber arrancado pese a perderse la respuesta.
	f, ocupado := e.candado(1)
	if ocupado != nil {
		return err
	}
	defer f.Close()
	if actual, readErr := s.leer(e.ID); readErr == nil && actual.Resultado == "aprobado" {
		if note := actual.anotar(diario.Evento{Paso: "inicio"}); note != nil {
			return errors.Join(err, note)
		}
		return errors.Join(err, actual.anotar(diario.Evento{Paso: "fin", Resultado: "fallo", Detalle: err.Error()}))
	}
	return err
}

func (s Encargos) segundoPlano(e EstadoEncargo, modo string) error {
	bin, err := os.Executable()
	if err != nil {
		return err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	path := os.Getenv("PATH") + ":" + filepath.Join(home, ".local/bin") + ":" + filepath.Join(home, "bin")
	// Si algo mata al motor, systemd abre otro, que retoma por el diario. Parar la unidad no la reabre.
	args := []string{"--user", "--quiet", "--collect", "--service-type=exec", "--property=Restart=on-abnormal", "--property=RestartSec=2",
		"--property=StartLimitIntervalSec=600", "--property=StartLimitBurst=10", "--unit=orq2-" + modo + "-" + e.ID + "-" + diario.NuevaOp(),
		"--slice=" + e.Propuesta.Config.Slice, "--working-directory=" + s.root, "--setenv=ORQ_NOMBRE=orq2", "--setenv=PATH=" + path}
	for _, key := range []string{"ORQ_CONFIG", "ORQ_LIMITS", "ORQ_STATE", "CTHULHU_ESTADO"} {
		if val := os.Getenv(key); val != "" {
			args = append(args, "--setenv="+key+"="+val)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "systemd-run", append(args, "--", bin, "encargo", modo, e.ID)...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("systemd-run: %w %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}
