package app

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"orq/internal/diario"
	"orq/internal/sysinfo"
	"orq/internal/terminal/herdr"
)

const plazoBandeja = 24 * time.Hour
const intervaloBandeja = 2 * time.Second

// Include outstanding attention and known worker reports in the opaque
// cursor so they can be compared even before the first sample.
func (v VistaBandeja) snapshotAtencion(digest string) string {
	var revisions []string
	for _, item := range v.Items {
		if item.cause != "" {
			revisions = append(revisions, item.cause)
		}
	}
	if len(revisions) == 0 {
		return digest
	}
	slices.Sort(revisions)
	raw, _ := hex.DecodeString(strings.Join(revisions, ""))
	return digest + "." + base64.RawURLEncoding.EncodeToString(raw)
}

func atencionDesde(cursor string) (map[string]bool, bool) {
	digest, encoded, extended := strings.Cut(cursor, ".")
	if !digestBandeja.MatchString(digest) {
		return nil, false
	}
	initial := map[string]bool{}
	if !extended {
		return initial, true
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(encoded)
	if err != nil || len(raw) == 0 || len(raw)%32 != 0 {
		return nil, false
	}
	for i := 0; i < len(raw); i += 32 {
		initial[hex.EncodeToString(raw[i:i+32])] = true
	}
	return initial, true
}

// esperarBandeja keeps one foreground command per consumer. A shell may
// background that command without creating a second waiter.
func esperarBandeja(ctx context.Context, q Consulta) (result VistaBandeja, resultErr error) {
	initial, valid := atencionDesde(q.Desde)
	if q.Esperar <= 0 || q.Esperar > plazoBandeja || !valid {
		return falloEspera(2, "entrada_invalida", "indica --esperar DURATION de hasta 24h y el snapshot de --desde")
	}
	waitCtx, cancel := context.WithTimeout(ctx, q.Esperar)
	defer cancel()
	defer func() {
		if waitCtx.Err() != nil {
			if result.V == 0 {
				result = nuevaVistaBandeja()
				result.Complete = false
				result.Coverage = CoberturaBandeja{Journal: "unknown", Herdr: "unknown", Scope: "unknown", Reports: "unknown"}
			}
			result.Wait = "plazo_agotado"
			failure := falloBandeja(5, "wait", result.Wait, "none", "terminó el plazo de espera")
			if ctx.Err() != nil {
				result.Wait = "interrumpido"
				failure = falloBandeja(130, "wait", result.Wait, "none", "espera interrumpida")
				result.Complete = false
			}
			if result.noticeCommit != "" {
				failure.Commit = result.noticeCommit
			}
			result.Errors = append(result.Errors, *failure)
			resultErr = failure
		}
		switch {
		case result.Wait == "cambio" && result.perdidaEspera() == "":
			result.Coverage.Orquestador = "activa"
		case result.Wait == "plazo_agotado" || result.Wait == "interrumpido" || result.Wait == "sin_cobertura":
			result.Coverage.Orquestador = "interrumpida"
		}
	}()
	d := herdr.Nuevo()
	if d.EspacioActual() == "" {
		view, err := ConsultarBandeja(waitCtx, Consulta{})
		view.Wait = "sin_cobertura"
		return view, err
	}
	lock, err := tomarEspera(d.PanelActual())
	if errors.Is(err, syscall.EWOULDBLOCK) {
		return falloEspera(3, "espera_existente", "este consumidor ya tiene una espera activa")
	}
	if err != nil {
		return falloEspera(4, "espera_ilegible", "no se pudo registrar la espera del consumidor")
	}
	defer lock.Close()

	store, projectErr := abrirBandeja(waitCtx)
	view, err := consultarBandeja(waitCtx, store, projectErr, d, nil)
	initialProject := view.Project
	var projectSealed bool
	if projectErr == nil {
		_, markerErr := store.marca()
		projectSealed = markerErr == nil
	}
	var target herdr.AgenteObservado
	var binding vinculoBandeja
	var lost string
	for {
		if waitCtx.Err() != nil {
			return view, err
		}
		globalLoss := view.perdidaEspera()
		loss := globalLoss
		if loss == "" && q.Avisar {
			if target.Pane == "" {
				target = view.consumer
				binding = vincularPanel(target, view.boot)
				if target.Agent != "codex" || target.Terminal == "" || target.Session == "" || view.boot == "" {
					return falloEspera(3, "consumidor_sin_identidad", "el aviso exige identificar la sesión Codex y el terminal del consumidor")
				}
			}
			loss = identidadAviso(view.consumer, target, binding, view.boot)
		}
		if loss != "" && (loss == lost || view.Coverage.Scope == "unknown") {
			view.Wait = "sin_cobertura"
			if globalLoss == "" {
				view.incompleta("notice", loss, "", motivoAviso(loss))
				err = falloBandeja(4, "notice", loss, "none", motivoAviso(loss))
			}
			return view, err
		}
		lost = loss
		if loss == "" {
			if item := nuevaAtencion(view, initial, q.Avisar); item != nil {
				if !q.Avisar {
					view.Wait = "cambio"
					return view, err
				}
				if view.consumer.ListoParaAviso() {
					if _, reason := comprobarDestinoAviso(waitCtx, d, target, binding); reason == "" && waitCtx.Err() == nil {
						fresh, noticeErr := avisarCambio(waitCtx, store, view, *item, d, target, binding)
						if !errors.Is(noticeErr, errAvisoSinIntento) {
							return fresh, noticeErr
						}
						view = fresh
					}
				}
			}
		}
		timer := time.NewTimer(intervaloBandeja)
		select {
		case <-waitCtx.Done():
			timer.Stop()
		case <-timer.C:
			next, nextErr := consultarBandeja(waitCtx, store, projectErr, d, &view)
			if waitCtx.Err() != nil {
				continue
			}
			if projectSealed && next.Project != "" && next.Project != initialProject {
				view.Wait = "sin_cobertura"
				view.Coverage.Journal = "partial"
				view.incompleta("project", "proyecto_cambio", "", "cambió la identidad del proyecto durante la espera")
				return view, falloBandeja(4, "project", "proyecto_cambio", "none", "cambió la identidad del proyecto durante la espera")
			}
			view, err = next, nextErr
		}
	}
}

// A bad report is attention for that item. Coverage needed for the wait itself
// is lost only if two consecutive samples cannot cover the same source.
func (v VistaBandeja) perdidaEspera() string {
	for _, failure := range v.Errors {
		if failure.Item == "" || failure.Source != "report" && failure.Source != "output" {
			return failure.Source
		}
	}
	return ""
}

func falloEspera(exit int, code, message string) (VistaBandeja, error) {
	failure := falloBandeja(exit, "wait", code, "none", message)
	view := nuevaVistaBandeja()
	view.Wait, view.Complete, view.Errors = "rechazado", false, []FalloBandeja{*failure}
	view.Coverage = CoberturaBandeja{Journal: "unknown", Herdr: "unknown", Scope: "unknown", Reports: "unknown", Orquestador: "desconocida"}
	return view, failure
}

func tomarEspera(pane string) (*os.File, error) {
	dir := filepath.Join(RaizVida(), "esperas-relevo")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(dir, hashBandeja(pane)+".lock"),
		os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0600)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err == nil && !info.Mode().IsRegular() {
		err = errors.New("el candado de espera no es regular")
	}
	if err == nil {
		err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	}
	if err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

type avisoBandeja struct {
	V       int           `json:"v"`
	Project string        `json:"project"`
	ID      string        `json:"id"`
	Key     string        `json:"notice_key"`
	Pane    string        `json:"pane"`
	Target  string        `json:"target_hash"`
	Prev    string        `json:"prev,omitempty"`
	State   string        `json:"notice"`
	Reason  string        `json:"reason,omitempty"`
	Skipped bool          `json:"skipped,omitempty"`
	Turn    *turnoBandeja `json:"turn,omitempty"`
	event   string
}

func (a avisoBandeja) valida(e diario.Evento) bool {
	if !idEncargoValido(a.ID) || opBandeja(a.ID) != e.Op || !digestBandeja.MatchString(a.Key) ||
		!herdr.PanelValido(a.Pane) || !digestBandeja.MatchString(a.Target) || !a.Turn.valido() {
		return false
	}
	if e.Paso == "aviso_registro" {
		return !a.Skipped && a.State == "entrega_incierta" && a.Reason == "sin_confirmacion" && a.Prev == ""
	}
	return digestBandeja.MatchString(a.Prev) && (!a.Skipped || a.State == "no_entregado") &&
		(a.State == "entregado" && a.Reason == "" ||
			a.State == "entrega_incierta" && a.Reason == "transporte" ||
			a.State == "no_entregado" && (a.Reason == "ocupado" || a.Reason == "bloqueado" || a.Reason == "no_listo" ||
				a.Reason == "ausente" || a.Reason == "identidad" || a.Reason == "consulta"))
}

func (i ItemBandeja) claveAviso() string {
	return hashBandeja([]string{i.cause, "orquestador"})
}

func (h historialBandeja) avisoActual(item *ItemBandeja) {
	if row := h.buscarAviso(item.ID, item.claveAviso()); row != nil {
		item.Notice, item.NoticeReason, item.noticed = row.State, row.Reason, !row.Skipped
	}
}

func nuevaAtencion(view VistaBandeja, initial map[string]bool, notice bool) *ItemBandeja {
	var other *ItemBandeja
	for i := range view.Items {
		item := &view.Items[i]
		if !item.wake || initial[item.cause] || notice && item.noticed {
			continue
		}
		if resultadoInteractivo(item.Execution.State) && (item.Execution.Source == "informe" || item.Execution.Source == "fin") {
			return item
		}
		if other == nil {
			other = item
		}
	}
	return other
}

var errAvisoSinIntento = errors.New("no se intentó enviar el aviso")

func avisarCambio(ctx context.Context, s bandejaStore, view VistaBandeja, item ItemBandeja, d *herdr.Driver,
	target herdr.AgenteObservado, binding vinculoBandeja) (VistaBandeja, error) {
	if s.validarCarpetaDiario() != nil {
		return errorAviso(view, item.ID, "diario_ilegible", "no se pudo abrir el diario para el aviso", "none")
	}
	if _, err := os.Lstat(s.journal()); err != nil {
		return errorAviso(view, item.ID, "diario_ilegible", "no se pudo abrir el diario para el aviso", "none")
	}
	notice := avisoBandeja{V: diario.VersionRelevo, Project: view.Project, ID: item.ID, Key: item.claveAviso(), Turn: item.turn,
		Pane: target.Pane, Target: hashBandeja(binding), State: "entrega_incierta", Reason: "sin_confirmacion"}

	// Reserve the cause for the project's orquestador before submitting.
	err := diario.AnotarSiContext(ctx, s.journal(), func(events []diario.Evento) (*diario.Evento, error) {
		history, err := s.historiaAviso(ctx, view.Project, events)
		if err != nil {
			return nil, err
		}
		if prior := history.buscarAviso(item.ID, notice.Key); prior != nil && !prior.Skipped {
			return nil, nil
		}
		if !item.wake || item.journalRev != history.revisionItem(item.ID, events) || !history.mismasRutas(item) || ctx.Err() != nil {
			return nil, nil
		}
		notice.Project, err = s.iniciarRelevo(ctx, history, item.ID)
		if err != nil {
			return nil, err
		}
		event := nuevoEventoRelevo(opBandeja(item.ID), "aviso_registro", notice)
		notice.event = hashBandeja(event)
		return &event, nil
	})
	if err != nil {
		if notice.event != "" {
			view.noticeCommit = "unknown"
			visible := view.item(item.ID)
			visible.Notice, visible.NoticeReason = notice.State, notice.Reason
		}
		return errorAviso(view, item.ID, "aviso_no_confirmado", "no se pudo confirmar el registro del aviso", "unknown")
	}
	if notice.event == "" {
		return view, errAvisoSinIntento
	}

	view.Project = notice.Project
	view.noticeCommit = "confirmed"
	visible := view.item(item.ID)
	visible.Notice, visible.NoticeReason = notice.State, notice.Reason
	notice.Prev = notice.event
	// A readiness check can fail after the reservation. Record that no
	// submission was attempted before letting the waiter keep observing.
	current, reason := comprobarDestinoAviso(ctx, d, target, binding)
	if ctx.Err() != nil {
		return view, ctx.Err()
	}
	if reason != "" {
		notice.State, notice.Reason, notice.Skipped = "no_entregado", reason, true
	} else {
		notice.State, notice.Reason = enviarAviso(ctx, d, current, item.ID)
	}
	err = diario.AnotarSiContext(ctx, s.journal(), func(events []diario.Evento) (*diario.Evento, error) {
		history, err := s.historiaAviso(ctx, notice.Project, events)
		if err != nil {
			return nil, err
		}
		prior := history.buscarAviso(item.ID, notice.Key)
		if prior == nil || prior.event != notice.Prev || prior.Prev != "" {
			return nil, errors.New("cambió la reserva del aviso")
		}
		event := nuevoEventoRelevo(opBandeja(item.ID), "aviso_envio", notice)
		return &event, nil
	})
	if err != nil {
		return errorAviso(view, item.ID, "aviso_no_confirmado", "no se pudo confirmar el envío del aviso en el diario", "unknown")
	}
	visible.Notice, visible.NoticeReason = notice.State, notice.Reason
	fresh, readErr := consultarBandeja(ctx, s, nil, d, &view)
	if ctx.Err() != nil {
		return view, ctx.Err()
	}
	fresh.Wait = "cambio"
	if notice.Skipped {
		return fresh, errAvisoSinIntento
	}
	if notice.State != "entregado" {
		return errorAviso(fresh, item.ID, notice.Reason, motivoAviso(notice.Reason), "confirmed")
	}
	return fresh, readErr
}

func (s bandejaStore) historiaAviso(ctx context.Context, expected string, events []diario.Evento) (historialBandeja, error) {
	project, err := s.proyecto(ctx, false)
	if err != nil || project != expected {
		return historialBandeja{}, errors.New("cambió la identidad del proyecto")
	}
	return s.plegar(ctx, project, events)
}

func errorAviso(view VistaBandeja, id, code, message, commit string) (VistaBandeja, error) {
	f := falloBandeja(4, "notice", code, commit, message)
	f.Item = id
	view.Errors = append(view.Errors, *f)
	view.Complete = false
	return view, f
}

func identidadAviso(current, target herdr.AgenteObservado, binding vinculoBandeja, boot string) string {
	switch {
	case current.Pane == "":
		return "ausente"
	case current.Terminal != target.Terminal || binding.comparar(current, boot) != "matched":
		return "identidad"
	default:
		return ""
	}
}

func comprobarDestinoAviso(ctx context.Context, d *herdr.Driver, target herdr.AgenteObservado, binding vinculoBandeja) (herdr.AgenteObservado, string) {
	boot, _, bootErr := sysinfo.Arranque()
	if bootErr != nil || boot != binding.Boot || d.EspacioActual() != target.Workspace {
		return herdr.AgenteObservado{}, "identidad"
	}
	agents, err := d.Agentes(ctx)
	if err != nil {
		return herdr.AgenteObservado{}, "consulta"
	}
	for _, current := range agents {
		if current.Pane != target.Pane {
			continue
		}
		if reason := identidadAviso(current, target, binding, boot); reason != "" {
			return current, reason
		}
		switch {
		case current.Status == "working":
			return current, "ocupado"
		case current.Status == "blocked":
			return current, "bloqueado"
		case !current.ListoParaAviso():
			return current, "no_listo"
		case ctx.Err() != nil:
			return current, "consulta"
		}
		return current, ""
	}
	return herdr.AgenteObservado{}, "ausente"
}

func enviarAviso(ctx context.Context, d *herdr.Driver, current herdr.AgenteObservado, id string) (string, string) {
	message := fmt.Sprintf("Encargo %s. Ejecuta orq2 bandeja ver.", id)
	err := d.AvisarConfirmado(ctx, current, message)
	switch {
	case err == nil:
		return "entregado", ""
	case errors.Is(err, herdr.ErrAvisoRechazado):
		return "no_entregado", "no_listo"
	default:
		return "entrega_incierta", "transporte"
	}
}

func motivoAviso(reason string) string {
	switch reason {
	case "ocupado":
		return "el consumidor está ocupado"
	case "bloqueado":
		return "el consumidor está bloqueado"
	case "ausente":
		return "el panel del consumidor ya no está disponible"
	case "identidad":
		return "cambió la identidad del consumidor"
	case "no_listo":
		return "el panel del consumidor no admite el aviso"
	case "consulta":
		return "no se pudo comprobar el panel del consumidor"
	default:
		return "Herdr no confirmó la entrega del aviso"
	}
}

func (h historialBandeja) buscarAviso(id, key string) *avisoBandeja {
	for _, row := range slices.Backward(h.notices[id]) {
		if row.Key == key {
			return row
		}
	}
	return nil
}
