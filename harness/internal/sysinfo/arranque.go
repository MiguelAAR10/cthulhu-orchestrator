package sysinfo

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Arranque devuelve el id de este arranque de la máquina (cambia en cada uno) y su hora.
func Arranque() (string, time.Time, error) { return ArranqueDe("/proc") }

// ArranqueDe lee de otra raíz (pruebas): sys/kernel/random/boot_id y la línea btime de stat.
func ArranqueDe(proc string) (string, time.Time, error) {
	raw, err := os.ReadFile(filepath.Join(proc, "sys", "kernel", "random", "boot_id"))
	if err != nil {
		return "", time.Time{}, fmt.Errorf("no se pudo leer el id del arranque: %w", err)
	}
	id := strings.TrimSpace(string(raw))
	f, err := os.Open(filepath.Join(proc, "stat"))
	if err != nil {
		return "", time.Time{}, fmt.Errorf("no se pudo leer la hora del arranque: %w", err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if v, ok := strings.CutPrefix(sc.Text(), "btime "); ok {
			s, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
			if err != nil {
				return "", time.Time{}, fmt.Errorf("btime ilegible: %q", v)
			}
			return id, time.Unix(s, 0), nil
		}
	}
	return "", time.Time{}, fmt.Errorf("%s/stat no trae btime", proc)
}
