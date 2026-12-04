package cli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"orq/internal/sandbox"
)

func TestRunUso(t *testing.T) {
	t.Setenv("ORQ_NOMBRE", "orq2")
	var out, errs bytes.Buffer
	if got := Run([]string{"run"}, nil, &out, &errs); got != 2 || !strings.Contains(errs.String(), "orq2 run --ticket") {
		t.Fatalf("exit %d, stderr %q", got, errs.String())
	}
}

func TestRunBoxUsaLaCajaDelBuilder(t *testing.T) {
	t.Setenv("ORQ_NOMBRE", "orq2")
	if err := sandbox.Disponible(); err != nil {
		t.Skipf("requires host bwrap: %v", err)
	}
	root := t.TempDir()
	t.Chdir(root)
	t.Setenv("CTHULHU_ESTADO", t.TempDir())
	t.Setenv("HOME", filepath.Join(t.TempDir(), "owner"))
	t.Setenv("ORQ_LIMITS", filepath.Join(root, "limits.json"))
	write := func(path, body string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(root, "limits.json"), `{"min_free_gb":{"/":1},"state_max_age_hours":24,"scratch":{"paths":["/tmp"],"quota_gb":1,"critical_free_gb":1}}`)
	write(filepath.Join(root, ".orq", "config.json"), `{"recursos":{"ram_por_agente_gb":0.01,"reserva_ram_gb":0,"cpu_por_agente":0.01,"reserva_cpus":0,"carga_max":100}}`)
	owner := filepath.Join(os.Getenv("HOME"), ".codex", "owner")
	write(owner, "owner\n")
	wt := filepath.Join(root, "worktree")
	git := func(args ...string) {
		t.Helper()
		if raw, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, raw)
		}
	}
	git("init", "-q", "-b", "main")
	git("-c", "user.name=Builder", "-c", "user.email=builder@example.invalid", "commit", "--allow-empty", "-m", "initial")
	git("worktree", "add", "-b", "feat/box", wt)
	log := filepath.Join(root, "run.log")
	var out, errs bytes.Buffer
	args := []string{"run", "--ticket", "01", "--attempt", "1", "--role", "scout", "--provider", "agy", "--worktree", wt, "--log", log, "--box", "--", "sh", "-c",
		`test "$(pwd)" = "$1" && ! test -e "$2" && ! (echo changed > "$2") && echo boxed > result`, "sh", wt, owner}
	if got := Run(args, nil, &out, &errs); got != 0 {
		t.Fatalf("exit %d, stdout %q, stderr %q", got, out.String(), errs.String())
	}
	if got, err := os.ReadFile(filepath.Join(wt, "result")); err != nil || string(got) != "boxed\n" {
		t.Fatalf("worktree result %q: %v", got, err)
	}
	if got, err := os.ReadFile(owner); err != nil || string(got) != "owner\n" {
		t.Fatalf("Owner file %q: %v", got, err)
	}
}
