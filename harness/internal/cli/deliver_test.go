package cli

import (
	"bytes"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"orq/internal/ticket"
)

const deliveryTicket = "tickets/01-mission-control-tui.md"
const deliveryBranch = "feat/01-demo"
const deliveryChange = "harness/internal/missioncontrol/change.txt"

type deliveryFixture struct {
	t                                                                      *testing.T
	dir, root, remote, evidence, log, base, sha, revision, brief, examHash string
	args                                                                   []string
	original                                                               string
}

func newDeliveryFixture(t *testing.T, change string, editTicket func(string) string) *deliveryFixture {
	t.Helper()
	return deliveryWithCases(t, change, editTicket, "")
}

func deliveryWithCases(t *testing.T, change string, editTicket func(string) string, cases string) *deliveryFixture {
	t.Helper()
	return deliveryWithObservation(t, change, editTicket, cases, "candidate change\n", "test -f "+deliveryChange+" || exit 1\nprintf '%s\\n' '"+originResults+"'\n")
}

func deliveryWithObservation(t *testing.T, change string, editTicket func(string) string, cases, candidate, verifier string) *deliveryFixture {
	t.Helper()
	return deliveryWithNumber(t, "01", change, editTicket, cases, candidate, verifier)
}

func deliveryWithNumber(t *testing.T, number, change string, editTicket func(string) string, cases, candidate, verifier string) *deliveryFixture {
	t.Helper()
	dir := t.TempDir()
	ticketPath := strings.Replace(deliveryTicket, "01", number, 1)
	deliveryDir := filepath.Join("docs/deliveries", number)
	f := &deliveryFixture{
		t: t, dir: dir, root: filepath.Join(dir, "local"),
		remote: filepath.Join(dir, "exam/demo.git"), evidence: filepath.Join(dir, "evidence"),
		log: filepath.Join(dir, "gh.log"), brief: "builder brief\n",
		examHash: fmt.Sprintf("%x", sha256.Sum256([]byte("exam\n"))),
	}
	_, source, _, _ := runtime.Caller(0) // TestMain runs outside the repository.
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(source), "../../..", deliveryTicket))
	if err != nil {
		t.Fatal(err)
	}
	f.original = string(raw)
	contract := f.original
	if editTicket != nil {
		contract = editTicket(contract)
	}
	f.revision = ticket.Revision(contract)
	f.write(filepath.Join(f.root, ticketPath), contract)
	f.write(filepath.Join(f.root, ".orq/config.json"), "{\"owner\":\"Miguel\"}\n")
	f.write(filepath.Join(f.root, deliveryDir, "exam.sha256"), f.examHash+"  exam.sh\n")
	if cases != "" {
		f.write(filepath.Join(f.root, deliveryDir, "business.json"), cases)
		if verifier != "" {
			f.write(filepath.Join(f.root, deliveryDir, "business.sh"), verifier)
		}
	}
	gitT(t, dir, "init", "-q", "--bare", "-b", "main", f.remote)
	gitT(t, f.root, "init", "-q", "-b", "main")
	gitT(t, f.root, "config", "user.name", "exam")
	gitT(t, f.root, "config", "user.email", "exam@example.invalid")
	gitT(t, f.root, "add", ".")
	gitT(t, f.root, "commit", "-qm", "trusted inputs")
	gitT(t, f.root, "remote", "add", "origin", f.remote)
	gitT(t, f.root, "push", "-q", "origin", "main")
	f.base = gitT(t, f.root, "rev-parse", "HEAD")
	gitT(t, f.root, "switch", "-qc", deliveryBranch)
	f.write(filepath.Join(f.root, change), candidate)
	gitT(t, f.root, "add", change)
	gitT(t, f.root, "commit", "-qm", "candidate")
	f.sha = gitT(t, f.root, "rev-parse", "HEAD")
	gitT(t, f.root, "switch", "-q", "main")
	f.write(filepath.Join(dir, "brief.md"), f.brief)
	f.receipt(f.sha, "make ci", "trusted-local")
	f.write(f.log, "")
	f.write(filepath.Join(dir, "bin/gh"), deliveryFakeGH)
	if err := os.Chmod(filepath.Join(dir, "bin/gh"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", filepath.Join(dir, "bin")+":"+os.Getenv("PATH"))
	t.Setenv("ORQ_NOMBRE", "orq2")
	t.Setenv("ORQ_ROL", "")
	t.Setenv("DELIVERY_DIR", dir)
	t.Setenv("DELIVERY_REMOTE", f.remote)
	t.Chdir(f.root)
	f.args = []string{"deliver", "--repo", "exam/demo", "--ticket", ticketPath,
		"--branch", deliveryBranch, "--base", "main", "--sha", f.sha,
		"--receipt", filepath.Join(dir, "receipt.md"), "--brief", filepath.Join(dir, "brief.md"),
		"--evidence", f.evidence, "--timeout", "1s", "--poll", "1ms"}
	return f
}

const deliveryFakeGH = `#!/bin/sh
set -eu
echo "$*" >> "$DELIVERY_DIR/gh.log"
case "$1 $2" in
"api repos/exam/demo") echo "${GH_PUSH:-true}";;
"api repos/exam/demo/branches/main/protection")
  if [ -n "${GH_PROTECTION:-}" ]; then echo "$GH_PROTECTION"
  else echo '{"required_status_checks":{"strict":true,"contexts":["ci"]},"enforce_admins":{"enabled":true},"allow_force_pushes":{"enabled":false}}'; fi;;
"pr list") cat "$DELIVERY_DIR/pr" 2>/dev/null || echo '[]';;
"pr create")
  oid=$(git --git-dir="$DELIVERY_REMOTE" rev-parse refs/heads/feat/01-demo)
  echo "$oid" > "$DELIVERY_DIR/head"
  printf '[{"number":7,"state":"OPEN","headRefOid":"%s"}]\n' "$oid" > "$DELIVERY_DIR/pr"
  if [ -n "${GH_CREATE_HANG:-}" ]; then exec sleep 20; fi
  echo https://example.invalid/pull/7;;
"pr edit") ;;
"pr view")
  case "$*" in
  *statusCheckRollup*)
    checks=${GH_CHECKS:-}
    if [ -z "$checks" ]; then checks='[{"name":"ci","status":"COMPLETED","conclusion":"SUCCESS"}]'; fi
    printf '{"headRefOid":"%s","mergeStateStatus":"%s","statusCheckRollup":%s}\n' "${GH_HEAD:-$(cat "$DELIVERY_DIR/head")}" "${GH_MERGEABLE:-CLEAN}" "$checks";;
  *) printf '{"state":"%s","mergeCommit":null}\n' "$(cat "$DELIVERY_DIR/state" 2>/dev/null || echo OPEN)";;
  esac;;
"pr merge")
  if [ -z "${GH_NOOP:-}" ]; then
    git --git-dir="$DELIVERY_REMOTE" update-ref refs/heads/main "$8"
    echo MERGED > "$DELIVERY_DIR/state"
  fi
  if [ -n "${GH_HANG:-}" ]; then exec sleep 20; fi;;
*) exit 1;;
esac
`

func (f *deliveryFixture) write(name, content string) {
	f.t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(content), 0o644); err != nil {
		f.t.Fatal(err)
	}
}

