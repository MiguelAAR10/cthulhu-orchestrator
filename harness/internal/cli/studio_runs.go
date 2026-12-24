package cli

import (
	"regexp"
	"slices"
	"time"

	"orq/internal/diario"
	"orq/internal/sysinfo"
)

// This projection spans the project, not a particular SHA. Keep only the
// latest operations and omit commands, branch names, files and messages.
type studioRunEvent struct {
	TS                                      time.Time
	Op, Tipo, Paso, Resultado, Actor, Slice string
	Intento                                 int
	Datos                                   struct {
		Ticket, Role, Kind, Candidate string
		File, SHA256                  string
		ContextSHA                    string `json:"context_sha256"`
		PID                           int
		Starttime                     uint64
		SupervisorPID                 int    `json:"supervisor_pid"`
		SupervisorStart               uint64 `json:"supervisor_starttime"`
		Wait                          *int64 `json:"heavy_wait_ms"`
		RSS                           *int64 `json:"max_rss_kib"`
		CPU                           *int64 `json:"cpu_ms"`
	}
}

type studioRun struct {
	op                                                  string
	started                                             time.Time
	Ticket, Role, Duration, Wait, Candidate, ContextSHA string
	state, pregunta                                     string // pregunta: de quién era, si su respuesta se perdió
	agent, supervisor                                   sysinfo.ProcesoID
	Attempt                                             int
	RSS, CPU                                            *int64
}

var studioCandidate = regexp.MustCompile(`^[0-9a-f]{40}$`)

func (r studioRun) Status() string {
	if r.state == "started" && sysinfo.Vivo(r.agent) && sysinfo.Vivo(r.supervisor) {
		return "En curso"
	}
	switch r.state {
	case "waiting":
		return "Espera sin cierre"
	case "rejected":
		return "Sin lanzamiento"
	case "complete":
		return "Proceso completado"
	case "failed":
		return "Fallo"
	case "question":
		return "Pregunta pendiente"
	case "owner":
		return "Decisión del responsable pendiente"
	case "answered":
		return "Respuesta del responsable registrada"
	case "stale":
		return "La respuesta registrada cambió o falta"
	case "technical":
		return "Respuesta técnica registrada"
	}
	return "Estado sin confirmar"
}

var studioTicket = regexp.MustCompile(`^[0-9]{2}$`)

func (v *studioView) observe(e studioRunEvent) {
	if e.Op == "" || len(e.Op) > 128 || e.Slice != "" {
		return
	}
	i := slices.IndexFunc(v.Runs, func(r studioRun) bool { return r.op == e.Op })
	d := e.Datos
	if e.Tipo == "heavy" && e.Paso == "espera" || e.Tipo == "lanzamiento" && e.Paso == "inicio" {
		if !studioTicket.MatchString(d.Ticket) || e.Intento < 1 {
			return
		}
		if i >= 0 {
			if v.Runs[i].state != "waiting" || e.Tipo != "lanzamiento" {
				return
			}
			v.Runs = slices.Delete(v.Runs, i, i+1)
		}
		row := studioRun{op: e.Op, Ticket: d.Ticket, Attempt: e.Intento, Role: "Recursos", state: "waiting"}
		if e.Tipo == "lanzamiento" {
			v.Launches++
			row.Role = map[string]string{"build": "Construcción", "review": "Revisión", "exam": "Verificación", "plan": "Planificación", "scout": "Exploración"}[d.Role]
			if row.Role == "" {
				row.Role = "Proceso"
			}
			row.state = "started"
			row.agent = sysinfo.ProcesoID{PID: d.PID, Starttime: d.Starttime}
			row.supervisor = sysinfo.ProcesoID{PID: d.SupervisorPID, Starttime: d.SupervisorStart}
			row.started = e.TS
			if studioHash.MatchString(d.ContextSHA) {
				row.ContextSHA = d.ContextSHA
			}
		}
		v.Runs = append([]studioRun{row}, v.Runs[:min(9, len(v.Runs))]...)
		i = 0
	}
	if i < 0 {
		return
	}
	r := &v.Runs[i]
	if d.Wait != nil && *d.Wait >= 0 && *d.Wait <= 86400000 {
		r.Wait = (time.Duration(*d.Wait) * time.Millisecond).String()
	}
	switch {
	case e.Tipo == "heavy" && e.Paso == "fin" && r.state == "waiting":
		r.state = "rejected"
	case e.Tipo == "lanzamiento" && e.Paso == "fin" && r.state == "started":
		if !r.started.IsZero() && !e.TS.Before(r.started) && e.Resultado != "desconocido" {
			r.Duration = e.TS.Sub(r.started).String()
		}
		if d.RSS != nil && *d.RSS > 0 {
			r.RSS = d.RSS
		}
		if d.CPU != nil && *d.CPU >= 0 {
			r.CPU = d.CPU
		}
		switch e.Resultado {
		case "ok":
			r.state = "complete"
			if studioCandidate.MatchString(d.Candidate) {
				r.Candidate = d.Candidate[:12]
			}
		case "fallo":
			r.state = "failed"
		case "question":
			r.state = "question"
			if d.Kind == "contract" {
				r.state = "owner"
			}
		default:
			r.state = "unknown"
		}
	case e.Tipo == "lanzamiento" && e.Paso == "respuesta":
		if r.state == "stale" {
			r.state = r.pregunta
		}
		if (r.state == "owner" || r.state == "question") && !diario.RespuestaIntacta(diario.Evento{Datos: map[string]any{"file": d.File, "sha256": d.SHA256}}) {
			r.state, r.pregunta = "stale", r.state
			return
		}
		if r.state == "owner" && e.Actor == "owner" {
			r.state = "answered"
		}
		if r.state == "question" && e.Actor == "planner" {
			r.state = "technical"
		}
	}
}
