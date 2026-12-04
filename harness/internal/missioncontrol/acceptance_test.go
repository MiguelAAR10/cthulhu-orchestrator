package missioncontrol_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"orq/internal/missioncontrol"
	"orq/internal/panel"
)

func TestSheetKnownEmptyRendersNone(t *testing.T) {
	v := loadGoldenFixture(t)
	v.Decisions.Value = []panel.DecisionV1{}
	v.Workstreams = panel.Sourced[[]panel.WorkstreamV1]{Value: []panel.WorkstreamV1{}, Source: "src/workstreams"}
	v.Evidence = panel.Sourced[[]panel.EvidenceV1]{Value: []panel.EvidenceV1{}, Source: "src/evidence"}
	v.Ideas = panel.Sourced[[]string]{Value: []string{}, Source: "src/ideas"}
	m := missioncontrol.New(v, 80, 24)
	for _, section := range []struct{ heading, label, source string }{
		{"WORKSTREAM DOSSIER", "Workstreams", "src/workstreams"},
		{"VERIFICATION EVIDENCE DOSSIER", "Evidence", "src/evidence"},
		{"IDEA INBOX DOSSIER", "Inbox", "src/ideas"},
	} {
		want := "none (" + section.source + ")"
		unknown := "unknown (" + section.source + ")"
		list := stripANSI(m.View())
		if !strings.Contains(list, "▌ [·] "+want) || strings.Contains(list, unknown) {
			t.Errorf("selected %s list row should say %q", section.label, want)
		}
		m, _ = sendKey(m, "enter")
		sheet := stripANSI(m.View())
		if !strings.Contains(sheet, section.heading) {
			t.Errorf("Enter did not open %s", section.heading)
		}
		var item string
		for _, line := range strings.Split(sheet, "\n") {
			if fields := strings.Fields(line); len(fields) > 0 && fields[0] == section.label {
				item = strings.Join(fields[1:], " ")
				break
			}
		}
		if item != "[·] "+want || strings.Contains(sheet, unknown) {
			t.Errorf("%s detail row = %q, want %q", section.label, item, "[·] "+want)
		}
		m, _ = sendKey(m, "esc")
		m, _ = sendKey(m, "j")
	}
}

func TestSheetReachesEveryTask(t *testing.T) {
	v := loadGoldenFixture(t)
	v.Decisions.Value = []panel.DecisionV1{}
	v.Backlog.Items.Value = nil
	const taskCount = 12
	for i := 1; i <= taskCount; i++ {
		v.Backlog.Items.Value = append(v.Backlog.Items.Value, panel.BacklogItemV1{
			ID:     panel.Sourced[string]{Value: fmt.Sprintf("S-01/task-%02d", i)},
			Title:  panel.Sourced[*string]{Value: strPtr(fmt.Sprintf("Step %02d", i))},
			Status: panel.Sourced[*string]{Value: strPtr("hecha")},
		})
	}
	m := missioncontrol.New(v, 80, 24)
	m, _ = sendKey(m, "enter")
	const heading = "WORKSTREAM DOSSIER · S-01"
	if !strings.Contains(stripANSI(m.View()), heading) {
		t.Fatal("Enter did not open the selected workstream sheet")
	}
	for _, key := range []string{"j", "k"} {
		seen := make(map[string]bool, taskCount)
		for step := 0; step <= taskCount; step++ {
			for _, line := range strings.Split(stripANSI(m.View()), "\n") {
				if fields := strings.Fields(line); len(fields) >= 2 && fields[0] == "Task" {
					seen[fields[1]] = true
				}
			}
			if step < taskCount {
				m, _ = sendKey(m, key)
			}
		}
		for i := 1; i <= taskCount; i++ {
			if id := fmt.Sprintf("S-01/task-%02d", i); !seen[id] {
				t.Errorf("%s never brought %s into view", key, id)
			}
		}
		if atTop := strings.Contains(stripANSI(m.View()), heading); atTop != (key == "k") {
			t.Errorf("sheet heading visible after %s = %v, want %v", key, atTop, key == "k")
		}
	}
	m, _ = sendKey(m, "esc")
	if list := stripANSI(m.View()); strings.Contains(list, heading) || !strings.Contains(list, "▌ S-01") {
		t.Fatal("Esc did not return to the selected workstream in the list")
	}
}

