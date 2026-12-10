package panel

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"

	"orq/internal/diario"
	"orq/internal/plan"
	"orq/internal/slice"
)

// Read bounds. The journal and the closed log are read from the tail; per-object files are capped.
const (
	MaxCola        = 256 << 10 // bytes read from the end of a .jsonl
	MaxArchivo     = 1 << 20   // bytes of one slices/NN.json, planes/NN.json or historias/ID.json
	MaxEventosLeer = 200
	MaxRegistros   = 100
	MaxCanal       = 400
	maxDirEntries  = 1024
)

// Leer reads what the board needs from orqDir. It only opens files read-only: it never calls
// slice.Repo (whose Load/Abiertos migrate and can write), never takes a lock, never reads .env* or
// config.json. A broken or oversized file becomes an aviso, never a crash.
func Leer(orqDir string) (Fuentes, []string) {
	f := Fuentes{
		Slug:      filepath.Base(filepath.Dir(orqDir)),
		Historias: map[string]slice.Historia{},
		Planes:    map[string]plan.Plan{},
		Reportes:  map[string]bool{},
	}
	if !directorio(orqDir) {
		return f, nil
	}
	var avisos []string
	aviso := func(format string, a ...any) { avisos = append(avisos, fmt.Sprintf(format, a...)) }

	for _, p := range archivos(filepath.Join(orqDir, "slices"), ".json") {
		var e slice.Estado
		if err := leerJSON(p, &e); err != nil {
			aviso("%s: %v", rel(orqDir, p), err)
			continue
		}
		if e.NN == "" {
			e.NN = strings.TrimSuffix(filepath.Base(p), ".json")
		}
		f.Slices = append(f.Slices, e)
	}
	for _, p := range archivos(filepath.Join(orqDir, "planes"), ".json") {
		var pl plan.Plan
		if err := leerJSON(p, &pl); err != nil {
			aviso("%s: %v", rel(orqDir, p), err)
			continue
		}
		f.Planes[strings.TrimSuffix(filepath.Base(p), ".json")] = pl
	}
	for _, p := range archivos(filepath.Join(orqDir, "historias"), ".json") {
		var h slice.Historia
		if err := leerJSON(p, &h); err != nil {
			aviso("%s: %v", rel(orqDir, p), err)
			continue
		}
		if h.ID == "" {
			h.ID = strings.TrimSuffix(filepath.Base(p), ".json")
		}
		f.Historias[h.ID] = h
	}
	for _, p := range archivos(filepath.Join(orqDir, "reportes"), ".xml") {
		b := strings.TrimSuffix(filepath.Base(p), ".xml")
		if nn, ok := strings.CutPrefix(b, "s"); ok {
			f.Reportes[nn] = true
		}
	}

	malas := 0
	lineas, err := cola(filepath.Join(orqDir, "slices.jsonl"), MaxRegistros)
	if err != nil {
		aviso("slices.jsonl: %v", err)
	}
	for _, l := range lineas {
		var r slice.Registro
		if json.Unmarshal(l, &r) != nil || r.NN == "" {
			malas++
			continue
		}
		f.Registros = append(f.Registros, r)
	}
	if malas > 0 {
		aviso("slices.jsonl: %d líneas ilegibles", malas)
	}

	malas = 0
	lineas, err = cola(diario.Ruta(orqDir), MaxEventosLeer)
	if err != nil {
		aviso("diario.jsonl: %v", err)
	}
	for _, l := range lineas {
		var e diario.Evento
		if json.Unmarshal(l, &e) != nil {
			malas++
			continue
		}
		f.Eventos = append(f.Eventos, e)
	}
	if malas > 0 {
		aviso("diario.jsonl: %d líneas ilegibles", malas)
	}

	malas = 0
	lineas, err = cola(filepath.Join(orqDir, "canal.jsonl"), MaxCanal)
	if err != nil {
		aviso("canal.jsonl: %v", err)
	}
	for _, l := range lineas {
		var c LineaCanal
		if json.Unmarshal(l, &c) != nil {
			malas++
			continue
		}
		if c.Tipo != "" {
			f.Canal = append(f.Canal, c)
		}
	}
	if malas > 0 {
		aviso("canal.jsonl: %d líneas ilegibles", malas)
	}

	if raw, err := leerAcotado(filepath.Join(orqDir, "pausa"), 4096); err == nil {
		f.Pausado, f.PausaMotivo = true, strings.TrimSpace(primeraLinea(string(raw)))
	} else if !os.IsNotExist(err) {
		aviso("pausa: %v", err)
	}
	f.Avisos = avisos
	return f, avisos
}

