package missioncontrol_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"orq/internal/missioncontrol"
	"orq/internal/panel"
)

var ansiRegexp = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)

func stripANSI(s string) string {
	return ansiRegexp.ReplaceAllString(s, "")
}

func loadGoldenFixture(t *testing.T) panel.ViewV1 {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "panel", "testdata", "view-model.v1.golden.json"))
	if err != nil {
		t.Fatalf("read golden fixture: %v", err)
	}
	var v panel.ViewV1
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("unmarshal golden fixture: %v", err)
	}
	return v
}

func strPtr(s string) *string { return &s }

func sendKey(m missioncontrol.Model, k string) (missioncontrol.Model, tea.Cmd) {
	var msg tea.KeyMsg
	switch k {
	case "enter":
		msg = tea.KeyMsg{Type: tea.KeyEnter}
	case "esc":
		msg = tea.KeyMsg{Type: tea.KeyEsc}
	case "tab":
		msg = tea.KeyMsg{Type: tea.KeyTab}
	case "shift+tab":
		msg = tea.KeyMsg{Type: tea.KeyShiftTab}
	default:
		msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
	}
	next, cmd := m.Update(msg)
	return next.(missioncontrol.Model), cmd
}

func TestGoldenView100x30(t *testing.T) {
	fixture := loadGoldenFixture(t)
	m := missioncontrol.New(fixture, 100, 30)
	got := stripANSI(m.View())

	wantRaw, err := os.ReadFile(filepath.Join("testdata", "view-100x30.golden"))
	if err != nil {
		t.Fatalf("read golden 100x30: %v", err)
	}
	want := string(wantRaw)

	lines := strings.Split(got, "\n")
	if len(lines) != 30 {
		t.Fatalf("100x30 line count = %d, want 30\ngot:\n%s", len(lines), got)
	}
	for i, line := range lines {
		if w := lipgloss.Width(line); w != 100 {
			t.Errorf("line %d visual width = %d, want 100: %q", i+1, w, line)
		}
	}
	if got != want {
		t.Fatalf("100x30 stripped view mismatch:\ngot:\n%s\n\nwant:\n%s", got, want)
	}
}

func TestGoldenView80x24(t *testing.T) {
	fixture := loadGoldenFixture(t)
	m := missioncontrol.New(fixture, 80, 24)
	got := stripANSI(m.View())

	wantRaw, err := os.ReadFile(filepath.Join("testdata", "view-80x24.golden"))
	if err != nil {
		t.Fatalf("read golden 80x24: %v", err)
	}
	want := string(wantRaw)

	lines := strings.Split(got, "\n")
	if len(lines) != 24 {
		t.Fatalf("80x24 line count = %d, want 24\ngot:\n%s", len(lines), got)
	}
	for i, line := range lines {
		if w := lipgloss.Width(line); w != 80 {
			t.Errorf("line %d visual width = %d, want 80: %q", i+1, w, line)
		}
	}
	if got != want {
		t.Fatalf("80x24 stripped view mismatch:\ngot:\n%s\n\nwant:\n%s", got, want)
	}
}

