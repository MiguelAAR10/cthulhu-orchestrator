package missioncontrol_test

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"orq/internal/missioncontrol"
	"orq/internal/panel"
)

func TestCompactHeaderKeepsBothRAMSources(t *testing.T) {
	v := loadGoldenFixture(t)
	v.Product.Name = panel.Sourced[*string]{Source: ".orq/PROYECTO.md#title"}
	v.Resources.RAMFreeBytes = panel.Sourced[*uint64]{Source: "/proc/meminfo#MemAvailable"}
	v.Resources.RAMTotalBytes = panel.Sourced[*uint64]{Source: "/proc/meminfo#MemTotal"}
	v.Resources.LiveAgents = panel.Sourced[[]panel.AgentV1]{Source: "orq vida: vivos/*.json + herdr pane list"}
	for _, size := range [][2]int{{80, 2}, {80, 3}, {80, 4}, {80, 5}, {80, 6}, {100, 3}} {
		width, height := size[0], size[1]
		t.Run(fmt.Sprintf("%dx%d", width, height), func(t *testing.T) {
			frame := stripANSI(missioncontrol.New(v, width, height).View())
			for _, want := range []string{"unknown (/proc/meminfo#MemAvailable)", "unknown (/proc/meminfo#MemTotal)", "▌ [!] S-01"} {
				if !strings.Contains(frame, want) {
					t.Errorf("missing %q:\n%s", want, frame)
				}
			}
			if height >= 3 && !strings.Contains(frame, "unknown (.orq/PROYECTO.md#title)") {
				t.Errorf("missing full product source:\n%s", frame)
			}
			if height >= 4 && !strings.Contains(frame, "unknown (orq vida: vivos/*.json + herdr pane list)") {
				t.Errorf("missing full agent source:\n%s", frame)
			}
			for _, line := range strings.Split(frame, "\n") {
				if w := lipgloss.Width(line); w != width {
					t.Errorf("line width = %d, want %d", w, width)
				}
			}
		})
	}
}

func TestKnownEmptyAgentsAndRelatedTasksShowSources(t *testing.T) {
	v := loadGoldenFixture(t)
	v.Decisions.Value = []panel.DecisionV1{}
	v.Resources.LiveAgents = panel.Sourced[[]panel.AgentV1]{
		Value: []panel.AgentV1{}, Source: "orq vida: vivos/*.json + herdr pane list",
	}
	v.Backlog.Items.Source = ".orq/planes/*.json"
	for _, height := range []int{20, 30} {
		list := stripANSI(missioncontrol.New(v, 80, height).View())
		if !strings.Contains(list, "none (orq vida: vivos/*.json + herdr pane list)") {
			t.Errorf("height %d: missing sourced empty agents:\n%s", height, list)
		}
	}
	unrelated := v.Backlog.Items.Value[3:4]
	for _, items := range [][]panel.BacklogItemV1{{}, unrelated} {
		v.Backlog.Items.Value = items
		m := missioncontrol.New(v, 80, 30)
		m, _ = sendKey(m, "enter")
		sheet := stripANSI(m.View())
		if !strings.Contains(sheet, "Tasks       [·] none (.orq/planes/*.json)") {
			t.Errorf("with %d backlog items, missing sourced empty related tasks:\n%s", len(items), sheet)
		}
	}
}

