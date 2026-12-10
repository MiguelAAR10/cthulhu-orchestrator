package panel

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"orq/internal/config"
	"orq/internal/diario"
	"orq/internal/gitx"
	"orq/internal/plan"
	"orq/internal/slice"
	"orq/internal/sysinfo"
	"orq/internal/terminal"
	"orq/internal/terminal/herdr"
	"orq/internal/vida"
)

const (
	sliceSource    = ".orq/slices/*.json"
	closedSource   = ".orq/slices.jsonl"
	planSource     = ".orq/planes/*.json"
	ticketSource   = "tickets/*.md"
	journalSource  = ".orq/diario.jsonl"
	receiptSource  = ".orq/recibos.jsonl"
	worktreeSource = "git worktree list --porcelain -z"
	vidaSource     = "orq vida: vivos/*.json"
	panesSource    = "herdr pane list"
)

// Snapshot reads the Mission Control view for the supplied project root. Each call
// reads current sources once. Missing or unreadable sources leave nullable values.
func Snapshot(root string) (ViewV1, error) {
	return snapshotFrom(root, snapshotSources{
		meminfo: "/proc/meminfo", vivos: vidaRecordsDir(), panes: herdr.Nuevo().Paneles,
		evidence: evidenceRoot(), owner: readOwner, alive: sysinfo.Vivo,
	})
}

// Keep the path in sync with app.RaizVida, which lives above panel in the import layers.
func vidaRecordsDir() string {
	if dir := os.Getenv("CTHULHU_ESTADO"); dir != "" {
		return filepath.Join(dir, vida.DirVivos)
	}
	if dir := os.Getenv("XDG_STATE_HOME"); dir != "" {
		return filepath.Join(dir, "cthulhu", vida.DirVivos)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".local", "state", "cthulhu", vida.DirVivos)
}

type snapshotSources struct {
	meminfo, vivos, evidence string
	panes                    func(context.Context) ([]terminal.PanelEstado, error)
	owner                    func(string) (string, error)
	alive                    func(sysinfo.ProcesoID) bool
}

func snapshotFrom(root string, sources snapshotSources) (ViewV1, error) {
	if root == "" {
		return ViewV1{}, fmt.Errorf("panel: project root is empty")
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return ViewV1{}, err
	}
	info, err := os.Stat(root)
	if err != nil {
		return ViewV1{}, err
	}
	if !info.IsDir() {
		return ViewV1{}, fmt.Errorf("panel: %s is not a directory", root)
	}
	projectConfig := config.RutaProyecto(root)
	orq := filepath.Dir(projectConfig)
	orqInfo, orqErr := os.Lstat(orq)
	// An absent or symlinked .orq has no project state.
	if orqErr != nil || !orqInfo.IsDir() {
		orq = ""
	}
	logPath := func(name string) string {
		if orq == "" {
			return ""
		}
		return filepath.Join(orq, name)
	}

	open := readObjects[slice.Estado](logPath("slices"), ".json")
	closed := readLog[slice.Registro](logPath("slices.jsonl"), MaxRegistros)
	plans := readObjects[plan.Plan](logPath("planes"), ".json")
	events := readLog[diario.Evento](logPath("diario.jsonl"), MaxEventosLeer)
	receipts := readLog[slice.Recibo](logPath("recibos.jsonl"), MaxRegistros)
	product := readProduct(logPath("PROYECTO.md"))
	blockedProjectConfig := orq == "" && !os.IsNotExist(orqErr)
	tickets := readTickets(root, logPath(filepath.Base(projectConfig)), blockedProjectConfig, sources.owner)
	runs := readRuns(events)
	paths, heads := readGitSources(root)
	evidence := readDeliveryEvidence(sources.evidence, product.Name.Value, heads, runs)
	fronts := runWorkstreams(paths, heads, runs, tickets, evidence, sources.alive)
	legacyPaths := slices.DeleteFunc(slices.Clone(paths), func(branch string) bool { return runs[branch] != nil })
	workstreams := buildWorkstreams(open, legacyPaths, events)
	if len(fronts) > 0 {
		workstreams = withV1Rows(fronts, journalSource+" + "+worktreeSource, workstreams)
	}
	decisions := buildDecisions(open)
	if pending := ownerDecisions(tickets, runs); pending != nil {
		decisions = withV1Rows(pending, ticketSource+"#Status + "+journalSource, decisions)
	}

	return ViewV1{
		SchemaVersion: 1,
		Product:       product,
		Priorities:    sourced[[]string](nil, unrecorded),
		Backlog:       buildBacklog(tickets, open, closed, plans),
		Workstreams:   workstreams,
		Decisions:     decisions,
		Evidence:      withV1Rows(evidence.rows, evidence.directorySource("*")+"/receipt-*.md", buildEvidence(receipts, open)),
		Resources:     readResources(sources.meminfo, sources.vivos, sources.panes, sources.alive),
		Models:        readModels(logPath("config.json")),
		Ideas:         sourced[[]string](nil, unrecorded),
	}, nil
}

