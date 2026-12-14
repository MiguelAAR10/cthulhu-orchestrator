package app

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"orq/internal/config"
	"orq/internal/diario"
	"orq/internal/limits"
	"orq/internal/plan"
	"orq/internal/sysinfo"
)

type NextWork struct {
	Ticket string `json:"ticket"`
	Task   string `json:"task,omitempty"`
	Reason string `json:"reason"`
}

type NextReport struct {
	Next     *NextWork  `json:"next"`
	Blocked  []NextWork `json:"blocked"`
	Capacity string     `json:"capacity,omitempty"`
}

// WorkflowNext is a read-only projection. RunAgent still owns admission under
// the launch lock, including branch, worktree and command checks.
func WorkflowNext() (NextReport, error) {
	s, err := openRunStore()
	if err != nil {
		return NextReport{}, err
	}
	return s.workflowNext(func() error {
		l, err := limits.Load(limits.DefaultPath())
		if err != nil {
			return err
		}
		s.limits = l
		return s.capacity(RunSpec{Role: "build"})
	})
}

var nextTicketFile = regexp.MustCompile(`^([0-9]{2})(-.*)?\.md$`)

// A project may contain symlinks or pipes. Never follow them to discover work.
func nextFile(path string, maxBytes int64) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() > maxBytes {
		return fmt.Errorf("archivo de trabajo inválido")
	}
	return nil
}

func (s runStore) workflowNext(capacity func() error) (NextReport, error) {
	report := NextReport{Blocked: []NextWork{}}
	dir := filepath.Join(s.root, "tickets")
	info, err := os.Lstat(dir)
	if os.IsNotExist(err) {
		return report, nil
	}
	if err != nil || !info.IsDir() {
		return report, fmt.Errorf("directorio de tickets inválido")
	}
	files, err := os.ReadDir(dir)
	if err != nil {
		return report, err
	}
	// ReadDir orders two-digit numbers deterministically. Duplicate numbers
	// never authorize a build, even when one file is approved.
	var order []string
	paths := map[string]string{}
	for _, f := range files {
		m := nextTicketFile.FindStringSubmatch(f.Name())
		if m == nil {
			continue
		}
		nn := m[1]
		if _, seen := paths[nn]; seen {
			paths[nn] = ""
			continue
		}
		order = append(order, nn)
		paths[nn] = filepath.Join(dir, f.Name())
	}
	if len(order) == 0 {
		return report, nil
	}
	state := filepath.Join(s.root, ".orq")
	for _, path := range []string{state, filepath.Join(state, "planes")} {
		info, err := os.Lstat(path)
		if !os.IsNotExist(err) && (err != nil || !info.IsDir()) {
			return report, fmt.Errorf("directorio de actividad inválido")
		}
	}
	if err := nextFile(s.journal(), 32<<20); err != nil && !os.IsNotExist(err) {
		return report, err
	}
	if err := nextFile(config.RutaProyecto(s.root), 1<<20); err != nil && !os.IsNotExist(err) {
		return report, err
	}
	events, err := diario.Leer(s.journal())
	if err != nil {
		return report, err
	}
	runs := recordedRuns(events)
	terminal := map[string]string{}
	for _, e := range events {
		switch {
		case e.Tipo == "fase" && e.A == "CERRADO":
			if e.Resultado == "aceptado" {
				terminal[e.Slice] = "closed"
			} else {
				terminal[e.Slice] = "failed"
			}
		case e.Tipo == "integracion" && e.Resultado == "ok":
			terminal[e.Slice] = "closed"
		case e.Tipo == "entrega" && (e.Paso == "merge_requested" || e.Paso == "unknown"):
			// The request is recorded before contacting GitHub. It is not proof of a merge.
			nn := dataString(e, "ticket")
			if m := nextTicketFile.FindStringSubmatch(filepath.Base(nn)); m != nil {
				nn = m[1]
			}
			terminal[nn] = "delivery"
		}
	}
	if capacity() != nil {
		report.Capacity = "unavailable"
	}
	for _, nn := range order {
		w := NextWork{Ticket: nn, Reason: "approval"}
		if reason := terminal[nn]; reason != "" {
			w.Reason = reason
		} else if paths[nn] != "" && nextFile(paths[nn], 1<<20) == nil {
			if _, err := s.ready(nn); err == nil {
				w.Reason = nextBuildState(nn, runs)
				if w.Reason == "ready" {
					w.Reason = nextRecapState(s.root, nn)
				}
				if w.Reason == "ready" || w.Reason == "answered" {
					w = nextPlanTask(state, w)
				}
			}
		}
		if w.Reason == "ready" || w.Reason == "answered" {
			if report.Capacity == "" {
				if report.Next == nil {
					report.Next = &w
				}
				continue
			}
			w.Reason = "capacity"
		}
		report.Blocked = append(report.Blocked, w)
	}
	return report, nil
}

// Runs have no plan-task ID. A question or unresolved writer therefore
// blocks the ticket, while an independent ticket can still advance.
func nextBuildState(nn string, runs []recordedRun) string {
	state := "ready"
	for _, r := range runs {
		if dataString(r.start, "ticket") != nn {
			continue
		}
		if r.end != nil && r.end.Resultado == "question" && r.answer == nil {
			return "question"
		}
		if dataString(r.start, "role") != "build" {
			continue
		}
		if r.end == nil {
			if sysinfo.Vivo(r.supervisor()) && sysinfo.Vivo(r.agent()) {
				return "active"
			}
			return "unknown"
		}
		switch r.end.Resultado {
		case "question":
			state = "answered"
		case "ok":
			state = "review"
		case "fallo":
			state = "failed"
		default:
			return "unknown"
		}
	}
	return state
}

func nextPlanTask(dir string, w NextWork) NextWork {
	path := plan.Path(dir, w.Ticket)
	err := nextFile(path, 1<<20)
	if os.IsNotExist(err) {
		return w
	}
	if err != nil {
		w.Reason = "plan"
		return w
	}
	p, err := plan.Leer(path)
	if err != nil || p.Slice != w.Ticket || !p.Debatido || plan.Validar(p, nil) != nil {
		w.Reason = "plan"
		return w
	}
	ready, blocked := plan.Listas(p)
	switch {
	case len(ready) > 0:
		w.Task = ready[0].ID
	case len(blocked) > 0:
		w.Reason = "dependencies"
	default:
		w.Reason = "done"
		for _, task := range p.Tareas {
			if task.Estado == "en_curso" {
				w.Reason = "active"
				break
			}
		}
	}
	return w
}

// A tracked recap survives a fresh clone. Its presence merits verification,
// but does not establish that the current revision was integrated.
func nextRecapState(root, nn string) string {
	dir := root
	for _, part := range []string{"docs", "deliveries", nn} {
		dir = filepath.Join(dir, part)
		info, err := os.Lstat(dir)
		if os.IsNotExist(err) {
			return "ready"
		}
		if err != nil || !info.IsDir() {
			return "unknown"
		}
	}
	info, err := os.Lstat(filepath.Join(dir, "recap-slice.md"))
	if os.IsNotExist(err) {
		return "ready"
	}
	if err != nil || !info.Mode().IsRegular() {
		return "unknown"
	}
	return "delivery"
}
