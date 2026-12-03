package missioncontrol

import (
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"orq/internal/panel"
)

type keyMap struct {
	Down    key.Binding
	Up      key.Binding
	Top     key.Binding
	Bottom  key.Binding
	NextSec key.Binding
	PrevSec key.Binding
	Open    key.Binding
	Back    key.Binding
	Refresh key.Binding
	Quit    key.Binding
}

var defaultKeys = keyMap{
	Down:    key.NewBinding(key.WithKeys("j", "down")),
	Up:      key.NewBinding(key.WithKeys("k", "up")),
	Top:     key.NewBinding(key.WithKeys("g", "home")),
	Bottom:  key.NewBinding(key.WithKeys("G", "end")),
	NextSec: key.NewBinding(key.WithKeys("tab")),
	PrevSec: key.NewBinding(key.WithKeys("shift+tab")),
	Open:    key.NewBinding(key.WithKeys("enter")),
	Back:    key.NewBinding(key.WithKeys("esc", "backspace")),
	Refresh: key.NewBinding(key.WithKeys("r")),
	Quit:    key.NewBinding(key.WithKeys("q", "ctrl+c")),
}

type Section int

const (
	SectionNeedsYou Section = iota
	SectionWorkstreams
	SectionEvidence
	SectionIdeas
)

type Row struct {
	Section Section
	Index   int
	Prefix  string
	ID      string
	Summary string
}

// RefreshRequestedMsg is emitted when the user presses r to request a fresh snapshot.
type RefreshRequestedMsg struct{}

// SnapshotMsg delivers a newly loaded snapshot (or load error) to Update.
type SnapshotMsg struct {
	View panel.ViewV1
	Err  error
}

// Model is the pure Mission Control Bubble Tea state machine.
// It performs zero I/O in Init, Update, or View.
type Model struct {
	snapshot   panel.ViewV1
	width      int
	height     int
	cursor     int
	inspecting bool
	rows       []Row
	lastErr    error
}

// New constructs a Mission Control model for the given v1 snapshot and terminal dimensions.
// When pending Owner decisions exist, the cursor starts on the first decision.
func New(snapshot panel.ViewV1, width, height int) Model {
	if width <= 0 {
		width = 100
	}
	if height <= 0 {
		height = 30
	}
	m := Model{
		snapshot: snapshot,
		width:    width,
		height:   height,
	}
	m.rows = buildRows(snapshot)
	m.cursor = 0
	return m
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if msg.Width > 0 {
			m.width = msg.Width
		}
		if msg.Height > 0 {
			m.height = msg.Height
		}
		return m, nil

	case SnapshotMsg:
		if msg.Err != nil {
			m.lastErr = msg.Err
			return m, nil
		}
		m.lastErr = nil
		hadDecisions := len(m.snapshot.Decisions.Value) > 0
		var prevRow *Row
		if m.cursor >= 0 && m.cursor < len(m.rows) {
			r := m.rows[m.cursor]
			prevRow = &r
		}
		m.snapshot = msg.View
		m.rows = buildRows(msg.View)
		if !hadDecisions && len(msg.View.Decisions.Value) > 0 {
			m.cursor = 0
		} else if prevRow != nil {
			m.cursor = restoreCursor(m.rows, *prevRow, m.cursor)
		}
		m.clampCursor()
		return m, nil

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, defaultKeys.Quit):
			return m, tea.Quit

		case key.Matches(msg, defaultKeys.Refresh):
			return m, func() tea.Msg { return RefreshRequestedMsg{} }

		case key.Matches(msg, defaultKeys.Back):
			if m.inspecting {
				m.inspecting = false
			}
			return m, nil

		case key.Matches(msg, defaultKeys.Open):
			if len(m.rows) > 0 {
				m.inspecting = true
			}
			return m, nil

		case key.Matches(msg, defaultKeys.Down):
			if m.cursor < len(m.rows)-1 {
				m.cursor++
			}
			return m, nil

		case key.Matches(msg, defaultKeys.Up):
			if m.cursor > 0 {
				m.cursor--
			}
			return m, nil

		case key.Matches(msg, defaultKeys.Top):
			m.cursor = 0
			return m, nil

		case key.Matches(msg, defaultKeys.Bottom):
			if len(m.rows) > 0 {
				m.cursor = len(m.rows) - 1
			}
			return m, nil

		case key.Matches(msg, defaultKeys.NextSec):
			m.jumpSection(1)
			return m, nil

		case key.Matches(msg, defaultKeys.PrevSec):
			m.jumpSection(-1)
			return m, nil
		}
	}
	return m, nil
}

