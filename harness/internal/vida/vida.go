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
//	vida-atascos.md     the last watch notice (a death, a long block or a stall), for the Orchestrator
//	vida-pendiente.txt  one Spanish line every new terminal prints while the last boot check names
//	                    sessions that did not come back; absent when there are none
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

// Umbral: a working session whose transcript has not moved for longer than this is a stall, and a
// session blocked continuously for longer than this is notified.
const Umbral = 10 * time.Minute

// What the watch pass found.
const (
	TipoCaida   = "dead"    // its pane is gone or holds no agent
	TipoBloqueo = "blocked" // blocked continuously for more than Umbral
	TipoAtasco  = "stall"   // working with a silent transcript for more than Umbral
)

// File names under Raiz.
const (
	DirVivos        = "vivos"
	ReporteArranque = "vida-arranque.md"
	ReporteAtascos  = "vida-atascos.md"
	Pendiente       = "vida-pendiente.txt"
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
	// CaidaAvisada is when the Owner was told this session is gone (by the watch or the boot check).
	// It clears when the watch sees the session alive again, so a new death is a new notice.
	CaidaAvisada time.Time `json:"death_notified,omitzero"`
	// BloqueadoDesde is the first watch pass that saw it blocked, while it stays blocked.
	BloqueadoDesde time.Time `json:"blocked_since,omitzero"`
	BloqueoAvisado bool      `json:"block_notified,omitempty"`
	// NoVolvio is the boot id of the last boot check that reported it missing: it is pending.
	NoVolvio string `json:"missing_at_boot,omitempty"`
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

// Hallazgo is a session reported, and why. Tipo is set by the watch pass (TipoCaida, ...).
type Hallazgo struct {
	Registro Registro
	Motivo   string
	Tipo     string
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
	// A session recorded again starts clean: no notice given, not pending.
	r.Visto, r.AtascoAvisado, r.CaidaAvisada, r.BloqueadoDesde, r.BloqueoAvisado, r.NoVolvio = ahora, time.Time{}, time.Time{}, time.Time{}, false, ""
	soltar, err := e.bloquear()
	if err != nil {
		return err
	}
	defer soltar()
	if err := e.guardar(r); err != nil {
		return err
	}
	return e.escribirPendiente(false)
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
	if err != nil {
		return err
	}
	return e.escribirPendiente(false)
}

// legible: Leer could parse the record (Registrar never writes one without a pane).
func legible(r Registro) bool { return r.Panel != "" }

// escribirPendiente rewrites vida-pendiente.txt from the records: those the last boot check
// reported, and any unreadable one. None left: the file is removed, so a new terminal prints
// nothing. Only the boot check creates it (crear); recording or closing only shrinks it. Called
// with the lock held.
func (e Entorno) escribirPendiente(crear bool) error {
	ruta := filepath.Join(e.Raiz, Pendiente)
	if !crear {
		if _, err := os.Stat(ruta); errors.Is(err, os.ErrNotExist) {
			return nil
		}
	}
	regs, err := Leer(e)
	if err != nil {
		return err
	}
	var ns []string
	for _, r := range regs {
		if r.NoVolvio != "" || !legible(r) {
			ns = append(ns, r.Nombre)
		}
	}
	if len(ns) == 0 {
		if err := os.Remove(ruta); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	cuantas := fmt.Sprintf("no volvieron %d sesiones", len(ns))
	if len(ns) == 1 {
		cuantas = "no volvió 1 sesión"
	}
	linea := fmt.Sprintf("Cthulhu: %s (%s). Detalle: %s\n", cuantas, strings.Join(ns, ", "), filepath.Join(e.Raiz, ReporteArranque))
	return escribirAtomico(ruta, []byte(linea))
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
	// Each record says whether this report names it (pending until recorded again or closed) and,
	// once the Owner was told, that its death was notified, so the watch does not repeat it.
	falta := map[string]bool{}
	for _, h := range inf.NoVolvieron {
		falta[h.Registro.Nombre] = true
	}
	for _, v := range vs {
		r := v.Registro
		if !legible(r) {
			continue
		}
		r.NoVolvio = ""
		if falta[r.Nombre] {
			r.NoVolvio = e.ArranqueID
			if inf.AvisoErr == nil && r.CaidaAvisada.IsZero() {
				r.CaidaAvisada = e.Ahora()
			}
		}
		if err := e.guardar(r); err != nil {
			return inf, err
		}
	}
	if err := e.escribirPendiente(true); err != nil {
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

// Vigilar is one watch pass over the recorded sessions. Each finding is notified once, all of one
// pass in one notification:
//   - dead: its pane is gone or holds no agent while the machine stays up. Notified once; seen alive
//     again, a new death is a new notice.
//   - blocked: Herdr has said blocked at every pass for longer than Umbral (counted from the first
//     pass that saw it). Never at once: a short block is normal. Once it clears, a new block is new.
//   - stall: Herdr says working and the transcript has not moved for longer than Umbral. The record
//     keeps the transcript time it was notified at, so only a new write and a new silence notify again.
//
// Idle and done sessions wait for someone and are never reported. Herdr unreadable: no verdict.
// An unreadable record is left to the boot check, which reports it.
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
		return nil, fmt.Errorf("Herdr could not be read; no verdict: %w", errH)
	}
	ahora := e.Ahora()
	var hallazgos []Hallazgo
	var vistos []Registro // what this pass observed, without the notices: saved even if notifying fails
	for _, v := range vs {
		r := v.Registro
		if !legible(r) {
			continue
		}
		visto, cambio := r, false
		hallar := func(tipo, motivo string) {
			hallazgos = append(hallazgos, Hallazgo{Registro: r, Motivo: motivo, Tipo: tipo})
		}
		if v.Panel == nil || v.Panel.Agente == "" {
			if !r.BloqueadoDesde.IsZero() || r.BloqueoAvisado { // a dead session is not blocked
				r.BloqueadoDesde, r.BloqueoAvisado = time.Time{}, false
				visto.BloqueadoDesde, visto.BloqueoAvisado, cambio = time.Time{}, false, true
			}
			if r.CaidaAvisada.IsZero() {
				motivo := "pane " + r.Panel + " is gone"
				if v.Panel != nil {
					motivo = "pane " + r.Panel + " has no agent"
				}
				r.CaidaAvisada = ahora
				hallar(TipoCaida, motivo)
			}
			if cambio {
				vistos = append(vistos, visto)
			}
			continue
		}
		if !r.CaidaAvisada.IsZero() { // alive again
			r.CaidaAvisada, visto.CaidaAvisada, cambio = time.Time{}, time.Time{}, true
		}
		if v.Panel.Estado == "blocked" {
			if r.BloqueadoDesde.IsZero() {
				r.BloqueadoDesde, visto.BloqueadoDesde, cambio = ahora, ahora, true
			} else if bloqueado := ahora.Sub(r.BloqueadoDesde); bloqueado > Umbral && !r.BloqueoAvisado {
				r.BloqueoAvisado = true
				hallar(TipoBloqueo, fmt.Sprintf("blocked for %d min (first seen blocked %s)", int(bloqueado.Minutes()), hora(r.BloqueadoDesde)))
			}
		} else if !r.BloqueadoDesde.IsZero() || r.BloqueoAvisado { // the block cleared
			r.BloqueadoDesde, r.BloqueoAvisado = time.Time{}, false
			visto.BloqueadoDesde, visto.BloqueoAvisado, cambio = time.Time{}, false, true
		}
		if v.Panel.Estado == "working" {
			ultima := v.Ultima
			if r.Lanzado.After(ultima) {
				ultima = r.Lanzado
			}
			if quieto := ahora.Sub(ultima); quieto > Umbral && !r.AtascoAvisado.Equal(ultima) {
				r.AtascoAvisado = ultima
				hallar(TipoAtasco, fmt.Sprintf("working, transcript silent for %d min (last write %s)", int(quieto.Minutes()), hora(v.Ultima)))
			}
		}
		if cambio {
			vistos = append(vistos, visto)
		}
	}
	if len(hallazgos) == 0 {
		return nil, e.guardarTodos(vistos)
	}
	if err := escribirAtomico(filepath.Join(e.Raiz, ReporteAtascos), []byte(reporteAtascos(ahora, hallazgos))); err != nil {
		return hallazgos, err
	}
	if err := e.Avisar(textoVigilar(ahora, hallazgos)); err != nil {
		if errG := e.guardarTodos(vistos); errG != nil {
			return hallazgos, errG
		}
		return hallazgos, fmt.Errorf("the Owner was not notified; the next pass tries again: %w", err)
	}
	// The notices are marked only once the Owner was told.
	notificados := map[string]bool{}
	for _, h := range hallazgos {
		notificados[h.Registro.Nombre] = true
		if err := e.guardar(h.Registro); err != nil {
			return hallazgos, err
		}
	}
	var resto []Registro
	for _, r := range vistos {
		if !notificados[r.Nombre] {
			resto = append(resto, r)
		}
	}
	return hallazgos, e.guardarTodos(resto)
}

func (e Entorno) guardarTodos(rs []Registro) error {
	for _, r := range rs {
		if err := e.guardar(r); err != nil {
			return err
		}
	}
	return nil
}

// textoVigilar is the one notification of a watch pass, in Spanish (the Owner reads it).
func textoVigilar(ahora time.Time, hs []Hallazgo) string {
	var caidas, bloqueos, atascos []string
	for _, h := range hs {
		r := h.Registro
		switch h.Tipo {
		case TipoCaida:
			por := "el panel ya no existe"
			if strings.HasSuffix(h.Motivo, "has no agent") {
				por = "el panel no tiene agente"
			}
			caidas = append(caidas, fmt.Sprintf("%s (panel %s, %s)", r.Nombre, r.Panel, por))
		case TipoBloqueo:
			bloqueos = append(bloqueos, fmt.Sprintf("%s (panel %s, %d min)", r.Nombre, r.Panel, int(ahora.Sub(r.BloqueadoDesde).Minutes())))
		case TipoAtasco:
			atascos = append(atascos, fmt.Sprintf("%s (panel %s, %d min)", r.Nombre, r.Panel, int(ahora.Sub(r.AtascoAvisado).Minutes())))
		}
	}
	var partes []string
	if len(caidas) > 0 {
		partes = append(partes, fmt.Sprintf("%d sesión(es) caída(s): %s", len(caidas), strings.Join(caidas, "; ")))
	}
	if len(bloqueos) > 0 {
		partes = append(partes, fmt.Sprintf("%d sesión(es) bloqueada(s) hace más de %d min: %s", len(bloqueos), int(Umbral.Minutes()), strings.Join(bloqueos, "; ")))
	}
	if len(atascos) > 0 {
		partes = append(partes, fmt.Sprintf("%d sesión(es) trabajando sin escribir hace más de %d min: %s", len(atascos), int(Umbral.Minutes()), strings.Join(atascos, "; ")))
	}
	return strings.Join(partes, ". ")
}

func reporteAtascos(ahora time.Time, hs []Hallazgo) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Watch: sessions notified\n\n- Checked: %s\n", hora(ahora))
	fmt.Fprintf(&b, "- dead: pane gone or no agent. blocked: blocked for more than %d min. stall: working with the transcript silent for more than %d min.\n\n", int(Umbral.Minutes()), int(Umbral.Minutes()))
	fmt.Fprintf(&b, "| Session | Kind | Pane | Purpose | Cwd | Why |\n|---|---|---|---|---|---|\n")
	for _, h := range hs {
		r := h.Registro
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s |\n", r.Nombre, h.Tipo, r.Panel, celda(r.Proposito), r.Cwd, celda(h.Motivo))
	}
	fmt.Fprintf(&b, "\nLook at the pane (`herdr pane read PANE`); a dead session: relaunch and `orq vida registrar` it, or `orq vida cerrar NAME`. Each finding is notified once.\n")
	return b.String()
}
