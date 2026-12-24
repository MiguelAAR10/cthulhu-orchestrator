package app

import (
	"bufio"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"unicode"

	"orq/internal/config"
	"orq/internal/diario"
	"orq/internal/sysinfo"
	"orq/internal/ticket"
)

type recordedRun struct {
	start       diario.Evento
	end, answer *diario.Evento
	cancelled   bool
}

func (s runStore) journal() string { return diario.Ruta(filepath.Join(s.root, ".orq")) }

func (s runStore) readRuns() ([]recordedRun, error) {
	events, err := diario.Leer(s.journal())
	if err != nil {
		return nil, err
	}
	return recordedRuns(events), nil
}

func recordedRuns(events []diario.Evento) []recordedRun {
	var runs []recordedRun
	index := make(map[string]int)
	for _, e := range events {
		if e.Tipo != "lanzamiento" || e.Slice != "" || e.Op == "" {
			continue
		}
		i, known := index[e.Op]
		switch {
		case e.Paso == "inicio" && !known:
			index[e.Op] = len(runs)
			runs = append(runs, recordedRun{start: e})
		case e.Paso == "fin" && known && runs[i].end == nil:
			runs[i].end = &e
		case e.Paso == "cancel" && known && runs[i].end == nil:
			runs[i].cancelled = true
		case e.Paso == "respuesta" && known: // la última: solo se repite si la anterior se perdió
			runs[i].answer = &e
		}
	}
	return runs
}

func dataString(e diario.Evento, name string) string {
	v, _ := e.Datos[name].(string)
	return v
}

func dataInt(data map[string]any, name string) int {
	v, _ := data[name].(float64)
	return int(v)
}

func (r recordedRun) agent() sysinfo.ProcesoID {
	return sysinfo.ProcesoID{PID: dataInt(r.start.Datos, "pid"), Starttime: uint64(dataInt(r.start.Datos, "starttime"))}
}

func (r recordedRun) supervisor() sysinfo.ProcesoID {
	return sysinfo.ProcesoID{PID: dataInt(r.start.Datos, "supervisor_pid"), Starttime: uint64(dataInt(r.start.Datos, "supervisor_starttime"))}
}

func (r recordedRun) scope() string {
	path := dataString(r.start, "scope_path")
	if filepath.Base(path) != scopeName(r.start.Op) {
		return ""
	}
	return path
}

func (r recordedRun) sameAttempt(spec RunSpec) bool {
	return r.start.Intento == spec.Attempt && dataString(r.start, "ticket") == spec.Ticket &&
		dataString(r.start, "branch") == spec.Branch
}

func (r recordedRun) sameWriterFront(ctx context.Context, spec RunSpec) bool {
	worktree := dataString(r.start, "worktree")
	if worktree == spec.Worktree {
		return true
	}
	if spec.gitDir == "" || dataString(r.start, "branch") != spec.Branch {
		return false
	}
	gitDir := dataString(r.start, "git_dir")
	if gitDir == "" && filepath.IsAbs(worktree) {
		// Starts recorded before git_dir still protect their branch in other linked worktrees.
		gitDir, _ = runGitDir(ctx, worktree)
	}
	return gitDir == spec.gitDir
}

func runEvent(start diario.Evento, step, result string) diario.Evento {
	return diario.Evento{Op: start.Op, Tipo: "lanzamiento", Paso: step, Intento: start.Intento, Actor: start.Actor, Resultado: result}
}

func (s runStore) ticketText(nn string) (string, error) {
	dir := filepath.Join(s.root, "tickets")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	var files []string
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() && (name == nn+".md" || (strings.HasPrefix(name, nn+"-") && strings.HasSuffix(name, ".md"))) {
			files = append(files, name)
		}
	}
	if len(files) != 1 {
		return "", fmt.Errorf("expected exactly one ticket %s in %s", nn, dir)
	}
	raw, err := os.ReadFile(filepath.Join(dir, files[0]))
	return string(raw), err
}

func (s runStore) ready(nn string) (string, error) {
	text, err := s.ticketText(nn)
	if err != nil {
		return "", refused("ticket-not-ready", err.Error())
	}
	owner, err := config.Owner(s.root)
	if err != nil {
		return "", refused("ticket-not-ready", err.Error())
	}
	r := ticket.Check(text, ticket.Opciones{Owner: owner})
	if !r.Listo() {
		return "", refused("ticket-not-ready", fmt.Sprintf("ticket %s · status %s · revision %s", nn, r.Estado, r.Revision))
	}
	return text, nil
}

var runQuota = regexp.MustCompile(`(?i)429|RESOURCE_EXHAUSTED|quota`)

type runMode struct{ sandbox, approval string }

func declaredMode(spec RunSpec) runMode {
	mode := runMode{"unknown", "unknown"}
	flag := map[string]string{}
	switch spec.Provider {
	case "codex":
		flag = map[string]string{"-s": "sandbox", "--sandbox": "sandbox", "-a": "approval", "--ask-for-approval": "approval",
			"--dangerously-bypass-approvals-and-sandbox": "danger-full-access never"}
	case "claude":
		flag = map[string]string{"--permission-mode": "approval", "--dangerously-skip-permissions": "bypassPermissions"}
	case "grok", "agy":
		flag = map[string]string{"--always-approve": "always-approve"}
	}
	if filepath.Base(spec.Command[0]) == spec.Provider {
		args := spec.Command[1:]
		for i := 0; i < len(args) && args[i] != "--"; i++ {
			name, value, assigned := strings.Cut(args[i], "=")
			switch flag[name] {
			case "sandbox", "approval":
				if !assigned && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
					i++
					value = args[i]
				}
				if value == "" {
					continue
				}
				if flag[name] == "sandbox" {
					mode.sandbox = value
				} else {
					mode.approval = value
				}
			case "danger-full-access never":
				mode = runMode{"danger-full-access", "never"}
			case "bypassPermissions", "always-approve":
				mode.approval = flag[name]
			}
		}
	}
	if spec.Box {
		mode.sandbox = "bwrap"
	}
	return mode
}

