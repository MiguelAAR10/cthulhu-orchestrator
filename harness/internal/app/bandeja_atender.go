package app

import (
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"time"

	"orq/internal/diario"
	"orq/internal/gitx"
	"orq/internal/sysinfo"
	"orq/internal/terminal/herdr"
)

type Accion struct {
	ID        string `json:"id"`
	Key       string `json:"key"`
	Rev       string `json:"prev"`
	By        string `json:"by"`
	Action    string `json:"action"`
	Ref       string `json:"ref,omitempty"`
	Result    string `json:"result,omitempty"`
	Actor     string `json:"actor_name,omitempty"`
	Next      string `json:"next,omitempty"`
	To        string `json:"to,omitempty"`
	Decision  string `json:"decision,omitempty"`
	Outcome   string `json:"outcome,omitempty"`
	Review    string `json:"review,omitempty"`
	Preserved bool   `json:"preserved,omitempty"`
	NoHolders bool   `json:"no_holders,omitempty"`
}

type declaracionBandeja struct {
	Result string    `json:"result"`
	Digest *string   `json:"output_sha256,omitempty"`
	Ref    string    `json:"ref,omitempty"`
	Origin string    `json:"origin"`
	At     time.Time `json:"at,omitzero"`
}

func (d declaracionBandeja) huella() string {
	if d.Result == "" {
		return ""
	}
	return hashBandeja([]any{d.Result, d.Digest, d.Ref, d.Origin})
}

type accionBandeja struct {
	Accion
	V           int                 `json:"v"`
	Project     string              `json:"project"`
	RequestHash string              `json:"request_hash"`
	Cause       string              `json:"cause"`
	After       string              `json:"after,omitempty"`
	Turn        *turnoBandeja       `json:"turn,omitempty"`
	ResultID    string              `json:"result_id,omitempty"`
	WorkHash    string              `json:"work_hash,omitempty"`
	Report      *declaracionBandeja `json:"report,omitempty"`
	ReportHash  string              `json:"report_hash,omitempty"`
	at          time.Time
	event       string
}

type seguimientoBandeja struct {
	owner, decision string
	transition      *accionBandeja
	relayed, frozen declaracionBandeja
	question        declaracionBandeja
}

func (a Accion) valido() bool {
	if !idEncargoValido(a.ID) || !claveBandeja.MatchString(a.Key) || !digestBandeja.MatchString(a.Rev) ||
		!rolBandeja(a.By) || a.Ref != "" && !referenciaBandeja(a.Ref) {
		return false
	}
	if a.Actor != "" && !claveBandeja.MatchString(a.Actor) {
		return false
	}
	claimFields := a.Next != ""
	routeFields := a.To != "" || a.Decision != ""
	closeFields := a.Outcome != "" || a.Review != "" || a.Preserved || a.NoHolders
	switch a.Action {
	case "informar":
		return idExterno.MatchString(a.ID) && resultadoInteractivo(a.Result) && a.Ref != "" &&
			a.Actor == "" && !claimFields && !routeFields && !closeFields
	case "tomar":
		return a.Actor != "" && referenciaBandeja(a.Next) && a.Result == "" && !routeFields && !closeFields
	case "derivar":
		return a.Actor != "" && rolBandeja(a.To) && a.To != a.By && referenciaBandeja(a.Decision) &&
			a.Ref != "" && a.Result == "" && !claimFields && !closeFields
	case "resolver":
		if a.Actor == "" || a.Ref == "" || a.Result != "" || claimFields || routeFields {
			return false
		}
		switch a.Outcome {
		case "revision":
			return idEncargoValido(a.Review) && !a.Preserved && !a.NoHolders
		case "devuelto", "continuar":
			return a.Review == "" && !a.Preserved && !a.NoHolders
		case "detener":
			return a.Review == "" && a.Preserved && a.NoHolders
		}
	}
	return false
}

func idEncargoValido(id string) bool {
	return idExterno.MatchString(id) || strings.HasPrefix(id, "run/") && claveBandeja.MatchString(strings.TrimPrefix(id, "run/"))
}

func rolBandeja(role string) bool { return role == "orquestador" || role == "atena" }

func resultadoInteractivo(result string) bool {
	return result == "terminado" || result == "fallo" || result == "pregunta"
}

