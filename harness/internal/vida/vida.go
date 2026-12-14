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
//	vida-orq-pendientes.md  every watch notice for the Orchestrator, kept even when its prompt
//	                    could not be given; the Orchestrator deletes a line once handled
//
// Who is told (Owner's decision, 02/12): what the Orchestrator can handle (a session dead, blocked
// or stalled) goes to it, by a prompt in its pane; the Owner hears only what is his: sessions cut by
// a shutdown, and the Orchestrator itself stopped or out of reach. The Orchestrator closed while
// nothing is pending (no other record, no unhandled line in vida-orq-pendientes.md) ended normally:
// the Owner is not told (Owner's correction, 02/12 night). The Owner's words name each
// session by what it does for him (ParaOwner) and end in one action; the details stay in the
// English reports.
//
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
	"unicode/utf8"

	"orq/internal/sysinfo"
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
	PendientesOrq   = "vida-orq-pendientes.md"
	marcaArranque   = "vida-arranque.id"
	candado         = "vida.lock"
)

// NombreOrquestador is the record whose pane receives the watch's notices.
const NombreOrquestador = "orquestador"

// Where a watch notice went.
const (
	DestinoOrquestador = "orchestrator"
	DestinoArchivo     = "orchestrator's pending file only (it is blocked; Herdr refuses a prompt)"
	DestinoOwner       = "owner"
	DestinoNadie       = "nobody (the Orchestrator ended normally: nothing pending)"
)

// Registro is one session that should be alive.
type Registro struct {
	Heavy       string             `json:"heavy,omitempty"`
	Nombre      string             `json:"name"`
	Panel       string             `json:"pane,omitempty"`
	PID         int                `json:"pid,omitempty"`
	Starttime   uint64             `json:"starttime,omitempty"`
	Log         string             `json:"log,omitempty"`
	Role        string             `json:"role,omitempty"`
	RAMGB       float64            `json:"ram_budget_gb,omitempty"`
	Supervisor  *sysinfo.ProcesoID `json:"supervisor,omitempty"`
	Scope       string             `json:"scope_path,omitempty"`
	Cwd         string             `json:"cwd"`
	Proposito   string             `json:"purpose"`
	ParaOwner   string             `json:"para_owner,omitempty"` // what it does for the Owner, in Spanish: the Owner's words name it so
	Lanzado     time.Time          `json:"launched"`
	Visto       time.Time          `json:"last_seen"`   // when it was last recorded alive: its launch or re-record
	Transcripts string             `json:"transcripts"` // Claude transcript directory (or one transcript file)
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
	// NoVolvioComo is how it was missing (FaltaSinPanel, FaltaSinAgente, FaltaCallado, FaltaHerdr):
	// for the Orchestrator, it picks the Owner's action at boot.
	NoVolvioComo string `json:"missing_how,omitempty"`
}

// How a session was missing at boot.
const (
	FaltaHerdr     = "herdr unreadable"
	FaltaSinPanel  = "pane gone"
	FaltaSinAgente = "no agent"
	FaltaCallado   = "agent silent" // its pane holds an agent that has not written since the boot
)

// Herdr is the only thing vida asks the multiplexer: its panes, with agent and status.
type Herdr interface {
	Paneles(ctx context.Context) ([]terminal.PanelEstado, error)
}

// Entorno is the machine as vida sees it. Tests replace every field.
type Entorno struct {
	Raiz   string
	Herdr  Herdr
	Avisar func(texto string) error // a desktop notification for the Owner
	// AvisarOrquestador submits a prompt to the Orchestrator's pane (herdr agent prompt).
	AvisarOrquestador func(panel, texto string) error
	Ahora             func() time.Time
	Arranque          time.Time // when this boot started
	ArranqueID        string    // changes on every boot
}

