package app

import (
	"cmp"
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"time"

	"orq/internal/diario"
	"orq/internal/sysinfo"
	"orq/internal/terminal/herdr"
	"orq/internal/vida"
)

type Encargo struct {
	Key, Brief, Output, Pane string
}

type Consulta struct {
	Wait    bool
	Esperar time.Duration
	Desde   string
	Avisar  bool
}

type Recibo struct {
	V        int           `json:"v"`
	Project  string        `json:"project,omitempty"`
	ID       string        `json:"id,omitempty"`
	Key      string        `json:"key,omitempty"`
	Event    string        `json:"event,omitempty"`
	Replay   bool          `json:"replay"`
	Dispatch string        `json:"dispatch,omitempty"`
	Action   string        `json:"action,omitempty"`
	Error    *FalloBandeja `json:"error,omitempty"`
}

type FalloBandeja struct {
	V         int    `json:"v"`
	Code      string `json:"code"`
	Source    string `json:"source"`
	Retryable bool   `json:"retryable"`
	Commit    string `json:"commit"`
	Item      string `json:"item,omitempty"`
	Message   string `json:"message"`
	Exit      int    `json:"-"`
}

func (f *FalloBandeja) Error() string { return f.Message }

type VistaBandeja struct {
	V         int               `json:"v"`
	Project   string            `json:"project,omitempty"`
	Snapshot  string            `json:"snapshot"`
	AsOf      time.Time         `json:"as_of"`
	Coverage  CoberturaBandeja  `json:"coverage"`
	Complete  bool              `json:"complete"`
	Wait      string            `json:"wait,omitempty"`
	Errors    []FalloBandeja    `json:"errors"`
	Counts    ConteoBandeja     `json:"counts"`
	Items     []ItemBandeja     `json:"items"`
	Unmatched []PanelSinEncargo `json:"unmatched"`
	consumer  herdr.AgenteObservado
	boot      string
}

type CoberturaBandeja struct {
	Journal string `json:"journal"`
	Herdr   string `json:"herdr"`
	Scope   string `json:"scope"`
	Reports string `json:"reports"`
}

type ConteoBandeja struct {
	Pending       int `json:"pending"`
	ToTake        int `json:"to_take"`
	Miguel        int `json:"miguel"`
	Earlier       int `json:"earlier"`
	EarlierFailed int `json:"earlier_failed"`
}

type ItemBandeja struct {
	ID                           string              `json:"id"`
	Rev                          string              `json:"rev"`
	StateSince                   time.Time           `json:"state_since,omitzero"`
	AgeSeconds                   *int64              `json:"age_seconds"`
	Mode                         string              `json:"mode"`
	Dispatch                     string              `json:"dispatch,omitempty"`
	Brief                        string              `json:"brief,omitempty"`
	Report                       string              `json:"report,omitempty"`
	ReportStatus                 string              `json:"report_status,omitempty"`
	ResultRef                    string              `json:"result_ref,omitempty"`
	Task                         string              `json:"task,omitempty"`
	Ticket                       string              `json:"ticket,omitempty"`
	Role                         string              `json:"role,omitempty"`
	Intento                      int                 `json:"intento,omitempty"`
	Candidate                    string              `json:"candidate,omitempty"`
	Log                          *LogBandeja         `json:"log,omitempty"`
	Question                     string              `json:"question,omitempty"`
	Answer                       string              `json:"answer,omitempty"`
	Execution                    EjecucionBandeja    `json:"execution"`
	Observation                  *ObservacionBandeja `json:"observation,omitempty"`
	Attention                    AtencionBandeja     `json:"attention"`
	Work                         []TrabajoBandeja    `json:"work"`
	Notice                       string              `json:"notice"`
	NoticeReason                 string              `json:"notice_reason,omitempty"`
	noticed                      bool
	Verification                 string `json:"verification"`
	Acceptance                   string `json:"acceptance"`
	journalRev, cycle, fileStamp string
	evidenceRev                  string
	declaration                  declaracionBandeja
	legacyCycles                 []string
	ordinaryPane                 bool
	ownPane                      bool
	completionSeq                *uint64
	workerReports                [2]string // fingerprints of the original and final reports
}

