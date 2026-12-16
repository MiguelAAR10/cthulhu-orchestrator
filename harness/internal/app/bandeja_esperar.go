package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"orq/internal/diario"
	"orq/internal/sysinfo"
	"orq/internal/terminal/herdr"
)

const plazoBandeja = 24 * time.Hour
const intervaloBandeja = 2 * time.Second

// esperarBandeja keeps one foreground command per consumer. A shell may
// background that command without creating a second waiter.
func esperarBandeja(ctx context.Context, q Consulta) (VistaBandeja, error) {
	if q.Esperar <= 0 || q.Esperar > plazoBandeja || !digestBandeja.MatchString(q.Desde) {
		return falloEspera(2, "entrada_invalida", "indica --esperar DURATION de hasta 24h y el snapshot de --desde")
	}
	d := herdr.Nuevo()
	if d.EspacioActual() == "" {
		view, err := ConsultarBandeja(ctx, Consulta{})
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

	deadline := time.Now().Add(q.Esperar)
	store, projectErr := abrirBandeja(ctx)
	view, err := consultarBandeja(ctx, store, projectErr, d)
	initialProject := view.Project
	var projectSealed bool
	if projectErr == nil {
		_, markerErr := store.marca()
		projectSealed = markerErr == nil
	}
	var target herdr.AgenteObservado
	var binding vinculoBandeja
	if q.Avisar && err == nil {
		target = view.consumer
		binding = vincularPanel(target, view.boot)
		if target.Agent != "codex" || target.Terminal == "" || target.Session == "" || view.boot == "" {
			return falloEspera(3, "consumidor_sin_identidad", "el aviso exige identificar la sesión Codex y el terminal del consumidor")
		}
	}
	initial := map[string]string{}
	if view.Snapshot == q.Desde {
		for _, item := range view.Items {
			initial[item.ID] = item.Rev
		}
	}
	for {
		switch {
		case err != nil:
			view.Wait = "sin_cobertura"
			if ctx.Err() != nil {
				view.Wait = "interrumpido"
			}
			return view, err
		case ctx.Err() != nil:
			view.Wait = "interrumpido"
			view.incompleta("wait", "interrumpido", "", "espera interrumpida")
			return view, falloBandeja(130, "wait", "interrumpido", "none", "espera interrumpida")
		case view.Snapshot != q.Desde:
			view.Wait = "cambio"
			if q.Avisar {
				if item := elegibleAviso(view, initial); item != nil {
					return avisarCambio(ctx, store, view, *item, d, target, binding)
				}
			}
			return view, nil
		case !time.Now().Before(deadline):
			view.Wait = "plazo_agotado"
			failure := falloBandeja(5, "wait", "plazo_agotado", "none", "terminó el plazo de espera sin cambios")
			view.Errors = append(view.Errors, *failure)
			return view, failure
		}
		timer := time.NewTimer(min(intervaloBandeja, time.Until(deadline)))
		select {
		case <-ctx.Done():
			timer.Stop()
		case <-timer.C:
			next, nextErr := consultarBandeja(ctx, store, projectErr, d)
			if projectSealed && next.Project != initialProject {
				view.Wait = "sin_cobertura"
				view.Coverage.Journal = "partial"
				view.incompleta("project", "proyecto_cambio", "", "cambió la identidad del proyecto durante la espera")
				return view, falloBandeja(4, "project", "proyecto_cambio", "none", "cambió la identidad del proyecto durante la espera")
			}
			view, err = next, nextErr
		}
	}
}

func falloEspera(exit int, code, message string) (VistaBandeja, error) {
	failure := falloBandeja(exit, "wait", code, "none", message)
	view := nuevaVistaBandeja()
	view.Wait, view.Complete, view.Errors = "rechazado", false, []FalloBandeja{*failure}
	view.Coverage = CoberturaBandeja{Journal: "unknown", Herdr: "unknown", Scope: "unknown", Reports: "unknown"}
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
	V        int    `json:"v"`
	Project  string `json:"project"`
	ID       string `json:"id"`
	Revision string `json:"rev"`
	Pane     string `json:"pane"`
	Target   string `json:"target_hash"`
	Prev     string `json:"prev,omitempty"`
	State    string `json:"notice"`
	Reason   string `json:"reason,omitempty"`
	event    string
}

func (a avisoBandeja) valida(e diario.Evento) bool {
	if !idEncargoValido(a.ID) || opBandeja(a.ID) != e.Op || !digestBandeja.MatchString(a.Revision) ||
		!herdr.PanelValido(a.Pane) || !digestBandeja.MatchString(a.Target) {
		return false
	}
	if e.Paso == "aviso_registro" {
		return a.State == "entrega_incierta" && a.Reason == "sin_confirmacion" && a.Prev == ""
	}
	return digestBandeja.MatchString(a.Prev) && (a.State == "entregado" && a.Reason == "" ||
		a.State == "entrega_incierta" && a.Reason == "transporte" ||
		a.State == "no_entregado" && (a.Reason == "ocupado" || a.Reason == "bloqueado" || a.Reason == "no_listo" ||
			a.Reason == "ausente" || a.Reason == "identidad" || a.Reason == "consulta"))
}

func (h historialBandeja) avisoActual(item *ItemBandeja) {
	list := h.notices[item.ID]
	if len(list) != 0 {
		last := list[len(list)-1]
		item.Notice, item.NoticeReason = last.State, last.Reason
	}
	for _, row := range list {
		if row.Revision == item.Rev {
			item.Notice, item.NoticeReason, item.noticed = row.State, row.Reason, true
			return
		}
	}
}

func elegibleAviso(view VistaBandeja, initial map[string]string) *ItemBandeja {
	var other *ItemBandeja
	for i := range view.Items {
		item := &view.Items[i]
		if item.Attention.State != "por_tomar" || !idEncargoValido(item.ID) || item.noticed || initial[item.ID] == item.Rev {
			continue
		}
		if resultadoInteractivo(item.Execution.State) && (item.Execution.Source == "informe" || item.Execution.Source == "fin") {
			return item
		}
		if other == nil && item.Attention.Next != "" {
			other = item
		}
	}
	return other
}

func avisarCambio(ctx context.Context, s bandejaStore, view VistaBandeja, item ItemBandeja, d *herdr.Driver,
	target herdr.AgenteObservado, binding vinculoBandeja) (VistaBandeja, error) {
	if s.validarCarpetaDiario() != nil {
		return errorAviso(view, item.ID, "diario_ilegible", "no se pudo abrir el diario para el aviso", "none")
	}
	if _, err := os.Lstat(s.journal()); err != nil {
		return errorAviso(view, item.ID, "diario_ilegible", "no se pudo abrir el diario para el aviso", "none")
	}
	notice := avisoBandeja{V: 1, Project: view.Project, ID: item.ID, Revision: item.Rev,
		Pane: target.Pane, Target: hashBandeja(binding), State: "entrega_incierta", Reason: "sin_confirmacion"}

	// Reserve this revision before typing. A lost reply leaves the attempt
	// visible and blocks another prompt for the same revision.
	err := diario.AnotarSi(s.journal(), func(events []diario.Evento) (*diario.Evento, error) {
		history, err := s.historiaAviso(view.Project, events)
		if err != nil {
			return nil, err
		}
		if prior := history.buscarAviso(item.ID, item.Rev); prior != nil {
			return nil, nil
		}
		if item.journalRev != history.revisionItem(item.ID, events) || !history.mismasRutas(item) || ctx.Err() != nil {
			return nil, nil
		}
		notice.Project, err = s.iniciarRelevo(history, item.ID)
		if err != nil {
			return nil, err
		}
		if notice.Project != view.Project {
			item.AgeSeconds = nil
			item.fijarRevision(notice.Project)
			notice.Revision = item.Rev
		}
		event := nuevoEventoRelevo(opBandeja(item.ID), "aviso_registro", notice)
		notice.event = hashBandeja(event)
		return &event, nil
	})
	if err != nil {
		return errorAviso(view, item.ID, "aviso_no_confirmado", "no se pudo confirmar el registro del aviso", "unknown")
	}
	if notice.event == "" {
		fresh, err := consultarBandeja(ctx, s, nil, d)
		fresh.Wait = "cambio"
		return fresh, err
	}

	notice.Prev = notice.event
	notice.State, notice.Reason = enviarAviso(ctx, d, target, binding, item.ID)
	err = diario.AnotarSi(s.journal(), func(events []diario.Evento) (*diario.Evento, error) {
		history, err := s.historiaAviso(notice.Project, events)
		if err != nil {
			return nil, err
		}
		prior := history.buscarAviso(item.ID, notice.Revision)
		if prior == nil || prior.event != notice.Prev || prior.Prev != "" {
			return nil, errors.New("cambió la reserva del aviso")
		}
		event := nuevoEventoRelevo(opBandeja(item.ID), "aviso_envio", notice)
		return &event, nil
	})
	fresh, readErr := consultarBandeja(ctx, s, nil, d)
	fresh.Wait = "cambio"
	if err != nil {
		return errorAviso(fresh, item.ID, "aviso_no_confirmado", "no se pudo confirmar el envío del aviso en el diario", "unknown")
	}
	if ctx.Err() != nil {
		fresh.Wait = "interrumpido"
		return fresh, falloBandeja(130, "wait", "interrumpido", "confirmed", "espera interrumpida")
	}
	if notice.State != "entregado" {
		return errorAviso(fresh, item.ID, notice.Reason, motivoAviso(notice.Reason), "confirmed")
	}
	return fresh, readErr
}

func (s bandejaStore) historiaAviso(expected string, events []diario.Evento) (historialBandeja, error) {
	project, err := s.proyecto(false)
	if err != nil || project != expected {
		return historialBandeja{}, errors.New("cambió la identidad del proyecto")
	}
	return s.plegar(project, events)
}

func errorAviso(view VistaBandeja, id, code, message, commit string) (VistaBandeja, error) {
	f := falloBandeja(4, "notice", code, commit, message)
	f.Item = id
	view.Errors = append(view.Errors, *f)
	view.Complete = false
	return view, f
}

func enviarAviso(ctx context.Context, d *herdr.Driver, target herdr.AgenteObservado, binding vinculoBandeja, id string) (string, string) {
	boot, _, bootErr := sysinfo.Arranque()
	if bootErr != nil || boot != binding.Boot || d.EspacioActual() != target.Workspace {
		return "no_entregado", "identidad"
	}
	agents, err := d.Agentes(ctx)
	if err != nil {
		return "no_entregado", "consulta"
	}
	for _, current := range agents {
		if current.Pane != target.Pane {
			continue
		}
		switch {
		case current.Terminal != target.Terminal || binding.comparar(current, boot) != "matched":
			return "no_entregado", "identidad"
		case current.Status == "working":
			return "no_entregado", "ocupado"
		case current.Status == "blocked":
			return "no_entregado", "bloqueado"
		case !current.ListoParaAviso():
			return "no_entregado", "no_listo"
		case ctx.Err() != nil:
			return "no_entregado", "consulta"
		}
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
	return "no_entregado", "ausente"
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

func (h historialBandeja) buscarAviso(id, revision string) *avisoBandeja {
	for _, row := range h.notices[id] {
		if row.Revision == revision {
			return row
		}
	}
	return nil
}