func readRunLog(f *os.File, offset int64) (runMode, string) {
	mode := runMode{"unknown", "unknown"}
	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return mode, ""
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	quota := ""
	for line := 1; sc.Scan(); line++ {
		raw := sc.Text()
		if line <= 50 {
			name, v, ok := strings.Cut(raw, ":")
			if v = strings.TrimSpace(v); ok && v != "" {
				switch name {
				case "sandbox":
					if mode.sandbox == "unknown" {
						mode.sandbox = v
					}
				case "approval":
					if mode.approval == "unknown" {
						mode.approval = v
					}
				}
			}
		}
		if quota == "" && runQuota.MatchString(raw) {
			quota = raw
		}
		if line >= 50 && quota != "" {
			break
		}
	}
	return mode, quota
}

const questionPath = ".cthulhu/question.md"

type questionSnapshot struct {
	info     os.FileInfo
	readable bool
}

func snapshotQuestion(worktree string) questionSnapshot {
	root, err := os.OpenRoot(worktree)
	if err != nil {
		return questionSnapshot{}
	}
	defer root.Close()
	info, err := root.Stat(questionPath)
	return questionSnapshot{info: info, readable: err == nil || os.IsNotExist(err)}
}

func (q questionSnapshot) changed(info os.FileInfo) bool {
	if !q.readable || !info.Mode().IsRegular() {
		return false
	}
	return q.info == nil || !os.SameFile(q.info, info) || !q.info.ModTime().Equal(info.ModTime()) || q.info.Size() != info.Size()
}

func runQuestion(worktree, contract string, before questionSnapshot) (string, string) {
	root, err := os.OpenRoot(worktree)
	if err != nil {
		return "", ""
	}
	defer root.Close()
	f, err := root.OpenFile(questionPath, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return "", ""
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !before.changed(info) {
		return "", ""
	}

	lines := make(map[string]bool)
	for _, line := range strings.Split(contract, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lines[line] = true
		}
	}
	kind, quoted, body := "", false, false
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		switch line {
		case "Kind: technical", "Kind: contract":
			if kind != "" {
				return "", ""
			}
			kind = strings.TrimPrefix(line, "Kind: ")
		default:
			if quote, ok := strings.CutPrefix(line, "> "); ok {
				if !lines[quote] {
					return "", ""
				}
				quoted = true
			} else if strings.HasPrefix(line, ">") || strings.HasPrefix(line, "Kind:") {
				return "", ""
			} else if !lines[line] && questionBody(line) {
				body = true
			}
		}
	}
	if sc.Err() != nil || !quoted || !body || kind == "" {
		return "", ""
	}
	return filepath.Join(worktree, questionPath), kind
}

func questionBody(line string) bool {
	if strings.HasPrefix(line, "#") || strings.IndexFunc(line, unicode.IsLetter) < 0 {
		return false
	}
	switch strings.ToLower(strings.Trim(line, " *:_-.?¿")) {
	case "todo", "question", "pregunta", "tbd":
		return false
	}
	return true
}

func AnswerRun(op, by, path string) error {
	s, err := openRunStore()
	if err != nil {
		return err
	}
	unlock, err := s.life.Bloquear()
	if err != nil {
		return err
	}
	defer unlock()
	runs, err := s.readRuns()
	if err != nil {
		return err
	}
	r, err := namedRun(runs, op)
	if err != nil {
		return err
	}
	if r.end == nil || r.end.Resultado != "question" {
		return refused("question", "no recorded question for "+op)
	}
	kind := dataString(*r.end, "kind")
	if (kind == "technical" && by != "planner") || (kind == "contract" && by != "owner") {
		return refused("not-delegated", kind+" question cannot be answered by "+by)
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return err
	}
	file, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !file.Mode().IsRegular() {
		return refused("answer", "expected a regular answer file")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	hash := fmt.Sprintf("%x", sha256.Sum256(raw))
	repetida := r.answer != nil
	if repetida && diario.RespuestaIntacta(*r.answer) {
		if r.answer.Actor == by && r.answer.Datos["sha256"] == hash {
			return nil
		}
		return refused("answer", "already recorded for "+op)
	}
	event := runEvent(r.start, "respuesta", "")
	event.Actor = by
	event.Datos = map[string]any{"ticket": dataString(r.start, "ticket"), "kind": kind, "file": path, "sha256": hash}
	if repetida { // la anterior no prueba que esta se haya guardado
		return diario.Anotar(s.journal(), event)
	}
	return s.noteUnlessRecorded(event)
}

func (s runStore) currentRun(op string) (recordedRun, error) {
	runs, err := s.readRuns()
	if err != nil {
		return recordedRun{}, err
	}
	return namedRun(runs, op)
}

// Read back after an uncertain append. Cancel requests use the journal's
// append lock directly so they can reach a launcher holding the vida lock.
func (s runStore) noteUnlessRecorded(event diario.Evento) error {
	err := diario.Anotar(s.journal(), event)
	if err == nil {
		return nil
	}
	events, readErr := diario.Leer(s.journal())
	for _, e := range events {
		if e.Tipo == event.Tipo && e.Op == event.Op && e.Paso == event.Paso {
			return nil
		}
	}
	return errors.Join(err, readErr)
}