func TestCursorBoundsAndRefreshSelection(t *testing.T) {
	v := loadGoldenFixture(t)
	decision := v.Decisions.Value[0]
	v.Decisions.Value = []panel.DecisionV1{}
	v.Ideas.Value = []string{"Audit"}
	v.Workstreams.Value = v.Workstreams.Value[:2]
	v.Workstreams.Value[1].ID.Value = "S-02"
	v.Workstreams.Value[1].Name.Value = strPtr("Delivery")
	m := missioncontrol.New(v, 80, 5)
	check := func(m missioncontrol.Model, id, marker string) {
		t.Helper()
		if got := m.Cursor(); got < 0 || got >= len(m.Rows()) || m.Rows()[got].ID != id {
			t.Errorf("cursor %d does not select %q", got, id)
		}
		if frame := stripANSI(m.View()); !strings.Contains(frame, marker) {
			t.Errorf("missing selected row %q:\n%s", marker, frame)
		}
	}
	m, _ = sendKey(m, "k")
	check(m, "S-01", "▌ S-01")
	m, _ = sendKey(m, "j")
	check(m, "S-02", "▌ S-02")
	m, _ = sendKey(m, "G")
	last := m.Rows()[m.Cursor()].ID
	m, _ = sendKey(m, "j")
	check(m, last, "▌ [·] Audit")
	m, _ = sendKey(m, "g")
	m, _ = sendKey(m, "j")
	next, _ := m.Update(missioncontrol.SnapshotMsg{Seq: 1, View: v})
	m = next.(missioncontrol.Model)
	check(m, "S-02", "▌ S-02")
	m, _ = sendKey(m, "enter")

	v.Workstreams.Value = []panel.WorkstreamV1{v.Workstreams.Value[1], v.Workstreams.Value[0]}
	next, _ = m.Update(missioncontrol.SnapshotMsg{Seq: 2, View: v})
	m = next.(missioncontrol.Model)
	if !strings.Contains(stripANSI(m.View()), "WORKSTREAM DOSSIER · S-02") {
		t.Errorf("refresh did not keep the selected dossier after reorder:\n%s", stripANSI(m.View()))
	}
	m, _ = sendKey(m, "esc")
	check(m, "S-02", "▌ S-02")

	v.Decisions.Value = []panel.DecisionV1{decision}
	next, _ = m.Update(missioncontrol.SnapshotMsg{Seq: 3, View: v})
	m = next.(missioncontrol.Model)
	check(m, decision.WorkstreamID.Value, "▌ [!] S-01")
	m, _ = sendKey(m, "j")
	next, _ = m.Update(missioncontrol.SnapshotMsg{Seq: 4, View: v})
	check(next.(missioncontrol.Model), "S-02", "▌ S-02")
}

func TestRefreshFallbackStaysInSelectedSection(t *testing.T) {
	for _, previousID := range []string{"S-02", ""} {
		t.Run("previous="+previousID, func(t *testing.T) {
			v := loadGoldenFixture(t)
			v.Workstreams.Value[0].ID.Value = previousID
			v.Workstreams.Value[0].Name.Value = strPtr("Before")
			v.Workstreams.Value[1].ID.Value = previousID
			v.Workstreams.Value[1].Name.Value = strPtr("Other")
			if previousID == "" {
				v.Workstreams.Value[0], v.Workstreams.Value[1] = v.Workstreams.Value[1], v.Workstreams.Value[0]
			}
			m := missioncontrol.New(v, 80, 24)
			m, _ = sendKey(m, "tab")
			want := "Replacement"
			v.Workstreams.Value[0].Name.Value = strPtr(want)
			if previousID != "" {
				v.Workstreams.Value[0].ID.Value = "S-03"
				v.Workstreams.Value[1].ID.Value = "S-04"
				v.Evidence.Value[0].SHA.Value = strPtr(previousID)
			} else {
				m, _ = sendKey(m, "j")
				want = "Before"
			}

			next, _ := m.Update(missioncontrol.SnapshotMsg{Seq: 1, View: v})
			m, _ = sendKey(next.(missioncontrol.Model), "enter")
			if frame := stripANSI(m.View()); !strings.Contains(frame, "WORKSTREAM DOSSIER · ") || !strings.Contains(frame, want) {
				t.Errorf("refresh selected a different row, want %q:\n%s", want, frame)
			}
		})
	}
}