func (row accionBandeja) valida(e diario.Evento) bool {
	if !row.Accion.valido() || e.Actor != row.By || e.Paso != row.Action || opBandeja(row.ID) != e.Op ||
		row.RequestHash != hashBandeja(row.Accion) || !digestBandeja.MatchString(row.Cause) ||
		row.After != "" && !digestBandeja.MatchString(row.After) || !row.Turn.valido() ||
		row.ResultID != "" && !digestBandeja.MatchString(row.ResultID) ||
		row.WorkHash != "" && (row.ResultID == "" || !digestBandeja.MatchString(row.WorkHash)) {
		return false
	}
	if row.Report == nil {
		return row.ReportHash == ""
	}
	return (row.Action == "tomar" || row.Action == "informar" && row.Report.Result == "pregunta" && cierreInteractivo(row.Result)) &&
		idExterno.MatchString(row.ID) &&
		resultadoInteractivo(row.Report.Result) && row.ReportHash == row.Report.huella() &&
		(row.Report.Origin == "archivo" || row.Report.Origin == "relevo") &&
		(row.Report.Digest == nil || digestBandeja.MatchString(*row.Report.Digest))
}

func opBandeja(id string) string {
	_, op, _ := strings.Cut(id, "/")
	return op
}

func (h historialBandeja) seguimiento(id string) seguimientoBandeja {
	state := seguimientoBandeja{owner: "orquestador"}
	for _, row := range h.actions[id] {
		switch row.Action {
		case "informar":
			if row.Report != nil {
				state.question = *row.Report
			}
			state.relayed = declaracionBandeja{Result: row.Result, Ref: row.Ref, Origin: "relevo", At: row.at}
			if row.Result == "pregunta" {
				state.question = state.relayed
			}
			continue
		case "tomar":
			if row.Report != nil && (state.frozen.Result == "" || state.frozen.Result == "pregunta" && cierreInteractivo(row.Report.Result)) {
				state.frozen = *row.Report
				if row.Report.Result == "pregunta" {
					state.question = state.frozen
				}
			}
		case "derivar":
			state.owner, state.decision = row.To, row.Decision
		case "resolver":
			state.decision = ""
		}
		state.transition = row
	}
	return state
}

func (state seguimientoBandeja) resuelto() bool {
	return state.transition != nil && state.transition.Action == "resolver" && state.transition.Outcome != "continuar"
}

func (state seguimientoBandeja) declaracion() declaracionBandeja {
	if state.frozen.Result == "" || state.frozen.Result == "pregunta" && cierreInteractivo(state.relayed.Result) {
		return state.relayed
	}
	return state.frozen
}

type turnoBandeja struct {
	Completion *uint64 `json:"completion,string,omitempty"`
	Weak       bool    `json:"weak,omitempty"`
}

func (t *turnoBandeja) valido() bool {
	return t == nil || t.Weak || t.Completion != nil
}

func ultimoTurno(a, b *turnoBandeja) *turnoBandeja {
	if b != nil && (a == nil || b.Completion != nil && (a.Completion == nil || *b.Completion >= *a.Completion)) {
		return b
	}
	return a
}

// reducirEncargo projects a cause and its responsibility, or checks a proposed
// action against a projection whose observations and history were revalidated.
func reducirEncargo(item ItemBandeja, state seguimientoBandeja, h historialBandeja, scope, project string,
	proposed *Accion, view VistaBandeja, events []diario.Evento) (ItemBandeja, error) {
	if proposed != nil {
		return item, proposed.permitida(item, state, view, h, events)
	}
	actions := h.actions[item.ID]
	for _, row := range actions {
		item.turn = ultimoTurno(item.turn, row.Turn)
	}
	for _, row := range h.notices[item.ID] {
		item.turn = ultimoTurno(item.turn, row.Turn)
	}
	reason, fact := causaObservada(&item, scope, actions)
	item.cause = hashBandeja([]any{scope, item.ID, reason, fact})
	if item.Attention.State != "anterior" {
		proyectarAtencion(&item, state, actions, reason)
	}
	item.Rev = hashBandeja([]any{project, item.ID, item.journalRev, item.cause, item.declaration.huella(),
		item.ReportStatus, item.Work, item.evidenceRev})
	return item, nil
}

