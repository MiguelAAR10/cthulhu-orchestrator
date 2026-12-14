package cli

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestStudioMissingObligation(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("ORQ_NOMBRE", "orq2")
	t.Setenv("ORQ_ROOT", "")
	t.Setenv("ORQ_ROL", "")
	git := func(args ...string) string {
		b, e := exec.Command("git", args...).CombinedOutput()
		if e != nil {
			t.Fatal(string(b))
		}
		return strings.TrimSpace(string(b))
	}
	git("init", "-q")
	commit := func() {
		git("-c", "user.email=test@example.org", "-c", "user.name=test", "commit", "--allow-empty", "-qm", "test")
	}
	commit()
	sha := git("rev-parse", "HEAD")
	rev := strings.Repeat("a", 64)
	write := func(file, data string) {
		if err := os.WriteFile(file, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("cases", `{"obligaciones":["FR1","FR2"],"casos":[{"id":"private-case","obligacion":"FR1","expected":[]}]}`)
	write("results", `[{"id":"private-case","estado":"completo","acciones":[]}]`)
	check := func(want int, args ...string) string {
		b, e, c := run(t, args...)
		if c != want {
			t.Fatalf("%v: %d %s %s", args, c, b, e)
		}
		return b
	}
	write("record", check(1, "check", "--business", "cases", "results", "--record", sha, rev))
	check(1, "workflow", "business", "cases", "record", rev)
	write("cases", `[{"id":"private-case","expected":[]}]`)
	write("record", check(0, "check", "--business", "cases", "results", "--record", sha, rev))
	check(0, "workflow", "business", "cases", "record", rev)
	page := check(0, "workflow", "studio")
	if !strings.Contains(page, "FR2 · pendiente") || !strings.Contains(page, "Falta evidencia") || strings.Contains(page, "private-case") {
		t.Fatal(page)
	}
	commit()
	if strings.Contains(check(0, "workflow", "studio"), "FR2") {
		t.Fatal("stale report")
	}
}