type LogBandeja struct {
	Ref    string   `json:"ref"`
	Offset *float64 `json:"offset,omitempty"`
}

type EjecucionBandeja struct {
	State  string `json:"state"`
	Source string `json:"source"`
}

type ObservacionBandeja struct {
	Status string `json:"status"`
	Match  string `json:"match"`
	Pane   string `json:"pane,omitempty"`
	Agent  string `json:"agent,omitempty"`
}

type AtencionBandeja struct {
	State    string  `json:"state"`
	Owner    string  `json:"owner"`
	Actor    *string `json:"actor"`
	Decision *string `json:"decision"`
	Next     string  `json:"next,omitempty"`
	Ref      string  `json:"ref,omitempty"`
	Outcome  string  `json:"outcome,omitempty"`
	Review   string  `json:"review,omitempty"`
}

type TrabajoBandeja struct {
	Ref    string `json:"ref"`
	Status string `json:"status"`
}

type PanelSinEncargo struct {
	Workspace string `json:"workspace"`
	Pane      string `json:"pane"`
	Agent     string `json:"agent"`
	Status    string `json:"status"`
}

func nuevaVistaBandeja() VistaBandeja {
	return VistaBandeja{V: 1, AsOf: time.Now().UTC(), Complete: true,
		Coverage: CoberturaBandeja{Journal: "ok", Herdr: "ok", Scope: "approved", Reports: "ok"},
		Errors:   []FalloBandeja{}, Items: []ItemBandeja{}, Unmatched: []PanelSinEncargo{}}
}

func ConsultarBandeja(ctx context.Context, q Consulta) (VistaBandeja, error) {
	if q.Wait || q.Esperar != 0 || q.Desde != "" || q.Avisar {
		return esperarBandeja(ctx, q)
	}
	s, err := abrirBandeja(ctx)
	return consultarBandeja(ctx, s, err, herdr.Nuevo())
}

