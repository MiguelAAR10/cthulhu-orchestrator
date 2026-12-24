package panel

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"orq/internal/config"
	"orq/internal/sysinfo"
	"orq/internal/ticket"
)

type sourceFixture struct {
	t                     *testing.T
	root, evidence, state string
	head                  string
}

func newSourceFixture(t *testing.T) sourceFixture {
	t.Helper()
	f := sourceFixture{t: t, root: t.TempDir(), evidence: t.TempDir(), state: t.TempDir()}
	t.Setenv("CTHULHU_EVIDENCE", f.evidence)
	t.Setenv("CTHULHU_ESTADO", f.state)
	t.Setenv("ORQ_CONFIG", filepath.Join(f.root, "user.json"))
	writeSnapshotFixture(t, f.root, map[string]string{".orq/PROYECTO.md": "# Demo   + Co · ficha viva\n"})
	f.git("init", "-qb", "main")
	f.git("commit", "-qm", "fixture", "--allow-empty")
	f.head = f.git("rev-parse", "HEAD")
	return f
}

func (f sourceFixture) git(args ...string) string {
	f.t.Helper()
	return fixtureGit(f.t, f.root, args...)
}

func (f sourceFixture) front(branch string) string {
	f.t.Helper()
	worktree := filepath.Join(f.t.TempDir(), "worktree")
	f.git("worktree", "add", "-qb", branch, worktree)
	return worktree
}

func (f sourceFixture) snapshot() ViewV1 {
	f.t.Helper()
	v, err := Snapshot(f.root)
	if err != nil {
		f.t.Fatal(err)
	}
	return v
}

func (f sourceFixture) writeEvidence(dir, name, body string) {
	f.t.Helper()
	writeSnapshotFixture(f.t, f.evidence, map[string]string{"demo-co/" + dir + "/" + name: body})
}

func (f sourceFixture) receipt(nn, branch string) string {
	f.t.Helper()
	name := "receipt-" + f.head[:8] + ".md"
	f.writeEvidence(nn, name, fmt.Sprintf("- **Commit:** `%s` on `%s`\n", f.head, branch))
	return "<evidence>/demo-co/" + nn + "/" + name
}

const completeDraft = `# Ticket fixture

## Type and value
Class: change
Type: fix
Language: en
Value: A user can inspect a source.

## Acceptance criterion
Given a source, when it is read, then the user sees "ready".

## Ceremony
fix: A bounded reader.
Risk: none

## Greenfield or brownfield
brownfield: existing reader.

## Status
draft
`

func approvedTicket(owner string) string {
	return strings.TrimSuffix(completeDraft, "draft\n") +
		"approved\nApproved by: " + owner + ", 2026-12-03\nApproved revision: " + ticket.Revision(completeDraft) + "\n"
}

func expectPanelText(t *testing.T, field Sourced[*string], value, source string) {
	t.Helper()
	if (field.Value == nil && value != "") || (field.Value != nil && *field.Value != value) || field.Source != source {
		actual := "<nil>"
		if field.Value != nil {
			actual = *field.Value
		}
		t.Errorf("got %q from %q, want %q from %q (empty means nil)", actual, field.Source, value, source)
	}
}

func TestV1TicketDecisionsAndApprovalValidity(t *testing.T) {
	f := newSourceFixture(t)
	writeSnapshotFixture(t, f.root, map[string]string{
		".orq/config.json":     `{"owner":"Rosa"}`,
		"tickets/01-ready.md":  approvedTicket("Rosa"),
		"tickets/02-draft.md":  completeDraft,
		"tickets/03-short.md":  "# Incomplete\n\n## Status\ndraft\n",
		"tickets/04-edited.md": strings.Replace(approvedTicket("Rosa"), "bounded reader", "bounded scan", 1),
		"tickets/05-other.md":  approvedTicket("Miguel"),
	})
	v := f.snapshot()
	for i, value := range []string{"approved", "draft", "draft", "stale", "stale"} {
		item := v.Backlog.Items.Value[i]
		source := item.ID.Value + "#Status"
		if value == "stale" {
			source += " (revision)"
		}
		expectPanelText(t, item.Status, value, source)
	}
	const path = "tickets/02-draft.md"
	want := DecisionV1{sourced(path, path+"#Status"), sourced("approveTicket", path+"#Status")}
	if got := v.Decisions.Value; len(got) != 1 || got[0] != want {
		t.Errorf("decisions = %+v, want [%+v]", got, want)
	}
}

