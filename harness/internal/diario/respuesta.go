package diario

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"syscall"
)

// RespuestaIntacta dice si el archivo de una respuesta sigue siendo el que se registró. El
// evento prueba que hubo una respuesta, no que su contenido todavía exista.
func RespuestaIntacta(e Evento) bool {
	path, _ := e.Datos["file"].(string)
	huella, _ := e.Datos["sha256"].(string)
	if path == "" || huella == "" {
		return false
	}
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return false
	}
	defer f.Close()
	if fi, err := f.Stat(); err != nil || !fi.Mode().IsRegular() {
		return false
	}
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return false
	}
	return fmt.Sprintf("%x", h.Sum(nil)) == huella
}
