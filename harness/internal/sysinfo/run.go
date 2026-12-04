package sysinfo

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// ProcesoID identifies a process within this boot, even when Linux reuses its PID.
type ProcesoID struct {
	PID       int    `json:"pid"`
	Starttime uint64 `json:"starttime"`
}

func statFields(pid int) ([]string, error) {
	raw, err := os.ReadFile(procPath(pid, "stat"))
	if err != nil {
		return nil, err
	}
	// comm may contain spaces and parentheses. Field 3 starts after its final ')'.
	i := strings.LastIndexByte(string(raw), ')')
	if i < 0 {
		return nil, fmt.Errorf("malformed stat for pid %d", pid)
	}
	return strings.Fields(string(raw[i+1:])), nil
}

func procPath(pid int, name string) string {
	return filepath.Join("/proc", strconv.Itoa(pid), name)
}

func Identidad(pid int) (ProcesoID, error) {
	f, err := statFields(pid)
	if err != nil {
		return ProcesoID{}, err
	}
	if len(f) <= 19 || f[0] == "Z" || f[0] == "X" {
		return ProcesoID{}, fmt.Errorf("pid %d is dead or has no start time", pid)
	}
	start, err := strconv.ParseUint(f[19], 10, 64)
	if err != nil || start == 0 {
		return ProcesoID{}, fmt.Errorf("invalid start time for pid %d", pid)
	}
	return ProcesoID{PID: pid, Starttime: start}, nil
}

func Vivo(id ProcesoID) bool {
	actual, err := Identidad(id.PID)
	return err == nil && actual == id
}

// Senalar opens the process handle before validating its identity. On Linux, Go
// uses a pidfd when available, so a subsequent PID reuse cannot redirect the signal.
func Senalar(id ProcesoID, signal syscall.Signal) error {
	p, err := os.FindProcess(id.PID)
	if err != nil {
		return err
	}
	defer p.Release()
	if !Vivo(id) {
		return os.ErrProcessDone
	}
	return p.Signal(signal)
}

// Descendientes walks a process snapshot, excluding the root.
func Descendientes(ps []Proc, root int) []Proc {
	children := make(map[int][]Proc)
	for _, p := range ps {
		children[p.PPID] = append(children[p.PPID], p)
	}
	seen := map[int]struct{}{root: {}}
	var out []Proc
	queue := []int{root}
	for len(queue) > 0 {
		pid := queue[0]
		queue = queue[1:]
		for _, p := range children[pid] {
			if _, ok := seen[p.PID]; !ok {
				out = append(out, p)
				queue = append(queue, p.PID)
				seen[p.PID] = struct{}{}
			}
		}
	}
	return out
}

func dentro(path, dir string) bool {
	path = filepath.Clean(strings.TrimSuffix(path, " (deleted)"))
	return filepath.IsAbs(path) && (dir == "/" || path == dir || strings.HasPrefix(path, dir+string(filepath.Separator)))
}

// Retienen includes processes whose cwd or open file is under dir.
func Retienen(ps []Proc, dir string) []Proc {
	dir = filepath.Clean(dir)
	out := Usan(ps, dir)
	seen := make(map[int]struct{}, len(out))
	for _, p := range out {
		seen[p.PID] = struct{}{}
	}
	for _, p := range ps {
		if _, ok := seen[p.PID]; p.PID != os.Getpid() && !ok && archivoAbierto(p.PID, dir) {
			out = append(out, p)
		}
	}
	return out
}

func archivoAbierto(pid int, dir string) bool {
	fds := procPath(pid, "fd")
	entries, err := os.ReadDir(fds)
	if err != nil {
		return false
	}
	for _, fd := range entries {
		path, err := os.Readlink(filepath.Join(fds, fd.Name()))
		if err == nil && dentro(path, dir) {
			return true
		}
	}
	return false
}

func ResidenteGB(pid int) float64 {
	raw, err := os.ReadFile(procPath(pid, "statm"))
	if err != nil {
		return 0
	}
	fields := strings.Fields(string(raw))
	if len(fields) < 2 {
		return 0
	}
	pages, _ := strconv.ParseUint(fields[1], 10, 64)
	return float64(pages) * float64(os.Getpagesize()) / 1e9
}

// Cgroup returns the unified cgroup path the kernel reports for pid.
func Cgroup(pid int) string {
	raw, err := os.ReadFile(procPath(pid, "cgroup"))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if path, ok := strings.CutPrefix(line, "0::"); ok && filepath.IsAbs(path) {
			return path
		}
	}
	return ""
}

func MiembrosCgroup(path string) ([]int, error) {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || path == "/" {
		return nil, fmt.Errorf("invalid run cgroup %q", path)
	}
	raw, err := os.ReadFile(filepath.Join("/sys/fs/cgroup", path, "cgroup.procs"))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var members []int
	for _, field := range strings.Fields(string(raw)) {
		if pid, err := strconv.Atoi(field); err == nil && pid > 0 {
			members = append(members, pid)
		}
	}
	return members, nil
}