func proyectarAtencion(item *ItemBandeja, state seguimientoBandeja, actions []*accionBandeja, reason string) {
	item.Attention.Owner = state.owner
	if state.decision != "" {
		item.Attention.Decision = &state.decision
	}
	if a := state.transition; a != nil {
		item.Attention.Ref = a.Ref
		sameCause := item.cause == a.Cause
		if item.partialObservation && item.declaration.Result == "" && item.ReportStatus == "" {
			item.cause = a.Cause
			sameCause = true
		}
		switch {
		case a.Action == "derivar" && sameCause:
			item.requiere("atender_derivacion")
			item.StateSince = a.at
		case a.Action == "tomar" && sameCause:
			item.Attention.State, item.Attention.Next, item.Attention.Actor = "tomado", a.Next, &a.Actor
			item.StateSince = a.at
		case a.Action == "resolver" && (sameCause || state.resuelto() && item.evidenciaRetirada(state.frozen)):
			item.Attention.State, item.Attention.Next = "atendido", ""
			item.Attention.Outcome, item.Attention.Review = a.Outcome, a.Review
			if a.Outcome == "continuar" {
				item.Attention.State = "seguimiento"
			}
			item.StateSince = a.at
		case item.Attention.State != "por_tomar":
			item.requiere("revisar_cambio")
		}
	}
	item.wake = item.Attention.State == "por_tomar" &&
		(state.owner == "orquestador" && (!item.ownPane || item.Execution.Source != "observacion" || item.ReportStatus != "") ||
			state.owner == "atena" && reason == "resultado" && item.ReportStatus == "valido") &&
		!slices.ContainsFunc(actions, func(row *accionBandeja) bool {
			return row.Action != "informar" && row.Cause == item.cause
		})
}

func causaObservada(item *ItemBandeja, scope string, actions []*accionBandeja) (string, any) {
	if item.Mode == "supervisado" {
		return item.Attention.Next, item.evidenceRev
	}
	if d := item.declaration; d.Result != "" {
		stage := "terminal"
		if d.Result == "pregunta" {
			stage = "pregunta"
		}
		item.ResultID = hashBandeja([]any{scope, item.ID, stage})
		item.Execution = EjecucionBandeja{d.Result, "informe"}
		item.StateSince, item.ResultRef = d.At, d.Ref
		item.requiere("revisar_informe")
		if d.Result != "pregunta" && len(item.Work) != 0 && !item.evidenciaDisponible() {
			item.requiere("comprobar_salida")
		}
	}
	switch item.ReportStatus {
	case "cambio", "ausente", "invalido":
		item.requiere("comprobar_informe")
		item.StateSince = time.Time{}
		return item.Attention.Next, []string{item.ReportStatus, item.fileStamp}
	}
	if item.ResultID != "" {
		// Anchor the inspection to the first intact work observed for this
		// result, so taking the inspection does not erase its cause.
		if idx := slices.IndexFunc(actions, func(row *accionBandeja) bool {
			return row.ResultID == item.ResultID && row.WorkHash != ""
		}); idx >= 0 && actions[idx].WorkHash != item.huellaTrabajo() {
			item.requiere("comprobar_salida")
			return "comprobar_salida", []any{item.ResultID, item.Work, item.evidenceRev}
		}
		return "resultado", item.ResultID
	}
	if item.Dispatch == despachoEnviado && item.Observation != nil {
		if retrocede(completion(item.turn), item.observedCompletion) {
			item.requiere("comprobar_turno")
			return item.Attention.Next, item.observedCompletion
		}
		seq := item.observedCompletion
		if seq != nil && (item.dispatchCompletion == nil || *seq > *item.dispatchCompletion) &&
			(completion(item.turn) == nil || *seq > *completion(item.turn)) {
			weak := item.turn != nil && item.turn.Weak && item.turn.Completion == nil
			item.turn = &turnoBandeja{Completion: seq, Weak: weak}
		} else if seq == nil && item.turn == nil && item.Observation.Status == "done" {
			item.turn = &turnoBandeja{Weak: true}
		}
		if item.turn != nil && (item.Attention.Next == "" || item.partialObservation) {
			if item.Observation.Status != "working" {
				item.Execution = EjecucionBandeja{"incierto", "observacion"}
				item.StateSince = time.Time{}
			}
			item.requiere("pedir_informe")
			if item.turn.Weak {
				return "turno", nil
			}
			return "turno", item.turn.Completion
		}
	}
	return item.Attention.Next, item.vinculoObservado()
}