func (f *deliveryFixture) receipt(sha, command, mode string) {
	content := fmt.Sprintf("- **Commit:** `%s` on `%s`\n- **Verify command:** `%s`\n- **Builder brief:** sha256 `%x`\n", sha, deliveryBranch, command, sha256.Sum256([]byte(f.brief)))
	if mode != "" {
		content += "- **Mode:** " + mode + "\n"
	}
	f.write(filepath.Join(f.dir, "receipt.md"), content)
}

func (f *deliveryFixture) evidenceFile(kind, ext string) string {
	return filepath.Join(f.evidence, kind+"-"+f.sha[:8]+ext)
}

func (f *deliveryFixture) exam(sha string, status any, digest string) {
	record := map[string]any{"sha": sha, "base": f.base, "exit_code": status, "exam_sha256": digest, "box": "bwrap", "clone": f.root, "command": []string{"bash", ".exam.sh", f.root}}
	if status == nil {
		delete(record, "exit_code")
	}
	raw, err := json.Marshal(record)
	if err != nil {
		f.t.Fatal(err)
	}
	f.write(f.evidenceFile("exam", ".json"), string(raw))
}

func (f *deliveryFixture) review(sha, base, revision, verdict string) {
	f.write(f.evidenceFile("review", ".md"), fmt.Sprintf("Commit: %s\nBase: %s\nTicket revision: %s\nVerdict: %s\n", sha, base, revision, verdict))
}

func (f *deliveryFixture) ready() {
	f.exam(f.sha, 0, f.examHash)
	f.review(f.sha, f.base, f.revision, "accept")
}

func (f *deliveryFixture) call(code int, prefix string, args ...string) string {
	f.t.Helper()
	var out bytes.Buffer
	got := Run(append(append([]string{}, f.args...), args...), nil, &out, &out)
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	last := lines[len(lines)-1]
	if got != code || !strings.HasPrefix(last, prefix) || strings.Contains(out.String(), "deployed") {
		f.t.Fatalf("exit %d, want %d, final prefix %q, output:\n%s", got, code, prefix, out.String())
	}
	return last
}

func (f *deliveryFixture) calls(prefix string) int {
	f.t.Helper()
	data, err := os.ReadFile(f.log)
	if err != nil {
		f.t.Fatal(err)
	}
	n := 0
	for _, line := range strings.Split(string(data), "\n") {
		if line != "" && strings.HasPrefix(line, prefix) {
			n++
		}
	}
	return n
}