type object[T any] struct {
	name  string
	value T
}

func readObjects[T any](dir, extension string) []object[T] {
	paths, err := archivosAcotados(dir, extension)
	if err != nil {
		return nil
	}
	out := []object[T]{}
	for _, path := range paths {
		var row *T
		if leerJSON(path, &row) == nil && row != nil {
			out = append(out, object[T]{filepath.Base(path), *row})
		}
	}
	if len(paths) > 0 && len(out) == 0 {
		return nil
	}
	return out
}

func readLog[T any](path string, limit int) []T {
	lines, err := colaAcotada(path, limit)
	if err != nil {
		return nil
	}
	out := []T{}
	for _, line := range lines {
		var row *T
		decoder := json.NewDecoder(bytes.NewReader(line))
		decoder.UseNumber()
		if json.Valid(line) && decoder.Decode(&row) == nil && row != nil {
			out = append(out, *row)
		}
	}
	if len(lines) > 0 && len(out) == 0 {
		return nil
	}
	return out
}

func readProduct(path string) ProductV1 {
	p := ProductV1{
		Name:    textValue("", ".orq/PROYECTO.md#title"),
		Purpose: textValue("", ".orq/PROYECTO.md#Qué es"),
	}
	raw, err := leerAcotado(path, MaxArchivo)
	if err != nil {
		return p
	}
	if title, ok := strings.CutPrefix(primeraLinea(string(raw)), "# "); ok {
		p.Name = textValue(strings.TrimSpace(strings.TrimSuffix(title, " · ficha viva")), p.Name.Source)
	}
	inPurpose := false
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "## ") {
			if inPurpose {
				break
			}
			inPurpose = line == "## Qué es"
			continue
		}
		value := strings.TrimSpace(strings.TrimPrefix(line, "- "))
		if inPurpose && value != "" {
			if value != "(sin datos)" {
				p.Purpose = textValue(value, p.Purpose.Source)
			}
			break
		}
	}
	return p
}

func readModels(path string) Sourced[map[string]string] {
	var cfg struct {
		Roles map[string]struct {
			Model string `json:"modelo"`
		} `json:"roles"`
	}
	var models map[string]string
	if leerJSON(path, &cfg) == nil && cfg.Roles != nil {
		models = map[string]string{}
		for role, entry := range cfg.Roles {
			if strings.TrimSpace(entry.Model) != "" {
				models[role] = entry.Model
			}
		}
	}
	return sourced(models, ".orq/config.json#roles.*.modelo")
}

func readResources(meminfo, vivos string, panes func(context.Context) ([]terminal.PanelEstado, error), alive func(sysinfo.ProcesoID) bool) ResourcesV1 {
	r := ResourcesV1{
		RAMFreeBytes:  sourced[*uint64](nil, "/proc/meminfo#MemFree"),
		RAMTotalBytes: sourced[*uint64](nil, "/proc/meminfo#MemTotal"),
		LiveAgents:    sourced[[]AgentV1](nil, vidaSource+" + "+panesSource),
	}
	if raw, err := leerAcotado(meminfo, 64<<10); err == nil {
		for _, line := range strings.Split(string(raw), "\n") {
			fields := strings.Fields(line)
			if len(fields) != 3 || fields[2] != "kB" {
				continue
			}
			kib, err := strconv.ParseUint(fields[1], 10, 54)
			if err != nil {
				continue
			}
			bytes := kib * 1024
			switch fields[0] {
			case "MemFree:":
				r.RAMFreeBytes.Value = &bytes
			case "MemTotal:":
				r.RAMTotalBytes.Value = &bytes
			}
		}
	}
	records := readObjects[vida.Registro](vivos, ".json")
	if records == nil {
		return r
	}
	r.LiveAgents.Value = []AgentV1{}
	livePanes := map[string]bool{}
	if slices.ContainsFunc(records, func(row object[vida.Registro]) bool { return row.value.Panel != "" }) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		current, err := panes(ctx)
		if err != nil {
			r.LiveAgents.Value = nil
			return r
		}
		for _, p := range current {
			if p.Agente != "" {
				livePanes[p.ID] = true
			}
		}
	}
	for _, row := range records {
		record := row.value
		if record.Nombre == "" {
			continue
		}
		nameField := "#name"
		switch {
		case record.PID != 0 || record.Starttime != 0:
			if record.PID <= 0 || record.Starttime == 0 || !alive(sysinfo.ProcesoID{PID: record.PID, Starttime: record.Starttime}) {
				continue
			}
			nameField = "#pid"
		case !livePanes[record.Panel]:
			continue
		}
		source := "orq vida: vivos/" + row.name
		r.LiveAgents.Value = append(r.LiveAgents.Value, AgentV1{
			Name:     sourced(record.Nombre, source+nameField),
			LastSeen: timeValue(record.Visto, source+"#last_seen"),
		})
	}
	return r
}