func TestBoundedOwnerMatchesConfig(t *testing.T) {
	for _, tc := range []struct{ name, user, project, owner string }{
		{"default", "", "", "Miguel"},
		{"user file", `{"owner":" Alma "}`, "", "Alma"},
		{"project file", "", `{"owner":"Rosa","models":false}`, "Rosa"},
		{"precedence", `{"owner":"Alma"}`, `{"owner":"Rosa"}`, "Rosa"},
		{"unset project field", `{"owner":"Alma"}`, `{"owner":null}`, "Alma"},
		{"empty Owner", `{"owner":" "}`, `{"owner":"Miguel"}`, ""},
		{"malformed user layer", `{}` + " invalid", `{"owner":"Miguel"}`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newSourceFixture(t)
			files := map[string]string{"tickets/01.md": approvedTicket(tc.owner)}
			if tc.user != "" {
				files["user.json"] = tc.user
			}
			if tc.project != "" {
				files[".orq/config.json"] = tc.project
			}
			writeSnapshotFixture(t, f.root, files)
			owner, err := config.Owner(f.root)
			if owner != tc.owner || (err != nil) != (tc.owner == "") {
				t.Fatalf("config.Owner = %q, %v", owner, err)
			}
			status := f.snapshot().Backlog.Items.Value[0].Status
			if owner == "" {
				expectPanelText(t, status, "stale", "tickets/01.md#Status (revision)")
			} else {
				expectPanelText(t, status, "approved", "tickets/01.md#Status")
			}
		})
	}
}

func TestV1EvidenceBindsExamToReceiptAndTip(t *testing.T) {
	f := newSourceFixture(t)
	f.git("branch", "current")
	f.git("commit", "-qm", "new tip", "--allow-empty")
	tip := f.git("rev-parse", "HEAD")
	prefix := f.head[:8]
	examName := "exam-" + prefix + ".json"
	rows := []struct{ nn, branch, exam, verdict, source string }{
		{"01", "current", fmt.Sprintf(`{"sha":"%s","base":"%s","exit_code":0,"exam_sha256":"%064d","box":"bwrap","command":"exam.sh","orq2_version":"test"}`, f.head, f.head, 0), "PASS", "#exit_code"},
		{"02", "main", "", "stale", "refs/heads/main = " + tip},
		{"03", "gone", "", "", "refs/heads/gone"},
		{"04", "current", fmt.Sprintf(`{"sha":"%s","exit_code":1}`, f.head), "FAIL", "#exit_code"},
		{"05", "current", fmt.Sprintf(`{"sha":"%s","exit_code":0}`, tip), "", ""},
		{"06", "current", "not JSON", "", ""},
		{"07", "current", "", "", ""},
		{"08", "current", fmt.Sprintf(`{"sha":"%s"}`, f.head), "", ""},
		{"09", "current", fmt.Sprintf(`{"sha":"%s","exit_code":null}`, f.head), "", ""},
	}
	for _, row := range rows {
		f.receipt(row.nn, row.branch)
		if row.exam != "" {
			f.writeEvidence(row.nn, examName, row.exam)
		}
	}
	f.writeEvidence("07", "exam-"+prefix+".txt", "PASS A1 builds\n")
	got := f.snapshot().Evidence.Value
	if len(got) != len(rows) {
		t.Fatalf("evidence = %d, want %d", len(got), len(rows))
	}
	for i, row := range rows {
		path := "<evidence>/demo-co/" + row.nn + "/"
		source := row.source
		if !strings.HasPrefix(source, "refs/") {
			source = path + examName + source
		}
		expectPanelText(t, got[i].SHA, f.head, path+"receipt-"+prefix+".md#Commit")
		expectPanelText(t, got[i].Verdict, row.verdict, source)
		expectPanelText(t, got[i].Path, filepath.Join(f.evidence, "demo-co", row.nn, "receipt-"+prefix+".md"), path+"receipt-"+prefix+".md")
	}
}

