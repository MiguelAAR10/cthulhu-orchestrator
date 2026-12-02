// Package vida is the liveness signal: a record of each session that should be alive, a check at
// boot that tells the Owner which of them did not come back, and a stall check while running.
//
// It only detects and notifies: it never restarts a session. It reads Herdr's pane list and file
// timestamps, nothing else (no network, no secrets).
//
// Under Raiz:
//
//	vivos/<name>.json   one record per session that should be alive
//	vida-arranque.md    the last boot check, for the Orchestrator
//	vida-atascos.md     the last stall notified, for the Orchestrator
//	vida-arranque.id    the boot already checked (the boot check runs once per boot)
//	vida.lock           serializes every writer
package vida

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"time"

	"orq/internal/terminal"
)

// Umbral: a working session whose transcript has not moved for longer than this is a stall.
const Umbral = 10 * time.Minute

// File names under Raiz.
const (
	DirVivos        = "vivos"
	ReporteArranque = "vida-arranque.md"
	ReporteAtascos  = "vida-atascos.md"
	marcaArranque   = "vida-arranque.id"
	candado         = "vida.lock"
)

// Registro is one session that should be alive.
type Registro struct {
	Nombre      string    `json:"name"`
	Panel       string    `json:"pane"`
	Cwd         string    `json:"cwd"`
	Proposito   string    `json:"purpose"`
	Lanzado     time.Time `json:"launched"`
	Visto       time.Time `json:"last_seen"`   // when it was last recorded alive: its launch or re-record
	Transcripts string    `json:"transcripts"` // Claude transcript directory (or one transcript file)
	// AtascoAvisado is the transcript write time of the stall already notified: one notice per stall.
	AtascoAvisado time.Time `json:"stall_notified,omitzero"`
}

// Herdr is the only thing vida asks the multiplexer: its panes, with agent and status.
type Herdr interface {
	Paneles(ctx context.Context) ([]terminal.PanelEstado, error)
}

// Entorno is the machine as vida sees it. Tests replace every field.
type Entorno struct {
	Raiz       string
	Herdr      Herdr
	Avisar     func(texto string) error // a desktop notification for the Owner
	Ahora      func() time.Time
	Arranque   time.Time // when this boot started
	ArranqueID string    // changes on every boot
}

// Hallazgo is a session reported, and why.
type Hallazgo struct {
	Registro Registro
	Motivo   string
}

// Informe is the result of the boot check.
type Informe struct {
	Registrados int
	NoVolvieron []Hallazgo
	HerdrErr    error
	AvisoErr    error
	Reporte     string
	YaRevisado  bool // this boot had already been checked: nothing was done
}

var nombreValido = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

// DirTranscripts is where Claude Code writes the transcripts of a session run in cwd:
// <config>/projects/<cwd with every character that is not a letter, digit or '-' as '-'>.
func DirTranscripts(config, cwd string) string {
	slug := regexp.MustCompile(`[^A-Za-z0-9-]`).ReplaceAllString(cwd, "-")
	return filepath.Join(config, "projects", slug)
}

func (e Entorno) dirVivos() string { return filepath.Join(e.Raiz, DirVivos) }

// bloquear takes the lock every writer shares.
func (e Entorno) bloquear() (func(), error) {
	if err := os.MkdirAll(e.dirVivos(), 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(e.Raiz, candado), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		f.Close()
		return nil, err
	}
	return func() { syscall.Flock(int(f.Fd()), syscall.LOCK_UN); f.Close() }, nil
}

// escribirAtomico writes a file whole or not at all.
func escribirAtomico(ruta string, datos []byte) error {
	tmp := ruta + ".tmp"
	if err := os.WriteFile(tmp, datos, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, ruta)
}

func (e Entorno) guardar(r Registro) error {
	raw, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return escribirAtomico(filepath.Join(e.dirVivos(), r.Nombre+".json"), append(raw, '\n'))
}