func consultarBandeja(ctx context.Context, s bandejaStore, projectErr error, driver *herdr.Driver) (VistaBandeja, error) {
	v := nuevaVistaBandeja()
	var events []diario.Evento
	var history historialBandeja
	if projectErr != nil {
		v.Coverage.Journal, v.Coverage.Scope = "unavailable", "unknown"
		v.incompleta("project", "proyecto_ilegible", "", "no se pudo identificar el proyecto")
	} else {
		events, history = v.leerDiario(s)
	}

	workspace := driver.EspacioActual()
	var agents []herdr.AgenteObservado
	if v.Coverage.Scope == "unknown" || workspace == "" {
		v.Coverage.Herdr, v.Coverage.Scope = "unavailable", "unknown"
		v.incompleta("herdr", "espacio_desconocido", "", "no se pudo identificar el espacio autorizado de Herdr")
	} else {
		var err error
		agents, err = driver.Agentes(ctx)
		if err != nil {
			v.Coverage.Herdr = "partial"
			v.incompleta("herdr", "consulta_incompleta", "", err.Error())
		}
	}

	byPane := make(map[string]herdr.AgenteObservado, len(agents))
	for _, a := range agents {
		byPane[a.Pane] = a
	}
	boot, _, bootErr := sysinfo.Arranque()
	v.consumer, v.boot = byPane[driver.PanelActual()], boot
	if bootErr != nil && len(history.items) > 0 {
		v.Coverage.Herdr = "partial"
		v.incompleta("herdr", "arranque_desconocido", "", "no se pudo comprobar el arranque de la máquina")
	}
	matched := map[string]bool{}
	for i := len(history.items) - 1; i >= 0; i-- {
		r := history.items[i]
		a := byPane[r.Pane]
		state := history.seguimiento(r.ID)
		item, match := v.interactivo(*r, a, workspace, boot, matched[r.Pane], state)
		item.ownPane = r.Pane == driver.PanelActual()
		item.journalRev = history.revisionDatos(r.ID, r.event, r.sendEvent)
		state.aplicar(&item)
		item.fijarRevision(v.Project)
		history.avisoActual(&item)
		v.Items = append(v.Items, item)
		matched[r.Pane] = matched[r.Pane] || match
	}
	for _, a := range agents {
		if !matched[a.Pane] {
			v.Unmatched = append(v.Unmatched, PanelSinEncargo{a.Workspace, a.Pane, a.Agent, a.Status})
		}
	}
	slices.SortFunc(v.Unmatched, func(a, b PanelSinEncargo) int { return strings.Compare(a.Pane, b.Pane) })

	runs := recordedRuns(events)
	reservations := v.reservas(s.life, runs)
	earlier := finesAnteriores(events, history)
	for _, run := range runs {
		item := supervisado(run, reservations["run-"+run.start.Op])
		item.journalRev = history.revisionDatos(item.ID, revisionRun(run))
		item.cycle = hashBandeja([]any{revisionRun(run), item.Execution, item.Observation})
		if earlier[run.start.Op] && len(history.actions[item.ID]) == 0 {
			item.Attention = AtencionBandeja{State: "anterior"}
		} else {
			history.seguimiento(item.ID).aplicar(&item)
		}
		item.fijarRevision(v.Project)
		history.avisoActual(&item)
		v.Items = append(v.Items, item)
	}
	slices.SortFunc(v.Items, ordenarBandeja)
	var revisions []string
	for i := range v.Items {
		item := &v.Items[i]
		if !item.StateSince.IsZero() && !item.StateSince.After(v.AsOf) {
			seconds := int64(v.AsOf.Sub(item.StateSince) / time.Second)
			item.AgeSeconds = &seconds
		}
		if item.Attention.State == "anterior" {
			v.Counts.Earlier++
			if item.Execution.State == "fallo" {
				v.Counts.EarlierFailed++
			}
			continue
		}
		if item.Attention.State != "atendido" {
			v.Counts.Pending++
			if item.Attention.Owner == "atena" && item.Attention.Decision != nil {
				v.Counts.Miguel++
			}
		}
		if item.Attention.State == "por_tomar" {
			v.Counts.ToTake++
		}
		// A caller can itself have a registration in this project. Its files
		// and journal are relevant, but its own pane transitions never wake it.
		if item.ownPane {
			revisions = append(revisions, hashBandeja([]any{item.journalRev, item.evidenceRev}))
		} else {
			revisions = append(revisions, item.Rev)
		}
	}
	interrupted := ctx.Err() != nil
	if interrupted {
		v.incompleta("view", "interrumpido", "", "consulta interrumpida")
	}
	slices.Sort(revisions)
	v.Snapshot = v.snapshotAtencion(hashBandeja([]any{v.Project, workspace, v.Coverage, v.Errors, revisions}))
	if interrupted {
		return v, falloBandeja(130, "view", "interrumpido", "none", "consulta interrumpida")
	}
	if !v.Complete {
		return v, falloBandeja(4, "view", "cobertura_parcial", "none", "la bandeja tiene cobertura parcial")
	}
	return v, nil
}

func finesAnteriores(events []diario.Evento, history historialBandeja) map[string]bool {
	var first string
	if len(history.items) > 0 {
		first = history.items[0].ID
	}
	earlier := map[string]bool{}
	started := map[string]bool{}
	for _, e := range events {
		if e.Tipo == "relevo" && e.Paso == "registro" && "ext/"+e.Op == first {
			break
		}
		if e.Tipo != "lanzamiento" || e.Slice != "" || e.Op == "" {
			continue
		}
		switch e.Paso {
		case "inicio":
			started[e.Op] = true
		case "fin":
			if started[e.Op] {
				earlier[e.Op] = true
			}
		}
	}
	return earlier
}

