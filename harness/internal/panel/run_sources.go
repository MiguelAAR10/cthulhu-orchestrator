package panel

import (
	"encoding/json"
	"maps"
	"slices"
	"strconv"

	"orq/internal/diario"
	"orq/internal/sysinfo"
)

type recordedRun struct {
	start    diario.Evento
	end      *diario.Evento
	answered bool
}

func runField(e diario.Evento, key string) string {
	value, _ := e.Datos[key].(string)
	return value
}

func readRuns(events []diario.Evento) map[string]*recordedRun {
	if events == nil {
		return nil
	}
	byOperation := make(map[string]*recordedRun)
	byBranch := make(map[string]*recordedRun)
	for _, e := range events {
		if e.Tipo != "lanzamiento" || e.Slice != "" || e.Op == "" {
			continue
		}
		run := byOperation[e.Op]
		switch {
		case e.Paso == "inicio" && run == nil:
			branch := runField(e, "branch")
			if branch == "" || runField(e, "worktree") == "" || e.Intento < 1 || !validTicketNumber(runField(e, "ticket")) {
				continue
			}
			run = &recordedRun{start: e}
			byOperation[e.Op] = run
			previous := byBranch[branch]
			if previous == nil || !e.TS.Before(previous.start.TS) {
				byBranch[branch] = run
			}
		case e.Paso == "fin" && run != nil && e.Intento == run.start.Intento && run.end == nil:
			run.end = &e
		case e.Paso == "respuesta" && run != nil && e.Intento == run.start.Intento:
			run.answered = diario.RespuestaIntacta(e)
		}
	}
	return byBranch
}

func (r recordedRun) source() string { return journalSource + "#op=" + r.start.Op }

func (r recordedRun) pendingQuestion() bool {
	return r.end != nil && r.end.Resultado == "question" && !r.answered
}

func (r recordedRun) process() sysinfo.ProcesoID {
	pid, _ := r.start.Datos["pid"].(json.Number)
	start, _ := r.start.Datos["starttime"].(json.Number)
	p, _ := strconv.Atoi(string(pid))
	s, _ := strconv.ParseUint(string(start), 10, 64)
	return sysinfo.ProcesoID{PID: p, Starttime: s}
}

func runState(run recordedRun, ticket ticketRecord, tip string, evidence deliveryEvidence, alive func(sysinfo.ProcesoID) bool) Sourced[*string] {
	if ticket.status.Value != nil && *ticket.status.Value == "stale" {
		return textValue("", ticket.status.Source)
	}
	nn, branch := runField(run.start, "ticket"), runField(run.start, "branch")
	if source := evidence.integrated[integrationKey{nn, tip}]; source != "" {
		return textValue("integrated", source)
	}
	source := run.source()
	if run.pendingQuestion() {
		return textValue("question", source)
	}
	if run.end == nil {
		id := run.process()
		if id.PID > 0 && id.Starttime > 0 && alive(id) {
			return textValue("building", source)
		}
		return textValue("", source+" (no end event)")
	}
	if receipt := evidence.current[receiptKey{nn, branch}]; receipt != "" {
		return textValue("verifying", receipt)
	}
	if run.end.Detalle == "cancelled" {
		return textValue("cancelled", source)
	}
	if !evidence.scanned || evidence.incomplete[nn] {
		return textValue("", evidence.directorySource(nn)+"/receipt-*.md")
	}
	if tip == "" {
		return textValue("", "refs/heads/"+branch)
	}
	switch run.end.Resultado {
	case "ok", "fallo", "question":
		return textValue("stopped", source)
	default:
		return textValue("", source)
	}
}

func runWorkstreams(branches []string, heads map[string]string, runs map[string]*recordedRun, tickets []ticketRecord, evidence deliveryEvidence, alive func(sysinfo.ProcesoID) bool) []WorkstreamV1 {
	index := ticketsByNumber(tickets)
	var rows []WorkstreamV1
	for _, branch := range branches {
		run := runs[branch]
		if run == nil {
			continue
		}
		rows = append(rows, WorkstreamV1{
			ID:           sourced("refs/heads/"+branch, worktreeSource),
			Name:         textValue(branch, worktreeSource),
			Branch:       textValue(branch, worktreeSource),
			OwnerRole:    textValue(runField(run.start, "role"), run.source()),
			State:        runState(*run, index[runField(run.start, "ticket")], heads[branch], evidence, alive),
			LastActivity: textValue("", unrecorded),
		})
	}
	return rows
}

func ownerDecisions(tickets []ticketRecord, runs map[string]*recordedRun) []DecisionV1 {
	var rows []DecisionV1
	if tickets != nil || runs != nil {
		rows = []DecisionV1{}
	}
	for _, row := range tickets {
		if row.draftReady {
			source := row.status.Source
			rows = append(rows, DecisionV1{sourced(row.path, source), sourced("approveTicket", source)})
		}
	}
	for _, branch := range slices.Sorted(maps.Keys(runs)) {
		run := runs[branch]
		if !run.pendingQuestion() || runField(*run.end, "kind") != "contract" {
			continue
		}
		if path := runField(*run.end, "question"); path != "" {
			rows = append(rows, DecisionV1{sourced("refs/heads/"+branch, run.source()), sourced("answerQuestion", path)})
		}
	}
	return rows
}

// Preserve the aggregate label of legacy-only rows in the frozen V1 fixture.
func withV1Rows[T any](v1 []T, source string, legacy Sourced[[]T]) Sourced[[]T] {
	if len(v1) == 0 && len(legacy.Value) != 0 {
		return legacy
	}
	if v1 == nil {
		return sourced(legacy.Value, source+" + "+legacy.Source)
	}
	return sourced(append(v1, legacy.Value...), source+" + "+legacy.Source)
}