func completion(turn *turnoBandeja) *uint64 {
	if turn == nil {
		return nil
	}
	return turn.Completion
}

func (item ItemBandeja) vinculoObservado() string {
	if item.Observation == nil {
		return ""
	}
	return item.Observation.Match
}

func (item ItemBandeja) huellaTrabajo() string {
	if item.evidenceRev != "" && item.evidenciaDisponible() && len(item.Work) != 0 {
		return hashBandeja(item.evidenceRev)
	}
	return ""
}

func (a accionBandeja) recibo(replay bool) Recibo {
	return Recibo{V: 1, Project: a.Project, ID: a.ID, Key: a.Key, Event: a.event,
		Action: a.Action, Replay: replay}
}

func Atender(ctx context.Context, a Accion) (Recibo, error) {
	a.Ref, a.Next, a.Decision = strings.TrimSpace(a.Ref), strings.TrimSpace(a.Next), strings.TrimSpace(a.Decision)
	receipt := Recibo{V: 1}
	if !a.valido() {
		return receipt, falloBandeja(2, "input", "entrada_invalida", "none", "faltan datos válidos para la acción solicitada")
	}
	s, err := abrirBandeja(ctx)
	if err != nil {
		return receipt, falloBandeja(4, "project", "proyecto_ilegible", "none", "no se pudo identificar el proyecto")
	}
	if top, err := gitx.Principal(ctx, ".", "rev-parse", "--show-toplevel"); err != nil || top != s.root {
		return receipt, falloBandeja(3, "scope", "checkout_no_autorizado", "none", "atiende desde el checkout principal del proyecto")
	}
	if s.validarCarpetaDiario() != nil {
		return receipt, falloBandeja(4, "journal", "diario_inseguro", "none", "la carpeta del diario no es segura")
	}
	if _, err := os.Lstat(s.journal()); err != nil {
		return receipt, falloBandeja(4, "journal", "diario_ilegible", "none", "no se pudo abrir el diario del proyecto")
	}

	// Sample once before the lock. Inside it, confirm the relevant journal
	// events and stat the approved paths again before using these observations.
	view, _ := consultarBandeja(ctx, s, nil, herdr.Nuevo(), nil)
	item := view.item(a.ID)
	request := hashBandeja(a)
	var proposed bool
	err = diario.AnotarSiContext(ctx, s.journal(), func(events []diario.Evento) (*diario.Evento, error) {
		project, err := s.proyecto(ctx, false)
		if err != nil {
			return nil, err
		}
		history, err := s.plegar(ctx, project, events)
		if err != nil {
			return nil, err
		}
		if old := history.actionKeys[a.Key]; old != nil {
			if old.RequestHash != request {
				return nil, conflictoAccion("clave_en_conflicto", "la clave ya corresponde a otra acción")
			}
			receipt = old.recibo(true)
			return nil, nil
		}
		if history.keys[a.Key] != nil {
			return nil, conflictoAccion("clave_en_conflicto", "la clave ya corresponde a una delegación")
		}
		if item == nil || item.Attention.State == "anterior" {
			return nil, conflictoAccion("encargo_no_atendible", "el encargo no está en el relevo activo")
		}
		if view.Coverage.Journal != "ok" || view.Project != project || item.Rev != a.Rev ||
			item.journalRev != history.revisionItem(a.ID, events) || !history.mismasRutas(*item) {
			return nil, conflictoAccion("revision_obsoleta", "la evidencia cambió. Consulta la bandeja antes de actuar")
		}
		state := history.seguimiento(a.ID)
		if _, err := reducirEncargo(*item, state, history, s.common, project, &a, view, events); err != nil {
			return nil, err
		}
		if ctx.Err() != nil {
			return nil, falloBandeja(130, "action", "interrumpido", "none", "acción interrumpida")
		}

		project, err = s.iniciarRelevo(ctx, history, a.ID)
		if err != nil {
			return nil, err
		}
		row := accionBandeja{V: diario.VersionRelevo, Project: project, Accion: a, RequestHash: request,
			Cause: item.cause, Turn: item.turn, After: history.ultimaAccion(a.ID), ResultID: item.ResultID}
		if cierreInteractivo(item.Execution.State) {
			row.WorkHash = item.huellaTrabajo()
		}
		freeze := a.Action == "tomar" && item.declaration.Result != "" &&
			(state.frozen.Result == "" || state.frozen.Result == "pregunta" && cierreInteractivo(item.declaration.Result))
		recordQuestion := a.Action == "informar" && item.declaration.Result == "pregunta" && state.question.Result == ""
		if freeze || recordQuestion {
			capture := item.declaration
			row.Report, row.ReportHash = &capture, capture.huella()
		}
		event := nuevoEventoRelevo(opBandeja(a.ID), a.Action, row)
		event.Actor = a.By
		row.event = hashBandeja(event)
		receipt, proposed = row.recibo(false), true
		return &event, nil
	})
	if err == nil {
		return receipt, nil
	}
	var failure *FalloBandeja
	if errors.As(err, &failure) {
		return receipt, failure
	}
	commit := "none"
	if proposed || receipt.Replay {
		commit = "unknown"
	}
	return Recibo{V: 1}, falloBandeja(4, "journal", "accion_no_confirmada", commit, "no se pudo confirmar la acción en el diario")
}