func TestNullFieldsRenderUnknownWithSource(t *testing.T) {
	v := panel.ViewV1{
		SchemaVersion: 1,
		Product: panel.ProductV1{
			Name:    panel.Sourced[*string]{Value: nil, Source: ".orq/PROYECTO.md#title"},
			Purpose: panel.Sourced[*string]{Value: nil, Source: ".orq/PROYECTO.md#purpose"},
		},
		Priorities: panel.Sourced[[]string]{Value: nil, Source: "src/priorities"},
		Backlog: panel.BacklogV1{
			Items: panel.Sourced[[]panel.BacklogItemV1]{Value: nil, Source: "src/backlog"},
		},
		Workstreams: panel.Sourced[[]panel.WorkstreamV1]{
			Value: []panel.WorkstreamV1{
				{
					ID:           panel.Sourced[string]{Value: "S-09", Source: ".orq/slices/09.json"},
					Name:         panel.Sourced[*string]{Value: nil, Source: "src/ws-name"},
					Branch:       panel.Sourced[*string]{Value: nil, Source: "src/ws-branch"},
					OwnerRole:    panel.Sourced[*string]{Value: nil, Source: "src/ws-owner"},
					State:        panel.Sourced[*string]{Value: nil, Source: "src/ws-state"},
					LastActivity: panel.Sourced[*string]{Value: nil, Source: "src/ws-activity"},
				},
			},
			Source: "src/workstreams",
		},
		Decisions: panel.Sourced[[]panel.DecisionV1]{Value: nil, Source: "src/decisions"},
		Evidence: panel.Sourced[[]panel.EvidenceV1]{
			Value: []panel.EvidenceV1{
				{
					SHA:     panel.Sourced[*string]{Value: nil, Source: "src/ev-sha"},
					Verdict: panel.Sourced[*string]{Value: nil, Source: "src/ev-verdict"},
					Path:    panel.Sourced[*string]{Value: nil, Source: "src/ev-path"},
				},
			},
			Source: "src/evidence",
		},
		Resources: panel.ResourcesV1{
			RAMFreeBytes:  panel.Sourced[*uint64]{Value: nil, Source: "src/ram-free"},
			RAMTotalBytes: panel.Sourced[*uint64]{Value: nil, Source: "src/ram-total"},
			LiveAgents:    panel.Sourced[[]panel.AgentV1]{Value: nil, Source: "src/agents"},
		},
		Models: panel.Sourced[map[string]string]{Value: nil, Source: "src/models"},
		Ideas:  panel.Sourced[[]string]{Value: nil, Source: "src/ideas"},
	}

	m := missioncontrol.New(v, 100, 30)
	plain := stripANSI(m.View())

	for _, want := range []string{
		"unknown (.orq/PROYECTO.md#title)",
		"unknown (src/priorities)",
		"unknown (src/ram-free)",
		"unknown (src/decisions)",
		"unknown (src/ws-owner)",
		"[?] unknown (src/ws-state)",
		"unknown (src/ev-sha)",
		"unknown (src/ev-path)",
		"[?] unknown (src/ev-verdict)",
		"unknown (src/models)",
		"[?] unknown (src/ideas)",
	} {
		if !strings.Contains(plain, want) {
			t.Errorf("expected null field rendering %q in view, got:\n%s", want, plain)
		}
	}
}

func TestDecisionsFirstCursor(t *testing.T) {
	fixture := loadGoldenFixture(t)
	fixture.Decisions.Value = []panel.DecisionV1{
		{
			WorkstreamID: panel.Sourced[string]{Value: "S-01", Source: ".orq/slices/01.json"},
			Kind:         panel.Sourced[string]{Value: "acceptOrReject", Source: ".orq/slices/01.json#fase"},
		},
		{
			WorkstreamID: panel.Sourced[string]{Value: "S-02", Source: ".orq/slices/02.json"},
			Kind:         panel.Sourced[string]{Value: "approveCard", Source: ".orq/slices/02.json#tarjeta"},
		},
	}

	m := missioncontrol.New(fixture, 100, 30)
	rows := m.Rows()
	if len(rows) == 0 {
		t.Fatal("expected selectable rows, got none")
	}
	if m.Cursor() != 0 {
		t.Fatalf("cursor = %d, want 0 (first decision)", m.Cursor())
	}
	if rows[0].Section != missioncontrol.SectionNeedsYou || rows[0].ID != "S-01" || rows[0].Prefix != missioncontrol.PrefixDecide {
		t.Fatalf("first row = %+v, want SectionNeedsYou S-01 with [!] prefix", rows[0])
	}

	// Without pending decisions, cursor starts on the first workstream.
	fixture.Decisions.Value = []panel.DecisionV1{}
	mNoDec := missioncontrol.New(fixture, 100, 30)
	rowsNoDec := mNoDec.Rows()
	if len(rowsNoDec) == 0 {
		t.Fatal("expected selectable rows when decisions are empty")
	}
	if rowsNoDec[mNoDec.Cursor()].Section != missioncontrol.SectionWorkstreams {
		t.Fatalf("without decisions, cursor started on section %v, want SectionWorkstreams", rowsNoDec[mNoDec.Cursor()].Section)
	}
}