func TestAlertHueOnlyOnAlertRows(t *testing.T) {
	v := loadGoldenFixture(t)
	v.Evidence.Value[0].Verdict.Value = strPtr("fallo")
	v.Backlog.Items.Value = append(v.Backlog.Items.Value, panel.BacklogItemV1{
		ID:     panel.Sourced[string]{Value: "S-01/task-blocked"},
		Title:  panel.Sourced[*string]{Value: strPtr("Blocked check")},
		Status: panel.Sourced[*string]{Value: strPtr("bloqueado")},
	})

	rgbSGR := regexp.MustCompile(`([34]8);2;([0-9]+;[0-9]+;[0-9]+)`)
	check := func(name, frame string) {
		t.Helper()
		seenAlerts := map[string]bool{}
		unexpectedColors := map[string]bool{}
		for _, line := range strings.Split(frame, "\n") {
			plain := strings.TrimSpace(stripANSI(line))
			alert := false
			for _, sgr := range ansiRegexp.FindAllString(line, -1) {
				for _, match := range rgbSGR.FindAllStringSubmatch(sgr, -1) {
					switch match[2] {
					case "10;10;9", "233;231;225", "139;136;127":
					case "193;18;31":
						if match[1] == "48" {
							t.Errorf("%s paints alert background on %q", name, plain)
						}
						alert = true
					default:
						unexpectedColors[match[2]] = true
					}
				}
			}
			decide := strings.Contains(plain, "[!]")
			fail := strings.Contains(plain, "[✗]")
			if alert != (decide || fail) {
				t.Errorf("%s alert foreground = %v on %q", name, alert, plain)
			}
			if alert && decide {
				seenAlerts["[!]"] = true
			}
			if alert && fail {
				seenAlerts["[✗]"] = true
			}
		}
		for color := range unexpectedColors {
			t.Errorf("%s paints RGB %s outside the four-color palette", name, color)
		}
		for _, marker := range []string{"[!]", "[✗]"} {
			if !seenAlerts[marker] {
				t.Errorf("%s did not paint a %s row in alert red", name, marker)
			}
		}
	}

	m := missioncontrol.New(v, 100, 32)
	check("focus list", m.View())
	m, _ = sendKey(m, "tab")
	m, _ = sendKey(m, "enter")
	sheet := m.View()
	for _, want := range []string{"WORKSTREAM DOSSIER · S-01", "[✓] hecha", "[?] unknown (.orq/planes/01.json)", "[✗] bloqueado"} {
		if !strings.Contains(stripANSI(sheet), want) {
			t.Errorf("workstream sheet is missing %q", want)
		}
	}
	check("workstream sheet", sheet)
}

func TestStageStripShowsOnlyRecordedPhase(t *testing.T) {
	v := loadGoldenFixture(t)
	v.Decisions.Value = []panel.DecisionV1{}
	m := missioncontrol.New(v, 80, 24)
	m, _ = sendKey(m, "enter")
	for i, phase := range []struct {
		value *string
		want  string
	}{
		{strPtr("VERIFICADO"), "[✓] VERIFICADO"},
		{strPtr("IMPLEMENTANDO"), "[·] IMPLEMENTANDO"},
		{nil, "[?] unknown"},
	} {
		const source = "src/recorded-phase"
		v.Workstreams.Value[0].State = panel.Sourced[*string]{Value: phase.value, Source: source}
		next, _ := m.Update(missioncontrol.SnapshotMsg{Seq: uint64(i + 1), View: v})
		m = next.(missioncontrol.Model)
		var strip, recorded string
		for _, line := range strings.Split(stripANSI(m.View()), "\n") {
			line = strings.TrimSpace(line)
			if strings.Contains(line, "T·C·A·D·D") {
				strip = line
			}
			if status, ok := strings.CutPrefix(line, "Phase "); ok {
				recorded = strings.TrimSpace(status)
			}
		}
		const wantStrip = "T·C·A·D·D   T·Translate · C·Context · A·Analyze · D·Develop · D·Doc&Demo"
		if strip != wantStrip {
			t.Errorf("for %s, stage strip = %q, want %q", phase.want, strip, wantStrip)
		}
		if want := phase.want + " (" + source + ")"; recorded != want {
			t.Errorf("recorded phase = %q, want %q", recorded, want)
		}
	}
}

func TestStaleSnapshotIsDropped(t *testing.T) {
	v := loadGoldenFixture(t)
	m := missioncontrol.New(v, 80, 24)
	m, _ = sendKey(m, "tab")
	m, _ = sendKey(m, "enter")

	v.Product.Name.Value = strPtr("Newer frame")
	next, _ := m.Update(missioncontrol.SnapshotMsg{Seq: 2, View: v})
	m = next.(missioncontrol.Model)
	newerFrame := m.View()
	if plain := stripANSI(newerFrame); !strings.Contains(plain, "Newer frame") || !strings.Contains(plain, "WORKSTREAM DOSSIER") {
		t.Fatal("new snapshot was not shown in the open workstream sheet")
	}
	v.Product.Name.Value = strPtr("Stale frame")
	next, _ = m.Update(missioncontrol.SnapshotMsg{Seq: 1, View: v})
	if next.View() != newerFrame {
		t.Fatal("sequence 1 changed the frame after sequence 2 was displayed")
	}
}
