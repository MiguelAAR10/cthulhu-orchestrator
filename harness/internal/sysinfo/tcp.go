package sysinfo

import (
	"encoding/hex"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// ConexionTCP es un socket TCP tal como lo da proc/net/tcp*. No guarda direcciones: solo si son
// de esta misma máquina (loopback), para que nada privado salga de aquí.
type ConexionTCP struct {
	PuertoLocal, PuertoRemoto int
	LocalLoopback             bool
	RemotoLoopback            bool
	Establecida, Escucha      bool
	Inodo                     string
}

// ConexionesTCPDe lee proc/net/tcp y tcp6. Error si no se pudo leer ninguno.
func ConexionesTCPDe(proc string) ([]ConexionTCP, error) {
	var out []ConexionTCP
	leido := false
	for _, f := range []string{"tcp", "tcp6"} {
		raw, err := os.ReadFile(filepath.Join(proc, "net", f))
		if err != nil {
			continue
		}
		leido = true
		for _, l := range strings.Split(string(raw), "\n")[1:] {
			fs := strings.Fields(l)
			if len(fs) < 10 {
				continue
			}
			li, lp, ok1 := direccion(fs[1])
			ri, rp, ok2 := direccion(fs[2])
			if !ok1 || !ok2 {
				continue
			}
			out = append(out, ConexionTCP{PuertoLocal: lp, PuertoRemoto: rp, LocalLoopback: li.IsLoopback(), RemotoLoopback: ri.IsLoopback(),
				Establecida: fs[3] == "01", Escucha: fs[3] == "0A", Inodo: fs[9]})
		}
	}
	if !leido {
		return nil, os.ErrNotExist
	}
	return out, nil
}

// direccion descifra «0100007F:3263»: cada palabra de 32 bits viene en el orden de la máquina (little-endian).
func direccion(s string) (net.IP, int, bool) {
	h, p, ok := strings.Cut(s, ":")
	if !ok {
		return nil, 0, false
	}
	puerto, err := strconv.ParseInt(p, 16, 32)
	if err != nil {
		return nil, 0, false
	}
	b, err := hex.DecodeString(h)
	if err != nil || len(b)%4 != 0 || len(b) == 0 {
		return nil, 0, false
	}
	for i := 0; i < len(b); i += 4 {
		b[i], b[i+1], b[i+2], b[i+3] = b[i+3], b[i+2], b[i+1], b[i]
	}
	return net.IP(b), int(puerto), true
}

// DuenosSockets dice de qué proceso es cada socket, mirando solo los procesos cuyo nombre acepta quien.
// Devuelve inodo → nombre del proceso. Los procesos que no se dejan leer se saltan.
func DuenosSockets(proc string, quien func(comm string) bool) map[string]string {
	out := map[string]string{}
	ents, _ := os.ReadDir(proc)
	for _, e := range ents {
		if _, err := strconv.Atoi(e.Name()); err != nil {
			continue
		}
		c, err := os.ReadFile(filepath.Join(proc, e.Name(), "comm"))
		comm := strings.TrimSpace(string(c))
		if err != nil || !quien(comm) {
			continue
		}
		fds, _ := os.ReadDir(filepath.Join(proc, e.Name(), "fd"))
		for _, fd := range fds {
			l, err := os.Readlink(filepath.Join(proc, e.Name(), "fd", fd.Name()))
			if ino, ok := strings.CutPrefix(l, "socket:["); err == nil && ok {
				out[strings.TrimSuffix(ino, "]")] = comm
			}
		}
	}
	return out
}

// ProcesosCon dice si hay algún proceso con ese nombre cuya carpeta de trabajo queda dentro de
// alguna de las dadas. Falso y error si no se pudo leer proc.
func ProcesosCon(proc, comm string, carpetas []string) (bool, error) {
	ents, err := os.ReadDir(proc)
	if err != nil {
		return false, err
	}
	for _, e := range ents {
		if _, err := strconv.Atoi(e.Name()); err != nil {
			continue
		}
		c, err := os.ReadFile(filepath.Join(proc, e.Name(), "comm"))
		if err != nil || strings.TrimSpace(string(c)) != comm {
			continue
		}
		cwd, err := os.Readlink(filepath.Join(proc, e.Name(), "cwd"))
		if err != nil {
			continue
		}
		for _, d := range carpetas {
			if d != "" && dentro(cwd, d) {
				return true, nil
			}
		}
	}
	return false, nil
}