func ordenarBandeja(a, b ItemBandeja) int {
	if order := cmp.Compare(a.prioridad(), b.prioridad()); order != 0 {
		return order
	}
	if a.StateSince.IsZero() != b.StateSince.IsZero() {
		if a.StateSince.IsZero() {
			return 1
		}
		return -1
	}
	order := a.StateSince.Compare(b.StateSince)
	if a.prioridad() != 0 {
		order = -order
	}
	if order != 0 {
		return order
	}
	return cmp.Compare(a.ID, b.ID)
}

func (v *VistaBandeja) incompleta(source, code, id, message string) {
	v.Complete = false
	f := falloBandeja(4, source, code, "none", message)
	f.Item = id
	v.Errors = append(v.Errors, *f)
}

func (v *VistaBandeja) leerDiario(s bandejaStore) ([]diario.Evento, historialBandeja) {
	var events []diario.Evento
	readErr := s.validarCarpetaDiario()
	if readErr == nil {
		events, readErr = diario.LeerEstricto(s.journal())
	}
	project, projectErr := s.proyecto(false)
	v.Project = project
	history, foldErr := s.plegar(project, events)
	switch {
	case projectErr != nil:
		v.Coverage.Journal = "partial"
		v.incompleta("journal", "identidad_invalida", "", "no se pudo comprobar la identidad local del diario")
	case foldErr != nil:
		v.Coverage.Journal = "partial"
		v.incompleta("journal", "historia_incompleta", "", foldErr.Error())
	case errors.Is(readErr, os.ErrNotExist) || readErr == nil && len(events) == 0:
		v.Coverage.Journal = "uninitialized"
		v.incompleta("journal", "diario_sin_inicializar", "", "el proyecto aún no tiene diario")
	case readErr != nil:
		v.Coverage.Journal = "partial"
		var line *diario.LineaDanada
		message := "no se pudo leer el diario completo"
		if errors.As(readErr, &line) {
			message = line.Error()
		}
		v.incompleta("journal", "diario_incompleto", "", message)
	}
	return events, history
}

func nuevoItem(id, mode string) ItemBandeja {
	return ItemBandeja{ID: id, Mode: mode, Execution: EjecucionBandeja{"incierto", "journal"},
		Attention: AtencionBandeja{State: "seguimiento", Owner: "orquestador"},
		Work:      []TrabajoBandeja{}, Notice: "sin_aviso", Verification: "sin_dictamen", Acceptance: "pendiente"}
}

func (i *ItemBandeja) fijarRevision(project string) {
	facts := *i
	facts.StateSince = time.Time{}
	facts.Rev = ""
	if i.Execution.Source == "informe" || i.Execution.Source == "fin" {
		facts.Observation = nil
	}
	if i.Attention.State == "por_tomar" && i.Attention.Next == "pedir_informe" && i.Observation != nil {
		observation := *i.Observation
		observation.Status = "done"
		facts.Observation = &observation
		i.Rev = hashBandeja([]any{project, i.journalRev, i.cycle, facts, i.completionSeq})
		return
	}
	if i.ordinaryPane && (i.Attention.State == "tomado" || i.Attention.Outcome == "continuar") {
		facts.Observation = nil
		facts.Execution = EjecucionBandeja{}
	}
	i.Rev = hashBandeja([]any{project, i.journalRev, i.cycle, facts})
}

func (i ItemBandeja) mismoCiclo(prior string) bool {
	return i.cycle == prior || slices.Contains(i.legacyCycles, prior)
}

func (i ItemBandeja) evidenciaRetirada(frozen declaracionBandeja) bool {
	return i.ReportStatus == "ausente" || i.fileStamp == "carpeta_insegura" ||
		(i.ReportStatus == "valido" || i.ReportStatus == "") && frozen.Result != "" && frozen.huella() == i.declaration.huella() &&
			slices.ContainsFunc(i.Work, func(work TrabajoBandeja) bool {
				return work.Status == "missing" || work.Status == "unreadable"
			})
}

