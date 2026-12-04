package missioncontrol_test

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"

	"orq/internal/missioncontrol"
	"orq/internal/panel"
)

func TestViewReplacesDataControls(t *testing.T) {
	const controls = "\x1b\a\x00\b\t\n\v\f\r\x1f\x7f\u0080\u0085\u009b\u009f\x9b"
	v := snapshotWithDataControls(t, controls)
	withControls := func(s string) string { return s + controls }

	const width, height = 160, 30
	checkFrame := func(t *testing.T, frame string, wants ...string) {
		t.Helper()
		checkDataFrame(t, frame, width, height)
		for _, want := range wants {
			if !strings.Contains(frame, want+"?") {
				t.Errorf("frame does not show %q with a visible replacement", want)
			}
		}
	}

	renderer := lipgloss.NewRenderer(io.Discard)
	const asciiProfile = 3
	renderer.SetColorProfile(asciiProfile)
	newModel := func(v panel.ViewV1) missioncontrol.Model {
		return missioncontrol.New(v, width, height, missioncontrol.WithRenderer(renderer))
	}
	m := newModel(v)
	t.Run("focus list", func(t *testing.T) {
		checkFrame(t, m.View(), "project", "purpose", "priority", "agent", "role", "model", "models-src",
			"slice", "action", "action-src", "title", "branch", "owner", "phase", "sha", "verdict", "artifact", "idea", "ideas-src")
	})
	for _, sheet := range []struct {
		name  string
		wants []string
	}{
		{"decision", []string{"slice", "action", "id-src", "title-src", "branch-src", "owner-src", "phase-src", "activity-src"}},
		{"workstream", []string{"activity", "/task", "task-title", "task-status"}},
		{"evidence", []string{"sha-src", "verdict-src", "artifact-src"}},
		{"idea", []string{"idea", "ideas-src"}},
	} {
		m, _ = sendKey(m, "enter")
		t.Run(sheet.name+" sheet", func(t *testing.T) { checkFrame(t, m.View(), sheet.wants...) })
		m, _ = sendKey(m, "esc")
		m, _ = sendKey(m, "j")
	}

	t.Run("refresh error", func(t *testing.T) {
		var allControls []rune
		for r := rune(0); r <= '\u009f'; r++ {
			if unicode.IsControl(r) {
				allControls = append(allControls, r)
			}
		}
		updated, _ := m.Update(missioncontrol.SnapshotMsg{Seq: 1, Err: errors.New("reason" + string(allControls))})
		checkFrame(t, updated.View(), "refresh error: reason"+strings.Repeat("?", len(allControls)-1))
	})

	t.Run("sourced states", func(t *testing.T) {
		v.Product.Name.Value = nil
		v.Product.Purpose.Value = nil
		v.Priorities = panel.Sourced[[]string]{Source: withControls("priorities-src")}
		v.Resources.RAMFreeBytes = panel.Sourced[*uint64]{Source: withControls("ram-free-src")}
		v.Resources.RAMTotalBytes = panel.Sourced[*uint64]{Source: withControls("ram-total-src")}
		v.Resources.LiveAgents = panel.Sourced[[]panel.AgentV1]{Value: []panel.AgentV1{}, Source: withControls("agents-src")}
		v.Decisions = panel.Sourced[[]panel.DecisionV1]{Source: withControls("decisions-src")}
		v.Workstreams = panel.Sourced[[]panel.WorkstreamV1]{Source: withControls("workstreams-src")}
		v.Evidence = panel.Sourced[[]panel.EvidenceV1]{Source: withControls("evidence-src")}
		v.Ideas.Value = nil
		checkFrame(t, newModel(v).View(), "project-src", "purpose-src", "priorities-src", "ram-free-src", "ram-total-src",
			"agents-src", "decisions-src", "workstreams-src", "evidence-src", "ideas-src")
	})

	t.Run("styled frame", func(t *testing.T) {
		frame := missioncontrol.New(v, width, height).View()
		plain := stripANSI(frame)
		if frame == plain {
			t.Error("styled frame has no renderer escapes")
		}
		checkFrame(t, plain)
	})
}

