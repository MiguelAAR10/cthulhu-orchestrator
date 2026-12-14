package cli

import (
	"orq/internal/diario"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestWorkflow(t *testing.T) {
	t.Setenv("ORQ_NOMBRE", "orq2")
	t.Setenv("ORQ_ROOT", "")
	t.Setenv("ORQ_ROL", "")
	root := t.TempDir()
	t.Chdir(root)
	git := func(args ...string) string {
		b, e := exec.Command("git", args...).CombinedOutput()
		if e != nil {
			t.Fatalf("%s %v", b, e)
		}
		return strings.TrimSpace(string(b))
	}
	git("init", "-q")
	git("-c", "user.name=Test", "-c", "user.email=test@example.org", "commit", "--allow-empty", "-qm", "start")
	sha := git("rev-parse", "HEAD")
	rev := strings.Repeat("b", 64)
	write := func(name, s string) {
		if err := os.WriteFile(name, []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("cases", `[{"id":"secret","expected":[]}]`)
	write("results", `[{"id":"secret","estado":"sin_evidencia","acciones":null}]`)
	record, errs, code := run(t, "check", "--business", "cases", "results", "--record", sha, rev)
	if code != 1 {
		t.Fatal(errs)
	}
	write("record", record)
	check := func(want int, args ...string) string {
		out, errs, code := run(t, append([]string{"workflow"}, args...)...)
		if code != want {
			t.Fatalf("%v exit %d %s %s", args, code, out, errs)
		}
		return out
	}
	if !strings.Contains(check(0, "route", "feature", "--risk", "data"), "ADR") {
		t.Fatal("missing obligations")
	}
	if !strings.Contains(check(1, "business", "cases", "record", rev), `"estado":"pendiente"`) {
		t.Fatal("missing case")
	}
	check(2, "business", "cases", "record", strings.Repeat("c", 64))
	git("-c", "user.name=Test", "-c", "user.email=test@example.org", "commit", "--allow-empty", "-qm", "changed")
	check(2, "business", "cases", "record", rev)
	t.Setenv("ORQ_ROOT", filepath.Join(root, "cases"))
	if out := check(2, "route", "meeting"); out != "" {
		t.Fatalf("partial result %q", out)
	}
	t.Setenv("ORQ_ROOT", "")
	t.Setenv("ORQ_ROL", "worker")
	check(1, "route", "meeting")
	journal := filepath.Join(root, ".orq", "diario.jsonl")
	events, err := diario.Leer(journal)
	if err != nil || len(events) != 2 || events[0].Datos["route"] != "slice" || events[1].Datos["pending"] != float64(1) || events[1].Datos["sha"] != sha {
		t.Fatal(events, err)
	}
	raw, _ := os.ReadFile(journal)
	if strings.Contains(string(raw), "secret") {
		t.Fatal("private data")
	}
}