func (v VistaBandeja) item(id string) *ItemBandeja {
	index := slices.IndexFunc(v.Items, func(i ItemBandeja) bool { return i.ID == id })
	if index < 0 {
		return nil
	}
	return &v.Items[index]
}

func conflictoAccion(code, message string) *FalloBandeja {
	return falloBandeja(3, "action", code, "none", message)
}

func (a Accion) permitida(item ItemBandeja, state seguimientoBandeja, view VistaBandeja, h historialBandeja, events []diario.Evento) error {
	if a.By != item.Attention.Owner {
		return conflictoAccion("rol_no_autorizado", "la responsabilidad corresponde al rol indicado en la bandeja")
	}
	switch a.Action {
	case "informar":
		continuation := item.declaration.Result == "pregunta" && cierreInteractivo(a.Result)
		if !continuation && (state.relayed.Result != "" || item.declaration.Result != "" && item.declaration.Result != a.Result) ||
			item.Attention.State == "atendido" {
			return conflictoAccion("informe_en_conflicto", "ya hay una declaración o disposición incompatible")
		}
		return nil
	case "tomar":
		if item.Attention.State != "por_tomar" && item.Attention.State != "tomado" {
			return conflictoAccion("accion_invalida", "solo se toma un encargo que requiere atención")
		}
		if item.Attention.Actor != nil && a.Ref == "" {
			return conflictoAccion("acuse_existente", "para recuperar el acuse indica la referencia de la inspección previa")
		}
		return nil
	}
	if item.Attention.State != "tomado" || item.Attention.Actor == nil || *item.Attention.Actor != a.Actor {
		return conflictoAccion("acuse_requerido", "la acción requiere el acuse vigente del actor indicado")
	}
	if a.Action == "derivar" {
		return nil
	}
	return a.puedeResolver(item, view, h, events)
}

func (a Accion) puedeResolver(item ItemBandeja, view VistaBandeja, h historialBandeja, events []diario.Evento) error {
	if a.Outcome == "detener" {
		supported := item.Observation == nil || item.Observation.Status != "working" && item.Observation.Status != "blocked"
		for _, run := range recordedRuns(events) {
			if "run/"+run.start.Op == a.ID && run.end == nil && (sysinfo.Vivo(run.agent()) || sysinfo.Vivo(run.supervisor())) {
				supported = false
			}
		}
		if a.By == "atena" && supported {
			return nil
		}
		return conflictoAccion("detencion_no_autorizada", "la detención requiere a Atena, evidencia de preservación y ausencia de titulares")
	}
	if a.Outcome == "continuar" {
		if !cierreInteractivo(item.Execution.State) && (item.Execution.State != "pregunta" || item.Mode == "interactivo") &&
			(item.ReportStatus == "" || item.ReportStatus == "valido") {
			return nil
		}
		return conflictoAccion("continuacion_invalida", "la continuación documenta una inspección aún abierta")
	}
	if item.Execution.State != "terminado" && item.Execution.State != "fallo" && !(item.Execution.State == "pregunta" && item.Answer != "") {
		return conflictoAccion("resultado_pendiente", "la disposición requiere un resultado o una respuesta registrada")
	}
	if !item.evidenciaDisponible() {
		return conflictoAccion("evidencia_pendiente", "hay una discrepancia en el informe o la salida prometida")
	}
	if a.Outcome == "revision" {
		review := view.item(a.Review)
		if review == nil || review.ID == a.ID || review.Attention.State == "anterior" ||
			review.Execution.State != "terminado" || !review.evidenciaDisponible() ||
			item.Ticket != "" && review.Ticket != "" && review.Ticket != item.Ticket ||
			item.Candidate != "" && review.Candidate != "" && item.Candidate != review.Candidate ||
			review.journalRev != h.revisionItem(review.ID, events) || !h.mismasRutas(*review) ||
			!h.revisionIndependiente(item, *review) || h.revisionCircular(a.ID, a.Review) {
			return conflictoAccion("revision_invalida", "vincula una revisión independiente, vigente y del mismo proyecto")
		}
	}
	return nil
}

