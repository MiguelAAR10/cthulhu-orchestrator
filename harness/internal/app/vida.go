package app

import (
	"os"
	"path/filepath"
	"time"

	"orq/internal/aviso"
	"orq/internal/sysinfo"
	"orq/internal/terminal/herdr"
	"orq/internal/vida"
)

// RaizVida is where the liveness records and reports live: $CTHULHU_ESTADO, else
// $XDG_STATE_HOME/cthulhu, else ~/.local/state/cthulhu. It belongs to the machine, not to a project.
func RaizVida() string {
	if d := os.Getenv("CTHULHU_ESTADO"); d != "" {
		return d
	}
	if d := os.Getenv("XDG_STATE_HOME"); d != "" {
		return filepath.Join(d, "cthulhu")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "state", "cthulhu")
}

// EntornoVida is the real machine for orq vida: Herdr's pane list, this boot from /proc and a
// Windows desktop notification. Replaced in tests: no test calls powershell.exe.
var EntornoVida = func() (vida.Entorno, error) {
	id, arranque, err := sysinfo.Arranque()
	if err != nil {
		return vida.Entorno{}, err
	}
	return vida.Entorno{
		Raiz:       RaizVida(),
		Herdr:      herdr.Nuevo(),
		Avisar:     func(texto string) error { return aviso.Windows("Cthulhu", texto) },
		Ahora:      time.Now,
		Arranque:   arranque,
		ArranqueID: id,
	}, nil
}
