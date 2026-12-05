package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"orq/internal/ticket"
)

const (
	recapApprovedAt  = "2026-12-01T10:00:00Z"
	recapMergedAt    = "2026-12-01T12:12:00Z"
	recapFile        = "docs/deliveries/01/recap-slice.md"
	draftRecapTicket = `# Ticket 01 · Report metrics
## Type and value
Class: idea
Type: feature
Language: en
Value: Miguel sees the delivery's cost.

## Acceptance criterion
Given a delivery, when metrics runs, then it reports 1 delivery's cost.

## Ceremony
fix: one output line
Risk: none

## Greenfield or brownfield
brownfield: the metrics command exists.

## Status
draft
`
)

type recapFixture struct {
	root, approved, merge, head string
}

func newRecapFixture(t *testing.T, mergeDate string, editApproval, editMerge func(string) string) recapFixture {
	t.Helper()
	t.Setenv("ORQ_NOMBRE", "orq2")
	root := repoCLI(t)
	writeRecapFixtureFile(t, root, ".orq/config.json", `{"owner":"Miguel"}`)
	draft := draftRecapTicket
	name := "tickets/01-metrics.md"
	writeRecapFixtureFile(t, root, name, draft)
	recapCommit(t, root, recapApprovedAt, "draft ticket")
	approved := approveRecapTicket(draft)
	if editApproval != nil {
		approved = editApproval(approved)
	}
	writeRecapFixtureFile(t, root, name, approved)
	start := recapCommit(t, root, recapApprovedAt, "approve ticket")
	gitT(t, root, "checkout", "-qb", "delivery")
	writeRecapFixtureFile(t, root, "feature.txt", "delivery\n")
	if editMerge != nil {
		writeRecapFixtureFile(t, root, name, editMerge(approved))
	}
	head := recapCommit(t, root, recapApprovedAt, "deliver feature")
	gitT(t, root, "checkout", "-q", "main")
	recapDate(t, mergeDate)
	gitT(t, root, "merge", "-q", "--no-ff", "-m", "merge delivery", "delivery")
	return recapFixture{root, start, gitT(t, root, "rev-parse", "HEAD"), head}
}

func approveRecapTicket(draft string) string {
	return strings.TrimSuffix(draft, "draft\n") + "approved\nApproved by: Miguel, 2026-12-01\nApproved revision: " + ticket.Revision(draft) + "\n"
}

func recapDate(t *testing.T, date string) {
	t.Helper()
	t.Setenv("GIT_COMMITTER_DATE", date)
	t.Setenv("GIT_AUTHOR_DATE", "2025-01-01T00:00:00Z")
}

func recapCommit(t *testing.T, dir, date, message string) string {
	t.Helper()
	recapDate(t, date)
	gitT(t, dir, "add", "-A")
	gitT(t, dir, "commit", "-qm", message)
	return gitT(t, dir, "rev-parse", "HEAD")
}

