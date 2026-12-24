package app

import (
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
	ID              string           `json:"id"`
	Propuesta       propuestaEncargo `json:"propuesta"`
	Huella          string           `json:"huella"`
	Etapa           string           `json:"etapa"`
	Resultado       string           `json:"resultado"`
	Motivo          string           `json:"motivo"`
	Rama            string           `json:"rama"`
	Carpeta         string           `json:"carpeta"`
	Commit          string           `json:"commit"`
	Comprobacion    string           `json:"comprobacion"`
	Veredicto       string           `json:"veredicto"`
	Informe         string           `json:"informe"`
	HuellaInforme   string           `json:"huella_informe,omitempty"`
	Log             string           `json:"log,omitempty"`
	Duraciones      []string         `json:"duraciones"`
	dir, correccion string
	intento         int
	inicio, ultimo  time.Time
	definitivo      bool
}

func (e EstadoEncargo) Tarjeta() string {
	return fmt.Sprintf("Encargo %s · %s\n%s", e.ID, e.Huella, e.Propuesta.Tarjeta())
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
	return e, nil
}

// Solo se proyectan transiciones del diario del motor. Una etapa iniciada
// sin fin no equivale a un fallo confirmado ni autoriza otro intento.
func (e *EstadoEncargo) aplicar(v diario.Evento) error {
	invalido := fmt.Errorf("transición de encargo inválida en %s (%s)", e.Etapa, v.Paso)
	if v.De != e.Etapa || e.definitivo {
		return invalido
	}
	e.ultimo = v.TS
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
		e.Etapa, e.Resultado = "preparar", "aprobado"
	case "inicio":
		if e.Etapa == "aprobar" || e.Etapa == "" || !e.inicio.IsZero() {
			return invalido
		}
		e.inicio = v.TS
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
		e.inicio, e.Resultado, e.Motivo, e.HuellaInforme = time.Time{}, "aprobado", "", ""
	case "fin":
		if e.inicio.IsZero() {
			return invalido
		}
		e.Duraciones = append(e.Duraciones, fmt.Sprintf("%s %s (%s)", e.Etapa, v.TS.Sub(e.inicio).Round(time.Millisecond), v.Resultado))
		e.inicio = time.Time{}
		e.HuellaInforme = dataString(v, "informe")
		if v.Resultado == "corregir" || v.Resultado == "bloqueado" {
			switch e.Etapa {
			case "comprobar":
				e.Comprobacion = "falló"
			case "revisar":
				e.Veredicto = "corregir"
			}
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
		switch e.Etapa {
		case "preparar":
			e.Etapa = "construir"
		case "construir", "reparar":
			e.Commit = dataString(v, "commit")
			if !deliverySHA.MatchString(e.Commit) {
				return invalido
			}
			e.Etapa, e.Comprobacion, e.Veredicto = "comprobar", "", ""
		case "comprobar":
			e.Etapa, e.Comprobacion = "revisar", "exit 0"
		case "revisar":
			e.Etapa, e.Veredicto = "entregar", "aprobar"
		case "entregar":
			e.Resultado, e.definitivo = "entregado", true
		default:
			return invalido
		}
	default:
		return invalido
	}
	return nil
}

func (e *EstadoEncargo) anotar(v diario.Evento) error {
	v.Tipo, v.Op, v.De, v.TS = "encargo", e.Huella, e.Etapa, time.Now().UTC().Truncate(time.Millisecond)
	if err := e.aplicar(v); err != nil {
		return err
	}
	if v.Paso == "fin" && (e.definitivo || e.Resultado == "bloqueado") {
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
	return diario.Anotar(diario.Ruta(e.dir), v)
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
			e.Resultado, e.Motivo = "bloqueado", "el ejecutor se detuvo en "+e.Etapa+". Usa "+identidad.Comando()+" encargo continuar "+e.ID
		}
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
		e, err := s.Ver(d.Name())
		if err != nil { // uno dañado no oculta a los demás
			e.ID, e.Resultado, e.Motivo = d.Name(), "bloqueado", err.Error()
		}
		out = append(out, e)
	}
	slices.SortFunc(out, func(a, b EstadoEncargo) int { return a.ultimo.Compare(b.ultimo) })
	return out, nil
}

