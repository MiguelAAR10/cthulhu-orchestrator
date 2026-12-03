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

// Cell holds one column's text for a Focus List row and whether it carries a null provenance marker.
type Cell struct {
	Text    string
	HasNull bool
}

type Row struct {
	Section   Section
	Index     int
	Prefix    string
	ID        string
	Summary   string
	FocusHead string
	FocusTail string
	TailNull  bool
	Cells     []Cell
}

// Option configures a Mission Control Model at construction time.
type Option func(*Model)

// WithRenderer injects an explicit Lip Gloss renderer with a fixed colour profile.
func WithRenderer(r *lipgloss.Renderer) Option {
	return func(m *Model) {
		if r != nil {
			m.styles = NewStyles(r)
		}
	}
}

// RefreshRequestedMsg is emitted when the user presses r to request a fresh snapshot.
type RefreshRequestedMsg struct{}

// SnapshotMsg delivers a newly loaded snapshot (or load error) tagged with a monotonic sequence number.
type SnapshotMsg struct {
	Seq  uint64
	View panel.ViewV1
	Err  error
}

// Model is the pure Mission Control Bubble Tea state machine.
// It performs zero I/O in Init, Update, or View.
type Model struct {
	snapshot    panel.ViewV1
	styles      Styles
	width       int
	height      int
	cursor      int
	inspecting  bool
	sheetScroll int
	appliedSeq  uint64
	rows        []Row
	lastErr     error
}

// New constructs a Mission Control model for the given v1 snapshot and terminal dimensions.
// When pending Owner decisions exist, the cursor starts on the first decision.
func New(snapshot panel.ViewV1, width, height int, opts ...Option) Model {
	if width <= 0 {
		width = 100
	}
	if height <= 0 {
		height = 30
	}
	m := Model{
		snapshot: snapshot,
		styles:   NewStyles(nil),
		width:    width,
		height:   height,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&m)
		}
	}
	m.rows = selectableRows(snapshot)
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
		m.clampSheetScroll()
		return m, nil

	case SnapshotMsg:
		if msg.Seq == m.appliedSeq {
			return m, nil
		}
		m.appliedSeq = msg.Seq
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
		m.rows = selectableRows(msg.View)
		if !hadDecisions && len(msg.View.Decisions.Value) > 0 {
			m.cursor = 0
			m.sheetScroll = 0
		} else if prevRow != nil {
			m.cursor = restoreCursor(m.rows, *prevRow, m.cursor)
		}
		m.clampCursor()
		m.clampSheetScroll()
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
				m.sheetScroll = 0
			}
			return m, nil

		case key.Matches(msg, defaultKeys.Open):
			if !m.inspecting && len(m.rows) > 0 {
				m.inspecting = true
				m.sheetScroll = 0
			}
			return m, nil

		case key.Matches(msg, defaultKeys.Down):
			if m.inspecting {
				if m.sheetScroll < m.maxSheetScroll() {
					m.sheetScroll += 0
				}
				return m, nil
			}
			if m.cursor < len(m.rows)-1 {
				m.cursor++
			}
			return m, nil

		case key.Matches(msg, defaultKeys.Up):
			if m.inspecting {
				if m.sheetScroll > 0 {
					m.sheetScroll--
				}
				return m, nil
			}
			if m.cursor > 0 {
				m.cursor--
			}
			return m, nil

		case key.Matches(msg, defaultKeys.Top):
			if m.inspecting {
				m.sheetScroll = 0
				return m, nil
			}
			m.cursor = 0
			return m, nil

		case key.Matches(msg, defaultKeys.Bottom):
			if m.inspecting {
				m.sheetScroll = m.maxSheetScroll()
				return m, nil
			}
			if len(m.rows) > 0 {
				m.cursor = len(m.rows) - 1
			}
			return m, nil

		case key.Matches(msg, defaultKeys.NextSec):
			m.jumpSection(1)
			m.sheetScroll = 0
			return m, nil

		case key.Matches(msg, defaultKeys.PrevSec):
			m.jumpSection(-1)
			m.sheetScroll = 0
			return m, nil
		}
	}
	return m, nil
}