func (i ItemBandeja) evidenciaDisponible() bool {
	return (i.ReportStatus == "" || i.ReportStatus == "valido") &&
		!slices.ContainsFunc(i.Work, func(w TrabajoBandeja) bool {
			return w.Status != "present" && w.Status != "digest_matched"
		})
}

func (h historialBandeja) revisionIndependiente(item, review ItemBandeja) bool {
	if review.Mode == "supervisado" {
		return review.Role == "review" || review.Role == "exam"
	}
	reviewer := h.ids[review.ID]
	if reviewer == nil || reviewer.send == nil || reviewer.send.Binding == nil || reviewer.send.Binding.Terminal == "" {
		return false
	}
	worker := h.ids[item.ID]
	if worker == nil {
		return true // The original execution ran under the supervisor.
	}
	if worker.Pane == reviewer.Pane || worker.send == nil || worker.send.Binding == nil {
		return false
	}
	a, b := worker.send.Binding, reviewer.send.Binding
	return a.Terminal != "" && a.Terminal != b.Terminal && (a.Session == "" || a.Session != b.Session)
}

func (h historialBandeja) revisionCircular(from, to string) bool {
	visited := map[string]bool{}
	var alcanza func(string) bool
	alcanza = func(id string) bool {
		if id == from {
			return true
		}
		if visited[id] {
			return false
		}
		visited[id] = true
		for _, action := range h.actions[id] {
			if action.Review != "" && alcanza(action.Review) {
				return true
			}
		}
		return false
	}
	return alcanza(to)
}

func (h historialBandeja) revisionItem(id string, events []diario.Evento) string {
	if r := h.ids[id]; r != nil {
		return h.revisionDatos(id, r.event, r.sendEvent)
	}
	for _, r := range recordedRuns(events) {
		if "run/"+r.start.Op == id {
			return h.revisionDatos(id, revisionRun(r))
		}
	}
	return ""
}

func (h historialBandeja) ultimaAccion(id string) string {
	if actions := h.actions[id]; len(actions) != 0 {
		return actions[len(actions)-1].event
	}
	return ""
}

func revisionRun(r recordedRun) string {
	return hashBandeja([]any{r.start, r.end, r.answer, r.cancelled})
}

func (h historialBandeja) revisionDatos(id string, values ...any) string {
	for _, action := range h.actions[id] {
		values = append(values, action.event)
	}
	return hashBandeja(values)
}

func (h historialBandeja) mismasRutas(item ItemBandeja) bool {
	r := h.ids[item.ID]
	if r == nil {
		return true
	}
	dir, err := abrirSalidaBandeja(r.registroBandeja)
	if err != nil {
		return item.fileStamp == "carpeta_insegura"
	}
	defer dir.Close()
	return item.fileStamp == huellaRutas(dir, r.registroBandeja)
}

func huellaRutas(dir *os.File, r registroBandeja) string {
	var parts []any
	for _, path := range []string{r.Report, r.Report + ".final", r.Output} {
		stat, err := statBandeja(dir, path)
		switch {
		case err == nil:
			parts = append(parts, stat.Dev, stat.Ino, stat.Mode, stat.Size, stat.Mtim, stat.Ctim)
		case errors.Is(err, os.ErrNotExist):
			parts = append(parts, "missing")
		default:
			parts = append(parts, "unreadable")
		}
	}
	return hashBandeja(parts)
}