func (i ItemBandeja) prioridad() int {
	switch {
	case i.Attention.State == "anterior":
		return 4
	case i.Attention.State == "atendido":
		return 3
	case i.Attention.State == "por_tomar" || i.Attention.State == "tomado":
		return 0
	case i.Execution.State == "activo":
		return 1
	default:
		return 2
	}
}

func (i *ItemBandeja) requiere(next string) {
	i.Attention.State, i.Attention.Next = "por_tomar", next
}

func (v *VistaBandeja) interactivo(r encargoRegistrado, a herdr.AgenteObservado, workspace, boot string, newer bool, state seguimientoBandeja) (ItemBandeja, bool) {
	item := nuevoItem(r.ID, "interactivo")
	item.Brief, item.Report, item.Dispatch = r.Brief, r.Report, r.dispatch()
	item.Execution = EjecucionBandeja{"registrado", "registro"}
	item.StateSince = r.registeredAt
	if r.send != nil {
		item.StateSince = r.sentAt
	}
	switch item.Dispatch {
	case despachoRechazado:
		item.requiere("comprobar_destino")
	case despachoIncierto:
		item.Execution = EjecucionBandeja{"incierto", "envio"}
		item.requiere("inspeccionar_envio")
	}
	local := workspace != "" && strings.HasPrefix(r.Pane, workspace+":")
	matched := false
	if local && !newer && r.send != nil && r.send.Binding != nil && item.Dispatch != despachoRechazado {
		match := r.send.Binding.comparar(a, boot)
		if boot == "" || match == "missing" && v.Coverage.Herdr != "ok" {
			match = "unknown"
		}
		switch match {
		case "missing", "different", "unknown":
			item.Observation = &ObservacionBandeja{Status: "unknown", Match: match, Pane: r.Pane}
		default:
			matched = true
			item.Observation = &ObservacionBandeja{Status: a.Status, Match: match, Pane: a.Pane, Agent: a.Agent}
		}
		if item.Dispatch == despachoEnviado {
			item.observarPanel(match, a, r.send.Binding)
		}
	} else if item.Dispatch == despachoEnviado {
		item.Execution = EjecucionBandeja{"incierto", "observacion"}
		item.requiere("inspeccionar_panel")
	}

	workFingerprint := v.evidenciaInteractiva(&item, r.registroBandeja, state)
	if item.declaration.Result != "" {
		d := item.declaration
		item.Execution = EjecucionBandeja{d.Result, "informe"}
		item.StateSince, item.ResultRef = d.At, d.Ref
		item.requiere("revisar_informe")
		if d.Result != "pregunta" && item.Work[0].Status != "present" && item.Work[0].Status != "digest_matched" {
			item.requiere("comprobar_salida")
		}
	}
	if item.ReportStatus == "cambio" || item.ReportStatus == "ausente" || item.ReportStatus == "invalido" {
		item.requiere("comprobar_informe")
		item.StateSince = time.Time{}
	}
	// Pane activity can change after the worker declares a result. It does
	// not start another attention cycle for that declaration.
	observation := item.Observation
	if item.declaration.Result != "" {
		observation = nil
	}
	item.evidenceRev = hashBandeja([]any{item.declaration.huella(), item.ReportStatus, workFingerprint, item.Work})
	item.cycle = hashBandeja([]any{r.event, r.sendEvent, item.evidenceRev, item.Execution, observation, item.Attention.Next})
	// Normal foreground activity does not supersede a claim or continuation.
	// Recognize the cycle hashes already recorded by earlier versions.
	if item.Dispatch == despachoEnviado && observation != nil &&
		(observation.Match == "matched" || observation.Match == "weak") &&
		(item.ReportStatus == "" || item.ReportStatus == "valido") {
		switch observation.Status {
		case "idle", "done", "working":
			item.ordinaryPane = true
			item.legacyCycles = ciclosPanelOrdinario(r, item.evidenceRev, *observation)
			item.cycle = item.legacyCycles[0]
		}
	}
	return item, matched
}