func (m *Model) clampCursor() {
	if len(m.rows) == 0 {
		m.cursor = 0
		m.inspecting = false
		m.sheetScroll = 0
		return
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor >= len(m.rows) {
		m.cursor = len(m.rows) - 1
	}
}

func (m *Model) clampSheetScroll() {
	if !m.inspecting {
		m.sheetScroll = 0
		return
	}
	maxOff := m.maxSheetScroll()
	if m.sheetScroll > maxOff {
		m.sheetScroll = maxOff
	}
	if m.sheetScroll < 0 {
		m.sheetScroll = 0
	}
}

func (m Model) maxSheetScroll() int {
	if !m.inspecting || len(m.rows) == 0 || m.cursor < 0 || m.cursor >= len(m.rows) {
		return 0
	}
	w, h := m.effectiveDims()
	top, bottom := m.chromeLines(w, h)
	bodyHeight := max(1, h-len(top)-len(bottom))
	total := len(m.buildDrillDownItems(w, m.rows[m.cursor]))
	return max(0, total-bodyHeight)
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
func (m Model) Styles() Styles   { return m.styles }
func (m Model) Rows() []Row {
	out := make([]Row, len(m.rows))
	for i, r := range m.rows {
		r.Cells = slices.Clone(r.Cells)
		out[i] = r
	}
	return out
}

// selectableRows is the single shared row builder used by both Model navigation and View rendering.
func selectableRows(v panel.ViewV1) []Row {
	var rows []Row
	pendingByWS := pendingDecisionMap(v.Decisions.Value)

	// 1. NEEDS YOU: selectable rows only when decisions exist, so cursor starts on first decision
	// when present and skips directly to WORKSTREAMS when no decisions are pending.
	for i, d := range v.Decisions.Value {
		wsID := d.WorkstreamID.Value
		kind := d.Kind.Value
		wsTitle := lookupWorkstreamTitle(v.Workstreams.Value, wsID)
		focusLabel := wsID
		col1 := PrefixDecide + " " + wsID
		if wsTitle != "" && wsTitle != wsID {
			focusLabel = wsID + " " + wsTitle
			col1 = PrefixDecide + " " + wsID + "  " + wsTitle
		}
		src := nonEmptySource(d.Kind.Source)
		summary := fmt.Sprintf("%s %s · %s (%s)", PrefixDecide, focusLabel, kind, src)
		rows = append(rows, Row{
			Section:   SectionNeedsYou,
			Index:     i,
			Prefix:    PrefixDecide,
			ID:        wsID,
			Summary:   summary,
			FocusHead: PrefixDecide + " " + focusLabel,
			FocusTail: fmt.Sprintf("%s (%s)", kind, src),
			Cells: []Cell{
				{Text: col1},
				{Text: kind},
				{Text: src},
			},
		})
	}

	// 2. WORKSTREAMS
	if v.Workstreams.Value == nil {
		u := formatUnknown(v.Workstreams.Source)
		rows = append(rows, Row{
			Section:   SectionWorkstreams,
			Index:     -1,
			Prefix:    PrefixUnknown,
			ID:        "workstreams:unknown",
			Summary:   fmt.Sprintf("%s WORKSTREAMS · %s", PrefixUnknown, u),
			FocusHead: PrefixUnknown + " WORKSTREAMS",
			FocusTail: u,
			TailNull:  true,
			Cells:     []Cell{{Text: PrefixUnknown + " " + u, HasNull: true}},
		})
	} else if len(v.Workstreams.Value) == 0 {
		emptyText := "none (" + nonEmptySource(v.Workstreams.Source) + ")"
		rows = append(rows, Row{
			Section:   SectionWorkstreams,
			Index:     -1,
			Prefix:    PrefixActive,
			ID:        "workstreams:empty",
			Summary:   fmt.Sprintf("%s WORKSTREAMS · %s", PrefixActive, emptyText),
			FocusHead: PrefixActive + " WORKSTREAMS",
			FocusTail: emptyText,
			Cells:     []Cell{{Text: PrefixActive + " " + emptyText}},
		})
	} else {
		for i, ws := range v.Workstreams.Value {
			prefix, stateDisplay, stateNull := classifyWorkstreamState(ws, pendingByWS[ws.ID.Value].Kind.Value)
			label, labelNull := workstreamDisplayLabel(ws)
			branch, branchNull := formatNullableText(ws.Branch)
			owner, ownerNull := formatNullableText(ws.OwnerRole)
			focusTitle, titleNull := workstreamFocusLabel(ws)
			tail := fmt.Sprintf("owner %s · %s", owner, stateDisplay)
			summary := fmt.Sprintf("%s %s · %s", prefix, focusTitle, tail)
			head := prefix + " " + focusTitle
			if titleNull {
				head = ""
			}
			rows = append(rows, Row{
				Section:   SectionWorkstreams,
				Index:     i,
				Prefix:    prefix,
				ID:        ws.ID.Value,
				Summary:   summary,
				FocusHead: head,
				FocusTail: tail,
				TailNull:  ownerNull || stateNull || titleNull,
				Cells: []Cell{
					{Text: label, HasNull: labelNull},
					{Text: branch, HasNull: branchNull},
					{Text: owner, HasNull: ownerNull},
					{Text: stateDisplay, HasNull: stateNull},
				},
			})
		}
	}

	// 3. VERIFICATION EVIDENCE
	if v.Evidence.Value == nil {
		u := formatUnknown(v.Evidence.Source)
		rows = append(rows, Row{
			Section:   SectionEvidence,
			Index:     -1,
			Prefix:    PrefixUnknown,
			ID:        "evidence:unknown",
			Summary:   fmt.Sprintf("%s VERIFICATION EVIDENCE · %s", PrefixUnknown, u),
			FocusHead: PrefixUnknown + " VERIFICATION EVIDENCE",
			FocusTail: u,
			TailNull:  true,
			Cells:     []Cell{{Text: PrefixUnknown + " " + u, HasNull: true}},
		})
	} else if len(v.Evidence.Value) == 0 {
		emptyText := "none (" + nonEmptySource(v.Evidence.Source) + ")"
		rows = append(rows, Row{
			Section:   SectionEvidence,
			Index:     -1,
			Prefix:    PrefixActive,
			ID:        "evidence:empty",
			Summary:   fmt.Sprintf("%s VERIFICATION EVIDENCE · %s", PrefixActive, emptyText),
			FocusHead: PrefixActive + " VERIFICATION EVIDENCE",
			FocusTail: emptyText,
			Cells:     []Cell{{Text: PrefixActive + " " + emptyText}},
		})
	} else {
		for i, ev := range v.Evidence.Value {
			prefix, verdictDisplay, verdictNull := classifyRecordedStatus(ev.Verdict)
			sha, shaNull := shortSHA(ev.SHA)
			path, pathNull := formatNullableText(ev.Path)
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
				TailNull: shaNull || pathNull || verdictNull,
				Cells: []Cell{
					{Text: sha, HasNull: shaNull},
					{Text: path, HasNull: pathNull},
					{Text: verdictDisplay, HasNull: verdictNull},
				},
			})
		}
	}

	// 4. IDEA INBOX
	if v.Ideas.Value == nil {
		u := formatUnknown(v.Ideas.Source)
		rows = append(rows, Row{
			Section:   SectionIdeas,
			Index:     -1,
			Prefix:    PrefixUnknown,
			ID:        "ideas:unknown",
			Summary:   fmt.Sprintf("%s IDEA INBOX · %s", PrefixUnknown, u),
			FocusHead: PrefixUnknown + " IDEA INBOX",
			FocusTail: u,
			TailNull:  true,
			Cells:     []Cell{{Text: PrefixUnknown + " " + u, HasNull: true}},
		})
	} else if len(v.Ideas.Value) == 0 {
		emptyText := "none (" + nonEmptySource(v.Ideas.Source) + ")"
		rows = append(rows, Row{
			Section:   SectionIdeas,
			Index:     -1,
			Prefix:    PrefixActive,
			ID:        "ideas:empty",
			Summary:   fmt.Sprintf("%s IDEA INBOX · %s", PrefixActive, emptyText),
			FocusHead: PrefixActive + " IDEA INBOX",
			FocusTail: emptyText,
			Cells:     []Cell{{Text: PrefixActive + " " + emptyText}},
		})
	} else {
		src := nonEmptySource(v.Ideas.Source)
		for i, idea := range v.Ideas.Value {
			rows = append(rows, Row{
				Section: SectionIdeas,
				Index:   i,
				Prefix:  PrefixActive,
				ID:      fmt.Sprintf("idea:%d", i),
				Summary: fmt.Sprintf("%s %s (%s)", PrefixActive, idea, src),
				Cells: []Cell{
					{Text: PrefixActive + " " + idea},
					{Text: src},
				},
			})
		}
	}

	return rows
}