func TestDeliverUsageAndOrq2Only(t *testing.T) {
	t.Setenv("ORQ_NOMBRE", "orq2")
	t.Setenv("ORQ_ROL", "")
	var out bytes.Buffer
	if code := Run(nil, nil, &out, &out); code != 1 || !strings.Contains(out.String(), "orq2 deliver --repo") {
		t.Errorf("orq2 usage omitted deliver (exit %d)", code)
	}
	out.Reset()
	if code := Run([]string{"deliver"}, nil, &out, &out); code != 2 || !strings.Contains(out.String(), "orq2 deliver --repo") {
		t.Errorf("missing flags should yield usage and exit 2, got %d", code)
	}
	t.Setenv("ORQ_NOMBRE", "orq")
	out.Reset()
	if code := Run([]string{"deliver"}, nil, &out, &out); code != 1 || strings.Contains(out.String(), "orq2 deliver") {
		t.Errorf("deliver must be unavailable in orq: exit %d", code)
	}
}

func TestDeliverRefusesLinkedWorktree(t *testing.T) {
	f := newDeliveryFixture(t, deliveryChange, nil)
	linked := filepath.Join(f.dir, "linked")
	gitT(t, f.root, "worktree", "add", "--detach", linked, f.base)
	t.Chdir(linked)
	f.call(1, "refused worktree:")
}

func TestDeliverFetchesFromCloneOnly(t *testing.T) {
	f := newDeliveryFixture(t, deliveryChange, nil)
	clone := filepath.Join(f.dir, "clone")
	gitT(t, f.dir, "clone", "-q", "--branch", deliveryBranch, f.root, clone)
	gitT(t, f.root, "branch", "-D", deliveryBranch)
	gitLog := filepath.Join(f.dir, "git.log")
	gitShim := filepath.Join(f.dir, "bin/git")
	f.write(gitShim, `#!/bin/sh
printf '%s|%s\n' "$PWD" "$*" >> "$DELIVERY_GIT_LOG"
PATH="$DELIVERY_ORIGINAL_PATH" exec git "$@"
`)
	if err := os.Chmod(gitShim, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DELIVERY_GIT_LOG", gitLog)
	t.Setenv("DELIVERY_ORIGINAL_PATH", strings.SplitN(os.Getenv("PATH"), ":", 2)[1])
	f.call(0, "published "+f.sha, "--from", clone)
	calls, err := os.ReadFile(gitLog)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(calls), "fetch ") || strings.Contains(string(calls), clone+"|") || strings.Contains(string(calls), "-C "+clone) {
		t.Fatalf("expected a fetch from the main checkout, got:\n%s", calls)
	}
	if got := gitT(t, f.root, "rev-parse", "refs/heads/"+deliveryBranch); got != f.sha {
		t.Fatalf("fetched %s, want %s", got, f.sha)
	}
	if got := gitT(t, clone, "status", "--porcelain"); got != "" {
		t.Fatalf("builder clone changed: %q", got)
	}
}

func TestDeliverAdmissionGuards(t *testing.T) {
	f := newDeliveryFixture(t, deliveryChange, nil)
	f.call(1, "refused repo:", "--repo", "other/name")
	f.receipt(strings.Repeat("0", 40), "make ci", "trusted-local")
	f.call(1, "refused sha:")
	if n := f.calls(""); n != 0 {
		t.Fatalf("gh was called before repo/SHA guards passed")
	}
	f.receipt(f.sha, "make ci", "trusted-local")
	t.Setenv("GH_PUSH", "false")
	f.call(1, "refused gh-account:")
	t.Setenv("GH_PUSH", "true")
	f.receipt(f.sha, "go test ./...", "trusted-local")
	f.call(1, "refused verify-command:")
	f.receipt(f.sha, "make ci", "trusted-local")
	f.write(filepath.Join(f.dir, "brief.md"), "different")
	f.call(1, "refused brief-sha:")
	if f.calls("pr ") != 0 {
		t.Fatal("admission failure reached PR operations")
	}
	if _, err := os.Stat(f.evidence); !os.IsNotExist(err) {
		t.Fatalf("evidence written before admission: %v", err)
	}
}

func TestDeliverRefusesReceiptWithoutMode(t *testing.T) {
	f := newDeliveryFixture(t, deliveryChange, nil)
	f.receipt(f.sha, "make ci", "")
	f.call(1, "refused mode:")
}

func TestDeliverRefusesOutsideZone(t *testing.T) {
	f := newDeliveryFixture(t, "outside.txt", nil)
	f.call(1, "refused scope: outside.txt")
}

