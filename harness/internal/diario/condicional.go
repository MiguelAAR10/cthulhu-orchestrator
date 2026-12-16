package diario

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"

	"orq/internal/orqdir"
)

const VersionRelevo = 2

const maxLinea = 4 * 1024 * 1024

type LineaDanada struct{ Numero int }

func (e *LineaDanada) Error() string {
	return fmt.Sprintf("línea %d del diario incompleta, dañada o de versión desconocida", e.Numero)
}

// LeerEstricto conserva las filas legibles e informa el daño. Un archivo ausente
// devuelve os.ErrNotExist para que el proyecto decida si perdió su historia.
func LeerEstricto(path string) ([]Evento, error) {
	return LeerEstrictoContext(context.Background(), path)
}

func LeerEstrictoContext(ctx context.Context, path string) ([]Evento, error) {
	f, err := abrirEstricto(ctx, path, os.O_RDONLY, syscall.LOCK_SH)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return leerEstricto(ctx, f)
}

// AnotarSi decide sobre la historia completa bajo el mismo candado que Anotar.
// Una decisión nil confirma la persistencia de lo leído sin agregar una fila.
func AnotarSi(path string, decide func([]Evento) (*Evento, error)) error {
	return AnotarSiContext(context.Background(), path, decide)
}

func AnotarSiContext(ctx context.Context, path string, decide func([]Evento) (*Evento, error)) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := abrirEstricto(ctx, path, os.O_CREATE|os.O_APPEND|os.O_RDWR, syscall.LOCK_EX)
	if err != nil {
		return err
	}
	defer f.Close()
	events, err := leerEstricto(ctx, f)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	event, err := decide(events)
	if err != nil {
		return err
	}
	// Once the decision commits to an event, finish its durable write.
	if event != nil {
		line, err := codificar(*event)
		if err != nil {
			return err
		}
		if len(line)+1 > maxLinea || !decodificarLinea(line, new(Evento)) {
			return errors.New("evento de diario inválido")
		}
		if _, err := f.Write(append(line, '\n')); err != nil {
			return err
		}
	}
	if err := f.Sync(); err != nil {
		return err
	}
	// Incluye la entrada del diario y la de .orq si se creó en este llamado.
	for _, path := range []string{dir, filepath.Dir(dir)} {
		if err := syncDir(path); err != nil {
			return err
		}
	}
	return nil
}

func syncDir(path string) error {
	d, err := os.Open(path)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}

func abrirEstricto(ctx context.Context, path string, flags, lock int) (*os.File, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, flags|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0o644)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err == nil && !info.Mode().IsRegular() {
		err = errors.New("el diario no es un archivo regular")
	}
	if err == nil {
		err = orqdir.FlockContext(ctx, f, lock)
	}
	if err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

func leerEstricto(ctx context.Context, f *os.File) ([]Evento, error) {
	r := bufio.NewReaderSize(f, 64*1024)
	var out []Evento
	var damage error
	for num := 1; ; num++ {
		line, complete, err := siguienteLinea(ctx, r)
		if ctx.Err() != nil {
			return out, errors.Join(damage, ctx.Err())
		}
		if err != nil && len(line) == 0 {
			if errors.Is(err, io.EOF) {
				return out, damage
			}
			return out, errors.Join(damage, err)
		}
		var e Evento
		if complete && decodificarLinea(line, &e) {
			out = append(out, e)
			continue
		}
		if damage == nil {
			damage = &LineaDanada{Numero: num}
		}
		if errors.Is(err, io.EOF) {
			return out, damage
		}
		if err != nil {
			return out, errors.Join(damage, err)
		}
	}
}

// Fast path for ordinary lines. The oversized path keeps reading so
// later intact events remain visible even after one line hits the limit.
func siguienteLinea(ctx context.Context, r *bufio.Reader) ([]byte, bool, error) {
	part, err := r.ReadSlice('\n')
	if err != bufio.ErrBufferFull {
		return part, err == nil, err
	}
	line := append([]byte(nil), part...)
	for err == bufio.ErrBufferFull {
		if err := ctx.Err(); err != nil {
			return nil, false, err
		}
		part, err = r.ReadSlice('\n')
		if len(line)+len(part) <= maxLinea {
			line = append(line, part...)
			continue
		}
		for err == bufio.ErrBufferFull && ctx.Err() == nil {
			_, err = r.ReadSlice('\n')
		}
		return line, false, err
	}
	return line, err == nil, err
}

func decodificarLinea(line []byte, event *Evento) bool {
	return json.Unmarshal(line, event) == nil && esquemaConocido(*event)
}

func esquemaConocido(e Evento) bool {
	if e.Tipo == "" {
		return false
	}
	if e.Tipo != "relevo" {
		return true
	}
	if e.Datos["v"] != float64(VersionRelevo) || e.Op == "" || e.Slice != "" {
		return false
	}
	switch e.Paso {
	case "registro", "envio", "informar", "tomar", "derivar", "resolver", "aviso_registro", "aviso_envio":
		return true
	default:
		return false
	}
}