func (m *Model) clampCursor() {
	if len(m.rows) == 0 {
		m.cursor = 0
		m.inspecting = false
		return
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor >= len(m.rows) {
		m.cursor = len(m.rows) - 1
	}
}

func (m *Model) jumpSection(delta int) {
	if len(m.rows) == 0 {
		return
	}
	sections := orderedPresentSections(m.rows)
	if len(sections) <= 1 {
		return
	}
	curSec := m.rows[m.cursor].Section
	pos := slices.Index(sections, curSec)
	if pos < 0 {
		pos = 0
	}
	nextPos := (pos + delta + len(sections)) % len(sections)
	target := sections[nextPos]
	for i, r := range m.rows {
		if r.Section == target {
			m.cursor = i
			return
		}
	}
}

func orderedPresentSections(rows []Row) []Section {
	var out []Section
	for _, r := range rows {
		if !slices.Contains(out, r.Section) {
			out = append(out, r.Section)
		}
	}
	return out
}

func restoreCursor(rows []Row, prev Row, fallback int) int {
	for i, r := range rows {
		if r.Section == prev.Section && r.ID != "" && r.ID == prev.ID {
			return i
		}
	}
	for i, r := range rows {
		if r.Section == prev.Section && r.Index == prev.Index {
			return i
		}
	}
	if fallback >= len(rows) {
		return max(0, len(rows)-1)
	}
	return max(0, fallback)
}

func (m Model) Cursor() int      { return m.cursor }
func (m Model) Inspecting() bool { return m.inspecting }
func (m Model) Rows() []Row      { return append([]Row(nil), m.rows...) }

// StyleForRow returns the Lip Gloss style applied to row idx in the current model state.
func (m Model) StyleForRow(idx int) lipgloss.Style {
	if idx < 0 || idx >= len(m.rows) {
		return RowStyle(PrefixUnknown, false)
	}
	return RowStyle(m.rows[idx].Prefix, idx == m.cursor)
}

func buildRows(v panel.ViewV1) []Row {
	var rows []Row
	pendingByWS := pendingDecisionMap(v.Decisions.Value)

	// 1. NEEDS YOU: selectable rows only when decisions exist, so cursor starts on first decision
	// when present and skips directly to WORKSTREAMS when no decisions are pending.
	for i, d := range v.Decisions.Value {
		wsID := nonEmptyOrUnknown(d.WorkstreamID.Value, d.WorkstreamID.Source)
		kind := nonEmptyOrUnknown(d.Kind.Value, d.Kind.Source)
		wsTitle := lookupWorkstreamTitle(v.Workstreams.Value, d.WorkstreamID.Value)
		label := wsID
		if wsTitle != "" && wsTitle != wsID {
			label = wsID + " " + wsTitle
		}
		summary := fmt.Sprintf("%s %s · %s (%s)", PrefixDecide, label, kind, nonEmptySource(d.Kind.Source))
		rows = append(rows, Row{
			Section: SectionNeedsYou,
			Index:   i,
			Prefix:  PrefixDecide,
			ID:      d.WorkstreamID.Value,
			Summary: summary,
		})
	}

	// 2. WORKSTREAMS
	if v.Workstreams.Value == nil {
		u := formatUnknown(v.Workstreams.Source)
		rows = append(rows, Row{
			Section: SectionWorkstreams,
			Index:   0,
			Prefix:  PrefixUnknown,
			ID:      "workstreams:unknown",
			Summary: fmt.Sprintf("%s WORKSTREAMS · %s", PrefixUnknown, u),
		})
	} else if len(v.Workstreams.Value) == 0 {
		rows = append(rows, Row{
			Section: SectionWorkstreams,
			Index:   0,
			Prefix:  PrefixActive,
			ID:      "workstreams:empty",
			Summary: fmt.Sprintf("%s WORKSTREAMS · none (%s)", PrefixActive, nonEmptySource(v.Workstreams.Source)),
		})
	} else {
		for i, ws := range v.Workstreams.Value {
			prefix, stateDisplay := classifyWorkstreamState(ws, pendingByWS[ws.ID.Value])
			owner := formatOptionalText(ws.OwnerRole)
			title := workstreamFocusLabel(ws)
			summary := fmt.Sprintf("%s %s · owner %s · %s", prefix, title, owner, stateDisplay)
			rows = append(rows, Row{
				Section: SectionWorkstreams,
				Index:   i,
				Prefix:  prefix,
				ID:      ws.ID.Value,
				Summary: summary,
			})
		}
	}

	// 3. VERIFICATION EVIDENCE
	if v.Evidence.Value == nil {
		u := formatUnknown(v.Evidence.Source)
		rows = append(rows, Row{
			Section: SectionEvidence,
			Index:   0,
			Prefix:  PrefixUnknown,
			ID:      "evidence:unknown",
			Summary: fmt.Sprintf("%s VERIFICATION EVIDENCE · %s", PrefixUnknown, u),
		})
	} else if len(v.Evidence.Value) == 0 {
		rows = append(rows, Row{
			Section: SectionEvidence,
			Index:   0,
			Prefix:  PrefixActive,
			ID:      "evidence:empty",
			Summary: fmt.Sprintf("%s VERIFICATION EVIDENCE · none (%s)", PrefixActive, nonEmptySource(v.Evidence.Source)),
		})
	} else {
		for i, ev := range v.Evidence.Value {
			prefix, verdictDisplay := classifyEvidenceVerdict(ev.Verdict)
			sha := shortSHA(ev.SHA)
			path := formatOptionalText(ev.Path)
			summary := fmt.Sprintf("%s %s · %s · %s", prefix, sha, path, verdictDisplay)
			id := sha
			if ev.SHA.Value != nil {
				id = *ev.SHA.Value
			}
			rows = append(rows, Row{
				Section: SectionEvidence,
				Index:   i,
				Prefix:  prefix,
				ID:      id,
				Summary: summary,
			})
		}
	}

	// 4. IDEA INBOX
	if v.Ideas.Value == nil {
		u := formatUnknown(v.Ideas.Source)
		rows = append(rows, Row{
			Section: SectionIdeas,
			Index:   0,
			Prefix:  PrefixUnknown,
			ID:      "ideas:unknown",
			Summary: fmt.Sprintf("%s IDEA INBOX · %s", PrefixUnknown, u),
		})
	} else if len(v.Ideas.Value) == 0 {
		rows = append(rows, Row{
			Section: SectionIdeas,
			Index:   0,
			Prefix:  PrefixActive,
			ID:      "ideas:empty",
			Summary: fmt.Sprintf("%s IDEA INBOX · none (%s)", PrefixActive, nonEmptySource(v.Ideas.Source)),
		})
	} else {
		for i, idea := range v.Ideas.Value {
			text := nonEmptyOrUnknown(idea, v.Ideas.Source)
			prefix := PrefixActive
			if strings.TrimSpace(idea) == "" {
				prefix = PrefixUnknown
			}
			rows = append(rows, Row{
				Section: SectionIdeas,
				Index:   i,
				Prefix:  prefix,
				ID:      fmt.Sprintf("idea:%d", i),
				Summary: fmt.Sprintf("%s %s (%s)", prefix, text, nonEmptySource(v.Ideas.Source)),
			})
		}
	}

	return rows
}

func pendingDecisionMap(decisions []panel.DecisionV1) map[string]string {
	out := make(map[string]string, len(decisions))
	for _, d := range decisions {
		if d.WorkstreamID.Value != "" {
			out[d.WorkstreamID.Value] = d.Kind.Value
		}
	}
	return out
}

func lookupWorkstreamTitle(workstreams []panel.WorkstreamV1, id string) string {
	for _, ws := range workstreams {
		if ws.ID.Value == id && ws.Name.Value != nil {
			return *ws.Name.Value
		}
	}
	return ""
}

func classifyWorkstreamState(ws panel.WorkstreamV1, pendingDecisionKind string) (string, string) {
	if ws.State.Value == nil {
		u := formatUnknown(ws.State.Source)
		return PrefixUnknown, PrefixUnknown + " " + u
	}
	raw := strings.TrimSpace(*ws.State.Value)
	if raw == "" {
		u := formatUnknown(ws.State.Source)
		return PrefixUnknown, PrefixUnknown + " " + u
	}
	upper := strings.ToUpper(raw)
	if pendingDecisionKind != "" || upper == "DECIDE" || upper == "APROBACION" {
		return PrefixDecide, PrefixDecide + " " + raw
	}
	switch upper {
	case "BLOQUEADO", "FAIL", "FAILED", "FALLO", "RECHAZADO", "ERROR":
		return PrefixFail, PrefixFail + " " + raw
	case "VERIFICADO", "ACEPTADO", "PASS", "PASO", "OK", "HECHA", "DONE":
		return PrefixPass, PrefixPass + " " + raw
	default:
		return PrefixActive, PrefixActive + " " + raw
	}
}

func classifyEvidenceVerdict(verdict panel.Sourced[*string]) (string, string) {
	if verdict.Value == nil {
		u := formatUnknown(verdict.Source)
		return PrefixUnknown, PrefixUnknown + " " + u
	}
	raw := strings.TrimSpace(*verdict.Value)
	if raw == "" {
		u := formatUnknown(verdict.Source)
		return PrefixUnknown, PrefixUnknown + " " + u
	}
	switch strings.ToLower(raw) {
	case "paso", "pass", "passed", "ok", "aceptado":
		return PrefixPass, PrefixPass + " " + raw
	case "fallo", "fail", "failed", "error", "timeout", "rechazado":
		return PrefixFail, PrefixFail + " " + raw
	default:
		return PrefixActive, PrefixActive + " " + raw
	}
}

func formatUnknown(source string) string {
	src := strings.TrimSpace(source)
	if src == "" {
		return "unknown"
	}
	return "unknown (" + src + ")"
}

func nonEmptySource(source string) string {
	src := strings.TrimSpace(source)
	if src == "" {
		return "unrecorded"
	}
	return src
}

func formatOptionalText(s panel.Sourced[*string]) string {
	if s.Value == nil || strings.TrimSpace(*s.Value) == "" {
		return formatUnknown(s.Source)
	}
	return *s.Value
}

func nonEmptyOrUnknown(val, source string) string {
	if strings.TrimSpace(val) == "" {
		return formatUnknown(source)
	}
	return val
}

func shortSHA(sha panel.Sourced[*string]) string {
	if sha.Value == nil || strings.TrimSpace(*sha.Value) == "" {
		return formatUnknown(sha.Source)
	}
	v := strings.TrimSpace(*sha.Value)
	if len(v) > 12 {
		return v[:12]
	}
	return v
}

func workstreamDisplayLabel(ws panel.WorkstreamV1) string {
	id := strings.TrimSpace(ws.ID.Value)
	if ws.Name.Value == nil || strings.TrimSpace(*ws.Name.Value) == "" {
		if id == "" {
			return formatUnknown(ws.Name.Source)
		}
		return id + "  " + formatUnknown(ws.Name.Source)
	}
	name := strings.TrimSpace(*ws.Name.Value)
	if id == "" || id == name || id == "refs/heads/"+name {
		return name
	}
	return id + "  " + name
}

func workstreamFocusLabel(ws panel.WorkstreamV1) string {
	id := strings.TrimSpace(ws.ID.Value)
	if ws.Name.Value == nil || strings.TrimSpace(*ws.Name.Value) == "" {
		if id == "" {
			return formatUnknown(ws.Name.Source)
		}
		return id
	}
	name := strings.TrimSpace(*ws.Name.Value)
	if id == "" || id == name || id == "refs/heads/"+name {
		return name
	}
	return id + " " + name
}
