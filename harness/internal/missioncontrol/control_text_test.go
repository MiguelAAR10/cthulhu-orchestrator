package missioncontrol_test

import (
	"errors"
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

	const width, height = 160, 30
	checkFrame := func(t *testing.T, frame string, wants ...string) {
		t.Helper()
		if !utf8.ValidString(frame) {
			t.Error("frame contains invalid UTF-8")
		}
		if i := strings.IndexFunc(frame, func(r rune) bool { return r != '\n' && unicode.IsControl(r) }); i >= 0 {
			r, _ := utf8.DecodeRuneInString(frame[i:])
			t.Errorf("frame contains data control %U at byte %d", r, i)
		}
		lines := strings.Split(frame, "\n")
		if len(lines) != height {
			t.Errorf("frame height = %d, want %d", len(lines), height)
		}
		for i, line := range lines {
			if got := lipgloss.Width(line); got != width {
				t.Errorf("line %d width = %d, want %d", i+1, got, width)
			}
		}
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
