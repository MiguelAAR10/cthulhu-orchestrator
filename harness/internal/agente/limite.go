package agente

import (
	"errors"
	"os"
	"strings"

	"orq/internal/identidad"
	"orq/internal/sysinfo"
)

// enSlice es variable solo para poder probarlo desde cualquier sitio.
var enSlice = func() bool { return strings.Contains(sysinfo.Cgroup(os.Getpid()), "/cthulhu.slice/") }

// BajoLimite niega a cthulhu los lanzamientos que no pasan por su slice. Solo «run» y los encargos
// lo piden a systemd. orq y orq2 conservan estos caminos tal como estaban.
func BajoLimite() error {
	if identidad.Comando() != identidad.Cthulhu || enSlice() {
		return nil
	}
	return errors.New("cthulhu no lanza agentes fuera del límite de la VM. Usa cthulhu run o un encargo; este camino sigue en orq2")
}
