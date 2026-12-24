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
	if err := exec.Command("systemd-run", "--user", "--scope", "--quiet", "true").Run(); err != nil {
		t.Skipf("requires systemd --user, runs never start outside its slice: %v", err)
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
	home := os.Getenv("HOME")
	owner := filepath.Join(home, ".gemini", "config", "owner")
	write(owner, "owner\n")
	protected := filepath.Join(home, ".config", "run-owner", "private")
	write(protected, "private\n")
	profile := sandbox.PerfilAgy(home)
	write(filepath.Join(profile, "antigravity-cli", "state"), "builder\n")
	write(filepath.Join(profile, "config", "state"), "builder\n")
	bin := filepath.Join(home, "tools", "bin")
	agy := filepath.Join(bin, "agy")
	write(agy, `#!/bin/sh
set -e
test "$(pwd)" = "$1" &&
! test -e "$2" &&
! (echo changed > "$3") &&
! test -e "$3" &&
echo boxed > "$HOME/.gemini/antigravity-cli/state" &&
echo boxed > "$HOME/.gemini/config/state" &&
echo boxed > result
`)
	if err := os.Chmod(agy, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	wt := filepath.Join(root, "worktree")
	gitT(t, root, "init", "-q", "-b", "main")
	gitT(t, root, "-c", "user.name=Builder", "-c", "user.email=builder@example.invalid", "commit", "--allow-empty", "-m", "initial")
	gitT(t, root, "worktree", "add", "-b", "feat/box", wt)
	log := filepath.Join(root, "run.log")
	var out, errs bytes.Buffer
	args := []string{"run", "--ticket", "01", "--attempt", "1", "--role", "scout", "--provider", "agy", "--worktree", wt, "--log", log, "--box", "--", "agy", wt, owner, protected}
	if got := Run(args, nil, &out, &errs); got != 0 {
		logged, _ := os.ReadFile(log)
		t.Fatalf("exit %d, stdout %q, stderr %q, log %q", got, out.String(), errs.String(), logged)
	}
	if got, err := os.ReadFile(filepath.Join(wt, "result")); err != nil || string(got) != "boxed\n" {
		t.Fatalf("worktree result %q: %v", got, err)
	}
	for _, dir := range []string{"antigravity-cli", "config"} {
		if got, err := os.ReadFile(filepath.Join(profile, dir, "state")); err != nil || string(got) != "boxed\n" {
			t.Fatalf("builder profile %s: %q: %v", dir, got, err)
		}
	}
	if got, err := os.ReadFile(owner); err != nil || string(got) != "owner\n" {
		t.Fatalf("Owner file %q: %v", got, err)
	}
}

func TestRunHeavyFlags(t *testing.T) {
	base := "--ticket 01 --attempt 1 --role scout --provider codex --worktree dir --log log "
	for _, kind := range []string{"test", "browser", "build"} {
		spec, ok := parseRun(strings.Fields(base + "--heavy " + kind + " --critical -- true"))
		if !ok || !spec.Critical || spec.Heavy != kind {
			t.Fatal(kind)
		}
	}
	for _, bad := range []string{"--critical", "--heavy other", "--heavy="} {
		if _, ok := parseRun(strings.Fields(base + bad + " -- true")); ok {
			t.Fatal(bad)
		}
	}
}