// Registrar records a session as one that should be alive. Recording a name again replaces it
// (a session relaunched after a reboot) and moves its last-seen time to now.
func Registrar(e Entorno, r Registro) error {
	if !nombreValido.MatchString(r.Nombre) {
		return fmt.Errorf("invalid name %q: letters, digits, '.', '_' and '-', starting with a letter or digit", r.Nombre)
	}
	if r.Panel == "" {
		return errors.New("a record needs the Herdr pane of the session")
	}
	if r.Transcripts == "" {
		return errors.New("a record needs the session's transcript directory")
	}
	ahora := e.Ahora()
	if r.Lanzado.IsZero() {
		r.Lanzado = ahora
	}
	r.Visto, r.AtascoAvisado = ahora, time.Time{}
	soltar, err := e.bloquear()
	if err != nil {
		return err
	}
	defer soltar()
	return e.guardar(r)
}

// Cerrar removes the record of a session closed on purpose. An unknown name is an error: a typo
// would otherwise leave the real record open.
func Cerrar(e Entorno, nombre string) error {
	if !nombreValido.MatchString(nombre) {
		return fmt.Errorf("invalid name %q", nombre)
	}
	soltar, err := e.bloquear()
	if err != nil {
		return err
	}
	defer soltar()
	err = os.Remove(filepath.Join(e.dirVivos(), nombre+".json"))
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("no record named %s (orq vida ver)", nombre)
	}
	return err
}

// Leer returns the records, by name. An unreadable record is kept with an empty pane, so the
// boot check reports it instead of skipping it.
func Leer(e Entorno) ([]Registro, error) {
	fs, err := filepath.Glob(filepath.Join(e.dirVivos(), "*.json"))
	if err != nil {
		return nil, err
	}
	var regs []Registro
	for _, f := range fs {
		nombre := strings.TrimSuffix(filepath.Base(f), ".json")
		var r Registro
		raw, err := os.ReadFile(f)
		if err == nil {
			err = json.Unmarshal(raw, &r)
		}
		if err != nil || r.Nombre != nombre {
			r = Registro{Nombre: nombre, Proposito: fmt.Sprintf("unreadable record %s: %v", f, err)}
		}
		regs = append(regs, r)
	}
	sort.Slice(regs, func(i, j int) bool { return regs[i].Nombre < regs[j].Nombre })
	return regs, nil
}

// UltimaEscritura is the last time the session's transcript was written: the file's time, or the
// newest .jsonl in the directory. Zero if there is none yet.
func UltimaEscritura(ruta string) time.Time {
	st, err := os.Stat(ruta)
	if err != nil {
		return time.Time{}
	}
	if !st.IsDir() {
		return st.ModTime()
	}
	var ultima time.Time
	fs, _ := filepath.Glob(filepath.Join(ruta, "*.jsonl"))
	for _, f := range fs {
		if st, err := os.Stat(f); err == nil && st.ModTime().After(ultima) {
			ultima = st.ModTime()
		}
	}
	return ultima
}

// Vista is a record next to what Herdr and the transcript say now.
type Vista struct {
	Registro Registro
	Panel    *terminal.PanelEstado // nil: Herdr does not show the pane
	Ultima   time.Time             // last transcript write; zero if none
}

// Mirar reads the records, Herdr's panes and the transcripts. A Herdr error comes back apart:
// the records are still returned, with no pane.
func Mirar(e Entorno) ([]Vista, error, error) {
	regs, err := Leer(e)
	if err != nil {
		return nil, nil, err
	}
	paneles, errH := e.Herdr.Paneles(context.Background())
	por := map[string]terminal.PanelEstado{}
	for _, p := range paneles {
		por[p.ID] = p
	}
	vs := make([]Vista, 0, len(regs))
	for _, r := range regs {
		v := Vista{Registro: r, Ultima: UltimaEscritura(r.Transcripts)}
		if p, ok := por[r.Panel]; ok && errH == nil {
			v.Panel = &p
		}
		vs = append(vs, v)
	}
	return vs, errH, nil
}

func hora(t time.Time) string {
	if t.IsZero() {
		return "never"
	}
	return t.Local().Format("2006-01-02 15:04:05")
}

