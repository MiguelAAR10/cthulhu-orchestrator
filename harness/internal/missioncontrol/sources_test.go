package missioncontrol_test

import (
	"regexp"
	"strings"
	"testing"

	"orq/internal/missioncontrol"
	"orq/internal/panel"
)

func v1Evidence(sha *string, path, verdict, source string) panel.EvidenceV1 {
	label := "<evidence>/demo/" + path
	return panel.EvidenceV1{
		SHA:     panel.Sourced[*string]{Value: sha, Source: label + "#Commit"},
		Path:    panel.Sourced[*string]{Value: strPtr("/tmp/a-long-evidence-directory/demo/" + path), Source: label},
		Verdict: panel.Sourced[*string]{Value: strPtr(verdict), Source: source},
	}
}

func TestEvidenceRowCarriesItsSHA(t *testing.T) {
	const sha = "0123456789abcdef0123456789abcdef01234567"
	evidence := []panel.EvidenceV1{
		v1Evidence(strPtr(sha), "01/receipt-01234567.md", "PASS", "<evidence>/demo/01/exam-01234567.json#exit_code"),
		v1Evidence(strPtr(sha), "02/receipt-01234567.md", "stale", "refs/heads/side/old = ffffffffffffffffffffffffffffffffffffffff"),
	}
	model := missioncontrol.New(panel.ViewV1{Evidence: panel.Sourced[[]panel.EvidenceV1]{Value: evidence}}, 200, 30)
	var ids []string
	for _, row := range model.Rows() {
		if row.Section == missioncontrol.SectionEvidence {
			ids = append(ids, row.ID)
		}
	}
	if len(ids) != 2 || ids[0] == ids[1] {
		t.Errorf("receipts of the same commit need distinct selections: %v", ids)
	}
	frame := stripANSI(model.View())
	want := regexp.MustCompile(`(?m)^[ ▌]+0123456789ab +.*\[✓\] PASS`)
	if !want.MatchString(frame) {
		t.Fatalf("missing passing row bound to SHA:\n%s", frame)
	}
}

func TestStaleEvidenceNeverLooksGreen(t *testing.T) {
	const sha = "0123456789abcdef0123456789abcdef01234567"
	const tip = "fedcba9876543210fedcba9876543210fedcba98"
	for _, w := range []int{80, 200} {
		evidence := []panel.EvidenceV1{
			v1Evidence(strPtr(sha), "01/receipt-01234567.md", "PASS", "<evidence>/demo/01/exam-01234567.json#exit_code"),
			v1Evidence(strPtr(sha), "02/receipt-01234567.md", "stale", "refs/heads/side/old = "+tip),
		}
		view := panel.ViewV1{Evidence: panel.Sourced[[]panel.EvidenceV1]{Value: evidence}}
		model := missioncontrol.New(view, w, 30)
		frame := stripANSI(model.View())
		want := regexp.MustCompile(`(?m)^[ ▌]+0123456789ab +.*\[!\] stale · tip fedcba987654`)
		row := want.FindString(frame)
		if row == "" || strings.Contains(row, "[✓]") {
			t.Errorf("at width %d, stale row must show SHA, alert and tip together:\n%s", w, frame)
		}
	}
}

func TestReceiptWithoutSHAIsUnknownNeverGreen(t *testing.T) {
	const path = "01/receipt-broken.md"
	receipt := v1Evidence(nil, path, "PASS", "<evidence>/demo/01/exam-broken.json#exit_code")
	view := panel.ViewV1{Evidence: panel.Sourced[[]panel.EvidenceV1]{Value: []panel.EvidenceV1{receipt}}}
	model := missioncontrol.New(view, 100, 30)
	frame := stripANSI(model.View())
	if !strings.Contains(frame, "unknown ("+receipt.SHA.Source+")") || strings.Contains(frame, "[✓] PASS") ||
		!strings.Contains(frame, "[!]") || strings.Contains(frame, "exam-broken") {
		t.Fatalf("invalid receipt must show unknown SHA with source and alert, with no verdict:\n%s", frame)
	}
}

func TestV1StatesAreDrawn(t *testing.T) {
	states := []string{"building", "question", "verifying", "cancelled", "stopped", "integrated", ""}
	view := panel.ViewV1{Workstreams: panel.Sourced[[]panel.WorkstreamV1]{Value: []panel.WorkstreamV1{}}}
	for i, state := range states {
		branch := "side/" + string(rune('a'+i))
		if state == "verifying" {
			branch = "feat/02-mission-control-tui"
		}
		ws := panel.WorkstreamV1{
			ID:        panel.Sourced[string]{Value: "refs/heads/" + branch},
			Branch:    panel.Sourced[*string]{Value: strPtr(branch)},
			Name:      panel.Sourced[*string]{Value: strPtr(branch)},
			OwnerRole: panel.Sourced[*string]{Value: strPtr("build"), Source: ".orq/diario.jsonl#op=fixture"},
			State:     panel.Sourced[*string]{Source: ".orq/diario.jsonl#op=fixture (no end event)"},
		}
		if state != "" {
			ws.State.Value = strPtr(state)
		}
		view.Workstreams.Value = append(view.Workstreams.Value, ws)
	}
	view.Decisions.Value = []panel.DecisionV1{
		{WorkstreamID: panel.Sourced[string]{Value: "tickets/02-draft.md"}, Kind: panel.Sourced[string]{Value: "approveTicket", Source: "tickets/02-draft.md#Status"}},
		{WorkstreamID: panel.Sourced[string]{Value: "refs/heads/side/b"}, Kind: panel.Sourced[string]{Value: "answerQuestion", Source: "/fixture/question.md"}},
	}
	model := missioncontrol.New(view, 200, 30)
	frame := stripANSI(model.View())
	for _, want := range []string{"NEEDS YOU (2)", "approveTicket", "answerQuestion", "building", "question", "verifying", "cancelled", "stopped", "integrated", "unknown (.orq/diario.jsonl#op=fixture (no end event))"} {
		if !strings.Contains(frame, want) {
			t.Errorf("missing %q in frame", want)
		}
	}
	for _, pattern := range []string{`approveTicket`, `answerQuestion`, `side/b .*question`, `feat/02-mission-control-tui .*verifying`} {
		if got := len(regexp.MustCompile(pattern).FindAllString(frame, -1)); got != 1 {
			t.Errorf("pattern %q occurs %d times, want 1", pattern, got)
		}
	}
}

func TestStaleEvidenceDoesNotInventATip(t *testing.T) {
	const sha = "0123456789abcdef0123456789abcdef01234567"
	for _, source := range []string{
		"refs/heads/side/old",
		"unrecorded = fedcba9876543210fedcba9876543210fedcba98",
		"refs/heads/side/old = deadbeef",
		"refs/heads/side/old = NotHexNotHexNotHexNotHexNotHexNotHex1234",
	} {
		t.Run(source, func(t *testing.T) {
			ev := v1Evidence(strPtr(sha), "01/receipt-01234567.md", "stale", source)
			view := panel.ViewV1{Evidence: panel.Sourced[[]panel.EvidenceV1]{Value: []panel.EvidenceV1{ev}}}
			frame := stripANSI(missioncontrol.New(view, 80, 24).View())
			if !strings.Contains(frame, "[!] stale") || strings.Contains(frame, "[!] stale · tip") {
				t.Errorf("stale receipt should alert without inventing a tip:\n%s", frame)
			}
		})
	}
}