func ciclosPanelOrdinario(r encargoRegistrado, evidence string, observation ObservacionBandeja) []string {
	var cycles []string
	for _, sample := range []struct {
		status string
		fact   EjecucionBandeja
		next   string
	}{
		{"done", EjecucionBandeja{"incierto", "observacion"}, "pedir_informe"},
		{"idle", EjecucionBandeja{"incierto", "observacion"}, "pedir_informe"},
		{"idle", EjecucionBandeja{"registrado", "registro"}, ""},
		{"working", EjecucionBandeja{"activo", "observacion"}, ""},
	} {
		observation.Status = sample.status
		cycles = append(cycles, hashBandeja([]any{r.event, r.sendEvent, evidence, sample.fact, &observation, sample.next}))
	}
	return cycles
}

func (v *VistaBandeja) evidenciaInteractiva(item *ItemBandeja, r registroBandeja, state seguimientoBandeja) string {
	item.declaration = state.declaracion()
	falla := func(source, code, message string) {
		if !state.resuelto() {
			v.Coverage.Reports = "partial"
			v.incompleta(source, code, r.ID, message)
		}
	}
	dir, err := abrirSalidaBandeja(r)
	if err != nil {
		falla("report", "carpeta_insegura", "no se pudo comprobar la carpeta aprobada del informe")
		status := "unreadable"
		if errors.Is(err, os.ErrNotExist) {
			status = "missing"
		}
		item.Work = append(item.Work, TrabajoBandeja{r.Output, status})
		item.ReportStatus, item.fileStamp = "invalido", "carpeta_insegura"
		item.requiere("comprobar_carpeta")
		return ""
	}
	defer dir.Close()
	item.fileStamp = huellaRutas(dir, r)
	var reports [2]string
	item.declaration, item.ReportStatus, reports = leerDeclaracion(dir, r, state)
	if item.ReportStatus == "invalido" {
		falla("report", "informe_invalido", "el informe no se pudo validar")
	}
	work, fingerprint, err := observarTrabajo(dir, r.Output, item.declaration.Digest)
	if err != nil {
		falla("output", "salida_ilegible", "la salida no se pudo comprobar")
		item.requiere("comprobar_salida")
	}
	current, err := abrirSalidaBandeja(r)
	if err != nil {
		falla("report", "carpeta_insegura", "la carpeta aprobada cambió durante la lectura")
		item.Work = append(item.Work, TrabajoBandeja{r.Output, "unreadable"})
		item.ReportStatus, item.fileStamp = "invalido", "carpeta_insegura"
		item.requiere("comprobar_carpeta")
		item.declaration = state.declaracion()
		return ""
	}
	current.Close()
	if item.fileStamp != huellaRutas(dir, r) {
		falla("report", "evidencia_en_cambio", "el informe o la salida cambió durante la lectura")
		item.fileStamp = ""
	} else if item.ReportStatus == "valido" {
		item.workerReports = reports
	}
	item.Work = append(item.Work, work)
	return fingerprint
}

func (b vinculoBandeja) comparar(a herdr.AgenteObservado, boot string) string {
	if a.Pane == "" {
		return "missing"
	}
	if b.Boot != boot || b.Agent != a.Agent ||
		b.Session != "" && a.Session != "" && b.Session != a.Session ||
		b.Terminal != "" && a.Terminal != "" && b.Terminal != hashOpcional(a.Terminal) ||
		b.CwdHash != "" && a.Cwd != "" && b.CwdHash != hashOpcional(a.Cwd) ||
		retrocede(b.StateSeq, a.StateSeq) || retrocede(b.CompletionSeq, a.CompletionSeq) {
		return "different"
	}
	if a.Session == "" || b.Session == "" {
		return "weak"
	}
	return "matched"
}

func retrocede(before, after *uint64) bool {
	return before != nil && after != nil && *after < *before
}