func writeRecapFixtureFile(t *testing.T, root, name, body string) {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func (f recapFixture) table(hours, source string) string {
	return fmt.Sprintf("# Recap\n\n## Metrics for this slice (fill in at close)\n\n"+
		"| Metric | Value | Source |\n|---|---|---|\n"+
		"| **Headline:** hours | %s | `git log -1 --format=%%cI %s` and `%s` · %s |\n"+
		"| Acceptance command failing | yes, `orq check red|parent.txt` | log |\n"+
		"| Owner minutes, learning and decisions (≤ 10) | 6 | Owner |\n"+
		"| Owner minutes, operational supervision (target 0) | 3 | Owner |\n"+
		"| Owner's three looks | read, read, read | Owner |\n"+
		"| What the Owner did not read | nothing | Owner |\n"+
		"| Owner interventions | 2 | log |\n"+
		"| Blockers in the first review | 1 | review |\n"+
		"| Repair rounds (builder) | 0 | branch |\n"+
		"| Orchestrator product commits | 0 | branch |\n"+
		"| Verification receipt | yes | receipt path |\n\n"+
		"## Other table\n\n| Another metric | | nowhere |\n",
		hours, f.approved, f.merge, source)
}

func (f recapFixture) write(t *testing.T, hours string) {
	t.Helper()
	writeRecapFixtureFile(t, f.root, recapFile, f.table(hours, "head "+f.head))
}

func assertRecapRefused(t *testing.T, want string) {
	t.Helper()
	out, errs, code := run(t, "metrics")
	if code != 1 || !strings.Contains(out+errs, "refused "+recapFile+": "+want+"\n") {
		t.Fatalf("want refusal %q, got exit %d\n%s%s", want, code, out, errs)
	}
	if strings.Contains(out, "01 · hours") {
		t.Fatalf("printed rows from a refused recap:\n%s", out)
	}
}

func TestRecapFolderOrderAndRows(t *testing.T) {
	f := newRecapFixture(t, recapMergedAt, nil, nil)
	body := strings.Replace(f.table("2.1", "head "+f.head), "| Owner interventions | 2 | log |", "| Owner interventions | 2 |", 1)
	writeRecapFixtureFile(t, f.root, recapFile, body)
	// Have the wider delivery sort first by folder, even when the second has fewer hours.
	first := f
	gitT(t, f.root, "checkout", "-qb", "second-delivery")
	secondDraft := strings.ReplaceAll(draftRecapTicket, "Ticket 01", "Ticket 00")
	secondApproved := approveRecapTicket(secondDraft)
	writeRecapFixtureFile(t, f.root, "tickets/00-other.md", secondApproved)
	first.approved = recapCommit(t, f.root, recapApprovedAt, "approve second ticket")
	writeRecapFixtureFile(t, f.root, "other.txt", "second delivery\n")
	first.head = recapCommit(t, f.root, recapApprovedAt, "deliver other feature")
	gitT(t, f.root, "checkout", "-q", "main")
	recapDate(t, "2026-12-01T16:30:00Z")
	gitT(t, f.root, "merge", "-q", "--no-ff", "-m", "merge other delivery", "second-delivery")
	first.merge = gitT(t, f.root, "rev-parse", "HEAD")
	writeRecapFixtureFile(t, f.root, "docs/deliveries/00/recap-slice.md", first.table("6.5", "head "+first.head))

	out, errs, code := run(t, "metrics")
	prefix := "recaps: 2 (docs/deliveries/*/recap-slice.md)\n00 · hours aprobado→merge (git) · 6.5\n"
	if code != 0 || errs != "" || !strings.HasPrefix(out, prefix) || strings.Count(out, "\n00 · ") != 14 || strings.Count(out, "\n01 · ") != 14 {
		t.Fatalf("want two recaps in folder order with 14 rows each, got exit %d\n%s%s", code, out, errs)
	}
	want := []string{
		"01 · hours aprobado→merge (git) · 2.2\n01 · size (git) · 1 files, +1 −0\n01 · risk (ticket) · none\n01 · value (ticket) · Miguel sees the delivery's cost.\n",
		"01 · Acceptance command failing · yes, `orq check red|parent.txt`\n",
		"01 · Owner minutes, learning and decisions (≤ 10) · 6\n01 · Owner minutes, operational supervision (target 0) · 3\n",
		"01 · Repair rounds (builder) · 0\n",
		"note: hours are duration, not efficiency; read them with size, risk, Owner minutes and repair rounds\nslices aceptados e integrados: ",
	}
	for _, line := range want {
		if !strings.Contains(out, line) {
			t.Errorf("missing %q in:\n%s", line, out)
		}
	}
}

func TestRecapBlankRowsAndPlaceholders(t *testing.T) {
	f := newRecapFixture(t, recapMergedAt, nil, nil)
	for _, value := range []string{"", "yes / no", "yes / no, with the output path", "read / not read, each", "<fill it at close>"} {
		t.Run(value, func(t *testing.T) {
			body := strings.Replace(f.table("2.2", "head "+f.head), "| 2 | log |", "| "+value+" | log |", 1)
			writeRecapFixtureFile(t, f.root, recapFile, body)
			assertRecapRefused(t, "blank row: Owner interventions")
		})
	}
}

func TestRecapRequiresBothOwnerTimeRows(t *testing.T) {
	f := newRecapFixture(t, recapMergedAt, nil, nil)
	body := f.table("2.2", "head "+f.head)
	learning := "| Owner minutes, learning and decisions (≤ 10) | 6 | Owner |\n"
	operational := "| Owner minutes, operational supervision (target 0) | 3 | Owner |\n"
	for _, tc := range []struct{ body, missing string }{
		{strings.Replace(body, learning, "", 1), "learning and decisions"},
		{strings.Replace(body, operational, "", 1), "operational supervision"},
		{strings.Replace(body, learning+operational, "| Owner minutes | 9 | Owner |\n", 1), "learning and decisions"},
	} {
		writeRecapFixtureFile(t, f.root, recapFile, tc.body)
		assertRecapRefused(t, "blank row: Owner minutes, "+tc.missing)
	}
}

func TestRecapMissingMetricsTable(t *testing.T) {
	f := newRecapFixture(t, recapMergedAt, nil, nil)
	body := f.table("2.2", "head "+f.head)
	for _, missing := range []string{
		strings.Replace(body, "## Metrics for this slice", "## Results", 1),
		"~~~md\n" + body + "~~~\n",
	} {
		writeRecapFixtureFile(t, f.root, recapFile, missing)
		assertRecapRefused(t, "blank row: metrics table")
	}
}

func TestRecapHoursMismatch(t *testing.T) {
	f := newRecapFixture(t, recapMergedAt, nil, nil)
	for _, written := range []string{"2.09999", "2.30001", "9.9", "NaN", "unknown", "123456789012345678901"} {
		f.write(t, written)
		assertRecapRefused(t, "hours mismatch: written "+written+", git 2.2")
	}
	f.write(t, "2.3")
	if out, errs, code := run(t, "metrics"); code != 0 || !strings.Contains(out, "01 · hours aprobado→merge (git) · 2.2\n") {
		t.Fatalf("upper tolerance boundary refused, exit %d\n%s%s", code, out, errs)
	}
}

func TestRecapNegativeHours(t *testing.T) {
	f := newRecapFixture(t, "2026-12-01T09:59:59Z", nil, nil)
	f.write(t, "0.0")
	assertRecapRefused(t, "hours mismatch: written 0.0, git -0.0")
}

func TestRecapWrittenHoursWithRepeatingBoundary(t *testing.T) {
	f := newRecapFixture(t, "2026-12-01T12:12:01Z", nil, nil)
	f.write(t, "2.3002777777777777777777")
	out, errs, code := run(t, "metrics")
	if code != 0 || !strings.Contains(out, "01 · hours aprobado→merge (git) · 2.2\n") {
		t.Fatalf("hours just within tolerance refused, exit %d\n%s%s", code, out, errs)
	}
	f.write(t, "2.3002777777777777777778")
	assertRecapRefused(t, "hours mismatch: written 2.3002777777777777777778, git 2.2")
}

func TestRecapZeroHours(t *testing.T) {
	f := newRecapFixture(t, recapApprovedAt, nil, nil)
	for _, written := range []string{"0.0", "-0.1", "0.1" + strings.Repeat("0", 2000)} {
		f.write(t, written)
		out, errs, code := run(t, "metrics")
		if code != 0 || !strings.Contains(out, "01 · hours aprobado→merge (git) · 0.0\n") {
			t.Fatalf("zero duration refused, exit %d\n%s%s", code, out, errs)
		}
	}
	f.write(t, "-0.100001")
	assertRecapRefused(t, "hours mismatch: written -0.100001, git 0.0")
}

func TestRecapUnknownCommitRefused(t *testing.T) {
	f := newRecapFixture(t, recapMergedAt, nil, nil)
	for _, position := range []string{"approved", "merge"} {
		t.Run(position, func(t *testing.T) {
			const missing = "abcdef0123456789abcdef0123456789abcdef01"
			recap := f
			switch position {
			case "approved":
				recap.approved = missing
			case "merge":
				recap.merge = missing
			}
			recap.write(t, "2.2")
			assertRecapRefused(t, "unknown commit "+missing)
		})
	}
}

func TestRecapApprovedCommitIsTheStatusChange(t *testing.T) {
	f := newRecapFixture(t, recapMergedAt, nil, nil)
	approvedText := gitT(t, f.root, "show", f.approved+":tickets/01-metrics.md")
	gitT(t, f.root, "checkout", "-q", "delivery")
	writeRecapFixtureFile(t, f.root, "tickets/01-metrics.md", approvedText+"\n\n")
	f.approved = recapCommit(t, f.root, recapApprovedAt, "touch ticket after approval")
	f.write(t, "9.9")
	assertRecapRefused(t, "not the approved commit of ticket 01")
}

func TestRecapApprovesNewRevision(t *testing.T) {
	f := newRecapFixture(t, recapMergedAt, nil, nil)
	newDraft := strings.Replace(draftRecapTicket, "delivery's cost", "delivery's measured cost", 1)
	writeRecapFixtureFile(t, f.root, "tickets/01-metrics.md", approveRecapTicket(newDraft))
	f.approved = recapCommit(t, f.root, recapApprovedAt, "approve revised ticket")
	gitT(t, f.root, "checkout", "-qb", "revised-delivery")
	writeRecapFixtureFile(t, f.root, "another.txt", "another change\n")
	f.head = recapCommit(t, f.root, recapApprovedAt, "deliver revised ticket")
	gitT(t, f.root, "checkout", "-q", "main")
	recapDate(t, recapMergedAt)
	gitT(t, f.root, "merge", "-q", "--no-ff", "-m", "merge revised ticket", "revised-delivery")
	f.merge = gitT(t, f.root, "rev-parse", "HEAD")
	f.write(t, "2.2")
	out, errs, code := run(t, "metrics")
	if code != 0 || !strings.Contains(out, "01 · hours aprobado→merge (git) · 2.2\n") {
		t.Fatalf("new approval refused, exit %d\n%s%s", code, out, errs)
	}
}

func TestRecapApprovalInRootCommit(t *testing.T) {
	t.Setenv("ORQ_NOMBRE", "orq2")
	root := repoCLI(t)
	gitT(t, root, "checkout", "-q", "--orphan", "approved-root")
	writeRecapFixtureFile(t, root, "tickets/01-metrics.md", approveRecapTicket(draftRecapTicket))
	approved := recapCommit(t, root, recapApprovedAt, "start with approved ticket")
	gitT(t, root, "checkout", "-qb", "from-root")
	writeRecapFixtureFile(t, root, "feature.txt", "delivery\n")
	head := recapCommit(t, root, recapApprovedAt, "deliver from root")
	gitT(t, root, "checkout", "-q", "approved-root")
	recapDate(t, recapMergedAt)
	gitT(t, root, "merge", "-q", "--no-ff", "-m", "merge root delivery", "from-root")
	f := recapFixture{root, approved, gitT(t, root, "rev-parse", "HEAD"), head}
	f.write(t, "2.2")
	out, errs, code := run(t, "metrics")
	if code != 0 || !strings.Contains(out, "01 · hours aprobado→merge (git) · 2.2\n") {
		t.Fatalf("root approval refused, exit %d\n%s%s", code, out, errs)
	}
}

func TestRecapApprovalRequiresReadableHistory(t *testing.T) {
	f := newRecapFixture(t, recapMergedAt, nil, nil)
	parent := gitT(t, f.root, "rev-parse", f.approved+"^")
	f.write(t, "2.2")
	bin := t.TempDir()
	const script = `#!/bin/sh
case " $* " in *"$TEST_RECAP_GIT_FAILURE"*) exit 1 ;; esac
PATH=${PATH#*:}
exec git "$@"
`
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	for _, fail := range []string{
		"cat-file blob " + f.approved + ":tickets/01-metrics.md",
		"log -1 --format=%P",
		"cat-file blob " + parent + ":tickets/01-metrics.md",
	} {
		t.Setenv("TEST_RECAP_GIT_FAILURE", fail)
		assertRecapRefused(t, "not the approved commit of ticket 01")
	}
}

func TestRecapRequiresReadyApproval(t *testing.T) {
	for _, tc := range []struct{ name, before, after string }{
		{"draft", "\napproved\n", "\ndraft\n"},
		{"wrong owner", "Approved by: Miguel", "Approved by: Someone else"},
		{"stale revision", "Miguel sees", "Everyone sees"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newRecapFixture(t, recapMergedAt, func(raw string) string {
				return strings.Replace(raw, tc.before, tc.after, 1)
			}, nil)
			f.write(t, "2.2")
			assertRecapRefused(t, "not the approved commit of ticket 01")
		})
	}
}