func TestDeliverUsesRemoteHistory(t *testing.T) {
	for _, mechanism := range []string{"replace-ref", "grafts", "commit-graph", "shallow"} {
		t.Run(mechanism, func(t *testing.T) {
			t.Run("integration", func(t *testing.T) {
				f := newDeliveryFixture(t, deliveryChange, nil)
				f.setHistoryMetadata(mechanism, f.base, f.sha)
				want := "refused exam-missing:"
				if mechanism == "shallow" {
					want = "refused shallow:"
				}
				f.call(1, want, "--merge")
				if f.calls("pr merge ") != 0 || gitT(t, f.dir, "--git-dir="+f.remote, "rev-parse", "main") != f.base {
					t.Fatal("delivery changed the remote base")
				}
			})
			t.Run("scope", func(t *testing.T) {
				f := newDeliveryFixture(t, "Makefile", nil)
				tmp := t.TempDir()
				t.Setenv("TMPDIR", tmp)
				// The base's sibling change has the same tree as the candidate.
				// Only the real merge base reveals the candidate's Makefile change.
				base := gitT(t, f.root, "commit-tree", f.sha+"^{tree}", "-p", f.base, "-m", "upstream change")
				gitT(t, f.root, "update-ref", "refs/heads/main", base)
				gitT(t, f.root, "push", "-q", "origin", "main")
				f.setHistoryMetadata(mechanism, f.sha, base)
				want := "refused protected-path: Makefile"
				if mechanism == "shallow" {
					want = "refused shallow:"
				}
				f.call(1, want)
				if f.calls("pr ") != 0 || gitT(t, f.dir, "--git-dir="+f.remote, "branch", "--list", deliveryBranch) != "" {
					t.Fatal("a protected path reached publication")
				}
				if _, err := os.Stat(f.evidence); !os.IsNotExist(err) {
					t.Fatalf("evidence written for a protected path: %v", err)
				}
				if entries, err := os.ReadDir(tmp); err != nil || len(entries) != 0 {
					t.Fatalf("private history remains after refusal: %v (%v)", entries, err)
				}
			})
		})
	}
}

func (f *deliveryFixture) setHistoryMetadata(kind, commit, parent string) {
	f.t.Helper()
	switch kind {
	case "replace-ref":
		gitT(f.t, f.root, "replace", "--graft", commit, parent)
	case "grafts":
		f.write(filepath.Join(f.root, ".git/info/grafts"), commit+" "+parent+"\n")
	case "commit-graph":
		f.writeCommitGraph(commit, parent)
	case "shallow":
		f.write(filepath.Join(f.root, ".git/shallow"), commit+"\n")
	}
}

func (f *deliveryFixture) writeCommitGraph(commit, parent string) {
	f.t.Helper()
	gitT(f.t, f.root, "-c", "commitGraph.generationVersion=1", "commit-graph", "write", "--reachable")
	name := filepath.Join(f.root, ".git/objects/info/commit-graph")
	graph, err := os.ReadFile(name)
	if err != nil {
		f.t.Fatal(err)
	}
	chunks := map[string]int{}
	for i := 8; i < 8+12*int(graph[6]); i += 12 {
		chunks[string(graph[i:i+4])] = int(binary.BigEndian.Uint64(graph[i+4 : i+12]))
	}
	position := func(sha string) int {
		id, err := hex.DecodeString(sha)
		if err != nil {
			f.t.Fatal(err)
		}
		oids := graph[chunks["OIDL"]:chunks["CDAT"]]
		for i := 0; i < len(oids); i += sha1.Size {
			if bytes.Equal(oids[i:i+sha1.Size], id) {
				return i / sha1.Size
			}
		}
		f.t.Fatalf("commit %s missing from graph", sha)
		return 0
	}
	const noParent = 0x70000000
	parentPosition := position(parent)
	parentData := chunks["CDAT"] + (sha1.Size+16)*parentPosition + sha1.Size
	commitData := chunks["CDAT"] + (sha1.Size+16)*position(commit) + sha1.Size
	// Keep the fixture acyclic when the stored parent is a child of the commit.
	if binary.BigEndian.Uint32(graph[parentData:]) == uint32(position(commit)) {
		binary.BigEndian.PutUint32(graph[parentData:], noParent)
		binary.BigEndian.PutUint32(graph[parentData+8:], 1<<2)
	}
	binary.BigEndian.PutUint32(graph[commitData:], uint32(parentPosition))
	generation := binary.BigEndian.Uint32(graph[parentData+8:]) >> 2
	binary.BigEndian.PutUint32(graph[commitData+8:], (generation+1)<<2)
	digest := sha1.Sum(graph[:len(graph)-sha1.Size])
	copy(graph[len(graph)-sha1.Size:], digest[:])
	if err := os.Remove(name); err != nil {
		f.t.Fatal(err)
	}
	f.write(name, string(graph))
	if got := gitT(f.t, f.root, "-c", "core.commitGraph=true", "rev-list", "--parents", "-1", commit); got != commit+" "+parent {
		f.t.Fatalf("commit graph returns %q, want %s %s", got, commit, parent)
	}
}