func pendingDecisionMap(decisions []panel.DecisionV1) map[string]panel.DecisionV1 {
	out := make(map[string]panel.DecisionV1, len(decisions))
	for _, d := range decisions {
		if d.WorkstreamID.Value != "" {
			out[d.WorkstreamID.Value] = d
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

func classifyWorkstreamState(ws panel.WorkstreamV1, pendingDecisionKind string) (string, string, bool) {
	if ws.State.Value == nil {
		u := formatUnknown(ws.State.Source)
		return PrefixUnknown, PrefixUnknown + " " + u, true
	}
	raw := strings.TrimSpace(*ws.State.Value)
	upper := strings.ToUpper(raw)
	if pendingDecisionKind != "" || upper == "DECIDE" || upper == "APROBACION" {
		if raw == "" {
			return PrefixDecide, PrefixDecide, false
		}
		return PrefixDecide, PrefixDecide + " " + raw, false
	}
	return classifyRecordedStatus(ws.State)
}

func classifyRecordedStatus(status panel.Sourced[*string]) (string, string, bool) {
	if status.Value == nil {
		u := formatUnknown(status.Source)
		return PrefixUnknown, PrefixUnknown + " " + u, true
	}
	raw := strings.TrimSpace(*status.Value)
	if raw == "" {
		return PrefixActive, PrefixActive, false
	}
	switch strings.ToLower(raw) {
	case "aprobacion", "decide":
		return PrefixDecide, PrefixDecide + " " + raw, false
	case "bloqueado", "fail", "failed", "fallo", "rechazado", "error", "timeout":
		return PrefixFail, PrefixFail + " " + raw, false
	case "verificado", "aceptado", "pass", "paso", "passed", "ok", "hecha", "done":
		return PrefixPass, PrefixPass + " " + raw, false
	default:
		return PrefixActive, PrefixActive + " " + raw, false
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

func formatNullableText(s panel.Sourced[*string]) (string, bool) {
	if s.Value == nil {
		return formatUnknown(s.Source), true
	}
	return *s.Value, false
}

func formatDossierSourcedText(s panel.Sourced[*string]) string {
	if s.Value == nil {
		return formatUnknown(s.Source)
	}
	return fmt.Sprintf("%s (%s)", *s.Value, nonEmptySource(s.Source))
}

func formatDossierStatus(status panel.Sourced[*string]) (string, string) {
	prefix, disp, isNull := classifyRecordedStatus(status)
	if isNull {
		return prefix, disp
	}
	return prefix, fmt.Sprintf("%s (%s)", disp, nonEmptySource(status.Source))
}

func shortSHA(sha panel.Sourced[*string]) (string, bool) {
	if sha.Value == nil {
		return formatUnknown(sha.Source), true
	}
	v := strings.TrimSpace(*sha.Value)
	if len(v) > 12 {
		return v[:12], false
	}
	return v, false
}

func workstreamDisplayLabel(ws panel.WorkstreamV1) (string, bool) {
	id := strings.TrimSpace(ws.ID.Value)
	if ws.Name.Value == nil {
		u := formatUnknown(ws.Name.Source)
		if id == "" {
			return u, true
		}
		return id + "  " + u, true
	}
	name := strings.TrimSpace(*ws.Name.Value)
	if id == "" || id == name || id == "refs/heads/"+name {
		return name, false
	}
	return id + "  " + name, false
}

func workstreamFocusLabel(ws panel.WorkstreamV1) (string, bool) {
	id := strings.TrimSpace(ws.ID.Value)
	if ws.Name.Value == nil {
		if id == "" {
			return formatUnknown(ws.Name.Source), true
		}
		return id, false
	}
	name := strings.TrimSpace(*ws.Name.Value)
	if id == "" || id == name || id == "refs/heads/"+name {
		return name, false
	}
	return id + " " + name, false
}
