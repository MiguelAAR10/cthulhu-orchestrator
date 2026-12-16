package app

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"orq/internal/diario"
	"orq/internal/gitx"
	"orq/internal/orqdir"
	"orq/internal/sysinfo"
	"orq/internal/terminal/herdr"
)

const (
	despachoIncierto  = "envio_incierto"
	despachoRechazado = "no_enviado"
	despachoEnviado   = "submitted"
	marcaRelevo       = "orq2-relevo"
)

var (
	digestBandeja = regexp.MustCompile(`^[0-9a-f]{64}$`)
	idExterno     = regexp.MustCompile(`^ext/[0-9a-f]{32}$`)
	claveBandeja  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/-]{0,127}$`)
)

type bandejaStore struct {
	runStore
	common string
}

type registroBandeja struct {
	V           int    `json:"v"`
	Project     string `json:"project"`
	ID          string `json:"id"`
	Key         string `json:"key"`
	RequestHash string `json:"request_hash"`
	Brief       string `json:"brief"`
	Output      string `json:"output"`
	Pane        string `json:"pane"`
	Report      string `json:"report"`
	Parent      string `json:"parent"`
}

type envioBandeja struct {
	V           int             `json:"v"`
	Project     string          `json:"project"`
	ID          string          `json:"id"`
	Key         string          `json:"key"`
	RequestHash string          `json:"request_hash"`
	Prev        string          `json:"prev"`
	Dispatch    string          `json:"dispatch"`
	Reason      string          `json:"reason,omitempty"`
	Binding     *vinculoBandeja `json:"binding,omitempty"`
}

type vinculoBandeja struct {
	Agent         string  `json:"agent"`
	Boot          string  `json:"boot"`
	Terminal      string  `json:"terminal,omitempty"`
	Session       string  `json:"session,omitempty"`
	CwdHash       string  `json:"cwd_hash,omitempty"`
	StateSeq      *uint64 `json:"state_seq,string,omitempty"`
	CompletionSeq *uint64 `json:"completion_seq,string,omitempty"`
}

type encargoRegistrado struct {
	registroBandeja
	event                string
	send                 *envioBandeja
	sendEvent            string
	registeredAt, sentAt time.Time
}

type historialBandeja struct {
	first      string
	items      []*encargoRegistrado
	ids        map[string]*encargoRegistrado
	keys       map[string]*encargoRegistrado
	actions    map[string][]*accionBandeja
	actionKeys map[string]*accionBandeja
	notices    map[string][]*avisoBandeja
}

func (r encargoRegistrado) dispatch() string {
	if r.send != nil {
		return r.send.Dispatch
	}
	return despachoIncierto
}

func (r encargoRegistrado) recibo(replay bool) Recibo {
	event := r.event
	if r.sendEvent != "" {
		event = r.sendEvent
	}
	return Recibo{V: 1, Project: r.Project, ID: r.ID, Key: r.Key, Event: event, Replay: replay, Dispatch: r.dispatch()}
}

func abrirBandeja(ctx context.Context) (bandejaStore, error) {
	s, err := openRunStoreContext(ctx)
	if err != nil {
		return bandejaStore{}, err
	}
	common, err := runGitDir(ctx, s.root)
	return bandejaStore{s, common}, err
}

func (s bandejaStore) validarCarpetaDiario() error {
	st, err := os.Lstat(filepath.Dir(s.journal()))
	if errors.Is(err, os.ErrNotExist) || err == nil && st.IsDir() {
		return nil
	}
	return errors.New("la carpeta del diario no es segura")
}

func (s bandejaStore) proyecto(ctx context.Context, create bool) (string, error) {
	id, err := orqdir.IdentidadLocalContext(ctx, s.common, create)
	if err != nil && (create || !errors.Is(err, os.ErrNotExist)) {
		return "", err
	}
	hash := sha256.Sum256([]byte(s.common + "\x00" + string(id)))
	return hex.EncodeToString(hash[:]), nil
}

func hashBandeja(value any) string {
	raw, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func datosBandeja(data any) map[string]any {
	raw, err := json.Marshal(data)
	if err != nil {
		panic(err)
	}
	var campos map[string]any
	if err := json.Unmarshal(raw, &campos); err != nil {
		panic(err)
	}
	return campos
}

func decodificarBandeja(data map[string]any, dst any) bool {
	raw, err := json.Marshal(data)
	if err != nil {
		return false
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	return decoder.Decode(dst) == nil
}

func referenciaBandeja(ref string) bool {
	return ref != "" && len(ref) < 4096 && utf8.ValidString(ref) && strings.IndexFunc(ref, unicode.IsControl) < 0
}

func (r registroBandeja) valido(e diario.Evento) bool {
	return r.ID == "ext/"+e.Op && idExterno.MatchString(r.ID) && claveBandeja.MatchString(r.Key) &&
		herdr.PanelValido(r.Pane) && referenciaBandeja(r.Brief) && referenciaBandeja(r.Output) &&
		filepath.IsAbs(r.Brief) && filepath.IsAbs(r.Output) && filepath.Clean(r.Brief) == r.Brief &&
		filepath.Clean(r.Output) == r.Output && r.Brief != r.Output && filepath.Base(r.Output) != "." &&
		r.Report == rutaInforme(r.Output, e.Op) && r.Parent != "" &&
		r.RequestHash == hashBandeja(Encargo{r.Key, r.Brief, r.Output, r.Pane})
}

func (s bandejaStore) plegar(ctx context.Context, project string, events []diario.Evento) (historialBandeja, error) {
	history := historialBandeja{
		ids: make(map[string]*encargoRegistrado), keys: make(map[string]*encargoRegistrado),
		actions: make(map[string][]*accionBandeja), actionKeys: make(map[string]*accionBandeja),
		notices: make(map[string][]*avisoBandeja),
	}
	runs := map[string]bool{}
	var damage error
	for _, e := range events {
		if err := ctx.Err(); err != nil {
			return history, errors.Join(damage, err)
		}
		if e.Tipo != "relevo" {
			if e.Tipo == "lanzamiento" && e.Slice == "" && e.Paso == "inicio" && e.Op != "" {
				runs["run/"+e.Op] = true
			}
			continue
		}
		if e.Datos["v"] != float64(diario.VersionRelevo) || e.Slice != "" || dataString(e, "project") != project {
			damage = errors.New("diario de relevo con proyecto o versión incompatible")
			continue
		}
		switch e.Paso {
		case "registro":
			var r registroBandeja
			if !decodificarBandeja(e.Datos, &r) || !r.valido(e) || history.ids[r.ID] != nil || history.keys[r.Key] != nil || history.actionKeys[r.Key] != nil {
				damage = errors.New("registro de relevo inválido o repetido")
				continue
			}
			row := &encargoRegistrado{registroBandeja: r, event: hashBandeja(e), registeredAt: e.TS}
			history.items = append(history.items, row)
			history.ids[r.ID], history.keys[r.Key] = row, row
			history.inicio(r.ID)
		case "envio":
			var envio envioBandeja
			if !decodificarBandeja(e.Datos, &envio) {
				damage = errors.New("envío de relevo inválido")
				continue
			}
			row := history.ids["ext/"+e.Op]
			if row == nil || row.send != nil || envio.ID != row.ID || envio.RequestHash != row.RequestHash ||
				envio.Key != row.Key || envio.Prev != row.event || !envio.valido() {
				damage = errors.New("envío de relevo sin registro compatible")
				continue
			}
			row.send, row.sendEvent, row.sentAt = &envio, hashBandeja(e), e.TS
		case "informar", "tomar", "derivar", "resolver":
			var row accionBandeja
			if !decodificarBandeja(e.Datos, &row) || !row.valida(e) ||
				history.ids[row.ID] == nil && !runs[row.ID] || row.After != history.ultimaAccion(row.ID) ||
				history.keys[row.Key] != nil || history.actionKeys[row.Key] != nil {
				damage = errors.New("acción de relevo sin encargo o clave compatible")
				continue
			}
			row.at, row.event = e.TS, hashBandeja(e)
			history.actions[row.ID] = append(history.actions[row.ID], &row)
			history.actionKeys[row.Key] = &row
			history.inicio(row.ID)
		case "aviso_registro", "aviso_envio":
			var row avisoBandeja
			if !decodificarBandeja(e.Datos, &row) || !row.valida(e) ||
				history.ids[row.ID] == nil && !runs[row.ID] {
				damage = errors.New("aviso de relevo inválido")
				continue
			}
			prior := history.buscarAviso(row.ID, row.Key)
			if e.Paso == "aviso_registro" {
				if prior != nil && !prior.Skipped {
					damage = errors.New("aviso repetido para la causa")
					continue
				}
				row.event = hashBandeja(e)
				history.notices[row.ID] = append(history.notices[row.ID], &row)
				history.inicio(row.ID)
			} else if prior == nil || prior.Prev != "" || prior.event != row.Prev || prior.Pane != row.Pane || prior.Target != row.Target || hashBandeja(prior.Turn) != hashBandeja(row.Turn) {
				damage = errors.New("envío de aviso sin registro compatible")
			} else {
				*prior = row
			}
		default:
			damage = errors.New("paso de relevo desconocido")
		}
	}
	// The first relevo entry identifies this journal even if it was removed,
	// replaced by an empty file, or copied to another checkout.
	seal, err := s.marca()
	switch {
	case errors.Is(err, os.ErrNotExist) && history.first == "":
	case err != nil || history.first == "" || seal != history.first:
		damage = errors.New("falta la historia original del relevo o cambió su marca de proyecto")
	}
	return history, damage
}

func (h *historialBandeja) inicio(id string) {
	if h.first == "" {
		h.first = id
	}
}

func (s bandejaStore) iniciarRelevo(ctx context.Context, h historialBandeja, id string) (string, error) {
	project, err := s.proyecto(ctx, true)
	if err != nil {
		return "", err
	}
	if h.first == "" {
		if err := orqdir.EscribirMarca(s.common, marcaRelevo, []byte(id)); err != nil {
			return "", err
		}
	}
	return project, nil
}

func (e envioBandeja) valido() bool {
	switch e.Dispatch {
	case despachoEnviado:
		return e.Reason == "" && e.Binding != nil && e.Binding.Agent != "" && e.Binding.Boot != ""
	case despachoRechazado, despachoIncierto:
		return e.Reason == "espacio" || e.Reason == "consulta" || e.Reason == "panel" ||
			e.Reason == "arranque" || e.Reason == "rechazo" || e.Reason == "transporte" || e.Reason == "rutas"
	}
	return false
}

func (s bandejaStore) marca() (string, error) {
	dir, _, err := abrirCarpetaBandeja(s.common)
	if err != nil {
		return "", err
	}
	defer dir.Close()
	f, _, err := abrirArchivoBandeja(dir, marcaRelevo)
	if err != nil {
		return "", err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, 133))
	if err != nil {
		return "", err
	}
	id := string(raw)
	if !idEncargoValido(id) {
		return "", errors.New("marca de relevo inválida")
	}
	return id, nil
}

func falloBandeja(exit int, source, code, commit, message string) *FalloBandeja {
	return &FalloBandeja{V: 1, Exit: exit, Source: source, Code: code, Commit: commit, Message: message}
}

func Delegar(ctx context.Context, e Encargo) (Recibo, error) {
	r := Recibo{V: 1}
	if !claveBandeja.MatchString(e.Key) || !herdr.PanelValido(e.Pane) ||
		!referenciaBandeja(e.Brief) || !referenciaBandeja(e.Output) {
		return r, falloBandeja(2, "input", "entrada_invalida", "none", "indica clave, brief, salida y panel válidos")
	}
	var err error
	e.Brief, err = filepath.Abs(e.Brief)
	if err == nil {
		e.Output, err = filepath.Abs(e.Output)
	}
	if err != nil || e.Brief == e.Output || e.Output == "/" {
		return r, falloBandeja(4, "paths", "ruta_insegura", "none", "indica rutas distintas para el brief y la salida")
	}
	s, err := abrirBandeja(ctx)
	if err != nil {
		return r, falloBandeja(4, "project", "proyecto_ilegible", "none", "no se pudo identificar el proyecto")
	}
	top, err := gitx.Principal(ctx, ".", "rev-parse", "--show-toplevel")
	if err != nil || top != s.root {
		return r, falloBandeja(3, "scope", "checkout_no_autorizado", "none", "delega desde el checkout principal del proyecto")
	}
	if err := s.validarCarpetaDiario(); err != nil {
		return r, falloBandeja(4, "journal", "diario_inseguro", "none", err.Error())
	}
	// Avoid creating an empty journal in place of a known lost history.
	if _, err := os.Lstat(s.journal()); errors.Is(err, os.ErrNotExist) {
		if _, err := s.marca(); !errors.Is(err, os.ErrNotExist) {
			return r, falloBandeja(4, "journal", "diario_perdido", "none", "falta el diario de un relevo ya iniciado")
		}
	}

	// Only local report evidence can release an occupied pane. Sample it before
	// taking the append lock, and reject changes to the rows or paths on reread.
	sample := nuevaVistaBandeja()
	events, before := sample.leerDiario(ctx, s)
	released := map[string]ItemBandeja{}
	if before.keys[e.Key] == nil && sample.Coverage.Journal == "ok" {
		for _, old := range before.items {
			if old.Pane != e.Pane || old.Output == e.Output || old.dispatch() == despachoRechazado {
				continue
			}
			state := before.seguimiento(old.ID)
			item := nuevoItem(old.ID, "interactivo")
			item.declaration = state.declaracion()
			item.partialObservation = true
			if !state.resuelto() && !cierreInteractivo(item.declaration.Result) {
				sample.evidenciaInteractiva(ctx, &item, old.registroBandeja, state)
			}
			item.journalRev = before.revisionItem(old.ID, events)
			item, _ = reducirEncargo(item, state, before, s.common, sample.Project, nil, sample, events)
			if item.Attention.State == "atendido" ||
				cierreInteractivo(item.Execution.State) && (item.fileStamp == "" || item.ReportStatus == "valido") {
				released[old.ID] = item
			}
		}
	}

	request := hashBandeja(e)
	var row *encargoRegistrado
	err = diario.AnotarSi(s.journal(), func(events []diario.Evento) (*diario.Evento, error) {
		project, err := s.proyecto(ctx, false)
		if err != nil {
			return nil, err
		}
		history, err := s.plegar(ctx, project, events)
		if err != nil {
			return nil, err
		}
		if history.actionKeys[e.Key] != nil {
			return nil, falloBandeja(3, "journal", "clave_en_conflicto", "none", "la clave ya corresponde a una acción")
		}
		if old := history.keys[e.Key]; old != nil {
			if old.RequestHash != request {
				return nil, falloBandeja(3, "journal", "clave_en_conflicto", "none", "la clave ya corresponde a otro encargo")
			}
			r = old.recibo(true)
			return nil, nil
		}
		for _, old := range history.items {
			if old.dispatch() == despachoRechazado {
				continue
			}
			paneFree := old.Pane != e.Pane
			if item, found := released[old.ID]; found {
				paneFree = item.journalRev == history.revisionItem(old.ID, events) &&
					(item.fileStamp == "" || history.mismasRutas(item))
			}
			if old.Output == e.Output || !paneFree {
				return nil, falloBandeja(3, "journal", "encargo_abierto", "none", "ya hay un encargo abierto para ese panel o salida")
			}
		}

		var id [16]byte
		if _, err := rand.Read(id[:]); err != nil {
			return nil, err
		}
		op := hex.EncodeToString(id[:])
		registro := registroBandeja{V: diario.VersionRelevo, ID: "ext/" + op, Key: e.Key, RequestHash: request,
			Brief: e.Brief, Output: e.Output, Pane: e.Pane, Report: rutaInforme(e.Output, op)}
		if err := registro.prepararRutas(); err != nil {
			return nil, falloBandeja(4, "paths", "ruta_insegura", "none", "el brief, la carpeta de salida o el archivo de informe no son seguros")
		}
		if err := ctx.Err(); err != nil {
			return nil, falloBandeja(130, "dispatch", "interrumpido", "none", "delegación interrumpida")
		}
		registro.Project, err = s.iniciarRelevo(ctx, history, registro.ID)
		if err != nil {
			return nil, err
		}
		event := nuevoEventoRelevo(op, "registro", registro)
		row = &encargoRegistrado{registroBandeja: registro, event: hashBandeja(event)}
		return &event, nil
	})
	if err != nil {
		var failure *FalloBandeja
		if errors.As(err, &failure) {
			return r, failure
		}
		commit := "none"
		if row != nil || r.Replay {
			commit = "unknown"
		}
		return Recibo{V: 1}, falloBandeja(4, "journal", "registro_no_confirmado", commit, "no se pudo confirmar el registro en el diario")
	}
	if r.Replay {
		return r, nil
	}

	send := row.despachar(ctx, herdr.Nuevo())
	err = diario.AnotarSi(s.journal(), func(events []diario.Evento) (*diario.Evento, error) {
		project, err := s.proyecto(context.WithoutCancel(ctx), false)
		if err != nil {
			return nil, err
		}
		history, err := s.plegar(context.WithoutCancel(ctx), project, events)
		if err != nil {
			return nil, err
		}
		old := history.keys[row.Key]
		if old == nil || old.event != row.event || old.send != nil {
			return nil, errors.New("cambió el registro")
		}
		event := nuevoEventoRelevo(strings.TrimPrefix(row.ID, "ext/"), "envio", send)
		row.sendEvent = hashBandeja(event)
		return &event, nil
	})
	if err != nil {
		row.sendEvent = ""
		return row.recibo(false), falloBandeja(4, "journal", "envio_no_registrado", "unknown", "quedó el registro, pero no se pudo confirmar el envío en el diario")
	}
	row.send = &send
	if send.Dispatch != despachoEnviado {
		exit := 4
		if ctx.Err() != nil {
			exit = 130
		}
		return row.recibo(false), falloBandeja(exit, "herdr", send.Reason, "confirmed", motivoEnvio(send.Reason))
	}
	return row.recibo(false), nil
}

func nuevoEventoRelevo(op, paso string, data any) diario.Evento {
	return diario.Evento{TS: time.Now().UTC().Truncate(time.Millisecond), Tipo: "relevo", Paso: paso,
		Op: op, Actor: "orquestador", Datos: datosBandeja(data)}
}

func (r *registroBandeja) prepararRutas() error {
	briefDir, _, err := abrirCarpetaBandeja(filepath.Dir(r.Brief))
	if err != nil {
		return err
	}
	_, err = statBandeja(briefDir, r.Brief)
	briefDir.Close()
	if err != nil {
		return err
	}
	dir, parent, err := abrirCarpetaBandeja(filepath.Dir(r.Output))
	if err != nil {
		return err
	}
	defer dir.Close()
	if _, err := statBandeja(dir, r.Output); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	for _, path := range []string{r.Report, r.Report + ".final"} {
		if _, err := statBandeja(dir, path); !errors.Is(err, os.ErrNotExist) {
			return errors.New("el archivo de informe no está libre")
		}
	}
	r.Parent = parent
	return nil
}

func (r encargoRegistrado) despachar(ctx context.Context, d *herdr.Driver) envioBandeja {
	send := envioBandeja{V: diario.VersionRelevo, Project: r.Project, ID: r.ID, Key: r.Key,
		RequestHash: r.RequestHash, Prev: r.event, Dispatch: despachoRechazado}
	workspace := d.EspacioActual()
	if workspace == "" || !strings.HasPrefix(r.Pane, workspace+":") || r.Pane == d.PanelActual() {
		send.Reason = "espacio"
		return send
	}
	agents, err := d.Agentes(ctx)
	if err != nil {
		send.Reason = "consulta"
		return send
	}
	for _, a := range agents {
		if a.Pane != r.Pane {
			continue
		}
		if !a.ListoParaAviso() {
			break
		}
		boot, _, err := sysinfo.Arranque()
		if err != nil || boot == "" {
			send.Reason = "arranque"
			return send
		}
		check := r.registroBandeja
		if err := check.prepararRutas(); err != nil || check.Parent != r.Parent {
			send.Reason = "rutas"
			return send
		}
		if ctx.Err() != nil {
			send.Reason = "consulta"
			return send
		}
		binding := vincularPanel(a, boot)
		send.Binding = &binding
		err = d.AvisarConfirmado(ctx, a, promptBandeja(r.registroBandeja))
		switch {
		case err == nil:
			send.Dispatch = despachoEnviado
		case errors.Is(err, herdr.ErrAvisoRechazado):
			send.Reason = "rechazo"
		default:
			send.Dispatch, send.Reason = despachoIncierto, "transporte"
		}
		return send
	}
	send.Reason = "panel"
	return send
}

func vincularPanel(a herdr.AgenteObservado, boot string) vinculoBandeja {
	return vinculoBandeja{Agent: a.Agent, Boot: boot, Terminal: hashOpcional(a.Terminal),
		Session: a.Session, CwdHash: hashOpcional(a.Cwd), StateSeq: a.StateSeq, CompletionSeq: a.CompletionSeq}
}

func hashOpcional(s string) string {
	if s == "" {
		return ""
	}
	return hashBandeja(s)
}

func motivoEnvio(reason string) string {
	switch reason {
	case "espacio":
		return "el panel no es un destino del espacio actual"
	case "consulta":
		return "no se pudo comprobar el panel en Herdr"
	case "panel":
		return "el panel no está disponible para recibir un encargo"
	case "arranque":
		return "no se pudo identificar el arranque de la máquina"
	case "rutas":
		return "cambiaron las rutas aprobadas antes del envío"
	case "rechazo":
		return "Herdr rechazó el aviso"
	default:
		return "Herdr no confirmó el envío. Inspecciona el panel antes de actuar"
	}
}
