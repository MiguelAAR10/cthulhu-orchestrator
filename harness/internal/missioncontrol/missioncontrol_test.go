package missioncontrol_test

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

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

	for _, dims := range [][2]int{{100, 30}, {80, 24}, {80, 18}} {
		m := missioncontrol.New(v, dims[0], dims[1])
		plain := stripANSI(m.View())

		wants := []string{
			"unknown (.orq/PROYECTO.md#title)",
			"unknown (src/ram-free)",
			"unknown (src/ram-total)",
			"unknown (src/agents)",
			"unknown (src/decisions)",
			"unknown (src/ws-name)",
			"unknown (src/ws-branch)",
			"unknown (src/ws-owner)",
			"[?] unknown (src/ws-state)",
			"unknown (src/ev-sha)",
			"unknown (src/ev-path)",
			"[?] unknown (src/ev-verdict)",
			"unknown (src/models)",
		}
		if dims[1] >= 24 {
			wants = append(wants,
				"unknown (.orq/PROYECTO.md#purpose)",
				"unknown (src/priorities)",
				"[?] unknown (src/ideas)",
			)
		}
		var missing []string
		for _, want := range wants {
			if !strings.Contains(plain, want) {
				missing = append(missing, want)
			}
		}
		if len(missing) > 0 {
			t.Errorf("%dx%d: missing null field renderings %v", dims[0], dims[1], missing)
		}
		for _, line := range strings.Split(plain, "\n") {
			idx := strings.Index(line, "unknown (")
			for idx >= 0 {
				rest := line[idx:]
				closeIdx := strings.IndexByte(rest, ')')
				ellipsisIdx := strings.IndexRune(rest, '…')
				if closeIdx < 0 || (ellipsisIdx >= 0 && ellipsisIdx < closeIdx) {
					t.Errorf("%dx%d: truncated null source in line %q", dims[0], dims[1], line)
					break
				}
				next := strings.Index(rest[len("unknown ("):], "unknown (")
				if next < 0 {
					break
				}
				idx += len("unknown (") + next
			}
		}
	}

	// Golden fixture at 80x24 must also preserve S-01's null owner source without truncation.
	golden80 := stripANSI(missioncontrol.New(loadGoldenFixture(t), 80, 24).View())
	if strings.Contains(golden80, "unknown (unr…") {
		t.Errorf("80x24 golden fixture truncated null owner source")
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
	styles := missioncontrol.NewStyles(nil)
	cases := []struct {
		prefix      string
		wantCrimson bool
	}{
		{missioncontrol.PrefixDecide, true},
		{missioncontrol.PrefixFail, true},
		{missioncontrol.PrefixPass, false},
		{missioncontrol.PrefixActive, false},
		{missioncontrol.PrefixUnknown, false},
		{"", false},
	}

	for _, tc := range cases {
		for _, surface := range []bool{false, true} {
			rs := styles.RowStyle(tc.prefix, surface)
			gotCrimson := missioncontrol.IsCrimsonColor(rs.GetForeground())
			if gotCrimson != tc.wantCrimson {
				t.Errorf("RowStyle(%q, surface=%v) crimson=%v, want %v (fg=%#v)", tc.prefix, surface, gotCrimson, tc.wantCrimson, rs.GetForeground())
			}
			if tc.wantCrimson && !rs.GetBold() {
				t.Errorf("RowStyle(%q, surface=%v) expected Bold=true", tc.prefix, surface)
			}
		}

		cs := styles.CursorStyle(tc.prefix)
		if got := missioncontrol.IsCrimsonColor(cs.GetForeground()); got != tc.wantCrimson {
			t.Errorf("CursorStyle(%q) crimson=%v, want %v", tc.prefix, got, tc.wantCrimson)
		}
	}

	// Non-row chrome styles never use crimson.
	for name, c := range map[string]lipgloss.TerminalColor{
		"masthead":      styles.MastheadStyle().GetForeground(),
		"masthead-meta": styles.MastheadMetaStyle().GetForeground(),
		"divider":       styles.DividerStyle().GetForeground(),
		"header-normal": styles.SectionHeaderStyle(false).GetForeground(),
		"header-urgent": styles.SectionHeaderStyle(true).GetForeground(),
		"footer-value":  styles.FooterValueStyle().GetForeground(),
		"keybar":        styles.KeyBarStyle().GetForeground(),
		"blank":         styles.BlankLineStyle().GetForeground(),
	} {
		if missioncontrol.IsCrimsonColor(c) {
			t.Errorf("chrome style %s unexpectedly uses crimson", name)
		}
	}

	// Verify production StyledLines() across Focus List AND every Dossier sheet:
	// crimson foreground appears iff the rendered line carries [!] or [✗].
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

	assertFrameCrimsonRule := func(label string, lines []missioncontrol.StyledLine) (bool, bool) {
		sawCrim, sawNonCrim := false, false
		for li, l := range lines {
			plain := l.PlainText()
			hasUrgentBadge := strings.Contains(plain, missioncontrol.PrefixDecide) || strings.Contains(plain, missioncontrol.PrefixFail)
			lineHasCrimson := false
			for _, sp := range l.Spans {
				if missioncontrol.IsCrimsonColor(sp.Style.GetBackground()) {
					t.Errorf("%s line %d has crimson background: %q", label, li+1, plain)
				}
				if missioncontrol.IsCrimsonColor(sp.Style.GetForeground()) {
					lineHasCrimson = true
					if !hasUrgentBadge {
						t.Errorf("%s line %d uses crimson without [!]/[✗]: %q", label, li+1, plain)
					}
				}
			}
			if hasUrgentBadge && !lineHasCrimson {
				t.Errorf("%s line %d carries [!]/[✗] without crimson foreground: %q", label, li+1, plain)
			}
			if lineHasCrimson {
				sawCrim = true
			} else {
				sawNonCrim = true
			}
		}
		return sawCrim, sawNonCrim
	}

	m := missioncontrol.New(fixture, 100, 30)
	if len(m.Rows()) < 5 {
		t.Fatalf("expected at least 5 rows in model, got %d", len(m.Rows()))
	}
	sawCrimson, sawNonCrimson := assertFrameCrimsonRule("focus-list", m.StyledLines())

	for i := 0; i < len(m.Rows()); i++ {
		mSheet, _ := sendKey(m, "enter")
		c, nc := assertFrameCrimsonRule(fmt.Sprintf("dossier-row-%d", i), mSheet.StyledLines())
		sawCrimson = sawCrimson || c
		sawNonCrimson = sawNonCrimson || nc
		m, _ = sendKey(m, "j")
	}
	if !sawCrimson || !sawNonCrimson {
		t.Fatalf("expected both crimson and non-crimson lines, got crimson=%v nonCrimson=%v", sawCrimson, sawNonCrimson)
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

type envProbeSpy struct {
	calls int
}

func (s *envProbeSpy) Environ() []string {
	s.calls++
	return nil
}

func (s *envProbeSpy) Getenv(string) string {
	s.calls++
	return ""
}

func TestViewPurityNeverProbesDefaultRendererOrEnv(t *testing.T) {
	orig := lipgloss.DefaultRenderer()
	t.Cleanup(func() { lipgloss.SetDefaultRenderer(orig) })

	spy := &envProbeSpy{}
	trap := lipgloss.NewRenderer(io.Discard, termenv.WithEnvironment(spy), termenv.WithProfile(termenv.TrueColor))
	lipgloss.SetDefaultRenderer(trap)

	fixture := loadGoldenFixture(t)
	m := missioncontrol.New(fixture, 100, 30)
	_ = m.View()

	if spy.calls != 0 {
		t.Fatalf("View() probed DefaultRenderer environment %d times, want 0", spy.calls)
	}
}

func TestAERTokensPalette(t *testing.T) {
	if missioncontrol.ColorBG.TrueColor != "#0a0a09" {
		t.Errorf("ColorBG.TrueColor = %q, want #0a0a09", missioncontrol.ColorBG.TrueColor)
	}
	if missioncontrol.ColorText.TrueColor != "#e9e7e1" {
		t.Errorf("ColorText.TrueColor = %q, want #e9e7e1", missioncontrol.ColorText.TrueColor)
	}
	if missioncontrol.ColorMuted.TrueColor != "#8b887f" {
		t.Errorf("ColorMuted.TrueColor = %q, want #8b887f", missioncontrol.ColorMuted.TrueColor)
	}
	if missioncontrol.ColorAccent.TrueColor != "#c1121f" {
		t.Errorf("ColorAccent.TrueColor = %q, want #c1121f", missioncontrol.ColorAccent.TrueColor)
	}
}

func TestKnownEmptyCollectionsRenderEmptyNotUnknown(t *testing.T) {
	name := "Cthulhu"
	purpose := "Coordinate software delivery."
	ram := uint64(1048576)
	v := panel.ViewV1{
		SchemaVersion: 1,
		Product: panel.ProductV1{
			Name:    panel.Sourced[*string]{Value: &name, Source: ".orq/PROYECTO.md#title"},
			Purpose: panel.Sourced[*string]{Value: &purpose, Source: ".orq/PROYECTO.md#purpose"},
		},
		Priorities: panel.Sourced[[]string]{Value: []string{}, Source: "src/priorities"},
		Backlog: panel.BacklogV1{
			Items: panel.Sourced[[]panel.BacklogItemV1]{Value: []panel.BacklogItemV1{}, Source: "src/backlog"},
		},
		Workstreams: panel.Sourced[[]panel.WorkstreamV1]{Value: []panel.WorkstreamV1{}, Source: "src/workstreams"},
		Decisions:   panel.Sourced[[]panel.DecisionV1]{Value: []panel.DecisionV1{}, Source: "src/decisions"},
		Evidence:    panel.Sourced[[]panel.EvidenceV1]{Value: []panel.EvidenceV1{}, Source: "src/evidence"},
		Resources: panel.ResourcesV1{
			RAMFreeBytes:  panel.Sourced[*uint64]{Value: &ram, Source: "src/ram-free"},
			RAMTotalBytes: panel.Sourced[*uint64]{Value: &ram, Source: "src/ram-total"},
			LiveAgents:    panel.Sourced[[]panel.AgentV1]{Value: []panel.AgentV1{}, Source: "src/agents"},
		},
		Models: panel.Sourced[map[string]string]{Value: map[string]string{}, Source: "src/models"},
		Ideas:  panel.Sourced[[]string]{Value: []string{}, Source: "src/ideas"},
	}

	m := missioncontrol.New(v, 100, 30)
	listPlain := stripANSI(m.View())
	if strings.Contains(listPlain, "unknown") {
		t.Errorf("known-empty Focus List rendered 'unknown':\n%s", listPlain)
	}

	// Open Enter drill-down on Workstreams, Evidence, and Ideas: none may turn into unknown.
	for i := 0; i < len(m.Rows()); i++ {
		sec := m.Rows()[m.Cursor()].Section
		m, _ = sendKey(m, "enter")
		sheetPlain := stripANSI(m.View())
		if strings.Contains(sheetPlain, "unknown") {
			t.Errorf("known-empty drill-down for section %v rendered 'unknown':\n%s", sec, sheetPlain)
		}
		if !strings.Contains(sheetPlain, "none") {
			t.Errorf("known-empty drill-down for section %v missing 'none':\n%s", sec, sheetPlain)
		}
		m, _ = sendKey(m, "esc")
		m, _ = sendKey(m, "j")
	}
}

func TestTCADDStageStripShowsOnlyRecordedPhase(t *testing.T) {
	fixture := loadGoldenFixture(t)
	fixture.Decisions.Value = []panel.DecisionV1{} // cursor starts on S-01 (State = VERIFICADO)
	m := missioncontrol.New(fixture, 100, 30)
	m, _ = sendKey(m, "enter")
	sheet := stripANSI(m.View())

	if !strings.Contains(sheet, "VERIFICADO") {
		t.Fatalf("expected recorded phase VERIFICADO in sheet:\n%s", sheet)
	}
	for _, derived := range []string{
		"[✓] D·Doc&Demo",
		"[✓] T·Translate",
		"[✓] C·Context",
		"[✓] A·Analyze",
		"[✓] D·Develop",
	} {
		if strings.Contains(sheet, derived) {
			t.Errorf("stage strip derived unrecorded stage outcome %q:\n%s", derived, sheet)
		}
	}
}

func TestDossierCrimsonRuleAndBacklogStatusPrefixes(t *testing.T) {
	tcRenderer := missioncontrol.NewPureRenderer(termenv.TrueColor)

	fixture := loadGoldenFixture(t)
	fixture.Evidence.Value = append(fixture.Evidence.Value, panel.EvidenceV1{
		SHA:     panel.Sourced[*string]{Value: strPtr("deadbeef12345678"), Source: ".orq/recibos.jsonl#[].head"},
		Verdict: panel.Sourced[*string]{Value: strPtr("fallo"), Source: ".orq/recibos.jsonl#[].resultado"},
		Path:    panel.Sourced[*string]{Value: strPtr(".orq/salidas/fail.txt"), Source: ".orq/recibos.jsonl#[].artefacto"},
	})

	const crimsonSGR = "38;2;193;18;31"

	// 1. Decision dossier heading must not render crimson without [!] or [✗].
	m := missioncontrol.New(fixture, 100, 30, missioncontrol.WithRenderer(tcRenderer))
	m, _ = sendKey(m, "enter")
	for _, line := range strings.Split(m.View(), "\n") {
		plain := stripANSI(line)
		if strings.Contains(line, crimsonSGR) && !strings.Contains(plain, "[!]") && !strings.Contains(plain, "[✗]") && !strings.Contains(plain, "▌") {
			t.Errorf("crimson applied to decision dossier line without [!]/[✗]: %q", plain)
		}
	}

	// 2. Workstream dossier heading must not render crimson, and backlog tasks must carry bracketed prefixes.
	m, _ = sendKey(m, "esc")
	m, _ = sendKey(m, "tab") // S-01 workstream
	m, _ = sendKey(m, "enter")
	wsRaw := m.View()
	wsPlain := stripANSI(wsRaw)
	for _, line := range strings.Split(wsRaw, "\n") {
		plain := stripANSI(line)
		if strings.Contains(line, crimsonSGR) && !strings.Contains(plain, "[!]") && !strings.Contains(plain, "[✗]") && !strings.Contains(plain, "▌") {
			t.Errorf("crimson applied to workstream dossier line without [!]/[✗]: %q", plain)
		}
	}
	for _, wantTaskStatus := range []string{
		"[✓] VERIFICADO",
		"[✓] hecha",
		"[?] unknown (.orq/planes/01.json)",
	} {
		if !strings.Contains(wsPlain, wantTaskStatus) {
			t.Errorf("expected prefixed backlog task status %q in workstream dossier:\n%s", wantTaskStatus, wsPlain)
		}
	}

	// 3. Failing evidence dossier heading must not render crimson.
	m, _ = sendKey(m, "esc")
	m, _ = sendKey(m, "tab") // Evidence[0]
	m, _ = sendKey(m, "j")   // Evidence[1] (fallo)
	m, _ = sendKey(m, "enter")
	for _, line := range strings.Split(m.View(), "\n") {
		plain := stripANSI(line)
		if strings.Contains(line, crimsonSGR) && !strings.Contains(plain, "[!]") && !strings.Contains(plain, "[✗]") && !strings.Contains(plain, "▌") {
			t.Errorf("crimson applied to evidence dossier line without [!]/[✗]: %q", plain)
		}
	}
}

func TestDrillDownSheetScrollsWithJKAt80x24(t *testing.T) {
	fixture := loadGoldenFixture(t)
	for i := 1; i <= 8; i++ {
		fixture.Backlog.Items.Value = append(fixture.Backlog.Items.Value, panel.BacklogItemV1{
			ID:     panel.Sourced[string]{Value: fmt.Sprintf("S-01/task-%02d", i), Source: ".orq/planes/01.json"},
			Title:  panel.Sourced[*string]{Value: strPtr(fmt.Sprintf("Step %02d", i)), Source: ".orq/planes/01.json"},
			Status: panel.Sourced[*string]{Value: strPtr("hecha"), Source: ".orq/planes/01.json"},
		})
	}

	m := missioncontrol.New(fixture, 80, 24)
	m, _ = sendKey(m, "tab") // move to S-01 workstream
	wantCursor := m.Cursor()
	m, _ = sendKey(m, "enter")

	for i := 0; i < 10; i++ {
		m, _ = sendKey(m, "j")
	}
	if m.Cursor() != wantCursor {
		t.Errorf("j inside open sheet moved list cursor from %d to %d", wantCursor, m.Cursor())
	}
	afterDown := stripANSI(m.View())
	if !strings.Contains(afterDown, "S-01/task-08") {
		t.Errorf("expected scrolling sheet at 80x24 to reach S-01/task-08, got:\n%s", afterDown)
	}
}

func TestOneLineViewportAndNarrowTerminalWidths(t *testing.T) {
	fixture := loadGoldenFixture(t)

	// Height 5 => 2-line compact masthead + 1-line body viewport + 2-line compact footer.
	m := missioncontrol.New(fixture, 80, 5)
	plain := stripANSI(m.View())
	if !strings.Contains(plain, "▌ [!] S-01") {
		t.Errorf("1-line viewport failed to display selected decision row:\n%s", plain)
	}
	m, _ = sendKey(m, "j")
	plainAfterJ := stripANSI(m.View())
	if !strings.Contains(plainAfterJ, "▌") || !strings.Contains(plainAfterJ, "S-01") {
		t.Errorf("1-line viewport after j failed to display selected workstream row:\n%s", plainAfterJ)
	}

	// Narrow widths (< 5 columns) must never emit >= 5 cells per line.
	for _, w := range []int{1, 2, 3, 4} {
		mn := missioncontrol.New(fixture, w, 6)
		lines := strings.Split(stripANSI(mn.View()), "\n")
		if len(lines) != 6 {
			t.Errorf("width=%d: line count = %d, want 6", w, len(lines))
		}
		for li, line := range lines {
			if gotW := lipgloss.Width(line); gotW != w {
				t.Errorf("width=%d line %d: visual width = %d, want %d (%q)", w, li+1, gotW, w, line)
			}
		}
	}
}

func TestModelDropsStaleSequencedSnapshots(t *testing.T) {
	fixture := loadGoldenFixture(t)
	m := missioncontrol.New(fixture, 100, 30)

	newer := fixture
	newerName := "NewerSeq2"
	newer.Product.Name.Value = &newerName

	stale := fixture
	staleName := "StaleSeq1"
	stale.Product.Name.Value = &staleName

	next, _ := m.Update(missioncontrol.SnapshotMsg{Seq: 2, View: newer})
	m = next.(missioncontrol.Model)

	next, _ = m.Update(missioncontrol.SnapshotMsg{Seq: 1, View: stale})
	m = next.(missioncontrol.Model)

	plain := stripANSI(m.View())
	if !strings.Contains(plain, newerName) || strings.Contains(plain, staleName) {
		t.Fatalf("expected Seq:2 snapshot to survive stale Seq:1 delivery:\n%s", plain)
	}
}