// Hallazgo is a session reported, and why. Tipo and Destino are set by the watch pass.
type Hallazgo struct {
	Registro Registro
	Motivo   string
	Tipo     string
	Destino  string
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

// Bloquear takes the lock every writer and run admission shares.
func (e Entorno) Bloquear() (func(), error) {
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
	soltar, err := e.Bloquear()
	if err != nil {
		return err
	}
	defer soltar()
	return RegistrarConCandado(e, r)
}

// RegistrarConCandado registers within a transaction that already holds Bloquear.
func RegistrarConCandado(e Entorno, r Registro) error {
	if !nombreValido.MatchString(r.Nombre) {
		return fmt.Errorf("invalid name %q: letters, digits, '.', '_' and '-', starting with a letter or digit", r.Nombre)
	}
	if !legible(r) {
		return errors.New("a record needs the Herdr pane or PID and start time of the session")
	}
	if r.PID == 0 && r.Transcripts == "" {
		return errors.New("a record needs the session's transcript directory")
	}
	if r.ParaOwner != "" && !fraseValida(r.ParaOwner) {
		return fmt.Errorf("the phrase for the Owner %q breaks his rules: a short Spanish phrase (at most 120 characters) with no pane id, no path, no flag and no '.', '?' or '!'", r.ParaOwner)
	}
	ahora := e.Ahora()
	if r.Lanzado.IsZero() {
		r.Lanzado = ahora
	}
	// A session recorded again starts clean: no notice given, not pending.
	r.Visto, r.AtascoAvisado, r.CaidaAvisada, r.BloqueadoDesde, r.BloqueoAvisado, r.NoVolvio, r.NoVolvioComo = ahora, time.Time{}, time.Time{}, time.Time{}, false, "", ""
	if err := e.guardar(r); err != nil {
		return err
	}
	return e.escribirPendiente(false)
}

// Cerrar removes the record of a session closed on purpose. An unknown name is an error: a typo
// would otherwise leave the real record open.
func Cerrar(e Entorno, nombre string) error {
	soltar, err := e.Bloquear()
	if err != nil {
		return err
	}
	defer soltar()
	return CerrarConCandado(e, nombre)
}

// CerrarConCandado removes a record within a transaction that already holds Bloquear.
func CerrarConCandado(e Entorno, nombre string) error {
	if !nombreValido.MatchString(nombre) {
		return fmt.Errorf("invalid name %q", nombre)
	}
	err := os.Remove(filepath.Join(e.dirVivos(), nombre+".json"))
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("no record named %s (orq vida ver)", nombre)
	}
	if err != nil {
		return err
	}
	return e.escribirPendiente(false)
}

var panelEnTexto = regexp.MustCompile(`w\d+:p`)

// fraseValida: one short phrase the Owner can read inside a sentence: no pane id, no path, no
// flag, no sentence end of its own.
func fraseValida(s string) bool {
	return s != "" && utf8.RuneCountInString(s) <= 120 && !panelEnTexto.MatchString(s) &&
		!strings.ContainsAny(s, "/.?!¿¡…\n") && !strings.Contains(s, "--")
}

// frase is how the Owner's words name a session: its ParaOwner phrase, else its purpose, else (a
// purpose that breaks his rules, or an unreadable record) a plain phrase.
func frase(r Registro) string {
	switch {
	case r.ParaOwner != "":
		return r.ParaOwner
	case fraseValida(r.Proposito):
		return r.Proposito
	}
	return "un trabajo sin descripción"
}

// listar joins phrases the Spanish way: "a", "a y b", "a, b y c".
func listar(fs []string) string {
	if len(fs) < 2 {
		return strings.Join(fs, "")
	}
	return strings.Join(fs[:len(fs)-1], ", ") + " y " + fs[len(fs)-1]
}

// EstadoOrquestador is where the Orchestrator is when the Owner must act: his action has to be one
// he can do in that state (Atena's condition 5).
type EstadoOrquestador int

const (
	OrquestadorVivo      EstadoOrquestador = iota // its pane holds an agent: it can be talked to
	OrquestadorSinAgente                          // its pane is there, with no agent
	OrquestadorSinPanel                           // its pane is gone, or there is no record named orquestador
)