// noVolvio says why a recorded session is not alive after this boot ("" if it came back): its pane
// must exist with an agent, and its transcript must have been written after both its record's
// last-seen time and the boot.
func noVolvio(e Entorno, v Vista, errH error) string {
	ref := v.Registro.Visto
	if e.Arranque.After(ref) {
		ref = e.Arranque
	}
	switch {
	case errH != nil:
		return "Herdr could not be read: " + errH.Error()
	case v.Panel == nil:
		return "pane " + v.Registro.Panel + " is gone"
	case v.Panel.Agente == "":
		return "pane " + v.Registro.Panel + " has no agent"
	case !v.Ultima.After(ref):
		return fmt.Sprintf("transcript not written since %s (last write %s)", hora(ref), hora(v.Ultima))
	}
	return ""
}

func nombres(hs []Hallazgo) string {
	ns := make([]string, len(hs))
	for i, h := range hs {
		ns[i] = h.Registro.Nombre
	}
	return strings.Join(ns, ", ")
}

// RevisarArranque compares the records with reality, once per boot (forzar runs it again). When
// any session did not come back it notifies the Owner once, naming how many and which. It always
// writes the report for the Orchestrator. If the notification fails, the boot is not marked as
// checked, so the next shell tries again.
func RevisarArranque(e Entorno, forzar bool) (Informe, error) {
	inf := Informe{Reporte: filepath.Join(e.Raiz, ReporteArranque)}
	soltar, err := e.bloquear()
	if err != nil {
		return inf, err
	}
	defer soltar()
	marca := filepath.Join(e.Raiz, marcaArranque)
	if raw, err := os.ReadFile(marca); err == nil && strings.TrimSpace(string(raw)) == e.ArranqueID && !forzar {
		inf.YaRevisado = true
		return inf, nil
	}
	vs, errH, err := Mirar(e)
	if err != nil {
		return inf, err
	}
	inf.Registrados, inf.HerdrErr = len(vs), errH
	var volvieron []Vista
	for _, v := range vs {
		if m := noVolvio(e, v, errH); m != "" {
			inf.NoVolvieron = append(inf.NoVolvieron, Hallazgo{Registro: v.Registro, Motivo: m})
		} else {
			volvieron = append(volvieron, v)
		}
	}
	if n := len(inf.NoVolvieron); n > 0 {
		inf.AvisoErr = e.Avisar(fmt.Sprintf("No volvieron %d de %d sesiones registradas: %s. Detalle: %s", n, len(vs), nombres(inf.NoVolvieron), inf.Reporte))
	}
	if err := escribirAtomico(inf.Reporte, []byte(reporteArranque(e, inf, volvieron))); err != nil {
		return inf, err
	}
	if inf.AvisoErr != nil {
		return inf, fmt.Errorf("the Owner was not notified: %w", inf.AvisoErr)
	}
	return inf, escribirAtomico(marca, []byte(e.ArranqueID+"\n"))
}

func reporteArranque(e Entorno, inf Informe, volvieron []Vista) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Liveness check at boot\n\n")
	fmt.Fprintf(&b, "- Boot: %s (id %s)\n- Checked: %s\n", hora(e.Arranque), e.ArranqueID, hora(e.Ahora()))
	if inf.HerdrErr != nil {
		fmt.Fprintf(&b, "- Herdr: not readable (%v)\n", inf.HerdrErr)
	} else {
		fmt.Fprintf(&b, "- Herdr: read\n")
	}
	fmt.Fprintf(&b, "- Recorded: %d · came back: %d · did not come back: %d\n", inf.Registrados, len(volvieron), len(inf.NoVolvieron))
	switch {
	case len(inf.NoVolvieron) == 0:
		fmt.Fprintf(&b, "- Owner notified: no (nothing missing)\n")
	case inf.AvisoErr != nil:
		fmt.Fprintf(&b, "- Owner notified: FAILED (%v); the next shell tries again\n", inf.AvisoErr)
	default:
		fmt.Fprintf(&b, "- Owner notified: yes\n")
	}
	if len(inf.NoVolvieron) > 0 {
		fmt.Fprintf(&b, "\n## Did not come back\n\n| Session | Pane | Purpose | Cwd | Launched | Why |\n|---|---|---|---|---|---|\n")
		for _, h := range inf.NoVolvieron {
			r := h.Registro
			fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s |\n", r.Nombre, r.Panel, celda(r.Proposito), r.Cwd, hora(r.Lanzado), celda(h.Motivo))
		}
	}
	if len(volvieron) > 0 {
		fmt.Fprintf(&b, "\n## Came back\n\n| Session | Pane | Agent status | Last transcript write |\n|---|---|---|---|\n")
		for _, v := range volvieron {
			fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", v.Registro.Nombre, v.Registro.Panel, v.Panel.Estado, hora(v.Ultima))
		}
	}
	fmt.Fprintf(&b, "\nRelaunch a session and record it again with `orq vida registrar`; drop one that is not coming back with `orq vida cerrar NAME`.\n")
	return b.String()
}