func TestDeliverPublishesUnpublishedCandidateFromPrivateHistory(t *testing.T) {
	f := newDeliveryFixture(t, deliveryChange, nil)
	gitT(t, f.root, "remote", "set-url", "origin", "../exam/demo.git")
	gitT(t, f.root, "repack", "-ad")
	gitT(t, f.root, "--git-dir="+f.remote, "repack", "-ad")
	if refs := gitT(t, f.dir, "--git-dir="+f.remote, "branch", "--list", deliveryBranch); refs != "" {
		t.Fatalf("unexpected prepublished branch %q", refs)
	}
	gitLog := filepath.Join(f.dir, "git.log")
	gitShim := filepath.Join(f.dir, "bin/git")
	f.write(gitShim, `#!/bin/sh
printf '%s|%s\n' "$PWD" "$*" >> "$DELIVERY_GIT_LOG"
PATH="$DELIVERY_ORIGINAL_PATH" exec git "$@"
`)
	if err := os.Chmod(gitShim, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DELIVERY_GIT_LOG", gitLog)
	t.Setenv("DELIVERY_ORIGINAL_PATH", strings.SplitN(os.Getenv("PATH"), ":", 2)[1])
	// A checkout-local TMPDIR must not put either store inside the worktree.
	t.Setenv("TMPDIR", f.root)

	f.call(0, "published "+f.sha)
	if got := gitT(t, f.dir, "--git-dir="+f.remote, "rev-parse", "refs/heads/"+deliveryBranch); got != f.sha {
		t.Fatalf("published %s, want %s", got, f.sha)
	}
	raw, err := os.ReadFile(gitLog)
	if err != nil {
		t.Fatal(err)
	}
	var scopeDir, remoteDir string
	pushed := false
	for line := range strings.SplitSeq(string(raw), "\n") {
		dir, args, _ := strings.Cut(line, "|")
		switch {
		case strings.Contains(args, " diff "):
			if pushed {
				t.Fatal("scope guard ran after push")
			}
			scopeDir = dir
		case strings.Contains(args, " push "):
			pushed = true
		case pushed && strings.Contains(args, " fetch ") && strings.Contains(args, "refs/heads/"+deliveryBranch):
			remoteDir = dir
		}
	}
	if scopeDir == "" || remoteDir == "" || scopeDir == remoteDir {
		t.Fatalf("wanted distinct stores before and after publication, got %q and %q", scopeDir, remoteDir)
	}
	for _, dir := range []string{scopeDir, remoteDir} {
		if dir == f.root || strings.HasPrefix(dir, f.root+string(filepath.Separator)) {
			t.Fatalf("history store inside checkout: %s", dir)
		}
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			t.Fatalf("private store remains after delivery: %s (%v)", dir, err)
		}
	}
}

func TestDeliverZonesComeFromBaseTicket(t *testing.T) {
	f := newDeliveryFixture(t, deliveryChange, func(raw string) string {
		return strings.Split(raw, "## Status")[0] + "## Status\ndraft\n"
	})
	gitT(t, f.root, "switch", "-q", deliveryBranch)
	f.write(filepath.Join(f.root, deliveryTicket), f.original)
	gitT(t, f.root, "add", deliveryTicket)
	gitT(t, f.root, "commit", "-qm", "candidate claims approval")
	f.sha = gitT(t, f.root, "rev-parse", "HEAD")
	gitT(t, f.root, "switch", "-q", "main")
	f.write(filepath.Join(f.root, deliveryTicket), f.original)
	f.receipt(f.sha, "make ci", "trusted-local")
	f.call(1, "refused ticket-not-ready:", "--sha", f.sha)
}

func TestDeliverZoneFlagOnlyNarrows(t *testing.T) {
	f := newDeliveryFixture(t, deliveryChange, nil)
	f.call(1, "refused zone-widens: harness/internal", "--zone", "harness/internal")
	f.call(1, "refused scope: "+deliveryChange, "--zone", "harness/cmd/cthulhu")
	f.call(0, "published "+f.sha, "--zone", "harness/internal/missioncontrol")
}

func TestDeliverTicketZoneOpensProtectedPath(t *testing.T) {
	f := newDeliveryFixture(t, "Makefile", func(raw string) string {
		raw = strings.Replace(raw, "- Builder zone:", "- Builder zone: `Makefile`,", 1)
		lines := strings.Split(raw, "\n")
		for i, line := range lines {
			if strings.HasPrefix(line, "Approved revision:") {
				lines[i] = "Approved revision: " + ticket.Revision(raw)
			}
		}
		return strings.Join(lines, "\n")
	})
	f.call(0, "published "+f.sha)
}