func timeValue(ts time.Time, source string) Sourced[*string] {
	if ts.IsZero() {
		return textValue("", source)
	}
	return textValue(ts.UTC().Format(time.RFC3339Nano), source)
}

func readGitSources(root string) (branches []string, heads map[string]string) {
	if info, err := os.Lstat(filepath.Join(root, ".git")); err != nil || info.Mode()&os.ModeSymlink != 0 {
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	raw, err := gitx.Principal(ctx, root, "worktree", "list", "--porcelain", "-z")
	if err == nil && len(raw) <= MaxArchivo {
		branches = parseWorktreeBranches(raw)
	}
	raw, err = gitx.Principal(ctx, root, "for-each-ref", "--format=%(objectname) %(refname:strip=2)", "refs/heads/")
	if err == nil && len(raw) <= MaxArchivo {
		heads = make(map[string]string)
		for line := range strings.SplitSeq(raw, "\n") {
			if sha, branch, ok := strings.Cut(line, " "); ok && validHex(sha, 40) && branch != "" {
				heads[branch] = sha
			}
		}
	}
	return branches, heads
}

func parseWorktreeBranches(raw string) []string {
	out := []string{}
	records := strings.Split(raw, "\x00\x00")
	for _, record := range records[1:] {
		var branch string
		prunable := false
		for _, field := range strings.Split(record, "\x00") {
			if ref, ok := strings.CutPrefix(field, "branch refs/heads/"); ok {
				branch = ref
			}
			prunable = prunable || field == "prunable" || strings.HasPrefix(field, "prunable ")
		}
		if branch != "" && !prunable {
			out = append(out, branch)
		}
	}
	slices.Sort(out)
	return out
}

func sliceID(nn, filename string) string {
	if nn == "" {
		nn = strings.TrimSuffix(filename, ".json")
	}
	return "S-" + nn
}

func buildBacklog(tickets []ticketRecord, open []object[slice.Estado], closed []slice.Registro, plans []object[plan.Plan]) BacklogV1 {
	b := BacklogV1{Items: sourced[[]BacklogItemV1](nil, ticketSource+" + "+sliceSource+" + "+closedSource+" + "+planSource)}
	add := func(id, title, status, source string, dependencies []string, dependencySource string) {
		b.Items.Value = append(b.Items.Value, BacklogItemV1{
			ID:           sourced(id, source),
			Title:        textValue(title, source),
			Status:       textValue(status, source),
			Dependencies: sourced(dependencies, dependencySource),
		})
	}

	if open != nil || closed != nil || plans != nil || tickets != nil {
		b.Items.Value = []BacklogItemV1{}
	}
	for _, row := range tickets {
		b.Items.Value = append(b.Items.Value, BacklogItemV1{
			ID:           sourced(row.path, row.path),
			Title:        textValue(row.title, row.path),
			Status:       row.status,
			Dependencies: sourced[[]string](nil, unrecorded),
		})
	}
	seen := map[string]bool{}
	for _, row := range open {
		id := sliceID(row.value.NN, row.name)
		seen[id] = true
		add(id, row.value.Titulo, row.value.Fase, ".orq/slices/"+row.name, nil, unrecorded)
	}
	closedByID := map[string]slice.Registro{}
	for _, entry := range closed {
		if entry.NN == "" {
			continue
		}
		id := sliceID(entry.NN, "")
		previous := closedByID[id]
		if !seen[id] && !entry.Cerrado.Before(previous.Cerrado) {
			closedByID[id] = entry
		}
	}
	for id, entry := range closedByID {
		add(id, entry.Titulo, entry.Result, closedSource, nil, unrecorded)
	}
	for _, row := range plans {
		id := sliceID(row.value.Slice, row.name)
		source := ".orq/planes/" + row.name
		for _, task := range row.value.Tareas {
			if task.ID == "" {
				continue
			}
			deps := task.DependeDe
			if deps != nil {
				deps = make([]string, len(task.DependeDe))
				for i, dep := range task.DependeDe {
					deps[i] = id + "/" + dep
				}
			}
			add(id+"/"+task.ID, task.Que, task.Estado, source, deps, source+"#tareas[].depende_de")
		}
	}
	slices.SortStableFunc(b.Items.Value, func(a, b BacklogItemV1) int {
		return strings.Compare(a.ID.Value, b.ID.Value)
	})
	return b
}

func buildWorkstreams(open []object[slice.Estado], branches []string, events []diario.Evento) Sourced[[]WorkstreamV1] {
	w := sourced[[]WorkstreamV1](nil, sliceSource+" + "+worktreeSource)
	if open != nil || branches != nil {
		w.Value = []WorkstreamV1{}
	}
	seen := map[string]bool{}
	workers := map[string]string{}
	for _, row := range open {
		e := row.value
		source := ".orq/slices/" + row.name
		for _, worker := range e.Equipo {
			if worker.Rama != "" {
				workers[worker.Rama] = source + "#equipo"
			}
		}
		last, lastSource := e.Abierto, source+"#abierto"
		if e.Recibo != nil && e.Recibo.TS.After(last) {
			last, lastSource = e.Recibo.TS, source+"#recibo.ts"
		}
		id := sliceID(e.NN, row.name)
		for _, event := range events {
			if "S-"+event.Slice == id && (event.Intento == 0 || event.Intento == e.Intento) && event.TS.After(last) {
				last, lastSource = event.TS, journalSource+"#ts"
			}
		}
		seen[e.Rama] = true
		w.Value = append(w.Value, WorkstreamV1{
			ID:           sourced(id, source),
			Name:         textValue(e.Titulo, source+"#titulo"),
			Branch:       textValue(e.Rama, source+"#rama"),
			OwnerRole:    textValue("", unrecorded),
			State:        textValue(e.Fase, source+"#fase"),
			LastActivity: timeValue(last, lastSource),
		})
	}
	for _, branch := range branches {
		if seen[branch] {
			continue
		}
		role := textValue("", unrecorded)
		if source, ok := workers[branch]; ok {
			role = textValue("worker", source)
		}
		w.Value = append(w.Value, WorkstreamV1{
			ID:           sourced("refs/heads/"+branch, worktreeSource),
			Name:         textValue(branch, worktreeSource),
			Branch:       textValue(branch, worktreeSource),
			OwnerRole:    role,
			State:        textValue("", unrecorded),
			LastActivity: textValue("", unrecorded),
		})
	}
	return w
}

func buildDecisions(open []object[slice.Estado]) Sourced[[]DecisionV1] {
	d := sourced[[]DecisionV1](nil, sliceSource)
	if open != nil {
		d.Value = []DecisionV1{}
	}
	for _, row := range open {
		e := row.value
		if e.Cierre != nil {
			continue
		}
		source := ".orq/slices/" + row.name
		var kind Sourced[string]
		switch {
		case e.Tarjeta != nil && !e.Tarjeta.Lista.IsZero() && e.Tarjeta.Aprobada.IsZero():
			kind = sourced("approveCard", source+"#tarjeta")
		case e.Fase == slice.Verificado:
			kind = sourced("acceptOrReject", source+"#fase")
		default:
			continue
		}
		d.Value = append(d.Value, DecisionV1{sourced(sliceID(e.NN, row.name), source), kind})
	}
	return d
}

func buildEvidence(receipts []slice.Recibo, open []object[slice.Estado]) Sourced[[]EvidenceV1] {
	e := sourced[[]EvidenceV1](nil, receiptSource+" + "+sliceSource+"#recibo")
	if receipts != nil || open != nil {
		e.Value = []EvidenceV1{}
	}
	type key struct{ attempt, head, time, verdict string }
	seen := map[key]bool{}
	add := func(r slice.Recibo, source string) {
		if r.Head == "" && r.Resultado == "" && r.Artefacto == "" {
			return
		}
		if r.Attempt != "" && r.Head != "" && !r.TS.IsZero() {
			k := key{r.Attempt, r.Head, r.TS.UTC().Format(time.RFC3339Nano), r.Resultado}
			if seen[k] {
				return
			}
			seen[k] = true
		}
		e.Value = append(e.Value, EvidenceV1{
			SHA:     textValue(r.Head, source+".head"),
			Verdict: textValue(r.Resultado, source+".resultado"),
			Path:    textValue(r.Artefacto, source+".artefacto"),
		})
	}
	for _, r := range receipts {
		add(r, receiptSource+"#[]")
	}
	for _, row := range open {
		if row.value.Recibo != nil {
			add(*row.value.Recibo, ".orq/slices/"+row.name+"#recibo")
		}
	}
	return e
}
