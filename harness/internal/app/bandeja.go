package app

import (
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

type Consulta struct{}

type Recibo struct {
	V        int           `json:"v"`
	Project  string        `json:"project,omitempty"`
	ID       string        `json:"id,omitempty"`
	Key      string        `json:"key,omitempty"`
	Event    string        `json:"event,omitempty"`
	Replay   bool          `json:"replay"`
	Dispatch string        `json:"dispatch,omitempty"`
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
	Errors    []FalloBandeja    `json:"errors"`
	Counts    ConteoBandeja     `json:"counts"`
	Items     []ItemBandeja     `json:"items"`
	Unmatched []PanelSinEncargo `json:"unmatched"`
}

type CoberturaBandeja struct {
	Journal string `json:"journal"`
	Herdr   string `json:"herdr"`
	Scope   string `json:"scope"`
	Reports string `json:"reports"`
}

type ConteoBandeja struct {
	Pending int `json:"pending"`
	ToTake  int `json:"to_take"`
	Miguel  int `json:"miguel"`
}

type ItemBandeja struct {
	ID           string              `json:"id"`
	Rev          string              `json:"rev"`
	Mode         string              `json:"mode"`
	Dispatch     string              `json:"dispatch,omitempty"`
	Brief        string              `json:"brief,omitempty"`
	Report       string              `json:"report,omitempty"`
	Task         string              `json:"task,omitempty"`
	Ticket       string              `json:"ticket,omitempty"`
	Role         string              `json:"role,omitempty"`
	Intento      int                 `json:"intento,omitempty"`
	Candidate    string              `json:"candidate,omitempty"`
	Log          *LogBandeja         `json:"log,omitempty"`
	Question     string              `json:"question,omitempty"`
	Answer       string              `json:"answer,omitempty"`
	Execution    EjecucionBandeja    `json:"execution"`
	Observation  *ObservacionBandeja `json:"observation,omitempty"`
	Attention    AtencionBandeja     `json:"attention"`
	Work         []TrabajoBandeja    `json:"work"`
	Notice       string              `json:"notice"`
	Verification string              `json:"verification"`
	Acceptance   string              `json:"acceptance"`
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

func ConsultarBandeja(ctx context.Context, _ Consulta) (VistaBandeja, error) {
	v := VistaBandeja{V: 1, AsOf: time.Now().UTC(), Complete: true,
		Coverage: CoberturaBandeja{Journal: "ok", Herdr: "ok", Scope: "approved", Reports: "ok"},
		Errors:   []FalloBandeja{}, Items: []ItemBandeja{}, Unmatched: []PanelSinEncargo{}}
	var events []diario.Evento
	var history historialBandeja
	s, err := abrirBandeja(ctx)
	if err != nil {
		v.Coverage.Journal, v.Coverage.Scope = "unavailable", "unknown"
		v.incompleta("project", "proyecto_ilegible", "", "no se pudo identificar el proyecto")
	} else {
		events, history = v.leerDiario(s)
	}

	driver := herdr.Nuevo()
	workspace := driver.EspacioActual()
	var agents []herdr.AgenteObservado
	if v.Coverage.Scope == "unknown" || workspace == "" {
		v.Coverage.Herdr, v.Coverage.Scope = "unavailable", "unknown"
		v.incompleta("herdr", "espacio_desconocido", "", "no se pudo identificar el espacio autorizado de Herdr")
	} else {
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
	if bootErr != nil && len(history.items) > 0 {
		v.Coverage.Herdr = "partial"
		v.incompleta("herdr", "arranque_desconocido", "", "no se pudo comprobar el arranque de la máquina")
	}
	matched := map[string]bool{}
	for i := len(history.items) - 1; i >= 0; i-- {
		r := history.items[i]
		a := byPane[r.Pane]
		item, match := v.interactivo(*r, a, workspace, boot, matched[r.Pane])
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
	for _, run := range runs {
		v.Items = append(v.Items, supervisado(run, reservations["run-"+run.start.Op]))
	}
	slices.SortStableFunc(v.Items, func(a, b ItemBandeja) int {
		return a.prioridad() - b.prioridad()
	})
	v.Counts.Pending = len(v.Items)
	var revisions []string
	for _, item := range v.Items {
		if item.Attention.State == "por_tomar" {
			v.Counts.ToTake++
		}
		revisions = append(revisions, item.Rev)
	}
	interrupted := ctx.Err() != nil
	if interrupted {
		v.incompleta("view", "interrumpido", "", "consulta interrumpida")
	}
	v.Snapshot = hashBandeja([]any{v.Project, v.Coverage, v.Errors, revisions, v.Unmatched})
	if interrupted {
		return v, falloBandeja(130, "view", "interrumpido", "none", "consulta interrumpida")
	}
	if !v.Complete {
		return v, falloBandeja(4, "view", "cobertura_parcial", "none", "la bandeja tiene cobertura parcial")
	}
	return v, nil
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

func (i ItemBandeja) prioridad() int {
	switch {
	case i.Attention.State == "por_tomar":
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

func (v *VistaBandeja) interactivo(r encargoRegistrado, a herdr.AgenteObservado, workspace, boot string, newer bool) (ItemBandeja, bool) {
	item := nuevoItem(r.ID, "interactivo")
	item.Brief, item.Report, item.Dispatch = r.Brief, r.Report, r.dispatch()
	item.Execution = EjecucionBandeja{"registrado", "registro"}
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

	report, workFingerprint := v.evidenciaInteractiva(&item, r.registroBandeja)
	if report.Result != "" {
		item.Execution = EjecucionBandeja{report.Result, "informe"}
		item.requiere("revisar_informe")
		if item.Work[0].Status == "missing" || item.Work[0].Status == "changed" || item.Work[0].Status == "unreadable" {
			item.requiere("comprobar_salida")
		}
	}
	item.Rev = hashBandeja([]any{r.event, r.sendEvent, report, workFingerprint, item})
	return item, matched
}

func (v *VistaBandeja) evidenciaInteractiva(item *ItemBandeja, r registroBandeja) (informeBandeja, string) {
	dir, err := abrirSalidaBandeja(r)
	if err != nil {
		v.Coverage.Reports = "partial"
		v.incompleta("report", "carpeta_insegura", r.ID, "no se pudo comprobar la carpeta aprobada del informe")
		item.Work = append(item.Work, TrabajoBandeja{r.Output, "unreadable"})
		item.requiere("comprobar_carpeta")
		return informeBandeja{}, ""
	}
	defer dir.Close()
	report, err := leerInforme(dir, r)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		v.Coverage.Reports = "partial"
		v.incompleta("report", "informe_invalido", r.ID, "el informe no se pudo validar")
		item.requiere("comprobar_informe")
	}
	work, fingerprint, err := observarTrabajo(dir, r.Output, report.OutputSHA256)
	if err != nil {
		v.Coverage.Reports = "partial"
		v.incompleta("output", "salida_ilegible", r.ID, "la salida no se pudo comprobar")
		item.requiere("comprobar_salida")
	}
	current, err := abrirSalidaBandeja(r)
	if err != nil {
		v.Coverage.Reports = "partial"
		v.incompleta("report", "carpeta_insegura", r.ID, "la carpeta aprobada cambió durante la lectura")
		item.Work = append(item.Work, TrabajoBandeja{r.Output, "unreadable"})
		item.requiere("comprobar_carpeta")
		return informeBandeja{}, ""
	}
	current.Close()
	item.Work = append(item.Work, work)
	return report, fingerprint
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
	switch {
	case match == "missing" || match == "different" || match == "unknown":
		i.Execution = EjecucionBandeja{"incierto", "observacion"}
		i.requiere("inspeccionar_panel")
	case a.Status == "blocked":
		i.Execution = EjecucionBandeja{"activo", "observacion"}
		i.requiere("desbloquear_panel")
	case a.Status == "working":
		i.Execution = EjecucionBandeja{"activo", "observacion"}
	case a.Status == "done" || a.Status == "idle" && a.CompletionSeq != nil &&
		(b.CompletionSeq == nil || *a.CompletionSeq > *b.CompletionSeq):
		i.Execution = EjecucionBandeja{"incierto", "observacion"}
		i.requiere("pedir_informe")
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
			if r.cancelled {
				item.requiere("comprobar_cancelacion")
			}
		default:
			item.requiere("inspeccionar_ejecucion")
		}
	}
	item.Rev = hashBandeja([]any{r.start, r.end, r.answer, r.cancelled, item})
	return item
}