// El sí se vincula a la copia que se mostró, incluso si la cambian durante la pregunta.
func (s Encargos) Aprobar(id string, confirmar func(EstadoEncargo) error) error {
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
	if err = confirmar(e); err != nil {
		return err
	}
	f, err := e.candado(20)
	if err != nil {
		return err
	}
	actual, err := s.leer(id)
	if err == nil && (actual.Huella != e.Huella || actual.Etapa != "aprobar") {
		err = errors.New("propuesta cambiada o ya aprobada")
	}
	if err == nil {
		err = e.anotar(diario.Evento{Paso: "aprobar", Actor: "owner"})
	}
	f.Close()
	if err != nil {
		return err
	}
	return s.lanzar(e)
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
	f, err := e.candado(20)
	if err != nil {
		return err
	}
	err = s.retomar(id)
	f.Close()
	if err != nil {
		return err
	}
	return s.lanzar(e)
}

func (s Encargos) retomar(id string) error {
	e, err := s.leer(id)
	switch {
	case err != nil:
		return err
	case e.Etapa == "aprobar":
		return errors.New("falta aprobación")
	case e.Resultado == "entregado":
		return errors.New("ya entregado, consulta " + e.Informe)
	case e.definitivo:
		return errors.New(e.Motivo)
	}
	runs, err := s.readRuns()
	if err != nil {
		return err
	}
	if err = e.sinProcesos(runs); err != nil {
		return err
	}
	if e.Etapa == "reparar" && !e.inicio.IsZero() && slices.ContainsFunc(runs, func(r recordedRun) bool {
		return dataString(r.start, "encargo") == e.Huella && r.start.Intento == e.intento
	}) {
		motivo := "la única reparación quedó interrumpida, revisa el trabajo en " + e.Carpeta
		return errors.Join(errors.New(motivo), e.anotar(diario.Evento{Paso: "fin", Resultado: "bloqueado", Detalle: motivo}))
	}
	if e.Etapa != "preparar" {
		if err = e.verificar(context.Background(), e.Carpeta, true); err != nil {
			return fmt.Errorf("%w. Guarda aparte o descarta ese trabajo y vuelve a continuar", err)
		}
	}
	return e.anotar(diario.Evento{Paso: "continuar"})
}

// sinProcesos evita un segundo agente mientras uno anterior, aunque haya perdido a su supervisor, siga vivo.
func (e EstadoEncargo) sinProcesos(runs []recordedRun) error {
	ps, err := sysinfo.ListProcs()
	if err != nil {
		return err
	}
	holders := sysinfo.Retienen(ps, e.Carpeta)
	for _, r := range runs {
		if dataString(r.start, "encargo") != e.Huella {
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

func (s Encargos) lanzar(e EstadoEncargo) error {
	err := s.segundoPlano(e)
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

func (s Encargos) segundoPlano(e EstadoEncargo) error {
	bin, err := os.Executable()
	if err != nil {
		return err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	path := os.Getenv("PATH") + ":" + filepath.Join(home, ".local/bin") + ":" + filepath.Join(home, "bin")
	args := []string{"--user", "--quiet", "--collect", "--service-type=exec", "--unit=orq2-encargo-" + e.ID,
		"--slice=" + e.Propuesta.Config.Slice, "--working-directory=" + s.root, "--setenv=ORQ_NOMBRE=orq2", "--setenv=PATH=" + path}
	for _, key := range []string{"ORQ_CONFIG", "ORQ_LIMITS", "ORQ_STATE", "CTHULHU_ESTADO"} {
		if val := os.Getenv(key); val != "" {
			args = append(args, "--setenv="+key+"="+val)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "systemd-run", append(args, "--", bin, "encargo", "ejecutar", e.ID)...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("systemd-run: %w %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}
