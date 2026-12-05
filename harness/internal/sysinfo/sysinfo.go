// Package sysinfo lee disco y procesos. Solo Linux (WSL).
package sysinfo

import (
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
)

// FreeGB devuelve los GB disponibles para el usuario en el sistema de archivos de path.
func FreeGB(path string) (float64, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0, err
	}
	return float64(st.Bavail) * float64(st.Bsize) / 1e9, nil
}

// Proc es lo mínimo que el gate necesita de un proceso.
type Proc struct {
	PID, PPID        int
	Starttime        uint64
	Comm, Cwd, State string
}

// ListProcs lee /proc. Los procesos ilegibles se omiten.
func ListProcs() ([]Proc, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, err
	}
	var out []Proc
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		c, err := os.ReadFile(filepath.Join("/proc", e.Name(), "comm"))
		if err != nil {
			continue
		}
		p := Proc{PID: pid, Comm: strings.TrimSpace(string(c))}
		fields, err := statFields(pid)
		if err == nil && len(fields) > 19 {
			p.State = fields[0]
			p.PPID, _ = strconv.Atoi(fields[1])
			p.Starttime, _ = strconv.ParseUint(fields[19], 10, 64)
		}
		p.Cwd, _ = os.Readlink(filepath.Join("/proc", e.Name(), "cwd"))
		out = append(out, p)
	}
	return out, nil
}

// Workers devuelve los agentes de primer nivel (nombre en names, padre no) cuyo
// directorio de trabajo cumple isWorker. Un agente con sus hijos cuenta una vez.
// Las sesiones interactivas del Owner, abiertas fuera de un worktree, no cuentan.
func Workers(procs []Proc, names []string, isWorker func(cwd string) bool) []Proc {
	want := map[string]bool{}
	for _, n := range names {
		want[n] = true
	}
	comm := map[int]string{}
	for _, p := range procs {
		comm[p.PID] = p.Comm
	}
	var out []Proc
	for _, p := range procs {
		if want[p.Comm] && !want[comm[p.PPID]] && p.Cwd != "" && isWorker(p.Cwd) {
			out = append(out, p)
		}
	}
	return out
}

// DirSizeBytes suma archivos regulares sin seguir symlinks y cuenta hardlinks una vez.
// Los hijos de primer nivel de root se recorren en paralelo (hasta tamanoParalelo a la vez), con un
// solo mapa de inodos: el total es el mismo que el de un recorrido en serie.
func DirSizeBytes(root string) (int64, error) {
	var (
		mu    sync.Mutex
		seen  = map[uint64]bool{}
		total int64
	)
	sumar := func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // directorio ilegible: se omite, no se aborta
		}
		if !d.Type().IsRegular() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		mu.Lock()
		defer mu.Unlock()
		if st, ok := info.Sys().(*syscall.Stat_t); ok && st.Nlink > 1 {
			if seen[st.Ino] {
				return nil
			}
			seen[st.Ino] = true
		}
		total += info.Size()
		return nil
	}
	var hijos []os.DirEntry
	fi, err := os.Lstat(root)
	if err == nil && fi.IsDir() {
		hijos, err = os.ReadDir(root)
	}
	if err != nil || !fi.IsDir() {
		// No es un directorio legible (un archivo, un symlink o no existe): el recorrido en serie decide.
		err := filepath.WalkDir(root, sumar)
		return total, err
	}
	trabajo := make(chan string)
	var wg sync.WaitGroup
	for range tamanoParalelo {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for p := range trabajo {
				filepath.WalkDir(p, sumar)
			}
		}()
	}
	for _, h := range hijos {
		p := filepath.Join(root, h.Name())
		if h.IsDir() {
			trabajo <- p
		} else {
			sumar(p, h, nil)
		}
	}
	close(trabajo)
	wg.Wait()
	return total, nil
}

// tamanoParalelo acota los recorridos simultáneos de DirSizeBytes.
const tamanoParalelo = 8

// Usan devuelve los procesos cuyo directorio de trabajo está dentro de dir (sin contar el propio).
func Usan(procs []Proc, dir string) []Proc {
	dir = filepath.Clean(dir)
	var out []Proc
	for _, p := range procs {
		if p.PID == os.Getpid() || p.Cwd == "" {
			continue
		}
		if dentro(p.Cwd, dir) {
			out = append(out, p)
		}
	}
	return out
}