func TestDeliverChecksAndMerge(t *testing.T) {
	f := newDeliveryFixture(t, deliveryChange, nil)
	wantWaiting := "published " + f.sha + " · waiting: exam-missing, review-missing"
	if got := f.call(0, "published "+f.sha); got != wantWaiting {
		t.Fatalf("waiting line = %q, want %q", got, wantWaiting)
	}
	f.call(1, "refused exam-missing:", "--merge")
	f.exam(f.base, 0, f.examHash)
	f.call(1, "refused exam-other-sha:", "--merge")
	f.exam(f.sha, nil, f.examHash)
	f.call(1, "refused exam-failed:", "--merge")
	f.exam(f.sha, 0, strings.Repeat("0", 64))
	f.call(1, "refused exam-hash:", "--merge")
	f.ready()
	t.Setenv("GH_PROTECTION", "{}")
	f.call(1, "refused branch-unprotected:", "--merge")
	t.Setenv("GH_PROTECTION", "")
	t.Setenv("GH_CHECKS", `[{"name":"lint","status":"COMPLETED","conclusion":"SUCCESS"}]`)
	f.call(1, "refused ci-not-green: ci", "--merge")
	t.Setenv("GH_CHECKS", "")
	t.Setenv("GH_HEAD", f.base)
	f.call(1, "refused ci-other-sha:", "--merge")
	t.Setenv("GH_HEAD", "")
	t.Setenv("GH_MERGEABLE", "BEHIND")
	f.call(1, "refused not-mergeable:", "--merge")
	t.Setenv("GH_MERGEABLE", "")
	f.review(f.sha, f.base, f.revision, "reject")
	f.call(1, "refused review-not-accept:", "--merge")
	f.ready()
	f.call(0, "ready "+f.sha)
	if f.calls("pr create ") != 1 || f.calls("pr merge ") != 0 || f.calls("pr edit 7 ") == 0 {
		t.Fatal("preparation must create one PR, update it on repeat, and request no merge")
	}
	f.call(0, "integrated "+f.sha, "--merge")
	f.call(0, "integrated "+f.sha+" · already integrated", "--merge")
	if f.calls("pr merge 7 --repo exam/demo --merge --match-head-commit "+f.sha) != 1 {
		t.Fatal("expected one merge request for the exact head")
	}
	record, err := os.ReadFile(f.evidenceFile("integrated", ".txt"))
	if err != nil || !strings.HasPrefix(string(record), "integrated "+f.sha+" base "+f.base+" ticket "+f.revision+" review ") {
		t.Fatalf("invalid integration record %q: %v", record, err)
	}
}

func TestDeliverFixHasNoExam(t *testing.T) {
	f := newDeliveryFixture(t, deliveryChange, func(string) string {
		raw := "# Ticket 01 · Fix a display\n\n" +
			"## Type and value\nClass: idea\nType: fix\nLanguage: en\nValue: The Owner can read the display.\n\n" +
			"## Implementation criteria\n- Builder zone: `harness/internal/missioncontrol/**`.\n\n" +
			"## Acceptance criterion\nGiven a display, when opened, then it renders `Ready`.\n\n" +
			"## Ceremony\nfix: one file, criteria 1–5 hold.\nRisk: none\n\n" +
			"## Greenfield or brownfield\nbrownfield: an existing display.\n"
		return raw + "\n## Status\napproved\nApproved by: Miguel, 2026-12-03\nApproved revision: " + ticket.Revision(raw) + "\n"
	})
	f.review(f.sha, f.base, f.revision, "accept")
	f.call(0, "ready "+f.sha)
	f.call(0, "integrated "+f.sha, "--merge")
}

func TestDeliverRefusesMovedBase(t *testing.T) {
	f := newDeliveryFixture(t, deliveryChange, nil)
	f.ready()
	f.write(filepath.Join(f.root, "upstream.txt"), "other change")
	gitT(t, f.root, "add", "upstream.txt")
	gitT(t, f.root, "commit", "-qm", "upstream")
	gitT(t, f.root, "push", "-q", "origin", "main")
	f.call(1, "refused base-moved:", "--merge")
}

func TestDeliverReconcilesUncertainCreate(t *testing.T) {
	f := newDeliveryFixture(t, deliveryChange, nil)
	t.Setenv("GH_CREATE_HANG", "1")
	f.call(0, "published "+f.sha)
	f.call(0, "published "+f.sha)
	if f.calls("pr create ") != 1 || f.calls("pr edit 7 ") != 1 {
		t.Fatal("a timed-out create should use the existing PR on repeat")
	}
}

func TestDeliverUncertainMergeIsNeverRepeated(t *testing.T) {
	f := newDeliveryFixture(t, deliveryChange, nil)
	f.ready()
	t.Setenv("GH_HANG", "1")
	t.Setenv("GH_NOOP", "1")
	f.call(3, "unknown merge-state: pr 7 "+f.sha, "--merge")
	t.Setenv("GH_HANG", "")
	f.call(3, "unknown merge-state: pr 7 "+f.sha, "--merge")
	if f.calls("pr merge ") != 1 {
		t.Fatal("the uncertain merge was requested again")
	}
	gitT(t, f.root, "--git-dir="+f.remote, "update-ref", "refs/heads/main", f.sha)
	f.call(0, "integrated "+f.sha+" · already integrated", "--merge")
}

func TestDeliverSameSHAUnderAnotherBranchKeepsMergeIntent(t *testing.T) {
	for _, tt := range []struct{ name, prs string }{
		{"no PR", `[]`},
		{"open PR", `[{"number":8,"state":"OPEN"}]`},
		{"closed PR", `[{"number":8,"state":"CLOSED"}]`},
		{"merged PR", `[{"number":8,"state":"MERGED"}]`},
		{"unreadable PR list", `invalid`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newDeliveryFixture(t, deliveryChange, nil)
			f.ready()
			t.Setenv("GH_NOOP", "1")
			want := "unknown merge-state: pr 7 " + f.sha
			f.call(3, want, "--merge")
			branch := "feat/01-alias"
			gitT(t, f.root, "branch", branch, f.sha)
			f.write(filepath.Join(f.dir, "pr"), tt.prs)
			f.call(3, want, "--merge", "--branch", branch)
			if f.calls("pr merge ") != 1 || f.calls("pr create ") != 1 || f.calls("pr edit ") != 0 {
				t.Fatal("a prior intent must prevent further PR writes for the same SHA")
			}
			if gitT(t, f.root, "--git-dir="+f.remote, "branch", "--list", branch) != "" {
				t.Fatal("a prior intent must prevent publication under the new branch")
			}
		})
	}
}