func TestV1ReceiptWithoutValidSHA(t *testing.T) {
	f := newSourceFixture(t)
	f.writeEvidence("01", "receipt-aaaaaaaa.md", "# No commit")
	f.writeEvidence("01", "receipt-bbbbbbbb.md", "- **Commit:** "+strings.Repeat("z", 40)+" on main")
	f.writeEvidence("01", "receipt-cccccccc.md", "- **Commit:** deadbeef on main")
	rows := f.snapshot().Evidence.Value
	if len(rows) != 3 {
		t.Fatalf("evidence rows = %d, want 3", len(rows))
	}
	for _, row := range rows {
		expectPanelText(t, row.SHA, "", row.Path.Source+"#Commit")
		expectPanelText(t, row.Verdict, "", row.SHA.Source)
	}
}

func TestV1WorkstreamsAndQuestionsUseLatestRun(t *testing.T) {
	f := newSourceFixture(t)
	writeSnapshotFixture(t, f.root, map[string]string{
		"tickets/01-approved.md": approvedTicket("Miguel"),
		"tickets/04-edited.md":   strings.Replace(approvedTicket("Miguel"), "bounded reader", "bounded scan", 1),
	})
	process, err := sysinfo.Identidad(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	reused := process.Starttime + 1
	answer := filepath.Join(t.TempDir(), "answer.md")
	if err := os.WriteFile(answer, []byte("ok"), 0o600); err != nil {
		t.Fatal(err)
	}
	recorded := func(op, path string) string {
		return runStep(op, "respuesta", fmt.Sprintf(`,"datos":{"file":%q,"sha256":"%x"}`, path, sha256.Sum256([]byte("ok"))))
	}
	tests := []struct {
		branch, op, nn string
		starttime      uint64
		events         string
		state, source  string
	}{
		{"feat/02-mission-control-tui", "verify", "01", reused, runEnd("verify", "ok", "", "", ""), "verifying", f.receipt("01", "feat/02-mission-control-tui") + "#Commit"},
		{"side/asked", "asked", "01", reused, runEnd("asked", "question", "", "contract", "/fixture/contract.md"), "question", ""},
		{"side/tech", "tech", "01", reused, runEnd("tech", "question", "", "technical", "/fixture/technical.md"), "question", ""},
		{"side/dead", "dead", "01", reused, "", "", " (no end event)"},
		{"side/live", "live", "01", process.Starttime, "", "building", ""},
		{"side/cancelled", "cancel", "01", reused, runEnd("cancel", "fallo", "cancelled", "", ""), "cancelled", ""},
		{"side/done", "done", "01", reused, runEnd("done", "ok", "", "", ""), "stopped", ""},
		{"side/stale", "stale", "04", process.Starttime, "", "", "tickets/04-edited.md#Status (revision)"},
		{"side/answered", "answered", "01", reused, runEnd("answered", "question", "", "contract", "/fixture/answered.md") + recorded("answered", answer), "stopped", ""},
		{"side/lost", "lost", "01", reused, runEnd("lost", "question", "", "technical", "/fixture/lost.md") + recorded("lost", answer+".gone"), "question", ""},
		{"side/retry", "retry", "01", reused, runEnd("retry", "fallo", "", "", ""), "stopped", ""},
	}
	f.front("feat/01-norecord")
	var journal strings.Builder
	for _, tc := range tests {
		path := f.front(tc.branch)
		if tc.op == "retry" {
			journal.WriteString(runStart("earlier", tc.nn, "plan", tc.branch, path, process.PID, process.Starttime))
		}
		journal.WriteString(runStart(tc.op, tc.nn, "build", tc.branch, path, process.PID, tc.starttime))
		journal.WriteString(tc.events)
	}
	journal.WriteString(runEnd("earlier", "question", "", "contract", "/fixture/old.md"))
	writeSnapshotFixture(t, f.root, map[string]string{".orq/diario.jsonl": journal.String()})

	v := f.snapshot()
	ws := make(map[string]WorkstreamV1)
	for _, row := range v.Workstreams.Value {
		ws[*row.Branch.Value] = row
	}
	expectPanelText(t, ws["feat/01-norecord"].State, "", "unrecorded")
	expectPanelText(t, ws["feat/01-norecord"].OwnerRole, "", "unrecorded")
	for _, tc := range tests {
		t.Run(tc.branch, func(t *testing.T) {
			src := ".orq/diario.jsonl#op=" + tc.op
			stateSource := tc.source
			if stateSource == "" || strings.HasPrefix(stateSource, " ") {
				stateSource = src + stateSource
			}
			expectPanelText(t, ws[tc.branch].OwnerRole, "build", src)
			expectPanelText(t, ws[tc.branch].State, tc.state, stateSource)
		})
	}
	if got := v.Decisions.Value; len(got) != 1 || got[0].WorkstreamID.Value != "refs/heads/side/asked" ||
		got[0].Kind != sourced("answerQuestion", "/fixture/contract.md") {
		t.Errorf("decisions = %+v, want only the contract question", got)
	}
}

func runStep(op, step, extra string) string {
	return fmt.Sprintf("{\"ts\":\"2026-12-03T10:00:00Z\",\"op\":%q,\"tipo\":\"lanzamiento\",\"paso\":%q,\"intento\":1%s}\n", op, step, extra)
}

func runStart(op, nn, role, branch, worktree string, pid int, starttime uint64) string {
	return runStep(op, "inicio", fmt.Sprintf(`,"datos":{"ticket":%q,"role":%q,"branch":%q,"worktree":%q,"pid":%d,"starttime":%d}`, nn, role, branch, worktree, pid, starttime))
}

func runEnd(op, result, detail, kind, question string) string {
	return runStep(op, "fin", fmt.Sprintf(`,"resultado":%q,"detalle":%q,"datos":{"kind":%q,"question":%q,"exit_code":0}`, result, detail, kind, question))
}

func TestV1IntegrationRequiresRecordForFullTip(t *testing.T) {
	f := newSourceFixture(t)
	path := f.front("odd")
	writeSnapshotFixture(t, f.root, map[string]string{
		"tickets/01.md": approvedTicket("Miguel"),
		".orq/diario.jsonl": runStart("run", "01", "build", "odd", path, os.Getpid(), 1) +
			runEnd("run", "ok", "", "", ""),
	})
	receipt := f.receipt("01", "odd")
	name := "integrated-" + f.head[:8] + ".txt"
	wrong := f.head[:8] + strings.Repeat("0", 32)
	record := func(sha string) string {
		return fmt.Sprintf("integrated %s base %s ticket %064d review %064d pr 7\n", sha, f.head, 0, 0)
	}
	for _, body := range []string{"", record(wrong), "integrated " + f.head + "\n", record(f.head)} {
		if body != "" {
			f.writeEvidence("01", name, body)
		}
		state := f.snapshot().Workstreams.Value[0].State
		if body == record(f.head) {
			expectPanelText(t, state, "integrated", "<evidence>/demo-co/01/"+name)
		} else {
			expectPanelText(t, state, "verifying", receipt+"#Commit")
		}
	}
}

func TestV1EvidenceAvailabilityAndBounds(t *testing.T) {
	f := newSourceFixture(t)
	path := f.front("side")
	writeSnapshotFixture(t, f.root, map[string]string{
		"tickets/01.md": approvedTicket("Miguel"),
		".orq/diario.jsonl": runStart("run", "01", "build", "side", path, os.Getpid(), 1) +
			runEnd("run", "ok", "", "", ""),
	})
	v := f.snapshot()
	if v.Evidence.Value == nil || len(v.Evidence.Value) != 0 {
		t.Errorf("empty evidence root must yield []: %+v", v.Evidence)
	}
	expectPanelText(t, v.Workstreams.Value[0].State, "stopped", ".orq/diario.jsonl#op=run")
	const source = "<evidence>/demo-co/*/receipt-*.md + .orq/recibos.jsonl + .orq/slices/*.json#recibo"
	t.Setenv("CTHULHU_EVIDENCE", filepath.Join(f.evidence, "missing"))
	v = f.snapshot()
	if v.Evidence.Value != nil || v.Evidence.Source != source {
		t.Errorf("missing evidence root: %+v", v.Evidence)
	}
	expectPanelText(t, v.Workstreams.Value[0].State, "", "<evidence>/demo-co/01/receipt-*.md")

	f.receipt("01", "side")
	link := filepath.Join(t.TempDir(), "linked")
	if err := os.Symlink(f.evidence, link); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CTHULHU_EVIDENCE", link)
	if got := f.snapshot().Evidence; got.Value != nil || got.Source != source {
		t.Errorf("followed linked evidence: %+v", got)
	}
	t.Setenv("CTHULHU_EVIDENCE", f.evidence)
	for i := 0; i < maxDirEntries; i++ {
		f.writeEvidence("01", fmt.Sprintf("unrelated-%04d", i), "")
	}
	if got := f.snapshot().Evidence; got.Value != nil || got.Source != source {
		t.Errorf("overly large directory must be unknown: %+v", got)
	}

	writeSnapshotFixture(t, f.root, map[string]string{".orq/PROYECTO.md": "# \n"})
	if got := f.snapshot().Evidence; got.Value != nil || !strings.HasPrefix(got.Source, "<evidence>/*/") {
		t.Errorf("missing product name: %+v", got)
	}
}

func TestV1LiveAgentsRequireMatchingProcess(t *testing.T) {
	f := newSourceFixture(t)
	id, err := sysinfo.Identidad(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	writeSnapshotFixture(t, f.state, map[string]string{
		"vivos/run-live.json":   fmt.Sprintf(`{"name":"run-live","pid":%d,"starttime":%d,"last_seen":"2026-12-03T10:00:00Z"}`, id.PID, id.Starttime),
		"vivos/run-reused.json": fmt.Sprintf(`{"name":"run-reused","pid":%d,"starttime":%d}`, id.PID, id.Starttime+1),
	})
	agents := f.snapshot().Resources.LiveAgents.Value
	if len(agents) != 1 || agents[0].Name != sourced("run-live", "orq vida: vivos/run-live.json#pid") {
		t.Errorf("live agents: %+v", agents)
	}
}

func TestLegacySourcesStartWithOrq(t *testing.T) {
	f := newSourceFixture(t)
	f.receipt("01", "main")
	receipt := `{"head":"recorded","resultado":"paso","artefacto":"legacy"}`
	writeSnapshotFixture(t, f.root, map[string]string{
		".orq/recibos.jsonl":  receipt + "\n",
		".orq/slices/01.json": `{"nn":"01","rama":"legacy","fase":"VERIFICADO"}`,
		"tickets/01-draft.md": completeDraft,
	})
	v := f.snapshot()
	if v.SchemaVersion != 1 {
		t.Errorf("schemaVersion = %d, want 1", v.SchemaVersion)
	}
	if got := v.Evidence.Value; len(got) != 2 || !strings.HasPrefix(got[0].SHA.Source, "<evidence>/") || !strings.HasPrefix(got[1].SHA.Source, ".orq/") {
		t.Errorf("evidence ordering and sources: %+v", got)
	}
	if got := v.Decisions.Value; len(got) != 2 || got[0].Kind.Value != "approveTicket" || !strings.HasPrefix(got[1].Kind.Source, ".orq/") {
		t.Errorf("decision ordering and sources: %+v", got)
	}
}

func TestSnapshotNoEscribe(t *testing.T) {
	f := newSourceFixture(t)
	path := f.front("side")
	f.receipt("01", "side")
	writeSnapshotFixture(t, f.root, map[string]string{
		"tickets/01.md": approvedTicket("Miguel"),
		".orq/diario.jsonl": runStart("run", "01", "build", "side", path, os.Getpid(), 1) +
			runEnd("run", "ok", "", "", ""),
	})
	writeSnapshotFixture(t, f.state, map[string]string{"vivos/run-dead.json": `{"name":"run-dead","pid":1,"starttime":0}`})
	roots := []string{f.root, f.evidence, f.state, path}
	hashes := make([]string, len(roots))
	for i, root := range roots {
		hashes[i] = huellaArbol(t, root)
	}
	v := f.snapshot()
	if len(v.Evidence.Value) != 1 {
		t.Error("fixture evidence must be projected during the read-only check")
	}
	for i, root := range roots {
		if huellaArbol(t, root) != hashes[i] {
			t.Errorf("snapshot wrote under %s", root)
		}
	}
}

func TestRunWithIncompleteProcessIdentityNeverChecksLiveness(t *testing.T) {
	f := newSourceFixture(t)
	for _, part := range []struct {
		name  string
		pid   int
		start uint64
	}{
		{"no-pid", 0, 12},
		{"no-start", 12, 0},
	} {
		path := f.front(part.name)
		writeSnapshotFixture(t, f.root, map[string]string{
			".orq/diario.jsonl": runStart("run", "01", "build", part.name, path, part.pid, part.start),
		})
		view, err := snapshotFrom(f.root, snapshotSources{
			evidence: f.evidence, owner: readOwner,
			alive: func(sysinfo.ProcesoID) bool {
				t.Error("incomplete process identity reached the liveness check")
				return true
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		for _, front := range view.Workstreams.Value {
			if *front.Branch.Value == part.name {
				expectPanelText(t, front.State, "", ".orq/diario.jsonl#op=run (no end event)")
			}
		}
	}
}

func TestV1ReadsAtMostOneHundredReceiptsWithoutFollowingFiles(t *testing.T) {
	f := newSourceFixture(t)
	label := f.receipt("01", "main")
	exam := "exam-" + f.head[:8] + ".json"
	record := fmt.Sprintf(`{"sha":"%s","exit_code":0}`, f.head)
	writeSnapshotFixture(t, f.root, map[string]string{"outside.json": record})
	if err := os.Symlink(filepath.Join(f.root, "outside.json"), filepath.Join(f.evidence, "demo-co", "01", exam)); err != nil {
		t.Fatal(err)
	}
	f.writeEvidence("01", "receipt-00000000.md", "- **Commit:** "+f.head+" on main\n"+strings.Repeat("x", MaxArchivo))
	for i := 1; i < 100; i++ {
		f.writeEvidence("02", fmt.Sprintf("receipt-%08d.md", i), "# No commit")
	}
	rows := f.snapshot().Evidence.Value
	if len(rows) != 100 {
		t.Fatalf("receipt count = %d, want 100", len(rows))
	}
	expectPanelText(t, rows[0].SHA, "", "<evidence>/demo-co/01/receipt-00000000.md#Commit")
	expectPanelText(t, rows[1].SHA, f.head, label+"#Commit")
	expectPanelText(t, rows[1].Verdict, "", "<evidence>/demo-co/01/"+exam)
	if got := rows[99].Path.Source; got != "<evidence>/demo-co/02/receipt-00000098.md" {
		t.Errorf("last retained receipt = %q", got)
	}
}

func TestBoundedOwnerRejectsSymlinksAndOversizedFiles(t *testing.T) {
	f := newSourceFixture(t)
	ownerRecord := `{"owner":"Rosa"}`
	writeSnapshotFixture(t, f.root, map[string]string{
		"tickets/01.md": approvedTicket("Rosa"),
		"outside.json":  ownerRecord,
	})
	configPath := filepath.Join(f.root, ".orq", "config.json")
	if err := os.Symlink(filepath.Join(f.root, "outside.json"), configPath); err != nil {
		t.Fatal(err)
	}
	expectPanelText(t, f.snapshot().Backlog.Items.Value[0].Status, "stale", "tickets/01.md#Status (revision)")
	if err := os.Remove(configPath); err != nil {
		t.Fatal(err)
	}
	writeSnapshotFixture(t, f.root, map[string]string{".orq/config.json": ownerRecord + strings.Repeat(" ", MaxArchivo)})
	expectPanelText(t, f.snapshot().Backlog.Items.Value[0].Status, "stale", "tickets/01.md#Status (revision)")
}
