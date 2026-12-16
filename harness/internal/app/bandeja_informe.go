package app

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

const maxInforme = 4096

type informeBandeja struct {
	published    time.Time
	V            int     `json:"v"`
	Project      string  `json:"project"`
	ID           string  `json:"id"`
	Result       string  `json:"result"`
	OutputSHA256 *string `json:"output_sha256"`
}

func rutaInforme(output, op string) string {
	return filepath.Join(filepath.Dir(output), op+".resultado")
}

func promptBandeja(r registroBandeja) string {
	schema, _ := json.Marshal(informeBandeja{V: 1, Project: r.Project, ID: r.ID, Result: "terminado"})
	return fmt.Sprintf(`Lee el encargo en %q. Respeta su alcance y deja el trabajo en %q.
Publica el informe en %q. Escribe primero un archivo temporal en la misma carpeta y publícalo con rename atómico sin reemplazar (mv -nT -- temporal destino).
Usa este JSON de hasta 4096 bytes: %s
Cambia result a fallo o pregunta si corresponde. Tras una pregunta, deja el informe original y publica el resultado final (terminado o fallo) del mismo modo en %q.
Si calculas el SHA-256 del archivo de trabajo, pon su valor hexadecimal en output_sha256. Si no puedes escribir el informe, da el ID y el resultado explícito en tu respuesta.`, r.Brief, r.Output, r.Report, schema, r.Report+".final")
}

func cierreInteractivo(result string) bool { return result == "terminado" || result == "fallo" }

// A final report after a question has its own file so neither publication
// overwrites the other. A claim can pin each stage in the journal.
func leerDeclaracion(dir *os.File, r registroBandeja, state seguimientoBandeja) (declaracionBandeja, string, [2]string) {
	current := state.declaracion()
	primary, primaryErr := leerInforme(dir, r)
	finalPath := r.Report + ".final"
	continuation := r
	continuation.Report = finalPath
	final, finalErr := leerInforme(dir, continuation)
	var publications [2]string
	if primaryErr != nil && !errors.Is(primaryErr, os.ErrNotExist) ||
		finalErr != nil && !errors.Is(finalErr, os.ErrNotExist) {
		return current, "invalido", publications
	}
	primaryDeclaration := declaracionArchivo(primary, r.Report)
	publications[0] = primaryDeclaration.huella()
	if state.question.Origin == "archivo" && primaryErr == nil && publications[0] != state.question.huella() {
		return current, "cambio", publications
	}
	if finalErr == nil {
		if !cierreInteractivo(final.Result) || primary.Result != "pregunta" && state.question.Result == "" ||
			primary.Result != "" && primary.Result != "pregunta" {
			return current, "invalido", publications
		}
		file := declaracionArchivo(final, finalPath)
		publications[1] = file.huella()
		if cierreInteractivo(current.Result) {
			chosen, status := conciliarDeclaracion(current, file, cierreInteractivo(state.frozen.Result))
			return chosen, status, publications
		}
		return file, "valido", publications
	}
	if current.Origin == "archivo" && current.Ref == finalPath {
		return current, "ausente", publications
	}
	if primaryErr == nil {
		if primary.Result == "pregunta" && cierreInteractivo(current.Result) && current.Origin == "relevo" {
			return current, "valido", publications
		}
		chosen, status := conciliarDeclaracion(current, primaryDeclaration, state.frozen.Result != "")
		return chosen, status, publications
	}
	if current.Origin == "archivo" {
		return current, "ausente", publications
	}
	return current, "", publications
}

func declaracionArchivo(report informeBandeja, path string) declaracionBandeja {
	return declaracionBandeja{Result: report.Result, Digest: report.OutputSHA256, Ref: path, Origin: "archivo", At: report.published}
}

func conciliarDeclaracion(current, file declaracionBandeja, frozen bool) (declaracionBandeja, string) {
	switch {
	case frozen && current.Origin == "archivo" && current.huella() != file.huella(),
		current.Result != "" && current.Result != file.Result:
		return current, "cambio"
	case frozen:
		return current, "valido"
	default:
		return file, "valido"
	}
}

// Open each directory without following symlinks, then use only names relative
// to the pinned descriptor. A renamed or replaced parent is detected on reread.
func abrirCarpetaBandeja(path string) (*os.File, string, error) {
	fd, err := unix.Open("/", unix.O_RDONLY|unix.O_CLOEXEC|unix.O_DIRECTORY, 0)
	if err != nil {
		return nil, "", err
	}
	for element := range strings.SplitSeq(strings.TrimPrefix(path, "/"), "/") {
		if element == "" {
			continue
		}
		next, err := unix.Openat(fd, element, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_DIRECTORY|unix.O_NOFOLLOW, 0)
		unix.Close(fd)
		if err != nil {
			return nil, "", err
		}
		fd = next
	}
	var st unix.Stat_t
	if err := unix.Fstat(fd, &st); err != nil {
		unix.Close(fd)
		return nil, "", err
	}
	return os.NewFile(uintptr(fd), path), fmt.Sprintf("%x:%x", st.Dev, st.Ino), nil
}