// The Owner's texts (Spanish, at most two sentences, one action sequence). An Orchestrator that is
// not running takes 2 or 3 steps to bring back (open a pane, start Claude, «retoma»): a one-step
// relaunch is not built here. "10 minutos" is Umbral. A stall is not a confirmed block (the
// Orchestrator may be thinking): its action is conditional ("Si sigue igual, abre Herdr ...").
const (
	accionOrquestador = "Abre Herdr y dile al Orquestador «retoma»."
	accionSinAgente   = "Abre su pestaña en Herdr, escribe «claude» y después «retoma»."
	accionSinPanel    = "Abre una pestaña nueva en Herdr en la carpeta cthulhu-orchestrator, escribe «claude» y después «retoma»."

	TextoOrquestadorAtascado  = "El Orquestador lleva más de 10 minutos sin actividad visible; puede estar pensando o detenido. Si sigue igual, abre Herdr y escríbele «retoma» en su pestaña."
	TextoOrquestadorBloqueado = "El Orquestador espera tu respuesta desde hace más de 10 minutos. Abre Herdr y contesta lo que pregunta en su pestaña."
	TextoOrquestadorSinAgente = "El Orquestador se cerró. " + accionSinAgente
	TextoOrquestadorSinPanel  = "El Orquestador se cerró junto con su pestaña. " + accionSinPanel
)

// TextoArranque: sessions cut by a shutdown. The balloon, and after "Cthulhu: " the terminal line.
// The action is keyed on whether the Orchestrator came back: back, the Owner tells it «retoma»;
// not back, the step that brings it back. frases leaves the Orchestrator out when it is not back
// (the second clause names it); empty, it is the only one cut.
func TextoArranque(frases []string, orq EstadoOrquestador) string {
	corte := ""
	switch len(frases) {
	case 0:
	case 1:
		corte = "Se cortó 1 trabajo por el apagado: " + frases[0]
	default:
		corte = fmt.Sprintf("Se cortaron %d trabajos por el apagado: %s", len(frases), listar(frases))
	}
	switch {
	case orq == OrquestadorVivo:
		return corte + ". " + accionOrquestador
	case corte == "" && orq == OrquestadorSinAgente:
		return "El Orquestador se cortó por el apagado. " + accionSinAgente
	case corte == "":
		return "El Orquestador se cortó por el apagado junto con su pestaña. " + accionSinPanel
	case orq == OrquestadorSinAgente:
		return corte + "; el Orquestador también se cortó. " + accionSinAgente
	}
	return corte + "; el Orquestador también se cortó junto con su pestaña. " + accionSinPanel
}

// estadoArranque is where the last boot check left the Orchestrator: back (or recorded again since),
// its pane with no agent, or its pane gone. No record, or an unreadable one, reads as pane gone. An
// agent in its pane that has not written since the boot can still be talked to.
func estadoArranque(regs []Registro) EstadoOrquestador {
	for _, r := range regs {
		if r.Nombre != NombreOrquestador {
			continue
		}
		switch {
		case !legible(r):
			return OrquestadorSinPanel
		case r.NoVolvio == "", r.NoVolvioComo == FaltaCallado:
			return OrquestadorVivo
		case r.NoVolvioComo == FaltaSinAgente:
			return OrquestadorSinAgente
		}
		return OrquestadorSinPanel
	}
	return OrquestadorSinPanel
}

// textoArranque is the Owner's boot text for the records as the last boot check left them: those it
// reported and any unreadable one. "" when none is pending.
func textoArranque(regs []Registro) string {
	orq := estadoArranque(regs)
	var fs []string
	pendientes := 0
	for _, r := range regs {
		if r.NoVolvio == "" && legible(r) {
			continue
		}
		pendientes++
		if r.Nombre == NombreOrquestador && orq != OrquestadorVivo {
			continue // named by the action's clause
		}
		fs = append(fs, frase(r))
	}
	if pendientes == 0 {
		return ""
	}
	return TextoArranque(fs, orq)
}

// TextoSinOrquestador: sessions stopped while the Orchestrator could not be told. The action is
// the step that brings the Orchestrator back, in the state it is in.
func TextoSinOrquestador(frases []string, orq EstadoOrquestador) string {
	detuvo := "Se detuvo 1 trabajo: " + frases[0]
	if len(frases) > 1 {
		detuvo = fmt.Sprintf("Se detuvieron %d trabajos: %s", len(frases), listar(frases))
	}
	switch orq {
	case OrquestadorSinAgente:
		return detuvo + "; el Orquestador también se cerró. " + accionSinAgente
	case OrquestadorSinPanel:
		return detuvo + "; el Orquestador también se cerró junto con su pestaña. " + accionSinPanel
	}
	return detuvo + ". " + accionOrquestador
}