func snapshotWithDataControls(t *testing.T, controls string) panel.ViewV1 {
	t.Helper()
	withControls := func(s string) string { return s + controls }
	sourced := func(s string) panel.Sourced[*string] {
		return panel.Sourced[*string]{Value: strPtr(withControls(s)), Source: withControls(s + "-src")}
	}

	v := loadGoldenFixture(t)
	v.Product.Name = sourced("project")
	v.Product.Purpose = sourced("purpose")
	v.Priorities.Value = []string{withControls("priority")}
	v.Resources.LiveAgents.Value = []panel.AgentV1{{Name: panel.Sourced[string]{Value: withControls("agent")}}}
	v.Models = panel.Sourced[map[string]string]{
		Value:  map[string]string{withControls("role"): withControls("model")},
		Source: withControls("models-src"),
	}
	id := panel.Sourced[string]{Value: withControls("slice"), Source: withControls("id-src")}
	v.Decisions.Value = []panel.DecisionV1{{
		WorkstreamID: id,
		Kind:         panel.Sourced[string]{Value: withControls("action"), Source: withControls("action-src")},
	}}
	v.Workstreams.Value = []panel.WorkstreamV1{{
		ID: id, Name: sourced("title"), Branch: sourced("branch"), OwnerRole: sourced("owner"),
		State: sourced("phase"), LastActivity: sourced("activity"),
	}}
	v.Backlog.Items.Value = []panel.BacklogItemV1{{
		ID:    panel.Sourced[string]{Value: id.Value + "/" + withControls("task")},
		Title: sourced("task-title"), Status: sourced("task-status"),
	}}
	v.Evidence.Value = []panel.EvidenceV1{{SHA: sourced("sha"), Verdict: sourced("verdict"), Path: sourced("artifact")}}
	v.Ideas = panel.Sourced[[]string]{Value: []string{withControls("idea")}, Source: withControls("ideas-src")}
	return v
}

func checkDataFrame(t *testing.T, frame string, width, height int) {
	t.Helper()
	if !utf8.ValidString(frame) {
		t.Error("frame contains invalid UTF-8")
	}
	lines := strings.Split(frame, "\n")
	if len(lines) != height {
		t.Errorf("frame height = %d, want %d", len(lines), height)
	}
	for i, line := range lines {
		if at := strings.IndexFunc(line, isDataControl); at >= 0 {
			r, _ := utf8.DecodeRuneInString(line[at:])
			t.Errorf("line %d contains data control %U at byte %d", i+1, r, at)
		}
		if got := lipgloss.Width(line); got != width {
			t.Errorf("line %d width = %d, want %d", i+1, got, width)
		}
	}
}

func isDataControl(r rune) bool {
	return unicode.In(r, unicode.Cc, unicode.Cf, unicode.Zl, unicode.Zp)
}

func TestViewReplacesAllDataControls(t *testing.T) {
	// Start with format and separator runes so they remain visible even in short cells.
	var payload strings.Builder
	payload.WriteString("\u00ad\u2028\u2029")
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if isDataControl(r) {
			payload.WriteRune(r)
		}
	}
	v := snapshotWithDataControls(t, payload.String())
	v.Priorities.Source = "priorities-src" + payload.String()
	v.Resources.RAMFreeBytes = panel.Sourced[*uint64]{Source: "ram-free-src" + payload.String()}
	v.Resources.RAMTotalBytes = panel.Sourced[*uint64]{Source: "ram-total-src" + payload.String()}
	v.Resources.LiveAgents.Source = "agents-src" + payload.String()
	v.Decisions.Source = "decisions-src" + payload.String()
	v.Workstreams.Source = "workstreams-src" + payload.String()
	v.Backlog.Items.Source = "tasks-src" + payload.String()
	v.Evidence.Source = "evidence-src" + payload.String()

	const height = 30
	renderer := lipgloss.NewRenderer(io.Discard)
	const asciiProfile = 3
	renderer.SetColorProfile(asciiProfile)
	for _, width := range []int{80, 100, 19} {
		t.Run(fmt.Sprintf("width_%d", width), func(t *testing.T) {
			m := missioncontrol.New(v, width, height, missioncontrol.WithRenderer(renderer))
			for _, section := range []string{"decision", "workstream", "evidence", "idea"} {
				t.Run(section, func(t *testing.T) {
					checkDataFrame(t, m.View(), width, height)
					m, _ = sendKey(m, "enter")
					checkDataFrame(t, m.View(), width, height)
					m, _ = sendKey(m, "esc")
					m, _ = sendKey(m, "j")
				})
			}
			t.Run("unknown and empty sources", func(t *testing.T) {
				unknown := v
				unknown.Product.Name.Value = nil
				unknown.Product.Purpose.Value = nil
				unknown.Priorities.Value = nil
				unknown.Resources.LiveAgents.Value = []panel.AgentV1{}
				unknown.Decisions.Value = nil
				unknown.Workstreams.Value = nil
				unknown.Evidence.Value = []panel.EvidenceV1{}
				unknown.Models.Value = nil
				unknown.Ideas.Value = nil
				updated, _ := m.Update(missioncontrol.SnapshotMsg{Seq: 1, View: unknown})
				checkDataFrame(t, updated.View(), width, height)
			})
			t.Run("unknown tasks", func(t *testing.T) {
				unknown := v
				unknown.Backlog.Items.Value = nil
				m := missioncontrol.New(unknown, width, height, missioncontrol.WithRenderer(renderer))
				m, _ = sendKey(m, "j")
				m, _ = sendKey(m, "enter")
				checkDataFrame(t, m.View(), width, height)
			})
			t.Run("refresh error", func(t *testing.T) {
				updated, _ := m.Update(missioncontrol.SnapshotMsg{Seq: 1, Err: errors.New("reason" + payload.String())})
				checkDataFrame(t, updated.View(), width, height)
			})
		})
	}
}

