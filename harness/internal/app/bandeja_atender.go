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
	Cycle       string              `json:"cycle"`
	Report      *declaracionBandeja `json:"report,omitempty"`
	ReportHash  string              `json:"report_hash,omitempty"`
	at          time.Time
	event       string
}

type seguimientoBandeja struct {
	owner, actor, decision, ref string
	transition                  *accionBandeja
	relayed, frozen             declaracionBandeja
	question                    declaracionBandeja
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
		row.RequestHash != hashBandeja(row.Accion) || !digestBandeja.MatchString(row.Cycle) {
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
			state.actor = row.Actor
			if row.Report != nil && (state.frozen.Result == "" || state.frozen.Result == "pregunta" && cierreInteractivo(row.Report.Result)) {
				state.frozen = *row.Report
				if row.Report.Result == "pregunta" {
					state.question = state.frozen
				}
			}
		case "derivar":
			state.owner, state.actor, state.decision = row.To, "", row.Decision
		case "resolver":
			state.actor, state.decision = "", ""
		}
		state.ref, state.transition = row.Ref, row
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

func (state seguimientoBandeja) aplicar(item *ItemBandeja) {
	item.Attention.Owner = state.owner
	if state.decision != "" {
		item.Attention.Decision = &state.decision
	}
	a := state.transition
	if a == nil {
		return
	}
	item.Attention.Ref = state.ref
	if state.actor != "" {
		item.Attention.Actor = &state.actor
	}
	// A referral survives a change of evidence. A take or disposition applies
	// to the evidence its claimant saw, so a new cycle brings it back to view.
	if a.Action == "derivar" {
		item.requiere("atender_derivacion")
		item.StateSince = a.at
		return
	}
	if !item.mismoCiclo(a.Cycle) && !(state.resuelto() && item.evidenciaRetirada(state.frozen)) {
		if a.Action == "tomar" || a.Action == "resolver" {
			item.requiere("revisar_cambio")
		}
		return
	}
	item.StateSince = a.at
	switch a.Action {
	case "tomar":
		item.Attention.State, item.Attention.Next = "tomado", a.Next
	case "resolver":
		item.Attention.State, item.Attention.Next = "atendido", ""
		item.Attention.Outcome, item.Attention.Review = a.Outcome, a.Review
		if a.Outcome == "continuar" {
			item.Attention.State = "seguimiento"
		}
	}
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
	view, _ := ConsultarBandeja(ctx, Consulta{})
	item := view.item(a.ID)
	request := hashBandeja(a)
	var proposed bool
	err = diario.AnotarSi(s.journal(), func(events []diario.Evento) (*diario.Evento, error) {
		project, err := s.proyecto(false)
		if err != nil {
			return nil, err
		}
		history, err := s.plegar(project, events)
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
		if err := a.permitida(*item, view, history, events); err != nil {
			return nil, err
		}
		if ctx.Err() != nil {
			return nil, falloBandeja(130, "action", "interrumpido", "none", "acción interrumpida")
		}

		project, err = s.iniciarRelevo(history, a.ID)
		if err != nil {
			return nil, err
		}
		row := accionBandeja{V: 1, Project: project, Accion: a, RequestHash: request, Cycle: item.cycle}
		state := history.seguimiento(a.ID)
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

func (a Accion) permitida(item ItemBandeja, view VistaBandeja, h historialBandeja, events []diario.Evento) error {
	if a.By != item.Attention.Owner {
		return conflictoAccion("rol_no_autorizado", "la responsabilidad corresponde al rol indicado en la bandeja")
	}
	switch a.Action {
	case "informar":
		state := h.seguimiento(a.ID)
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