// TextoOrquestador: the Orchestrator itself found dead, blocked or stalled by the watch.
func TextoOrquestador(tipo string, orq EstadoOrquestador) string {
	switch {
	case tipo == TipoAtasco:
		return TextoOrquestadorAtascado
	case tipo == TipoBloqueo:
		return TextoOrquestadorBloqueado
	case orq == OrquestadorSinAgente:
		return TextoOrquestadorSinAgente
	}
	return TextoOrquestadorSinPanel
}

// legible: Leer could parse the record (Registrar never writes one without a pane).
func legible(r Registro) bool { return r.Panel != "" || (r.PID > 0 && r.Starttime > 0) }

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
	texto := textoArranque(regs)
	if texto == "" {
		if err := os.Remove(ruta); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	return escribirAtomico(ruta, []byte("Cthulhu: "+texto+"\n"))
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
	Vivo     bool                  // PID record whose identity still matches /proc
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
	var paneles []terminal.PanelEstado
	var errH error
	for _, r := range regs {
		if r.PID == 0 {
			paneles, errH = e.Herdr.Paneles(context.Background())
			break
		}
	}
	por := map[string]terminal.PanelEstado{}
	for _, p := range paneles {
		por[p.ID] = p
	}
	vs := make([]Vista, 0, len(regs))
	for _, r := range regs {
		v := Vista{Registro: r, Ultima: UltimaEscritura(r.Transcripts)}
		if r.PID > 0 {
			v.Vivo = sysinfo.Vivo(sysinfo.ProcesoID{PID: r.PID, Starttime: r.Starttime})
			v.Ultima = UltimaEscritura(r.Log)
		} else if p, ok := por[r.Panel]; ok && errH == nil {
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

// noVolvio says why a recorded session is not alive after this boot ("" if it came back), and how
// it is missing (a Falta value): its pane must exist with an agent, and its transcript must have
// been written after both its record's last-seen time and the boot.
func noVolvio(e Entorno, v Vista, errH error) (string, string) {
	if v.Registro.PID > 0 {
		if v.Vivo {
			return "", ""
		}
		return fmt.Sprintf("process %d is gone", v.Registro.PID), FaltaSinAgente
	}
	ref := v.Registro.Visto
	if e.Arranque.After(ref) {
		ref = e.Arranque
	}
	switch {
	case errH != nil:
		return "Herdr could not be read: " + errH.Error(), FaltaHerdr
	case v.Panel == nil:
		return "pane " + v.Registro.Panel + " is gone", FaltaSinPanel
	case v.Panel.Agente == "":
		return "pane " + v.Registro.Panel + " has no agent", FaltaSinAgente
	case !v.Ultima.After(ref):
		return fmt.Sprintf("transcript not written since %s (last write %s)", hora(ref), hora(v.Ultima)), FaltaCallado
	}
	return "", ""
}

// RevisarArranque compares the records with reality, once per boot (forzar runs it again). When
// any session did not come back it notifies the Owner once, naming how many and which. It always
// writes the report for the Orchestrator. If the notification fails, the boot is not marked as
// checked, so the next shell tries again.
func RevisarArranque(e Entorno, forzar bool) (Informe, error) {
	inf := Informe{Reporte: filepath.Join(e.Raiz, ReporteArranque)}
	soltar, err := e.Bloquear()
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
	// Each record says whether this report names it, and how (pending until recorded again or
	// closed); the Owner's text is made from the records so marked, as the terminal line is.
	var volvieron []Vista
	regs := make([]Registro, len(vs))
	for i, v := range vs {
		r := v.Registro
		m, como := noVolvio(e, v, errH)
		if m != "" {
			inf.NoVolvieron = append(inf.NoVolvieron, Hallazgo{Registro: r, Motivo: m})
		} else {
			volvieron = append(volvieron, v)
		}
		if legible(r) {
			r.NoVolvio, r.NoVolvioComo = "", ""
			if m != "" {
				r.NoVolvio, r.NoVolvioComo = e.ArranqueID, como
			}
		}
		regs[i] = r
	}
	if len(inf.NoVolvieron) > 0 {
		inf.AvisoErr = e.Avisar(textoArranque(regs))
	}
	if err := escribirAtomico(inf.Reporte, []byte(reporteArranque(e, inf, volvieron))); err != nil {
		return inf, err
	}
	// Once the Owner was told, each missing record notes its death was notified, so the watch does
	// not repeat it.
	for _, r := range regs {
		if !legible(r) {
			continue
		}
		if r.NoVolvio != "" && inf.AvisoErr == nil && r.CaidaAvisada.IsZero() {
			r.CaidaAvisada = e.Ahora()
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
			if v.Registro.PID > 0 {
				fmt.Fprintf(&b, "| %s | PID %d | alive | %s |\n", v.Registro.Nombre, v.Registro.PID, hora(v.Ultima))
			} else {
				fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", v.Registro.Nombre, v.Registro.Panel, v.Panel.Estado, hora(v.Ultima))
			}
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
// The Orchestrator dead with nothing pending (no other record, no unhandled line in its pending
// file) ended normally: nobody is told, its pending file gets no line, and the watch report says so
// in one line. Its record keeps the death as notified, so it is not reported again.
//
// Idle and done sessions wait for someone and are never reported. Herdr unreadable: no verdict.
// An unreadable record is left to the boot check, which reports it.
func Vigilar(e Entorno) ([]Hallazgo, error) {
	soltar, err := e.Bloquear()
	if err != nil {
		return nil, err
	}
	defer soltar()
	vs, errH, err := Mirar(e)
	if err != nil {
		return nil, err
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
		if r.PID > 0 {
			if !v.Vivo && r.CaidaAvisada.IsZero() {
				r.CaidaAvisada = ahora
				hallar(TipoCaida, fmt.Sprintf("process %d is gone", r.PID))
			}
			continue
		}
		if errH != nil {
			continue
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
		if errH != nil {
			return nil, fmt.Errorf("Herdr could not be read; no verdict: %w", errH)
		}
		return nil, e.guardarTodos(vistos)
	}
	reporte := filepath.Join(e.Raiz, ReporteAtascos)
	var destino string
	if e.terminoNormal(vs, hallazgos) {
		destino = DestinoNadie
		if err := escribirAtomico(reporte, []byte(reporteAtascos(ahora, hallazgos)+finNormal)); err != nil {
			return hallazgos, err
		}
	} else {
		if err := escribirAtomico(reporte, []byte(reporteAtascos(ahora, hallazgos))); err != nil {
			return hallazgos, err
		}
		linea := lineaOrquestador(hallazgos, reporte, filepath.Join(e.Raiz, PendientesOrq))
		// Kept for the Orchestrator as well as prompted: a notice it cannot take now is not lost.
		if err := e.anotarOrquestador(ahora, linea); err != nil {
			return hallazgos, err
		}
		destino, err = e.entregar(vs, hallazgos, linea)
		if err != nil {
			if errG := e.guardarTodos(vistos); errG != nil {
				return hallazgos, errG
			}
			return hallazgos, fmt.Errorf("nobody was notified; the next pass tries again: %w", err)
		}
	}
	for i := range hallazgos {
		hallazgos[i].Destino = destino
	}
	// The notices are marked only once someone was told.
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

// finNormal is the watch report's line when the Orchestrator ended normally.
const finNormal = "\nThe Orchestrator ended normally: nothing pending (no other record, no unhandled line in " + PendientesOrq + "); the Owner was not told.\n"

// terminoNormal: the pass found only the Orchestrator dead (pane gone or no agent), no other record
// exists, and its pending file holds no unhandled line. Called with the lock held, before this
// pass's line is added to the pending file.
func (e Entorno) terminoNormal(vs []Vista, hs []Hallazgo) bool {
	if len(hs) != 1 || hs[0].Registro.Nombre != NombreOrquestador || hs[0].Tipo != TipoCaida {
		return false
	}
	for _, v := range vs {
		if v.Registro.Nombre != NombreOrquestador { // unreadable records count: they are pending too
			return false
		}
	}
	return !e.lineaPendiente()
}

// lineaPendiente: the Orchestrator's pending file holds a notice line ("- ...") not yet deleted. A
// file that cannot be read counts as pending, so the Owner is told rather than not.
func (e Entorno) lineaPendiente() bool {
	raw, err := os.ReadFile(filepath.Join(e.Raiz, PendientesOrq))
	if errors.Is(err, os.ErrNotExist) {
		return false
	}
	if err != nil {
		return true
	}
	for _, l := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "- ") {
			return true
		}
	}
	return false
}

func (e Entorno) guardarTodos(rs []Registro) error {
	for _, r := range rs {
		if err := e.guardar(r); err != nil {
			return err
		}
	}
	return nil
}

// entregar gives the pass's notice to whoever it belongs to (Owner's decision, 02/12):
//   - the Orchestrator itself is dead, blocked or stalled: the Owner, with the action for that
//     state; the other findings wait in the Orchestrator's pending file (dead with nothing pending
//     never reaches here: Vigilar's terminoNormal);
//   - no record named orquestador, its pane gone or without an agent: the Owner, with the step that
//     brings the Orchestrator back;
//   - the Orchestrator is blocked: Herdr refuses a prompt, so the pending file only (its own block,
//     past Umbral, is the Owner's);
//   - otherwise a prompt in the Orchestrator's pane; if it fails, the Owner.
func (e Entorno) entregar(vs []Vista, hs []Hallazgo, linea string) (string, error) {
	var orq *Vista
	for i := range vs {
		if vs[i].Registro.Nombre == NombreOrquestador {
			orq = &vs[i]
		}
	}
	estado := OrquestadorVivo
	switch {
	case orq == nil || orq.Panel == nil:
		estado = OrquestadorSinPanel
	case orq.Panel.Agente == "":
		estado = OrquestadorSinAgente
	}
	var otros []string
	for _, h := range hs {
		if h.Registro.Nombre == NombreOrquestador {
			return DestinoOwner, e.Avisar(TextoOrquestador(h.Tipo, estado))
		}
		otros = append(otros, frase(h.Registro))
	}
	switch {
	case estado != OrquestadorVivo || e.AvisarOrquestador == nil:
		return DestinoOwner, e.Avisar(TextoSinOrquestador(otros, estado))
	case orq.Panel.Estado == "blocked":
		return DestinoArchivo, nil
	}
	err := e.AvisarOrquestador(orq.Registro.Panel, linea)
	if err == nil {
		return DestinoOrquestador, nil
	}
	if errO := e.Avisar(TextoSinOrquestador(otros, estado)); errO != nil {
		return DestinoOwner, fmt.Errorf("prompt to the Orchestrator: %v; Owner: %w", err, errO)
	}
	return DestinoOwner, nil
}

// lineaOrquestador is the pass's notice for the Orchestrator: one English line with the details.
func lineaOrquestador(hs []Hallazgo, reporte, pendientes string) string {
	partes := make([]string, len(hs))
	for i, h := range hs {
		partes[i] = fmt.Sprintf("%s %s (pane %s): %s", h.Tipo, h.Registro.Nombre, h.Registro.Panel, h.Motivo)
	}
	return fmt.Sprintf("[vida] %s. Report: %s; kept in %s (delete a line once handled)", strings.Join(partes, "; "), reporte, pendientes)
}

// anotarOrquestador appends the notice to the Orchestrator's pending file. Called with the lock held.
func (e Entorno) anotarOrquestador(ahora time.Time, linea string) error {
	ruta := filepath.Join(e.Raiz, PendientesOrq)
	f, err := os.OpenFile(ruta, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	if st, err := f.Stat(); err == nil && st.Size() == 0 {
		fmt.Fprintf(f, "# Liveness notices for the Orchestrator\n\nEach line is also prompted in the Orchestrator's pane when it can take one. Delete a line once handled.\n\n")
	}
	_, err = fmt.Fprintf(f, "- %s %s\n", hora(ahora), linea)
	return err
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
