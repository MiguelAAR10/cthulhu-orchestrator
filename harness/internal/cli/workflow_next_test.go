package cli

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestWorkflowNext(t *testing.T) {
	t.Setenv("ORQ_NOMBRE", "orq2")
	t.Setenv("ORQ_ROL", "")
	root := t.TempDir()
	t.Chdir(root)
	t.Setenv("ORQ_ROOT", "")
	for _, args := range [][]string{{"init", "-q"}, {"-c", "user.name=Test", "-c", "user.email=test@example.org", "commit", "--allow-empty", "-qm", "start"}} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("%s %v", out, err)
		}
	}
	out, errs, code := run(t, "workflow", "next")
	if code != 0 || strings.TrimSpace(out) != `{"next":null,"blocked":[]}` {
		t.Fatal(code, out, errs)
	}
	if _, _, code := run(t, "workflow", "next", "extra"); code != 2 {
		t.Fatal(code)
	}
	if files, err := os.ReadDir(root); err != nil || len(files) != 1 || files[0].Name() != ".git" {
		t.Fatal(files, err)
	}
}
