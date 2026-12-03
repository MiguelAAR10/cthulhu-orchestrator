package sysinfo

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// The boot is read from /proc: its id (one per boot) and its time (btime in /proc/stat).
func TestArranqueDe(t *testing.T) {
	proc := t.TempDir()
	os.MkdirAll(filepath.Join(proc, "sys", "kernel", "random"), 0o755)
	os.WriteFile(filepath.Join(proc, "sys", "kernel", "random", "boot_id"), []byte("86e416b6-68fe\n"), 0o644)
	os.WriteFile(filepath.Join(proc, "stat"), []byte("cpu  1 2 3\nbtime 1764712361\nprocesses 9\n"), 0o644)
	id, cuando, err := ArranqueDe(proc)
	if err != nil || id != "86e416b6-68fe" || !cuando.Equal(time.Unix(1764712361, 0)) {
		t.Fatalf("%q %v %v", id, cuando, err)
	}
	os.WriteFile(filepath.Join(proc, "stat"), []byte("cpu 1\n"), 0o644)
	if _, _, err := ArranqueDe(proc); err == nil {
		t.Fatal("a missing btime is not an error")
	}
}