func TestResizeKeepsLastPositiveDimensions(t *testing.T) {
	m := missioncontrol.New(loadGoldenFixture(t), 100, 30)
	for _, step := range []struct {
		msg           tea.WindowSizeMsg
		width, height int
	}{
		{tea.WindowSizeMsg{Width: 60, Height: 12}, 60, 12},
		{tea.WindowSizeMsg{Width: 0, Height: -1}, 60, 12},
		{tea.WindowSizeMsg{Width: 80, Height: 0}, 80, 12},
		{tea.WindowSizeMsg{Width: -1, Height: 5}, 80, 5},
	} {
		next, _ := m.Update(step.msg)
		m = next.(missioncontrol.Model)
		lines := strings.Split(stripANSI(m.View()), "\n")
		if len(lines) != step.height || lipgloss.Width(lines[0]) != step.width {
			t.Errorf("resize %+v produced %dx%d, want %dx%d", step.msg, lipgloss.Width(lines[0]), len(lines), step.width, step.height)
		}
	}
}

func TestRepeatedSequenceKeepsAppliedFrame(t *testing.T) {
	v := loadGoldenFixture(t)
	m := missioncontrol.New(v, 80, 20)
	next, _ := m.Update(missioncontrol.SnapshotMsg{Seq: 1, View: v})
	m = next.(missioncontrol.Model)
	before := m.View()
	v.Product.Name.Value = strPtr("Duplicate result")
	next, _ = m.Update(missioncontrol.SnapshotMsg{Seq: 1, View: v})
	if next.View() != before {
		t.Error("an already applied sequence replaced the frame")
	}
}

func TestDossierScrollStopsAtBothEnds(t *testing.T) {
	m := missioncontrol.New(loadGoldenFixture(t), 80, 5)
	m, _ = sendKey(m, "tab")
	m, _ = sendKey(m, "enter")
	top := m.View()
	second, _ := sendKey(m, "j")
	if second.View() == top {
		t.Fatal("j did not scroll the dossier")
	}
	m, _ = sendKey(m, "k")
	m, _ = sendKey(m, "j")
	if m.View() != second.View() {
		t.Error("k overscrolled above the first dossier line")
	}

	m, _ = sendKey(m, "G")
	bottom := m.View()
	up, _ := sendKey(m, "k")
	if up.View() == bottom {
		t.Fatal("k did not scroll back from the last dossier line")
	}
	m, _ = sendKey(m, "enter")
	if m.View() != bottom {
		t.Error("pressing Enter in the open dossier reset its scroll position")
	}
	m, _ = sendKey(m, "j")
	m, _ = sendKey(m, "k")
	if m.View() != up.View() {
		t.Error("j overscrolled below the last dossier line")
	}
}

func TestDecisionWithNoDistinctTitleShowsIDOnce(t *testing.T) {
	for _, title := range []*string{nil, strPtr("S-01")} {
		v := loadGoldenFixture(t)
		v.Workstreams.Value[0].Name.Value = title
		lines := strings.Split(stripANSI(missioncontrol.New(v, 80, 24).View()), "\n")
		var decision string
		for _, line := range lines {
			if strings.Contains(line, "▌ [!]") {
				decision = line
				break
			}
		}
		if strings.Count(decision, "S-01") != 1 {
			t.Errorf("decision should display its ID once: %q", decision)
		}
	}
}