func TestCrimsonColourRuleViaStyleFunction(t *testing.T) {
	cases := []struct {
		prefix      string
		wantCrimson bool
	}{
		{missioncontrol.PrefixDecide, true},
		{missioncontrol.PrefixFail, true},
		{missioncontrol.PrefixPass, false},
		{missioncontrol.PrefixActive, false},
		{missioncontrol.PrefixUnknown, false},
	}

	for _, tc := range cases {
		for _, selected := range []bool{false, true} {
			rs := missioncontrol.RowStyle(tc.prefix, selected)
			gotCrimson := missioncontrol.IsCrimsonColor(rs.GetForeground())
			if gotCrimson != tc.wantCrimson {
				t.Errorf("RowStyle(%q, selected=%v) crimson=%v, want %v (fg=%#v)", tc.prefix, selected, gotCrimson, tc.wantCrimson, rs.GetForeground())
			}
			if tc.wantCrimson && !rs.GetBold() {
				t.Errorf("RowStyle(%q, selected=%v) expected Bold=true", tc.prefix, selected)
			}
		}

		cs := missioncontrol.CursorStyle(tc.prefix)
		if got := missioncontrol.IsCrimsonColor(cs.GetForeground()); got != tc.wantCrimson {
			t.Errorf("CursorStyle(%q) crimson=%v, want %v", tc.prefix, got, tc.wantCrimson)
		}
	}

	// Non-row chrome styles never use crimson.
	for name, c := range map[string]lipgloss.TerminalColor{
		"masthead":      missioncontrol.MastheadStyle().GetForeground(),
		"divider":       missioncontrol.DividerStyle().GetForeground(),
		"header-normal": missioncontrol.SectionHeaderStyle(false).GetForeground(),
		"header-urgent": missioncontrol.SectionHeaderStyle(true).GetForeground(),
		"footer-label":  missioncontrol.FooterLabelStyle().GetForeground(),
		"keybar":        missioncontrol.KeyBarStyle().GetForeground(),
	} {
		if missioncontrol.IsCrimsonColor(c) {
			t.Errorf("chrome style %s unexpectedly uses crimson", name)
		}
	}

	// Verify across a populated model with all row kinds that StyleForRow applies crimson iff [!] or [✗].
	fixture := loadGoldenFixture(t)
	fixture.Workstreams.Value = append(fixture.Workstreams.Value,
		panel.WorkstreamV1{
			ID:        panel.Sourced[string]{Value: "S-03", Source: ".orq/slices/03.json"},
			Name:      panel.Sourced[*string]{Value: strPtr("Broken gate"), Source: ".orq/slices/03.json#titulo"},
			Branch:    panel.Sourced[*string]{Value: strPtr("feat/broken"), Source: ".orq/slices/03.json#rama"},
			OwnerRole: panel.Sourced[*string]{Value: strPtr("worker"), Source: ".orq/slices/03.json#equipo"},
			State:     panel.Sourced[*string]{Value: strPtr("BLOQUEADO"), Source: ".orq/slices/03.json#fase"},
		},
		panel.WorkstreamV1{
			ID:        panel.Sourced[string]{Value: "S-04", Source: ".orq/slices/04.json"},
			Name:      panel.Sourced[*string]{Value: strPtr("Active build"), Source: ".orq/slices/04.json#titulo"},
			Branch:    panel.Sourced[*string]{Value: strPtr("feat/active"), Source: ".orq/slices/04.json#rama"},
			OwnerRole: panel.Sourced[*string]{Value: strPtr("worker"), Source: ".orq/slices/04.json#equipo"},
			State:     panel.Sourced[*string]{Value: strPtr("IMPLEMENTANDO"), Source: ".orq/slices/04.json#fase"},
		},
	)
	fixture.Evidence.Value = append(fixture.Evidence.Value, panel.EvidenceV1{
		SHA:     panel.Sourced[*string]{Value: strPtr("deadbeef12345678"), Source: ".orq/recibos.jsonl#[].head"},
		Verdict: panel.Sourced[*string]{Value: strPtr("fallo"), Source: ".orq/recibos.jsonl#[].resultado"},
		Path:    panel.Sourced[*string]{Value: strPtr(".orq/salidas/fail.txt"), Source: ".orq/recibos.jsonl#[].artefacto"},
	})

	m := missioncontrol.New(fixture, 100, 30)
	if len(m.Rows()) < 5 {
		t.Fatalf("expected at least 5 rows in model, got %d", len(m.Rows()))
	}
	sawCrimson, sawNonCrimson := false, false
	for i, r := range m.Rows() {
		st := m.StyleForRow(i)
		want := r.Prefix == missioncontrol.PrefixDecide || r.Prefix == missioncontrol.PrefixFail
		got := missioncontrol.IsCrimsonColor(st.GetForeground())
		if got != want {
			t.Errorf("row %d (%+v): crimson=%v, want %v", i, r, got, want)
		}
		if got {
			sawCrimson = true
		} else {
			sawNonCrimson = true
		}
	}
	if !sawCrimson || !sawNonCrimson {
		t.Fatalf("expected both crimson and non-crimson rows, got crimson=%v nonCrimson=%v", sawCrimson, sawNonCrimson)
	}
}