func TestRecapHeadMergeIdentity(t *testing.T) {
	f := newRecapFixture(t, recapMergedAt, nil, nil)
	gitT(t, f.root, "checkout", "-qb", "unrelated")
	writeRecapFixtureFile(t, f.root, "side.txt", "side\n")
	recapCommit(t, f.root, recapMergedAt, "unrelated change")
	gitT(t, f.root, "checkout", "-q", "main")
	gitT(t, f.root, "merge", "-q", "--no-ff", "-m", "merge unrelated", "unrelated")
	otherMerge := gitT(t, f.root, "rev-parse", "HEAD")
	for _, tc := range []struct{ merge, source string }{
		{f.head, "head " + f.head},
		{otherMerge, "head " + f.head},
		{f.merge, "from a log, without a delivery reference"},
		{f.merge, "head abcd000000000000000000000000000000000012"},
	} {
		recap := f
		recap.merge = tc.merge
		writeRecapFixtureFile(t, f.root, recapFile, recap.table("9.9", tc.source))
		assertRecapRefused(t, "not the merge commit of ticket 01")
	}
}

func TestRecapPRMergeIdentity(t *testing.T) {
	f := newRecapFixture(t, recapMergedAt, nil, nil)
	bin := t.TempDir()
	gh := filepath.Join(bin, "gh")
	const script = `#!/bin/sh
echo "$*" >> "$TEST_RECAP_GH_LOG"
[ "$#" = 5 ] && [ "$1 $2 $3 $4 $5" = "pr view 7 --json mergeCommit" ] || exit 9
[ "$TEST_RECAP_GH_MODE" != fail ] || exit 1
printf '{"mergeCommit":{"oid":"%s"}}\n' "$TEST_RECAP_GH_MERGE"
`
	if err := os.WriteFile(gh, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(bin, "calls")
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("TEST_RECAP_GH_LOG", log)
	t.Setenv("TEST_RECAP_GH_MODE", "")
	t.Setenv("TEST_RECAP_GH_MERGE", f.merge)
	f.write(t, "2.2")
	out, errs, code := run(t, "metrics")
	if code != 0 || !strings.Contains(out, "01 · hours") {
		t.Errorf("head delivery, exit %d\n%s%s", code, out, errs)
	}
	if _, err := os.Stat(log); !os.IsNotExist(err) {
		t.Fatalf("head delivery used gh: %v", err)
	}
	writeRecapFixtureFile(t, f.root, recapFile, f.table("2.2", "PR #7"))
	out, errs, code = run(t, "metrics")
	if code != 0 || !strings.Contains(out, "01 · hours") {
		t.Errorf("PR delivery, exit %d\n%s%s", code, out, errs)
	}
	raw, _ := os.ReadFile(log)
	if string(raw) != "pr view 7 --json mergeCommit\n" {
		t.Errorf("expected one read-only gh request, got %q", raw)
	}
	for _, oid := range []string{f.head, ""} {
		t.Setenv("TEST_RECAP_GH_MERGE", oid)
		assertRecapRefused(t, "not the merge commit of ticket 01")
	}
	t.Setenv("TEST_RECAP_GH_MODE", "fail")
	assertRecapRefused(t, "not the merge commit of ticket 01")
}

func TestRecapMergeContainsApproval(t *testing.T) {
	f := newRecapFixture(t, recapMergedAt, nil, nil)
	gitT(t, f.root, "checkout", "-qb", "before-approval", f.approved+"^")
	gitT(t, f.root, "checkout", "-qb", "side-before-approval")
	writeRecapFixtureFile(t, f.root, "unrelated.txt", "unrelated\n")
	f.head = recapCommit(t, f.root, recapMergedAt, "side")
	gitT(t, f.root, "checkout", "-q", "before-approval")
	gitT(t, f.root, "merge", "-q", "--no-ff", "-m", "merge before approval", "side-before-approval")
	f.merge = gitT(t, f.root, "rev-parse", "HEAD")
	f.write(t, "2.2")
	assertRecapRefused(t, "not the merge commit of ticket 01")
}

func TestRecapRiskAndValueFromMerge(t *testing.T) {
	f := newRecapFixture(t, recapMergedAt, nil, func(raw string) string {
		raw = strings.Replace(raw, "Risk: none", "", 1)
		return strings.Replace(raw, "Miguel sees the delivery's cost.", "Miguel sees the merged value.", 1)
	})
	writeRecapFixtureFile(t, f.root, "tickets/01-metrics.md", draftRecapTicket)
	f.write(t, "2.2")
	out, errs, code := run(t, "metrics")
	want := "01 · risk (ticket) · unrecorded\n01 · value (ticket) · Miguel sees the merged value.\n"
	if code != 0 || !strings.Contains(out, want) {
		t.Fatalf("want merge metadata %q, got exit %d\n%s%s", want, code, out, errs)
	}
}

func TestRecapRefusalsKeepOtherRecaps(t *testing.T) {
	f := newRecapFixture(t, recapMergedAt, nil, nil)
	f.write(t, "2.2")
	for _, id := range []string{"02", "03"} {
		body := strings.Replace(f.table("2.2", "head "+f.head), "| 2 | log |", "| | log |", 1)
		writeRecapFixtureFile(t, f.root, "docs/deliveries/"+id+"/recap-slice.md", body)
	}
	out, errs, code := run(t, "metrics")
	if code != 1 || !strings.HasPrefix(out, "recaps: 3 ") || strings.Count(out, "\n01 · ") != 14 {
		t.Errorf("want valid rows alongside refusals, got exit %d\n%s%s", code, out, errs)
	}
	for _, id := range []string{"02", "03"} {
		if !strings.Contains(out+errs, "refused docs/deliveries/"+id+"/recap-slice.md: blank row: Owner interventions\n") {
			t.Errorf("missing refusal for %s:\n%s%s", id, out, errs)
		}
	}
}

func TestRecapNoneWithoutWriting(t *testing.T) {
	t.Setenv("ORQ_NOMBRE", "orq2")
	root := repoCLI(t)
	out, errs, code := run(t, "metrics")
	if code != 0 || !strings.HasPrefix(out, "recaps: none (docs/deliveries/*/recap-slice.md)\n") {
		t.Errorf("want empty recap section, got exit %d\n%s%s", code, out, errs)
	}
	if _, err := os.Stat(filepath.Join(root, ".orq")); !os.IsNotExist(err) {
		t.Errorf("metrics changed the filesystem: .orq stat returned %v", err)
	}
}

func TestRecapSizeLimit(t *testing.T) {
	f := newRecapFixture(t, recapMergedAt, nil, nil)
	writeRecapFixtureFile(t, f.root, recapFile, f.table("2.2", "head "+f.head)+strings.Repeat("x", 1<<20))
	assertRecapRefused(t, "recap exceeds 1 MiB")
}

func TestRecapFileCountLimit(t *testing.T) {
	t.Setenv("ORQ_NOMBRE", "orq2")
	root := repoCLI(t)
	for i := 0; i < 1025; i++ {
		writeRecapFixtureFile(t, root, fmt.Sprintf("docs/deliveries/%04d/recap-slice.md", i), "")
	}
	out, errs, code := run(t, "metrics")
	if code != 1 || !strings.HasPrefix(out, "recaps: 1025 ") ||
		strings.Count(errs, ": blank row: metrics table\n") != 1024 ||
		strings.Contains(errs, "deliveries/1024/recap-slice.md") ||
		!strings.Contains(errs, "more than 1024 recap files") {
		t.Fatalf("file limit not enforced, exit %d with %d refusals", code, strings.Count(errs, "refused "))
	}
}

func TestRecapRejectsPathsOutsideProject(t *testing.T) {
	f := newRecapFixture(t, recapMergedAt, nil, nil)
	outside := t.TempDir()
	writeRecapFixtureFile(t, outside, recapFile, f.table("2.2", "head "+f.head))
	if err := os.MkdirAll(filepath.Join(f.root, "docs/deliveries/01"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, recapFile), filepath.Join(f.root, recapFile)); err != nil {
		t.Fatal(err)
	}
	assertRecapRefused(t, "recap must be a regular file")
}

func TestRecapLegacyFlags(t *testing.T) {
	f := newRecapFixture(t, recapMergedAt, nil, nil)
	jsonBefore, _, code := run(t, "metrics", "--json", "--desde", "2026-12-03")
	if code != 0 || !json.Valid([]byte(jsonBefore)) {
		t.Fatalf("legacy JSON, exit %d:\n%s", code, jsonBefore)
	}
	f.write(t, "9.9")
	jsonAfter, errs, code := run(t, "metrics", "--json", "--desde", "2026-12-03")
	if code != 0 || errs != "" || jsonBefore != jsonAfter {
		t.Fatalf("JSON changed with recap, exit %d\n%s%s", code, jsonAfter, errs)
	}
	f.write(t, "2.2")
	out, errs, code := run(t, "metrics", "--desde", "2026-12-03")
	if code != 0 || !strings.Contains(out, "01 · hours aprobado→merge (git) · 2.2\n") {
		t.Fatalf("--desde is for the journal, exit %d\n%s%s", code, out, errs)
	}
}
