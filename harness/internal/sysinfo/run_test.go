package sysinfo

import (
	"os"
	"os/exec"
	"slices"
	"testing"
)

func TestVivoPorInicio(t *testing.T) {
	p, err := Identidad(os.Getpid())
	if err != nil || !Vivo(p) {
		t.Fatalf("current process: %v, %v", p, err)
	}
	p.Starttime++
	if Vivo(p) {
		t.Fatal("accepted the same PID with a different start time")
	}
	if Vivo(ProcesoID{}) {
		t.Fatal("accepted an empty process identity")
	}
}

func TestDescendientes(t *testing.T) {
	ps := []Proc{{PID: 7, PPID: 6}, {PID: 6, PPID: 5}, {PID: 8, PPID: 1}, {PID: 5, PPID: 7}, {PID: 6, PPID: 5}}
	var got []int
	for _, p := range Descendientes(ps, 5) {
		got = append(got, p.PID)
	}
	slices.Sort(got)
	if !slices.Equal(got, []int{6, 7}) {
		t.Fatalf("descendants %v", got)
	}
}

func TestRunProcesoConArchivoAbiertoFueraDelWorktree(t *testing.T) {
	dir := t.TempDir()
	f, err := os.CreateTemp(dir, "file")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	cmd := exec.Command("sleep", "30")
	cmd.ExtraFiles = []*os.File{f}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	ps, err := ListProcs()
	if err != nil {
		t.Fatal(err)
	}
	got := Retienen(ps, dir)
	if len(got) != 1 || got[0].PID != cmd.Process.Pid {
		t.Fatalf("holders %v, want exactly %d", got, cmd.Process.Pid)
	}
	for i := range ps {
		if ps[i].PID == cmd.Process.Pid {
			ps[i].Cwd = dir
		}
	}
	if got := Retienen(ps, dir); len(got) != 1 || got[0].PID != cmd.Process.Pid {
		t.Fatalf("holder with both cwd and fd must appear once: %v", got)
	}
}