func rel(base, p string) string {
	if r, err := filepath.Rel(base, p); err == nil {
		return r
	}
	return p
}

// archivos lists dir/*ext sorted, without following anything outside dir.
func archivos(dir, ext string) []string {
	paths, _ := archivosAcotados(dir, ext)
	return paths
}

func directorio(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.IsDir()
}

func archivosAcotados(dir, ext string) ([]string, error) {
	fh, err := os.OpenFile(dir, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_DIRECTORY, 0)
	if err != nil {
		return nil, err
	}
	defer fh.Close()
	ents, err := readBoundedDir(fh)
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, e := range ents {
		if e.Type().IsRegular() && !strings.HasPrefix(e.Name(), ".") && strings.HasSuffix(e.Name(), ext) {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	sort.Strings(out)
	return out, nil
}

func readBoundedDir(dir *os.File) ([]os.DirEntry, error) {
	entries, err := dir.ReadDir(maxDirEntries + 1)
	if err != nil && err != io.EOF {
		return nil, err
	}
	if len(entries) > maxDirEntries {
		return nil, fmt.Errorf("directory exceeds %d entries", maxDirEntries)
	}
	return entries, nil
}

func abrirRegular(path string) (*os.File, error) {
	fh, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	if err := checkRegular(fh); err != nil {
		fh.Close()
		return nil, err
	}
	return fh, nil
}

func checkRegular(fh *os.File) error {
	info, err := fh.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("not a regular file")
	}
	return nil
}

func leerAcotado(p string, max int64) ([]byte, error) {
	fh, err := abrirRegular(p)
	if err != nil {
		return nil, err
	}
	defer fh.Close()
	return readBounded(fh, max)
}

func readBounded(reader io.Reader, max int64) ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(reader, max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(raw)) > max {
		return nil, fmt.Errorf("pasa de %d bytes; no se lee", max)
	}
	return raw, nil
}

func leerJSON(p string, v any) error {
	raw, err := leerAcotado(p, MaxArchivo)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, v)
}

// cola returns up to n complete lines from the last MaxCola bytes of p. A missing file is no lines.
func cola(p string, n int) ([][]byte, error) {
	lines, err := colaAcotada(p, n)
	if os.IsNotExist(err) {
		return nil, nil
	}
	return lines, err
}

func colaAcotada(p string, n int) ([][]byte, error) {
	fh, err := abrirRegular(p)
	if err != nil {
		return nil, err
	}
	defer fh.Close()
	st, err := fh.Stat()
	if err != nil {
		return nil, err
	}
	inicio := st.Size() - MaxCola
	if inicio < 0 {
		inicio = 0
	}
	raw, err := io.ReadAll(io.NewSectionReader(fh, inicio, st.Size()-inicio))
	if err != nil {
		return nil, err
	}
	if inicio > 0 { // drop the first partial line
		if i := bytes.IndexByte(raw, '\n'); i >= 0 {
			raw = raw[i+1:]
		} else {
			raw = nil
		}
	}
	var out [][]byte
	for _, l := range bytes.Split(raw, []byte("\n")) {
		if l = bytes.TrimSpace(l); len(l) > 0 {
			out = append(out, l)
		}
	}
	if len(out) > n {
		out = out[len(out)-n:]
	}
	return out, nil
}