func (i *ItemBandeja) observarPanel(match string, a herdr.AgenteObservado, b *vinculoBandeja) {
	defer func() {
		if i.Execution.Source == "observacion" {
			i.StateSince = time.Time{}
		}
	}()
	switch {
	case match == "missing" || match == "different" || match == "unknown":
		i.Execution = EjecucionBandeja{"incierto", "observacion"}
		i.requiere("inspeccionar_panel")
	case a.Status == "blocked":
		i.Execution = EjecucionBandeja{"activo", "observacion"}
		i.requiere("desbloquear_panel")
	case a.Status == "working":
		i.Execution = EjecucionBandeja{"activo", "observacion"}
	case a.Status == "done" && a.CompletionSeq == nil,
		(a.Status == "done" || a.Status == "idle") && a.CompletionSeq != nil &&
			(b.CompletionSeq == nil || *a.CompletionSeq > *b.CompletionSeq):
		i.Execution = EjecucionBandeja{"incierto", "observacion"}
		i.requiere("pedir_informe")
		i.completionSeq = a.CompletionSeq
	case a.Status == "unknown":
		i.Execution = EjecucionBandeja{"incierto", "observacion"}
		i.requiere("inspeccionar_panel")
	}
}

func (v *VistaBandeja) reservas(env vida.Entorno, runs []recordedRun) map[string]vida.Registro {
	var regs []vida.Registro
	for _, run := range runs {
		if run.end == nil && run.agent().PID > 0 {
			var err error
			regs, err = vida.Leer(env)
			if err != nil {
				v.incompleta("vida", "reservas_ilegibles", "", "no se pudieron leer las reservas de ejecución")
			}
			break
		}
	}
	byName := make(map[string]vida.Registro, len(regs))
	for _, reg := range regs {
		byName[reg.Nombre] = reg
	}
	for _, run := range runs {
		if run.end == nil && run.agent().PID > 0 {
			if reg, found := byName["run-"+run.start.Op]; found && reg.PID == 0 {
				v.incompleta("vida", "reserva_ilegible", "run/"+run.start.Op, "no se pudo validar la reserva de ejecución")
			}
		}
	}
	return byName
}

func supervisado(r recordedRun, reservation vida.Registro) ItemBandeja {
	item := nuevoItem("run/"+r.start.Op, "supervisado")
	item.StateSince = r.start.TS
	item.Role, item.Ticket, item.Intento = dataString(r.start, "role"), dataString(r.start, "ticket"), r.start.Intento
	item.Task, item.Candidate = dataString(r.start, "task"), dataString(r.start, "candidate")
	if log := dataString(r.start, "log"); referenciaBandeja(log) {
		item.Log = &LogBandeja{Ref: log}
		if offset, ok := r.start.Datos["log_offset"].(float64); ok && offset >= 0 {
			item.Log.Offset = &offset
		}
	}
	if r.end != nil {
		item.Execution.Source = "fin"
		item.StateSince = r.end.TS
		switch r.end.Resultado {
		case "ok":
			item.Execution.State = "terminado"
		case "fallo":
			item.Execution.State = "fallo"
		case "question":
			item.Execution.State = "pregunta"
			item.Question = dataString(*r.end, "question")
		}
		if sha := dataString(*r.end, "candidate"); sha != "" {
			item.Candidate = sha
		}
		item.requiere("revisar_resultado")
	}
	if r.answer != nil {
		item.Answer = dataString(*r.answer, "file")
	}
	if r.end == nil {
		agent, sup := r.agent(), r.supervisor()
		switch {
		case reservation.PID == agent.PID && reservation.Starttime == agent.Starttime &&
			reservation.Supervisor != nil && *reservation.Supervisor == sup && sysinfo.Vivo(agent) && sysinfo.Vivo(sup):
			item.Execution = EjecucionBandeja{"activo", "reserva"}
			item.Observation = &ObservacionBandeja{Status: "working", Match: "weak"}
			item.StateSince = reservation.Lanzado
			if r.cancelled {
				item.requiere("comprobar_cancelacion")
			}
		default:
			if agent.PID > 0 {
				item.StateSince = time.Time{}
			}
			item.requiere("inspeccionar_ejecucion")
		}
	}
	return item
}