func celda(s string) string { return strings.ReplaceAll(strings.ReplaceAll(s, "|", "/"), "\n", " ") }

// Vigilar is one stall pass: a recorded session whose Herdr agent is working and whose transcript
// has not moved for longer than Umbral is a stall. Each stall is notified once: the record keeps the
// transcript time it was notified at, so only a new write followed by a new silence notifies again.
// Idle, done or blocked sessions wait for someone and are never stalls. Herdr unreadable: no verdict.
func Vigilar(e Entorno) ([]Hallazgo, error) {
	soltar, err := e.bloquear()
	if err != nil {
		return nil, err
	}
	defer soltar()
	vs, errH, err := Mirar(e)
	if err != nil {
		return nil, err
	}
	if errH != nil {
		return nil, fmt.Errorf("Herdr could not be read; no stall verdict: %w", errH)
	}
	ahora := e.Ahora()
	var atascos []Hallazgo
	for _, v := range vs {
		if v.Panel == nil || v.Panel.Agente == "" || v.Panel.Estado != "working" {
			continue
		}
		ultima := v.Ultima
		if v.Registro.Lanzado.After(ultima) {
			ultima = v.Registro.Lanzado
		}
		quieto := ahora.Sub(ultima)
		if quieto <= Umbral || v.Registro.AtascoAvisado.Equal(ultima) {
			continue
		}
		r := v.Registro
		r.AtascoAvisado = ultima
		atascos = append(atascos, Hallazgo{Registro: r, Motivo: fmt.Sprintf("working, transcript silent for %d min (last write %s)", int(quieto.Minutes()), hora(v.Ultima))})
	}
	if len(atascos) == 0 {
		return nil, nil
	}
	if err := escribirAtomico(filepath.Join(e.Raiz, ReporteAtascos), []byte(reporteAtascos(ahora, atascos))); err != nil {
		return atascos, err
	}
	partes := make([]string, len(atascos))
	for i, h := range atascos {
		partes[i] = fmt.Sprintf("%s (panel %s, %d min)", h.Registro.Nombre, h.Registro.Panel, int(ahora.Sub(h.Registro.AtascoAvisado).Minutes()))
	}
	if err := e.Avisar(fmt.Sprintf("%d sesión(es) trabajando sin escribir hace más de %d min: %s", len(atascos), int(Umbral.Minutes()), strings.Join(partes, "; "))); err != nil {
		return atascos, fmt.Errorf("the Owner was not notified; the next pass tries again: %w", err)
	}
	// Marked only once the Owner was told.
	for _, h := range atascos {
		if err := e.guardar(h.Registro); err != nil {
			return atascos, err
		}
	}
	return atascos, nil
}

func reporteAtascos(ahora time.Time, hs []Hallazgo) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Stall notified\n\n- Checked: %s\n- Threshold: transcript silent for more than %d min while Herdr says working\n\n", hora(ahora), int(Umbral.Minutes()))
	fmt.Fprintf(&b, "| Session | Pane | Purpose | Cwd | Why |\n|---|---|---|---|---|\n")
	for _, h := range hs {
		r := h.Registro
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n", r.Nombre, r.Panel, celda(r.Proposito), r.Cwd, celda(h.Motivo))
	}
	fmt.Fprintf(&b, "\nLook at the pane (`herdr pane read PANE`). Each stall is notified once.\n")
	return b.String()
}