func TestDeliverConcurrentRunsMergeOnce(t *testing.T) {
	f := newDeliveryFixture(t, deliveryChange, nil)
	f.ready()
	// El segundo espera a que el primero suelte el candado, por lenta que vaya la máquina.
	f.args = append(f.args, "--timeout", "1m")
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	start := func() *os.Process {
		p, err := os.StartProcess(bin, []string{bin, "-test.run=^TestDeliverChild$", "--"}, &os.ProcAttr{
			Dir: f.root, Env: append(os.Environ(), "DELIVERY_ROOT="+f.root, "DELIVERY_CHILD="+strings.Join(append(f.args, "--merge"), "\n")),
			Files: []*os.File{os.Stdin, os.Stdout, os.Stderr},
		})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	first, second := start(), start()
	for _, p := range []*os.Process{first, second} {
		state, err := p.Wait()
		if err != nil || !state.Success() {
			t.Errorf("delivery subprocess: %v, %v", state, err)
		}
	}
	if f.calls("pr create ") != 1 || f.calls("pr merge ") != 1 {
		t.Fatal("concurrent runs must create one PR and request one merge")
	}
}

func TestDeliverChild(t *testing.T) {
	if args := os.Getenv("DELIVERY_CHILD"); args != "" {
		if err := os.Chdir(os.Getenv("DELIVERY_ROOT")); err != nil {
			t.Fatal(err)
		}
		if code := Run(strings.Split(args, "\n"), nil, os.Stdout, os.Stderr); code != 0 {
			t.Fatalf("deliver exit %d", code)
		}
	}
}

func TestBuilderRunWritesExamRecord(t *testing.T) {
	if os.Getenv("ORQ_SIN_BWRAP") == "1" {
		t.Skip("ORQ_SIN_BWRAP=1")
	}
	f := newDeliveryFixture(t, deliveryChange, nil)
	gitT(t, f.root, "switch", "-q", deliveryBranch)
	exam := filepath.Join(f.root, ".exam.sh")
	script := "echo modified > .exam.sh\nexit 7\n"
	f.write(exam, script)
	var out bytes.Buffer
	code := runBuilder([]string{"run", "--clone", f.root, "--sin-tickets", "--record", f.evidence,
		"--exam", exam, "--base", f.base, "--", "bash", ".exam.sh", f.root}, nil, &out, &out)
	if code != 7 {
		t.Fatalf("expected command exit 7, got %d: %s", code, out.String())
	}
	raw, err := os.ReadFile(f.evidenceFile("exam", ".json"))
	if err != nil {
		t.Fatal(err)
	}
	var record struct {
		SHA      string
		Base     string
		Clone    string
		ExitCode int    `json:"exit_code"`
		ExamHash string `json:"exam_sha256"`
		Box      string
		Command  []string
		Version  string `json:"orq2_version"`
	}
	if err := json.Unmarshal(raw, &record); err != nil {
		t.Fatal(err)
	}
	if record.SHA != f.sha || record.Base != f.base || record.ExitCode != 7 || record.ExamHash != fmt.Sprintf("%x", sha256.Sum256([]byte(script))) ||
		record.Box != "bwrap" || record.Clone != f.root || strings.Join(record.Command, " ") != "bash .exam.sh "+f.root || record.Version != VersionOrq2 {
		t.Fatalf("unexpected exam record: %s", raw)
	}
}

func TestDeliverChecksBusinessEvidenceFromBase(t *testing.T) {
	const action = `[{"tipo":"consultar_inventario","sku":"T"}]`
	const cases = `[{"id":"FR1","expected":` + action + `}]`
	f := deliveryWithCases(t, deliveryChange, nil, cases)
	f.ready()
	// A local edit cannot remove a requirement in the trusted base.
	f.write(filepath.Join(f.root, "docs/deliveries/01/business.json"), "[]")
	f.call(1, "refused business-missing:", "--merge")
	record := func(sha, revision, stock string) {
		results := fmt.Sprintf(`[{"id":"FR1","estado":"completo","acciones":%s,"afirmacion":{"sku":"T","disponible":true},"inventario":%s}]`, action, stock)
		raw, err := json.Marshal(map[string]string{"sha": sha, "revision": revision, "cases_sha256": fmt.Sprintf("%x", sha256.Sum256([]byte(cases))), "results_json": results})
		if err != nil {
			t.Fatal(err)
		}
		f.write(f.evidenceFile("business", ".json"), string(raw))
	}
	const available = `{"sku":"T","stock":1}`
	record(f.base, f.revision, available)
	f.call(1, "refused business-stale:", "--merge")
	record(f.sha, "different", available)
	f.call(1, "refused business-stale:", "--merge")
	record(f.sha, f.revision, "null")
	f.call(1, "refused business-pending:", "--merge")
	record(f.sha, f.revision, `{"sku":"T","stock":0}`)
	f.call(1, "refused business-failed:", "--merge")
	record(f.sha, f.revision, available)
	f.call(1, "refused business-unverified:", "--merge")
	if f.calls("pr merge ") != 0 {
		t.Fatal("no merge expected")
	}
}

func TestDeliverRejectsUnrelatedExam(t *testing.T) {
	f := newDeliveryFixture(t, deliveryChange, nil)
	f.ready()
	for _, tt := range []struct {
		name, base, clone string
		command           []string
		want              string
	}{
		{"wrong base", f.sha, f.root, []string{"bash", ".exam.sh", f.root}, "exam-other-base"},
		{"missing base", "", f.root, []string{"bash", ".exam.sh", f.root}, "exam-other-base"},
		{"missing argument", f.base, f.root, []string{"bash", ".exam.sh"}, "exam-command"},
		{"wrong interpreter", f.base, f.root, []string{"sh", ".exam.sh", f.root}, "exam-command"},
		{"unrelated", f.base, f.root, []string{"true"}, "exam-command"},
		{"absent", f.base, f.root, nil, "exam-command"},
		{"other script", f.base, f.root, []string{"bash", "other/.exam.sh", f.root}, "exam-command"},
		{"extra argument", f.base, f.root, []string{"bash", ".exam.sh", f.root, "--skip"}, "exam-command"},
		{"other checkout", f.base, f.root, []string{"bash", ".exam.sh", f.dir}, "exam-command"},
		{"missing checkout", f.base, "", []string{"bash", ".exam.sh", f.root}, "exam-command"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			sub := *f
			sub.t = t
			raw, err := json.Marshal(map[string]any{"sha": f.sha, "base": tt.base, "exit_code": 0, "exam_sha256": f.examHash, "box": "bwrap", "clone": tt.clone, "command": tt.command})
			if err != nil {
				t.Fatal(err)
			}
			f.write(f.evidenceFile("exam", ".json"), string(raw))
			sub.call(0, "published "+f.sha+" · waiting: "+tt.want)
		})
	}
	f.call(1, "refused exam-command:", "--merge")
	if f.calls("pr merge ") != 0 {
		t.Fatal("merge requested for an unrelated exam")
	}
}