func TestFocusKeepsSourcesForUnknownSelections(t *testing.T) {
	for _, section := range []string{"workstreams", "evidence", "ideas", "owner", "state"} {
		for _, long := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/long=%v", section, long), func(t *testing.T) {
				v := loadGoldenFixture(t)
				v.Decisions.Value = []panel.DecisionV1{}
				source := "src/" + section + "/" + strings.Repeat("x", 44-len(section)) + "/value"
				if long {
					source += "/detail"
				}
				var key string
				switch section {
				case "workstreams":
					v.Workstreams = panel.Sourced[[]panel.WorkstreamV1]{Source: source}
				case "evidence":
					v.Evidence = panel.Sourced[[]panel.EvidenceV1]{Source: source}
					key = "tab"
				case "ideas":
					v.Ideas = panel.Sourced[[]string]{Source: source}
					key = "G"
				case "owner":
					ws := &v.Workstreams.Value[0]
					ws.Name.Value = strPtr(strings.Repeat("long title ", 8))
					source = "src/owner/long/path/value"
					ws.OwnerRole = panel.Sourced[*string]{Source: source}
					ws.State.Value = strPtr("hecha")
				case "state":
					ws := &v.Workstreams.Value[0]
					ws.Name.Value = strPtr(strings.Repeat("long title ", 8))
					ws.OwnerRole.Value = strPtr("builder")
					source = "src/state/long/path/value"
					ws.State = panel.Sourced[*string]{Source: source}
				}
				m := missioncontrol.New(v, 80, 24)
				if key != "" {
					m, _ = sendKey(m, key)
				}
				frame := stripANSI(m.View())
				_, footer, ok := strings.Cut(frame, "FOCUS")
				focus, _, _ := strings.Cut(footer, "─")
				want := "unknown (" + source + ")"
				if !ok || !strings.Contains(strings.Join(strings.Fields(focus), " "), want) {
					t.Errorf("focus omitted full source %q:\n%s", source, frame)
				}
				first, _, _ := strings.Cut(focus, "\n")
				if !long && !strings.Contains(first, want) {
					t.Errorf("focus split a source that fits on one line:\n%s", focus)
				}
			})
		}
	}
}

func TestUnknownCollectionSourcesWrapInList(t *testing.T) {
	v := loadGoldenFixture(t)
	v.Decisions.Value = []panel.DecisionV1{}
	const source = "git worktree list --porcelain -z + .orq/slices/*.json + .orq/recibos.jsonl"
	for _, section := range []string{"workstreams", "evidence", "ideas"} {
		v.Workstreams.Source = "src/workstreams"
		v.Evidence.Source = "src/evidence"
		v.Ideas.Source = "src/ideas"
		switch section {
		case "workstreams":
			v.Workstreams = panel.Sourced[[]panel.WorkstreamV1]{Source: source}
		case "evidence":
			v.Evidence = panel.Sourced[[]panel.EvidenceV1]{Source: source}
		case "ideas":
			v.Ideas = panel.Sourced[[]string]{Source: source}
		}
		frame := stripANSI(missioncontrol.New(v, 80, 30).View())
		body, _, _ := strings.Cut(frame, "MODELS")
		if !strings.Contains(strings.Join(strings.Fields(body), " "), "unknown ("+source+")") {
			t.Errorf("%s list lost its full source:\n%s", section, frame)
		}
	}
}

func TestRefreshClampsSelectionAfterLastRowDisappears(t *testing.T) {
	v := loadGoldenFixture(t)
	v.Ideas.Value = []string{"Keep", "Remove"}
	m := missioncontrol.New(v, 80, 5)
	m, _ = sendKey(m, "G")
	if !strings.Contains(stripANSI(m.View()), "▌ [·] Remove") {
		t.Fatal("End did not select the final idea")
	}
	v.Ideas.Value = []string{"Keep"}
	next, _ := m.Update(missioncontrol.SnapshotMsg{Seq: 1, View: v})
	if !strings.Contains(stripANSI(next.View()), "▌ [·] Keep") {
		t.Errorf("refresh did not keep the remaining last row selected:\n%s", stripANSI(next.View()))
	}
}

func TestPendingFirstSnapshotIgnoresSelectionKeys(t *testing.T) {
	var m missioncontrol.Model
	m, _ = sendKey(m, "G")
	if m.Cursor() != 0 {
		t.Errorf("End selected index %d before any rows existed", m.Cursor())
	}
	m, _ = sendKey(m, "enter")
	if m.Inspecting() {
		t.Error("Enter opened a dossier before any rows existed")
	}
	v := loadGoldenFixture(t)
	next, _ := m.Update(missioncontrol.SnapshotMsg{Seq: 1, View: v})
	got := next.(missioncontrol.Model)
	if got.Cursor() != 0 || len(got.Rows()) == 0 || got.Rows()[0].Section != missioncontrol.SectionNeedsYou {
		t.Fatal("the first snapshot did not select the pending decision")
	}
}