func TestNavigationAndWorkstreamTCADDDrillDown(t *testing.T) {
	fixture := loadGoldenFixture(t)
	m := missioncontrol.New(fixture, 100, 30)

	// Move down with j, up with k, bottom with G, top with g.
	m, _ = sendKey(m, "j")
	if m.Cursor() != 1 {
		t.Fatalf("after j: cursor = %d, want 1", m.Cursor())
	}
	m, _ = sendKey(m, "G")
	if m.Cursor() != len(m.Rows())-1 {
		t.Fatalf("after G: cursor = %d, want %d", m.Cursor(), len(m.Rows())-1)
	}
	m, _ = sendKey(m, "g")
	if m.Cursor() != 0 {
		t.Fatalf("after g: cursor = %d, want 0", m.Cursor())
	}

	// Tab cycles sections: NEEDS YOU -> WORKSTREAMS -> VERIFICATION EVIDENCE -> IDEA INBOX -> NEEDS YOU.
	wantSections := []missioncontrol.Section{
		missioncontrol.SectionWorkstreams,
		missioncontrol.SectionEvidence,
		missioncontrol.SectionIdeas,
		missioncontrol.SectionNeedsYou,
	}
	for _, ws := range wantSections {
		m, _ = sendKey(m, "tab")
		gotSec := m.Rows()[m.Cursor()].Section
		if gotSec != ws {
			t.Fatalf("after Tab: section = %v, want %v", gotSec, ws)
		}
	}

	// Tab onto WORKSTREAMS and press Enter to open the drill-down sheet with compact T·C·A·D·D strip.
	m, _ = sendKey(m, "tab")
	m, _ = sendKey(m, "enter")
	if !m.Inspecting() {
		t.Fatal("expected Enter on workstream to open drill-down sheet")
	}
	sheet := stripANSI(m.View())
	for _, token := range []string{"T·C·A·D·D", "T·Translate", "C·Context", "A·Analyze", "D·Develop", "D·Doc&Demo"} {
		if !strings.Contains(sheet, token) {
			t.Errorf("workstream drill-down missing %q:\n%s", token, sheet)
		}
	}

	// Also verify 80-column drill-down stays within 80 cells wide.
	m80 := missioncontrol.New(fixture, 80, 24)
	m80, _ = sendKey(m80, "tab")
	m80, _ = sendKey(m80, "enter")
	for i, line := range strings.Split(stripANSI(m80.View()), "\n") {
		if w := lipgloss.Width(line); w != 80 {
			t.Errorf("80x24 drill-down line %d width = %d, want 80: %q", i+1, w, line)
		}
	}

	// Esc closes the drill-down sheet.
	m, _ = sendKey(m, "esc")
	if m.Inspecting() {
		t.Fatal("expected Esc to close drill-down sheet")
	}

	// r requests refresh; q quits.
	_, cmd := sendKey(m, "r")
	if cmd == nil {
		t.Fatal("expected r to return refresh command")
	}
	if _, ok := cmd().(missioncontrol.RefreshRequestedMsg); !ok {
		t.Fatalf("expected RefreshRequestedMsg from r command, got %T", cmd())
	}

	_, qcmd := sendKey(m, "q")
	if qcmd == nil {
		t.Fatal("expected q to return quit command")
	}
	if _, ok := qcmd().(tea.QuitMsg); !ok {
		t.Fatalf("expected tea.QuitMsg from q command, got %T", qcmd())
	}
}