func statBandeja(dir *os.File, path string) (unix.Stat_t, error) {
	var st unix.Stat_t
	err := unix.Fstatat(int(dir.Fd()), filepath.Base(path), &st, unix.AT_SYMLINK_NOFOLLOW)
	if err == nil && st.Mode&unix.S_IFMT != unix.S_IFREG {
		err = errors.New("se esperaba un archivo regular")
	}
	return st, err
}

func abrirArchivoBandeja(dir *os.File, path string) (*os.File, unix.Stat_t, error) {
	st, err := statBandeja(dir, path)
	if err != nil {
		return nil, st, err
	}
	fd, err := unix.Openat(int(dir.Fd()), filepath.Base(path), unix.O_RDONLY|unix.O_NONBLOCK|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, st, err
	}
	var opened unix.Stat_t
	if err := unix.Fstat(fd, &opened); err != nil || !mismoArchivo(st, opened) || opened.Nlink != 1 {
		unix.Close(fd)
		return nil, st, errors.New("archivo sustituido o con enlaces adicionales")
	}
	return os.NewFile(uintptr(fd), path), opened, nil
}

func mismoArchivo(a, b unix.Stat_t) bool {
	return a.Dev == b.Dev && a.Ino == b.Ino && a.Mode == b.Mode && a.Size == b.Size &&
		a.Mtim == b.Mtim && a.Ctim == b.Ctim
}

func abrirSalidaBandeja(r registroBandeja) (*os.File, error) {
	dir, fingerprint, err := abrirCarpetaBandeja(filepath.Dir(r.Output))
	if err != nil {
		return nil, err
	}
	if fingerprint != r.Parent {
		dir.Close()
		return nil, errors.New("cambió la carpeta aprobada")
	}
	return dir, nil
}

func leerInforme(dir *os.File, r registroBandeja) (informeBandeja, error) {
	var report informeBandeja
	f, before, err := abrirArchivoBandeja(dir, r.Report)
	if err != nil {
		return report, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxInforme+1))
	after, statErr := statBandeja(dir, r.Report)
	if err != nil || statErr != nil || !mismoArchivo(before, after) || len(raw) > maxInforme {
		return report, errors.New("informe ilegible, cambiado o mayor de 4096 bytes")
	}
	if !clavesInformeValidas(raw) || json.Unmarshal(raw, &report) != nil ||
		report.V != 1 || report.Project != r.Project || report.ID != r.ID ||
		(report.OutputSHA256 != nil && !digestBandeja.MatchString(*report.OutputSHA256)) {
		return informeBandeja{}, errors.New("el informe tiene campos o identidad inválidos")
	}
	switch report.Result {
	case "terminado", "fallo", "pregunta":
		report.published = time.Unix(before.Mtim.Sec, before.Mtim.Nsec).UTC()
		return report, nil
	default:
		return informeBandeja{}, errors.New("el informe tiene un resultado inválido")
	}
}

// Reject duplicate and extra fields before decoding their types. Worker text
// outside the four identifiers and the optional digest never enters the view.
func clavesInformeValidas(raw []byte) bool {
	d := json.NewDecoder(bytes.NewReader(raw))
	token, err := d.Token()
	if err != nil || token != json.Delim('{') {
		return false
	}
	seen := make(map[string]bool)
	for d.More() {
		token, err = d.Token()
		key, ok := token.(string)
		if err != nil || !ok || seen[key] {
			return false
		}
		switch key {
		case "v", "project", "id", "result", "output_sha256":
			seen[key] = true
		default:
			return false
		}
		var value json.RawMessage
		if d.Decode(&value) != nil {
			return false
		}
	}
	return true
}

func observarTrabajo(dir *os.File, path string, expected *string) (TrabajoBandeja, string, error) {
	work := TrabajoBandeja{Ref: path, Status: "present"}
	st, err := statBandeja(dir, path)
	if errors.Is(err, os.ErrNotExist) {
		work.Status = "missing"
		return work, "", nil
	}
	if err != nil {
		work.Status = "unreadable"
		return work, "", err
	}
	fingerprint := fmt.Sprintf("%x:%x:%d:%v:%v", st.Dev, st.Ino, st.Size, st.Mtim, st.Ctim)
	if expected == nil {
		return work, fingerprint, nil
	}

	f, before, err := abrirArchivoBandeja(dir, path)
	if err != nil {
		work.Status = "unreadable"
		return work, fingerprint, err
	}
	defer f.Close()
	h := sha256.New()
	_, err = io.CopyN(h, f, before.Size)
	after, statErr := statBandeja(dir, path)
	if err != nil || statErr != nil || !mismoArchivo(before, after) {
		work.Status = "unreadable"
		return work, fingerprint, errors.New("el trabajo cambió durante la lectura")
	}
	digest := hex.EncodeToString(h.Sum(nil))
	work.Status = "digest_matched"
	if digest != *expected {
		work.Status = "changed"
	}
	return work, digest, nil
}
