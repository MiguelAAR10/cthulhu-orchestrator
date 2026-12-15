package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"orq/internal/diario"
	"orq/internal/gitx"
)

func TestDeliveryExamRecordVerdict(t *testing.T) {
	dir := t.TempDir()
	d := delivery{
		DeliverOptions: DeliverOptions{SHA: strings.Repeat("a", 40), Evidence: dir, Timeout: time.Second},
		ctx:            context.Background(), authority: dir, number: "01",
	}
	git := func(args ...string) string {
		t.Helper()
		out, err := gitx.Principal(d.ctx, dir, args...)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	git("init", "-q")
	git("config", "user.name", "exam")
	git("config", "user.email", "exam@example.invalid")
	examHash := digest([]byte("exam source"))
	seal := "docs/deliveries/01/exam.sha256"
	for name, content := range map[string]string{
		seal:                             examHash + "  exam.sh\n",
		"docs/deliveries/exam.sha256":    examHash + "  exam.sh\n",
		"docs/deliveries/02/exam.sha256": "",
	} {
		if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		git("add", name)
	}
	git("commit", "-qm", "sealed")
	d.baseSHA = git("rev-parse", "HEAD")
	if err := os.WriteFile(filepath.Join(dir, seal), []byte(strings.Repeat("b", 64)), 0o644); err != nil {
		t.Fatal(err)
	}
	assert := func(guards []*deliveryGuard, want string) {
		t.Helper()
		got := ""
		if len(guards) > 0 {
			got = guards[0].name
		}
		if got != want {
			t.Fatalf("exam guard = %q, want %q", got, want)
		}
	}
	assert(d.examGuards(), "exam-missing")
	d.fix = true
	assert(d.examGuards(), "")
	d.fix = false
	for _, tt := range []struct{ sha, code, hash, want string }{
		{d.SHA, "0", examHash, ""},
		{d.SHA, "0", strings.Repeat("b", 64), "exam-hash"},
		{d.SHA, "0", "short", "exam-hash"},
		{d.SHA, "1", examHash, "exam-failed"},
		{d.SHA, "-1", examHash, "exam-failed"},
		{d.SHA, "null", examHash, "exam-failed"},
		{d.SHA, "invalid", examHash, "exam-failed"},
		{strings.Repeat("0", 40), "0", examHash, "exam-other-sha"},
	} {
		raw := fmt.Sprintf(`{"sha":%q,"exit_code":%s,"exam_sha256":%q,"base":%q,"clone":"/clone","command":["bash",".exam.sh","/clone"]}`, tt.sha, tt.code, tt.hash, d.baseSHA)
		if err := os.WriteFile(d.artifact("exam", ".json"), []byte(raw), 0o644); err != nil {
			t.Fatal(err)
		}
		assert(d.examGuards(), tt.want)
	}
	for _, number := range []string{"", "02"} {
		d.number = number
		if d.trustedExamHash(examHash) {
			t.Errorf("trusted the exam hash with an empty seal or ticket number %q", number)
		}
	}
}

func TestDeliveryIntentUsesSHA(t *testing.T) {
	d := delivery{
		DeliverOptions: DeliverOptions{Branch: "feat/demo", SHA: strings.Repeat("a", 40)},
		root:           t.TempDir(), baseSHA: strings.Repeat("b", 40), revision: strings.Repeat("c", 64),
		pr: 7, reviewHash: strings.Repeat("d", 64),
	}
	write := func(kind, step, branch, sha string, pr int) {
		t.Helper()
		data := d.journalData()
		data["branch"], data["sha"], data["pr"], data["review"] = branch, sha, pr, d.reviewHash
		if err := diario.Anotar(d.journalPath(), diario.Evento{Tipo: kind, Paso: step, Datos: data}); err != nil {
			t.Fatal(err)
		}
	}
	write("entrega", "refused", d.Branch, d.SHA, 8)
	write("review", "merge_requested", d.Branch, d.SHA, 9)
	write("entrega", "merge_requested", d.Branch, d.baseSHA, 11)
	if got, err := d.mergeIntent(); err != nil || got != nil {
		t.Fatalf("unrelated journal events yielded an intent: %+v, %v", got, err)
	}
	write("entrega", "merge_requested", "feat/other", d.SHA, d.pr)
	write("entrega", "unknown", d.Branch, d.SHA, 12)
	got, err := d.mergeIntent()
	want := mergeIntentRecord{d.baseSHA, d.revision, d.reviewHash, d.pr}
	if err != nil || got == nil || *got != want {
		t.Fatalf("pending intent = %+v, %v, want %+v", got, err, want)
	}
}

func TestDeliveryPRStates(t *testing.T) {
	dir := t.TempDir()
	script := `#!/bin/sh
printf '%s\n' "$*" >> "$DELIVERY_GH_LOG"
printf '%s' "$DELIVERY_GH_REPLY"
exit "$DELIVERY_GH_STATUS"
`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(dir, "gh.log")
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	t.Setenv("DELIVERY_GH_LOG", log)
	d := delivery{DeliverOptions: DeliverOptions{
		Repo: "exam/demo", Branch: "feat/demo", Base: "main", Timeout: time.Second,
	}, ctx: context.Background(), root: dir}
	for _, tt := range []struct {
		reply, status string
		open, refuse  bool
	}{
		{`[]`, "0", false, false},
		{`[{"number":7,"state":"OPEN"}]`, "0", true, false},
		{`[{"number":7,"state":"OPEN"}]`, "1", false, true},
		{`[{"number":7,"state":"CLOSED"}]`, "0", false, true},
		{`[{"number":7,"state":"MERGED"}]`, "0", false, true},
		{`[{"number":7,"state":"OPEN"},{"number":8,"state":"CLOSED"}]`, "0", false, true},
		{`[{"number":0,"state":"OPEN"}]`, "0", false, true},
		{`null`, "0", false, true},
		{`invalid`, "0", false, true},
	} {
		t.Setenv("DELIVERY_GH_REPLY", tt.reply)
		t.Setenv("DELIVERY_GH_STATUS", tt.status)
		got, g := d.findPR()
		if got != tt.open || (g != nil) != tt.refuse || g != nil && g.name != "pr-state" {
			t.Errorf("PR list %q, exit %s yielded open=%t, guard=%+v", tt.reply, tt.status, got, g)
		}
	}
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	want := "pr list --repo exam/demo --head feat/demo --base main --state all --json number,state,headRefOid"
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 9 {
		t.Fatalf("expected nine reads, got %q", lines)
	}
	for _, line := range lines {
		if line != want {
			t.Fatalf("PR listing arguments = %q, want %q", line, want)
		}
	}
}