func TestSnapshotSourceIsReplacedBeforeFormatting(t *testing.T) {
	const width, height = 80, 24
	v := loadGoldenFixture(t)
	v.Product.Name = panel.Sourced[*string]{Source: "\u2028\u2029"}
	check := func(t *testing.T, frame string) {
		t.Helper()
		plain := stripANSI(frame)
		checkDataFrame(t, plain, width, height)
		if !strings.Contains(plain, "unknown (??)") {
			t.Error("missing visible replacements for the unknown product's source")
		}
	}
	t.Run("initial", func(t *testing.T) {
		check(t, missioncontrol.New(v, width, height).View())
	})
	t.Run("refresh", func(t *testing.T) {
		m := missioncontrol.New(loadGoldenFixture(t), width, height)
		updated, _ := m.Update(missioncontrol.SnapshotMsg{Seq: 1, View: v})
		check(t, updated.View())
	})
}

func TestSnapshotKeepsDistinctIdentifiers(t *testing.T) {
	const firstID, secondID = "slice\u00ad", "slice\u200b"
	v := loadGoldenFixture(t)
	v.Workstreams.Value = []panel.WorkstreamV1{
		{ID: panel.Sourced[string]{Value: firstID}, Name: panel.Sourced[*string]{Value: strPtr("first stream")}},
		{ID: panel.Sourced[string]{Value: secondID}, Name: panel.Sourced[*string]{Value: strPtr("second stream")}},
	}
	v.Decisions.Value = []panel.DecisionV1{{
		WorkstreamID: panel.Sourced[string]{Value: secondID},
		Kind:         panel.Sourced[string]{Value: "approve"},
	}}
	v.Backlog.Items.Value = []panel.BacklogItemV1{
		{ID: panel.Sourced[string]{Value: firstID + "/first-task"}},
		{ID: panel.Sourced[string]{Value: secondID + "/second-task"}},
	}
	v.Models.Value = map[string]string{"role\u00ad": "alpha", "role\u200b": "beta"}
	m := missioncontrol.New(v, 100, 30)
	if frame := stripANSI(m.View()); !strings.Contains(frame, "role?:alpha · role?:beta") {
		t.Error("focus list should show both roles")
	}
	m, _ = sendKey(m, "enter")
	if frame := stripANSI(m.View()); !strings.Contains(frame, "second stream") || strings.Contains(frame, "first stream") {
		t.Error("decision sheet should show the second workstream")
	}
	m, _ = sendKey(m, "esc")
	m, _ = sendKey(m, "j")
	m, _ = sendKey(m, "enter")
	if frame := stripANSI(m.View()); !strings.Contains(frame, "slice?/first-task") || strings.Contains(frame, "second-task") {
		t.Error("first workstream sheet should show only its own task")
	}
	if v.Workstreams.Value[0].ID.Value != firstID || v.Backlog.Items.Value[0].ID.Value != firstID+"/first-task" {
		t.Error("constructing a model changed the caller's snapshot")
	}
}

func TestSnapshotRefreshKeepsEvidenceWithSharedSHAPrefix(t *testing.T) {
	v := loadGoldenFixture(t)
	v.Evidence.Value = []panel.EvidenceV1{
		{SHA: panel.Sourced[*string]{Value: strPtr("123456789abc1")}, Path: panel.Sourced[*string]{Value: strPtr("first.txt")}},
		{SHA: panel.Sourced[*string]{Value: strPtr("123456789abc2")}, Path: panel.Sourced[*string]{Value: strPtr("second.txt")}},
	}
	m := missioncontrol.New(v, 100, 30)
	m, _ = sendKey(m, "tab")
	m, _ = sendKey(m, "tab")

	checkSelectedEvidence := func(t *testing.T, m missioncontrol.Model) {
		t.Helper()
		sheet, _ := sendKey(m, "enter")
		if frame := stripANSI(sheet.View()); !strings.Contains(frame, "first.txt") || strings.Contains(frame, "second.txt") {
			t.Error("selected evidence should be first.txt")
		}
	}
	checkSelectedEvidence(t, m)

	v.Evidence.Value[0], v.Evidence.Value[1] = v.Evidence.Value[1], v.Evidence.Value[0]
	updated, _ := m.Update(missioncontrol.SnapshotMsg{Seq: 1, View: v})
	checkSelectedEvidence(t, updated.(missioncontrol.Model))
}
