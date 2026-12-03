package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"orq/internal/limits"
	"orq/internal/orqdir"
)

// A worker whose cwd is an orq clone (marker in .git, not a linked worktree) counts against max_workers.
func TestCapacidadCuentaWorkersEnClones(t *testing.T) {
	clon := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", clon).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	if err := os.WriteFile(filepath.Join(clon, ".git", orqdir.MarcaClon), []byte(`{"slice":"01"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	// Keep a uniquely named process alive on a pipe. Renaming sleep can break multicall binaries.
	bin := filepath.Join(t.TempDir(), "orqfakewrk")
	if err := os.Symlink("/bin/sh", bin); err != nil {
		t.Fatal(err)
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	cmd := exec.Command(bin, "-c", "read -r hold")
	cmd.Dir = clon
	cmd.Stdin = r
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { cmd.Process.Kill(); cmd.Wait() }()
	vivos, err := MedirReal().Vivos(limits.Limits{WorkerProcessName: []string{"orqfakewrk"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range vivos {
		if p.PID == cmd.Process.Pid {
			return
		}
	}
	t.Fatalf("a worker running in a clone was not counted: %+v", vivos)
}