func TestBuilderRejectsExamMismatchBeforeRunning(t *testing.T) {
	f := newDeliveryFixture(t, deliveryChange, nil)
	script := filepath.Join(f.root, ".exam.sh")
	other := filepath.Join(f.root, "other.sh")
	f.write(script, "touch should-not-run\n")
	f.write(other, "exit 0\n")
	for _, tt := range []struct {
		exam string
		cmd  []string
	}{
		{other, []string{"bash", ".exam.sh", f.root}},
		{script, []string{"bash", "-c", "touch should-not-run"}},
		{script, []string{"bash", ".exam.sh"}},
		{script, []string{"sh", ".exam.sh", f.root}},
		{script, []string{"bash", ".exam.sh", f.dir}},
	} {
		var out bytes.Buffer
		args := []string{"run", "--clone", f.root, "--sin-tickets", "--record", f.evidence, "--exam", tt.exam, "--base", f.base, "--"}
		code := runBuilder(append(args, tt.cmd...), nil, &out, &out)
		if code == 0 || !strings.Contains(out.String(), "exam command") {
			t.Errorf("expected exam command refusal, got %d: %s", code, out.String())
		}
	}
	if err := os.Remove(script); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, script); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if code := runBuilder([]string{"run", "--clone", f.root, "--sin-tickets", "--record", f.evidence, "--exam", script, "--base", f.base, "--", "bash", ".exam.sh", f.root}, nil, &out, &out); code == 0 || !strings.Contains(out.String(), "exam command") {
		t.Errorf("expected symlink refusal, got %d: %s", code, out.String())
	}
	for _, path := range []string{filepath.Join(f.root, "should-not-run"), f.evidenceFile("exam", ".json")} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("unexpected effect %s: %v", path, err)
		}
	}
}

func TestBuilderExamUsesSystemBash(t *testing.T) {
	if os.Getenv("ORQ_SIN_BWRAP") == "1" {
		t.Skip("ORQ_SIN_BWRAP=1")
	}
	f := newDeliveryFixture(t, deliveryChange, nil)
	exam := filepath.Join(f.root, ".exam.sh")
	f.write(exam, "exit 9\n")
	t.Setenv("HOME", f.dir)
	if err := os.Symlink("/usr/bin/true", filepath.Join(f.dir, "bin/bash")); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	code := runBuilder([]string{"run", "--clone", f.root, "--sin-tickets", "--record", f.evidence,
		"--exam", exam, "--base", f.base, "--", "bash", ".exam.sh", f.root}, nil, &out, &out)
	if code != 9 {
		t.Fatalf("expected exam exit 9, got %d: %s", code, out.String())
	}
}
