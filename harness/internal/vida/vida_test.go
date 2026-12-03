package vida

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"orq/internal/terminal"
)

// herdrFalso answers `herdr pane list` from a fixed list; the tests never call the real herdr.
type herdrFalso struct {
	paneles []terminal.PanelEstado
	err     error
}

func (h *herdrFalso) Paneles(context.Context) ([]terminal.PanelEstado, error) {
	return h.paneles, h.err
}

// mundo is a fake machine: a clock, a boot, Herdr and a notifier that only records. Never powershell.exe.
type mundo struct {
	t      *testing.T
	ahora  time.Time
	herdr  *herdrFalso
	avisos []string // the Owner's desktop notifications
	orq    []string // prompts to the Orchestrator's pane: "PANE TEXT"
	orqErr error    // herdr agent prompt fails
	e      Entorno
}

var t0 = time.Date(2026, 12, 2, 15, 0, 0, 0, time.UTC)

func nuevoMundo(t *testing.T) *mundo {
	m := &mundo{t: t, ahora: t0, herdr: &herdrFalso{}}
	m.e = Entorno{
		Raiz:   t.TempDir(),
		Herdr:  m.herdr,
		Avisar: func(texto string) error { m.avisos = append(m.avisos, texto); return nil },
		AvisarOrquestador: func(panel, texto string) error {
			if m.orqErr != nil {
				return m.orqErr
			}
			m.orq = append(m.orq, panel+" "+texto)
			return nil
		},
		Ahora:      func() time.Time { return m.ahora },
		Arranque:   t0.Add(-24 * time.Hour),
		ArranqueID: "boot-1",
	}
	return m
}

// transcript makes a Claude transcript directory whose newest .jsonl was written at cuando.
func (m *mundo) transcript(nombre string, cuando time.Time) string {
	m.t.Helper()
	dir := filepath.Join(m.t.TempDir(), nombre)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		m.t.Fatal(err)
	}
	m.escribir(dir, cuando)
	return dir
}

// escribir touches the session's transcript file at cuando, as Claude does on every turn.
func (m *mundo) escribir(dir string, cuando time.Time) {
	m.t.Helper()
	f := filepath.Join(dir, "sesion.jsonl")
	if err := os.WriteFile(f, []byte("{}\n"), 0o644); err != nil {
		m.t.Fatal(err)
	}
	if err := os.Chtimes(f, cuando, cuando); err != nil {
		m.t.Fatal(err)
	}
}

func (m *mundo) registrar(nombre, panel, transcripts string) {
	m.t.Helper()
	if err := Registrar(m.e, Registro{Nombre: nombre, Panel: panel, Cwd: "/w/" + nombre, Proposito: "build " + nombre, Transcripts: transcripts}); err != nil {
		m.t.Fatalf("registrar %s: %v", nombre, err)
	}
}

// registrarPara records a session with the phrase the Owner reads for it.
func (m *mundo) registrarPara(nombre, panel, transcripts, paraOwner string) {
	m.t.Helper()
	if err := Registrar(m.e, Registro{Nombre: nombre, Panel: panel, Cwd: "/w/" + nombre, Proposito: "build " + nombre, ParaOwner: paraOwner, Transcripts: transcripts}); err != nil {
		m.t.Fatalf("registrar %s: %v", nombre, err)
	}
}

// conOrquestador records the Orchestrator (the record named orquestador) on pane w1:p0, idle and
// writing: the watch's notices go to it.
func (m *mundo) conOrquestador() {
	m.t.Helper()
	m.registrarPara("orquestador", "w1:p0", m.transcript("orquestador", m.ahora), "el Orquestador")
	m.panel("w1:p0", "idle")
}

// estado changes what Herdr says of one pane.
func (m *mundo) estado(id, estado string) {
	for i := range m.herdr.paneles {
		if m.herdr.paneles[i].ID == id {
			m.herdr.paneles[i].Estado = estado
			return
		}
	}
	m.panel(id, estado)
}

// quitar closes a pane in Herdr.
func (m *mundo) quitar(id string) {
	ps := m.herdr.paneles[:0]
	for _, p := range m.herdr.paneles {
		if p.ID != id {
			ps = append(ps, p)
		}
	}
	m.herdr.paneles = ps
}

func (m *mundo) panel(id, estado string) {
	m.herdr.paneles = append(m.herdr.paneles, terminal.PanelEstado{ID: id, Agente: "claude", Estado: estado, Cwd: "/w"})
}

func leerReporte(t *testing.T, ruta string) string {
	t.Helper()
	raw, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatalf("no report for the Orchestrator: %v", err)
	}
	return string(raw)
}

// The ordinary case first: a session that came back (pane with an agent, transcript written after
// the boot and after its record) raises nothing, and the report still says what was checked.
func TestArranqueSesionQueVolvioNoAvisa(t *testing.T) {
	m := nuevoMundo(t)
	tr := m.transcript("ok", t0.Add(-time.Hour))
	m.registrar("builder-ok", "w1:p1", tr)
	m.ahora = t0.Add(2 * time.Hour)
	m.e.Arranque, m.e.ArranqueID = t0.Add(time.Hour), "boot-2"
	m.escribir(tr, t0.Add(90*time.Minute))
	m.panel("w1:p1", "idle")
	inf, err := RevisarArranque(m.e, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.avisos) != 0 || len(inf.NoVolvieron) != 0 {
		t.Fatalf("a session that came back was reported: avisos %q, informe %+v", m.avisos, inf)
	}
	if inf.Registrados != 1 || !strings.Contains(leerReporte(t, inf.Reporte), "builder-ok") {
		t.Fatalf("the report does not list what was checked: %+v", inf)
	}
}

// Missing pane → reported, in the notification and in the report the Orchestrator reads.
func TestArranquePanelAusenteSeReporta(t *testing.T) {
	m := nuevoMundo(t)
	m.registrar("builder-s0", "w1:p1", m.transcript("s0", t0))
	m.registrar("canvas", "w1:p2", m.transcript("canvas", t0))
	m.ahora = t0.Add(time.Hour)
	m.e.Arranque, m.e.ArranqueID = t0.Add(30*time.Minute), "boot-2"
	inf, err := RevisarArranque(m.e, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.avisos) != 1 {
		t.Fatalf("want one notification, got %q", m.avisos)
	}
	for _, w := range []string{"2", "builder-s0", "canvas"} {
		if !strings.Contains(m.avisos[0], w) {
			t.Errorf("notification %q lacks %q (how many and which)", m.avisos[0], w)
		}
	}
	rep := leerReporte(t, inf.Reporte)
	for _, w := range []string{"builder-s0", "w1:p1", "canvas", "w1:p2", "build canvas"} {
		if !strings.Contains(rep, w) {
			t.Errorf("report lacks %q:\n%s", w, rep)
		}
	}
	if len(inf.NoVolvieron) != 2 {
		t.Fatalf("informe %+v", inf)
	}
}

// A pane that exists but holds no agent (a bare shell after the reboot) is not the session.
func TestArranquePanelSinAgenteSeReporta(t *testing.T) {
	m := nuevoMundo(t)
	tr := m.transcript("x", t0)
	m.registrar("builder-x", "w1:p1", tr)
	m.ahora = t0.Add(time.Hour)
	m.e.Arranque, m.e.ArranqueID = t0.Add(30*time.Minute), "boot-2"
	m.escribir(tr, t0.Add(40*time.Minute))
	m.herdr.paneles = []terminal.PanelEstado{{ID: "w1:p1", Estado: "unknown"}}
	inf, _ := RevisarArranque(m.e, false)
	if len(m.avisos) != 1 || len(inf.NoVolvieron) != 1 {
		t.Fatalf("a pane without an agent counted as alive: %q %+v", m.avisos, inf)
	}
}

// Transcript older than the record → reported, even if the pane id exists with an agent.
func TestArranqueTranscriptAnteriorAlRegistroSeReporta(t *testing.T) {
	m := nuevoMundo(t)
	tr := m.transcript("viejo", t0.Add(-5*time.Minute))
	m.registrar("builder-viejo", "w1:p1", tr) // recorded at t0, after its transcript's last write
	m.panel("w1:p1", "idle")
	m.ahora = t0.Add(time.Hour)
	m.e.ArranqueID = "boot-2" // same boot window as the record: only the record's time counts
	inf, err := RevisarArranque(m.e, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.avisos) != 1 || !strings.Contains(m.avisos[0], "builder-viejo") {
		t.Fatalf("a stale transcript was not reported: %q", m.avisos)
	}
	if len(inf.NoVolvieron) != 1 || !strings.Contains(inf.NoVolvieron[0].Motivo, "transcript") {
		t.Fatalf("the reason does not name the transcript: %+v", inf.NoVolvieron)
	}
}

// A transcript written before the reboot does not prove the session came back.
func TestArranqueTranscriptAnteriorAlArranqueSeReporta(t *testing.T) {
	m := nuevoMundo(t)
	tr := m.transcript("pre", t0)
	m.registrar("builder-pre", "w1:p1", tr)
	m.escribir(tr, t0.Add(20*time.Minute)) // it kept working until the machine went down
	m.panel("w1:p1", "idle")
	m.ahora = t0.Add(2 * time.Hour)
	m.e.Arranque, m.e.ArranqueID = t0.Add(time.Hour), "boot-2"
	inf, _ := RevisarArranque(m.e, false)
	if len(inf.NoVolvieron) != 1 {
		t.Fatalf("a transcript from before the boot counted as alive: %+v", inf)
	}
}

// Herdr not running after a reboot: nothing could be seen alive, so every record is reported, and
// the report says Herdr could not be read.
func TestArranqueHerdrCaidoReportaTodo(t *testing.T) {
	m := nuevoMundo(t)
	m.registrar("a", "w1:p1", m.transcript("a", t0))
	m.herdr.err = errors.New("herdr: connection refused")
	m.ahora = t0.Add(time.Hour)
	m.e.Arranque, m.e.ArranqueID = t0.Add(30*time.Minute), "boot-2"
	inf, err := RevisarArranque(m.e, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.avisos) != 1 || len(inf.NoVolvieron) != 1 || inf.HerdrErr == nil {
		t.Fatalf("%q %+v", m.avisos, inf)
	}
	if !strings.Contains(leerReporte(t, inf.Reporte), "connection refused") {
		t.Fatal("the report hides why Herdr could not be read")
	}
}

// The boot check runs once per boot: every new shell may call it, the Owner hears it once.
func TestArranqueUnaVezPorArranque(t *testing.T) {
	m := nuevoMundo(t)
	m.registrar("a", "w1:p1", m.transcript("a", t0))
	m.ahora = t0.Add(time.Hour)
	m.e.Arranque, m.e.ArranqueID = t0.Add(30*time.Minute), "boot-2"
	if _, err := RevisarArranque(m.e, false); err != nil {
		t.Fatal(err)
	}
	inf, err := RevisarArranque(m.e, false)
	if err != nil || !inf.YaRevisado || len(m.avisos) != 1 {
		t.Fatalf("second run in the same boot notified again: %q %+v %v", m.avisos, inf, err)
	}
	if _, err := RevisarArranque(m.e, true); err != nil || len(m.avisos) != 2 {
		t.Fatalf("--forzar did not run the check: %q %v", m.avisos, err)
	}
	m.e.ArranqueID = "boot-3"
	if _, err := RevisarArranque(m.e, false); err != nil || len(m.avisos) != 3 {
		t.Fatalf("a new boot was not checked: %q %v", m.avisos, err)
	}
}

// A record closed on purpose is never reported: not at boot, not as a stall.
func TestCerradoAPropositoNuncaSeReporta(t *testing.T) {
	m := nuevoMundo(t)
	trA := m.transcript("a", t0)
	m.registrar("terminado", "w1:p1", trA)
	m.registrar("vivo", "w1:p2", m.transcript("b", t0))
	if err := Cerrar(m.e, "terminado"); err != nil {
		t.Fatal(err)
	}
	regs, err := Leer(m.e)
	if err != nil || len(regs) != 1 || regs[0].Nombre != "vivo" {
		t.Fatalf("closed record still listed: %+v %v", regs, err)
	}
	// Its pane is still there, working, with a stale transcript: a closed record is not watched.
	m.panel("w1:p1", "working")
	m.panel("w1:p2", "idle")
	m.ahora = t0.Add(time.Hour)
	if st, err := Vigilar(m.e); err != nil || len(st) != 0 || len(m.avisos) != 0 {
		t.Fatalf("a closed record raised a stall: %+v %q %v", st, m.avisos, err)
	}
	m.e.Arranque, m.e.ArranqueID = t0.Add(30*time.Minute), "boot-2"
	inf, err := RevisarArranque(m.e, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.avisos) != 1 || strings.Contains(m.avisos[0], "terminado") || !strings.Contains(m.avisos[0], "vivo") {
		t.Fatalf("notification %q: want only the open record", m.avisos)
	}
	if strings.Contains(leerReporte(t, inf.Reporte), "terminado") {
		t.Fatal("the report names a record closed on purpose")
	}
	if err := Cerrar(m.e, "terminado"); err == nil {
		t.Fatal("closing an unknown record is silent: a typo would leave the real one open")
	}
}

// An idle session waiting for the Owner is not a stall, however old its transcript.
func TestVigilarSesionInactivaNoEsAtasco(t *testing.T) {
	m := nuevoMundo(t)
	m.registrar("espera", "w1:p1", m.transcript("e", t0))
	for _, estado := range []string{"idle", "done", "blocked", "unknown"} {
		m.herdr.paneles = nil
		m.panel("w1:p1", estado)
		m.ahora = t0.Add(3 * time.Hour)
		st, err := Vigilar(m.e)
		if err != nil || len(st) != 0 || len(m.avisos) != 0 {
			t.Fatalf("status %s counted as a stall: %+v %q %v", estado, st, m.avisos, err)
		}
	}
}

// A working session whose transcript has not moved for more than 10 minutes is a stall, notified once.
func TestVigilarAtascoSeAvisaUnaVez(t *testing.T) {
	m := nuevoMundo(t)
	tr := m.transcript("w", t0)
	m.registrar("builder-w", "w1:p1", tr)
	m.panel("w1:p1", "working")

	m.ahora = t0.Add(9 * time.Minute)
	if st, _ := Vigilar(m.e); len(st) != 0 || len(m.avisos) != 0 {
		t.Fatalf("9 minutes is not a stall: %+v %q", st, m.avisos)
	}
	m.ahora = t0.Add(11 * time.Minute)
	st, err := Vigilar(m.e)
	if err != nil || len(st) != 1 || len(m.avisos) != 1 || !strings.Contains(m.avisos[0], "builder-w") {
		t.Fatalf("stall not notified: %+v %q %v", st, m.avisos, err)
	}
	m.ahora = t0.Add(30 * time.Minute)
	if st, _ := Vigilar(m.e); len(st) != 0 || len(m.avisos) != 1 {
		t.Fatalf("the same stall was notified again: %+v %q", st, m.avisos)
	}
	// It moves again, then stalls again: that is a new stall.
	m.escribir(tr, t0.Add(31*time.Minute))
	m.ahora = t0.Add(35 * time.Minute)
	if st, _ := Vigilar(m.e); len(st) != 0 || len(m.avisos) != 1 {
		t.Fatalf("a session writing again is not a stall: %+v %q", st, m.avisos)
	}
	m.ahora = t0.Add(45 * time.Minute)
	if st, _ := Vigilar(m.e); len(st) != 1 || len(m.avisos) != 2 {
		t.Fatalf("a second stall was not notified: %+v %q", st, m.avisos)
	}
}

// Just launched, no transcript yet: the clock starts at the launch, not at year zero.
func TestVigilarRecienLanzadoSinTranscript(t *testing.T) {
	m := nuevoMundo(t)
	m.registrar("nuevo", "w1:p1", filepath.Join(t.TempDir(), "todavia-no"))
	m.panel("w1:p1", "working")
	m.ahora = t0.Add(2 * time.Minute)
	if st, _ := Vigilar(m.e); len(st) != 0 {
		t.Fatalf("a session launched 2 minutes ago is a stall: %+v", st)
	}
	m.ahora = t0.Add(12 * time.Minute)
	if st, _ := Vigilar(m.e); len(st) != 1 {
		t.Fatalf("12 minutes working without a transcript is not a stall: %+v", st)
	}
}

// Several stalls in one pass are one notification, and the report names them.
func TestVigilarVariosAtascosUnAviso(t *testing.T) {
	m := nuevoMundo(t)
	m.registrar("alfa", "w1:p1", m.transcript("a", t0))
	m.registrar("beta", "w1:p2", m.transcript("b", t0))
	m.panel("w1:p1", "working")
	m.panel("w1:p2", "working")
	m.ahora = t0.Add(20 * time.Minute)
	st, _ := Vigilar(m.e)
	if len(st) != 2 || len(m.avisos) != 1 || !strings.Contains(m.avisos[0], "alfa") || !strings.Contains(m.avisos[0], "beta") {
		t.Fatalf("%+v %q", st, m.avisos)
	}
	if rep := leerReporte(t, filepath.Join(m.e.Raiz, ReporteAtascos)); !strings.Contains(rep, "w1:p2") {
		t.Fatalf("stall report:\n%s", rep)
	}
}

// Names become file names: anything but a plain name is refused.
func TestRegistrarNombreInvalido(t *testing.T) {
	m := nuevoMundo(t)
	for _, n := range []string{"", "../x", "a/b", ".oculto", "con espacio"} {
		if err := Registrar(m.e, Registro{Nombre: n, Panel: "w1:p1", Transcripts: "/x"}); err == nil {
			t.Errorf("name %q accepted", n)
		}
	}
	if err := Registrar(m.e, Registro{Nombre: "ok", Transcripts: "/x"}); err == nil {
		t.Error("a record without a pane accepted")
	}
}

// Re-recording a session (relaunched after a reboot) replaces its record and its last-seen time.
func TestRegistrarDeNuevoReemplaza(t *testing.T) {
	m := nuevoMundo(t)
	m.registrar("a", "w1:p1", "/x")
	m.ahora = t0.Add(time.Hour)
	m.registrar("a", "w1:p9", "/x")
	regs, _ := Leer(m.e)
	if len(regs) != 1 || regs[0].Panel != "w1:p9" || !regs[0].Visto.Equal(t0.Add(time.Hour)) {
		t.Fatalf("%+v", regs)
	}
}

// The default transcript directory is Claude's: <config>/projects/<cwd with every non-alphanumeric as '-'>.
func TestDirTranscriptsPorDefecto(t *testing.T) {
	got := DirTranscripts("/home/u/.claude-alt", "/home/u/worktrees/cthulhu-vida")
	if got != "/home/u/.claude-alt/projects/-home-u-worktrees-cthulhu-vida" {
		t.Fatal(got)
	}
	if got := DirTranscripts("/c", "/a/b.c_d"); got != "/c/projects/-a-b-c-d" {
		t.Fatal(got)
	}
}

// A session that dies while the machine stays up (its pane closed, or its agent gone from the pane)
// is reported by the watch, once, to the Orchestrator; a live one is not.
func TestVigilarSesionCaidaSeAvisaUnaVez(t *testing.T) {
	m := nuevoMundo(t)
	m.conOrquestador()
	m.registrar("cerrado", "w1:p1", m.transcript("a", t0))
	m.registrar("sin-agente", "w1:p2", m.transcript("b", t0))
	m.registrar("vivo", "w1:p3", m.transcript("c", t0))
	m.herdr.paneles = append(m.herdr.paneles, terminal.PanelEstado{ID: "w1:p2", Estado: "unknown"})
	m.panel("w1:p3", "idle")
	m.ahora = t0.Add(time.Minute)
	st, err := Vigilar(m.e)
	if err != nil || len(st) != 2 || len(m.orq) != 1 || len(m.avisos) != 0 {
		t.Fatalf("want one prompt to the Orchestrator naming two dead sessions, nothing to the Owner: %+v orq %q owner %q %v", st, m.orq, m.avisos, err)
	}
	for _, w := range []string{"w1:p0 [vida] ", "cerrado", "sin-agente", "w1:p1", "w1:p2"} {
		if !strings.Contains(m.orq[0], w) {
			t.Errorf("prompt %q lacks %q", m.orq[0], w)
		}
	}
	if strings.Contains(m.orq[0], "vivo") {
		t.Errorf("a live session was reported: %q", m.orq[0])
	}
	rep := leerReporte(t, filepath.Join(m.e.Raiz, ReporteAtascos))
	for _, w := range []string{"cerrado", "is gone", "sin-agente", "no agent"} {
		if !strings.Contains(rep, w) {
			t.Errorf("watch report lacks %q:\n%s", w, rep)
		}
	}
	m.ahora = t0.Add(6 * time.Minute)
	if st, err := Vigilar(m.e); err != nil || len(st) != 0 || len(m.orq) != 1 {
		t.Fatalf("the same death was notified again: %+v %q %v", st, m.orq, err)
	}
	// Its agent comes back in the pane, then dies again: that is a new death.
	m.quitar("w1:p2")
	m.panel("w1:p2", "idle")
	m.ahora = t0.Add(11 * time.Minute)
	if st, _ := Vigilar(m.e); len(st) != 0 || len(m.orq) != 1 {
		t.Fatalf("a session alive again was reported: %+v %q", st, m.orq)
	}
	m.quitar("w1:p2")
	m.herdr.paneles = append(m.herdr.paneles, terminal.PanelEstado{ID: "w1:p2", Estado: "unknown"})
	m.ahora = t0.Add(16 * time.Minute)
	if st, _ := Vigilar(m.e); len(st) != 1 || len(m.orq) != 2 || !strings.Contains(m.orq[1], "sin-agente") {
		t.Fatalf("a second death was not notified: %+v %q", st, m.orq)
	}
	if len(m.avisos) != 0 {
		t.Fatalf("the Owner got what the Orchestrator handles: %q", m.avisos)
	}
}

// Herdr unreadable during the watch is no verdict: nobody is reported dead for it.
func TestVigilarHerdrCaidoNoMataANadie(t *testing.T) {
	m := nuevoMundo(t)
	m.registrar("a", "w1:p1", m.transcript("a", t0))
	m.herdr.err = errors.New("herdr: connection refused")
	m.ahora = t0.Add(time.Minute)
	if st, _ := Vigilar(m.e); len(st) != 0 || len(m.avisos) != 0 {
		t.Fatalf("Herdr down reported deaths: %+v %q", st, m.avisos)
	}
}

// The boot check already told the Owner a session did not come back: the watch pass that runs right
// after it in the same shell does not tell him again.
func TestVigilarNoRepiteLoQueAvisoElArranque(t *testing.T) {
	m := nuevoMundo(t)
	m.registrar("a", "w1:p1", m.transcript("a", t0))
	m.ahora = t0.Add(time.Hour)
	m.e.Arranque, m.e.ArranqueID = t0.Add(30*time.Minute), "boot-2"
	if _, err := RevisarArranque(m.e, false); err != nil || len(m.avisos) != 1 {
		t.Fatalf("%q %v", m.avisos, err)
	}
	if st, err := Vigilar(m.e); err != nil || len(st) != 0 || len(m.avisos) != 1 {
		t.Fatalf("the watch repeated the boot notice: %+v %q %v", st, m.avisos, err)
	}
}

// A blocked session (waiting on a prompt nobody sees) is notified once, after the same 10 minutes
// as a stall: blocked continuously for more than 10 minutes. Never at once: a short block is
// normal. A new block after it clears is notified again. It goes to the Orchestrator.
func TestVigilarBloqueadoSeAvisaUnaVezTrasElUmbral(t *testing.T) {
	m := nuevoMundo(t)
	m.conOrquestador()
	m.registrar("espera", "w1:p1", m.transcript("e", t0.Add(-3*time.Hour)))
	m.panel("w1:p1", "blocked")
	pasada := func(min int, quiere int) {
		t.Helper()
		m.ahora = t0.Add(time.Duration(min) * time.Minute)
		if _, err := Vigilar(m.e); err != nil || len(m.orq) != quiere || len(m.avisos) != 0 {
			t.Fatalf("minute %d: want %d prompts to the Orchestrator and none to the Owner, got %q / %q (%v)", min, quiere, m.orq, m.avisos, err)
		}
	}
	pasada(0, 0)  // first seen blocked: never at once, however old the transcript
	pasada(5, 0)  // short block
	pasada(10, 0) // exactly 10: not more than 10
	pasada(11, 1) // blocked continuously for more than 10 minutes
	if !strings.Contains(m.orq[0], "espera") || !strings.Contains(m.orq[0], "blocked") {
		t.Fatalf("prompt %q does not say which session is blocked", m.orq[0])
	}
	if rep := leerReporte(t, filepath.Join(m.e.Raiz, ReporteAtascos)); !strings.Contains(rep, "blocked") {
		t.Fatalf("watch report does not say blocked:\n%s", rep)
	}
	pasada(16, 1) // the same block: once
	pasada(40, 1)
	m.estado("w1:p1", "idle")
	pasada(41, 1) // cleared
	m.estado("w1:p1", "blocked")
	pasada(45, 1) // a new block starts its own clock
	pasada(55, 1)
	pasada(56, 2) // and is notified again
}

// A block that clears before 10 minutes is never notified; the next block's clock starts at zero.
func TestVigilarBloqueoCortoNoAvisa(t *testing.T) {
	m := nuevoMundo(t)
	tr := m.transcript("e", t0)
	m.registrar("corto", "w1:p1", tr)
	for _, paso := range []struct {
		min    int
		estado string
	}{{0, "blocked"}, {5, "blocked"}, {8, "idle"}, {9, "blocked"}, {14, "blocked"}, {19, "blocked"}} {
		m.herdr.paneles = nil
		m.panel("w1:p1", paso.estado)
		m.ahora = t0.Add(time.Duration(paso.min) * time.Minute)
		if _, err := Vigilar(m.e); err != nil || len(m.avisos) != 0 {
			t.Fatalf("minute %d (%s): %q %v", paso.min, paso.estado, m.avisos, err)
		}
	}
}

// pendiente reads the line the hook prints in every new terminal; "" when there is no file.
func pendiente(t *testing.T, m *mundo) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(m.e.Raiz, "vida-pendiente.txt"))
	if errors.Is(err, os.ErrNotExist) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// While the last boot report names sessions that did not come back, a pending file holds the one
// Spanish line every new terminal prints. Recording one again or closing it drops it from the line;
// when none is left, the file is gone, so the terminal prints nothing.
func TestPendienteArranqueCicloDeVida(t *testing.T) {
	m := nuevoMundo(t)
	m.registrarPara("atena", "w1:p1", m.transcript("a", t0), "tu conversación con Atena sobre el ticket")
	m.registrarPara("s2", "w1:p2", m.transcript("b", t0), "la verificación automática")
	trO := m.transcript("o", t0)
	m.registrar("orquestador", "w1:p3", trO)
	if p := pendiente(t, m); p != "" {
		t.Fatalf("pending before any boot check: %q", p)
	}
	m.ahora = t0.Add(2 * time.Hour)
	m.e.Arranque, m.e.ArranqueID = t0.Add(time.Hour), "boot-2"
	m.panel("w1:p3", "idle")
	m.escribir(trO, t0.Add(90*time.Minute)) // the orchestrator came back
	inf, err := RevisarArranque(m.e, false)
	if err != nil || len(inf.NoVolvieron) != 2 {
		t.Fatalf("%+v %v", inf, err)
	}
	want := "Cthulhu: Se cortaron 2 trabajos por el apagado: tu conversación con Atena sobre el ticket y la verificación automática. Abre Herdr y dile al Orquestador «retoma».\n"
	if p := pendiente(t, m); p != want {
		t.Fatalf("pending line\n got %q\nwant %q", p, want)
	}
	// A watch pass does not change what the last boot report says.
	if _, err := Vigilar(m.e); err != nil || pendiente(t, m) != want {
		t.Fatalf("the watch changed the pending line: %q %v", pendiente(t, m), err)
	}
	// atena is relaunched and recorded again: only s2 is left.
	m.panel("w1:p9", "working")
	m.registrarPara("atena", "w1:p9", m.transcript("a2", m.ahora), "tu conversación con Atena sobre el ticket")
	if p, w := pendiente(t, m), "Cthulhu: Se cortó 1 trabajo por el apagado: la verificación automática. Abre Herdr y dile al Orquestador «retoma».\n"; p != w {
		t.Fatalf("after recording atena again\n got %q\nwant %q", p, w)
	}
	// Closing a session that was not pending does not change the line.
	if err := Cerrar(m.e, "atena"); err != nil || pendiente(t, m) != "Cthulhu: Se cortó 1 trabajo por el apagado: la verificación automática. Abre Herdr y dile al Orquestador «retoma».\n" {
		t.Fatalf("closing a session that came back changed the line: %q %v", pendiente(t, m), err)
	}
	// s2 is closed on purpose: nothing pending, no file.
	if err := Cerrar(m.e, "s2"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(m.e.Raiz, "vida-pendiente.txt")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("pending file left after every missing session was closed: %v", err)
	}
	// Recording or closing never creates it when nothing is pending.
	m.panel("w1:p4", "idle")
	m.registrar("nuevo", "w1:p4", m.transcript("n", m.ahora))
	if p := pendiente(t, m); p != "" {
		t.Fatalf("recording created a pending line: %q", p)
	}
}

// Each boot check rewrites the pending line from its own report: a new boot where everything came
// back removes a stale line; a failed notification still leaves the line (the terminal is the
// fallback for a missed or failed balloon).
func TestPendienteSigueAlUltimoArranque(t *testing.T) {
	m := nuevoMundo(t)
	tr := m.transcript("a", t0)
	m.registrarPara("a", "w1:p1", tr, "el informe de ventas")
	m.ahora = t0.Add(time.Hour)
	m.e.Arranque, m.e.ArranqueID = t0.Add(30*time.Minute), "boot-2"
	m.e.Avisar = func(string) error { return errors.New("powershell.exe: not found") }
	if _, err := RevisarArranque(m.e, false); err == nil {
		t.Fatal("a failed notification is not an error")
	}
	if p := pendiente(t, m); !strings.Contains(p, "Se cortó 1 trabajo por el apagado: el informe de ventas") {
		t.Fatalf("a failed notification left no pending line: %q", p)
	}
	m.e.Avisar = func(texto string) error { m.avisos = append(m.avisos, texto); return nil }
	// Next boot: it is back (pane with an agent, transcript written after the boot).
	m.ahora = t0.Add(3 * time.Hour)
	m.e.Arranque, m.e.ArranqueID = t0.Add(2*time.Hour), "boot-3"
	m.panel("w1:p1", "idle")
	m.escribir(tr, t0.Add(150*time.Minute))
	if inf, err := RevisarArranque(m.e, false); err != nil || len(inf.NoVolvieron) != 0 {
		t.Fatalf("%+v %v", inf, err)
	}
	if p := pendiente(t, m); p != "" {
		t.Fatalf("a boot where everything came back left the old line: %q", p)
	}
}

// The boot text, by whether the orquestador record came back (condition 5 applied to the boot):
// came back, the Owner tells it «retoma»; not back, the action is the step that brings it back, in
// the state it is in, for the balloon and for the terminal line alike. No record reads as pane gone.
// An agent in its pane that has not written since the boot can still be talked to.
func TestAccionArranquePorEstado(t *testing.T) {
	const (
		volvio   = "Se cortó 1 trabajo por el apagado: la verificación automática. Abre Herdr y dile al Orquestador «retoma»."
		sinPanel = "Se cortó 1 trabajo por el apagado: la verificación automática; el Orquestador también se cortó junto con su pestaña. Abre una pestaña nueva en Herdr en la carpeta cthulhu-orchestrator, escribe «claude» y después «retoma»."
		sinAgen  = "Se cortó 1 trabajo por el apagado: la verificación automática; el Orquestador también se cortó. Abre su pestaña en Herdr, escribe «claude» y después «retoma»."
		soloPan  = "El Orquestador se cortó por el apagado junto con su pestaña. Abre una pestaña nueva en Herdr en la carpeta cthulhu-orchestrator, escribe «claude» y después «retoma»."
		soloAgen = "El Orquestador se cortó por el apagado. Abre su pestaña en Herdr, escribe «claude» y después «retoma»."
		callado  = "Se cortaron 2 trabajos por el apagado: la verificación automática y el Orquestador. Abre Herdr y dile al Orquestador «retoma»."
	)
	for _, c := range []struct {
		caso, estado, want string
		orq, builder       bool
	}{
		{"came back", "alive", volvio, true, true},
		{"gone", "gone", sinPanel, true, true},
		{"no agent", "no agent", sinAgen, true, true},
		{"gone, alone", "gone", soloPan, true, false},
		{"no agent, alone", "no agent", soloAgen, true, false},
		{"no record", "gone", sinPanel, false, true},
		{"agent silent", "alive", callado, true, true},
	} {
		t.Run(c.caso, func(t *testing.T) {
			m := nuevoMundo(t)
			var trO string
			if c.orq {
				trO = m.transcript("o", t0)
				m.registrarPara("orquestador", "w1:p0", trO, "el Orquestador")
			}
			if c.builder {
				m.registrarPara("builder-s2", "w1:p1", m.transcript("b", t0), "la verificación automática")
			}
			m.ahora = t0.Add(time.Hour)
			m.e.Arranque, m.e.ArranqueID = t0.Add(30*time.Minute), "boot-2"
			switch c.caso {
			case "came back":
				m.panel("w1:p0", "idle")
				m.escribir(trO, t0.Add(40*time.Minute))
			case "no agent", "no agent, alone":
				m.herdr.paneles = append(m.herdr.paneles, terminal.PanelEstado{ID: "w1:p0", Estado: "unknown"})
			case "agent silent":
				m.panel("w1:p0", "idle")
			}
			if _, err := RevisarArranque(m.e, false); err != nil {
				t.Fatal(err)
			}
			if len(m.avisos) != 1 || m.avisos[0] != c.want {
				t.Fatalf("balloon\n got %q\nwant %q", m.avisos, c.want)
			}
			if p := pendiente(t, m); p != "Cthulhu: "+c.want+"\n" {
				t.Fatalf("terminal line\n got %q\nwant %q", p, "Cthulhu: "+c.want+"\n")
			}
			accionCabe(t, c.estado, m.avisos[0])
		})
	}
	// The Orchestrator relaunched and recorded again: the terminal line now tells it «retoma».
	m := nuevoMundo(t)
	m.registrarPara("orquestador", "w1:p0", m.transcript("o", t0), "el Orquestador")
	m.registrarPara("builder-s2", "w1:p1", m.transcript("b", t0), "la verificación automática")
	m.ahora = t0.Add(time.Hour)
	m.e.Arranque, m.e.ArranqueID = t0.Add(30*time.Minute), "boot-2"
	if _, err := RevisarArranque(m.e, false); err != nil {
		t.Fatal(err)
	}
	m.panel("w1:p5", "idle")
	m.registrarPara("orquestador", "w1:p5", m.transcript("o2", m.ahora), "el Orquestador")
	if p := pendiente(t, m); p != "Cthulhu: "+volvio+"\n" {
		t.Fatalf("after the Orchestrator is recorded again\n got %q\nwant %q", p, "Cthulhu: "+volvio+"\n")
	}
}

// --- Owner's decision of 02/12: only what is his reaches him; the rest goes to the Orchestrator.

// The Owner's text for each state of the Orchestrator (Atena's condition 5): its action must be
// one he can do in that state.
const (
	orqAtascado  = "El Orquestador lleva más de 10 minutos sin actividad visible; puede estar pensando o detenido. Si sigue igual, abre Herdr y escríbele «retoma» en su pestaña."
	orqBloqueado = "El Orquestador espera tu respuesta desde hace más de 10 minutos. Abre Herdr y contesta lo que pregunta en su pestaña."
	orqSinAgente = "El Orquestador se cerró. Abre su pestaña en Herdr, escribe «claude» y después «retoma»."
	orqSinPanel  = "El Orquestador se cerró junto con su pestaña. Abre una pestaña nueva en Herdr en la carpeta cthulhu-orchestrator, escribe «claude» y después «retoma»."
)

// The action each state needs, and the actions that cannot work in it.
var accionPorEstado = map[string]struct{ debe, noPuede []string }{
	"alive":    {[]string{"dile al Orquestador «retoma»"}, []string{"«claude»", "pestaña nueva", "Abre su pestaña"}},
	"stalled":  {[]string{"escríbele «retoma»"}, []string{"contesta", "«claude»", "pestaña nueva"}},
	"blocked":  {[]string{"contesta lo que pregunta"}, []string{"«retoma»", "«claude»", "pestaña nueva"}},
	"no agent": {[]string{"Abre su pestaña en Herdr", "escribe «claude» y después «retoma»"}, []string{"escríbele", "contesta", "pestaña nueva", "dile al Orquestador"}},
	"gone":     {[]string{"Abre una pestaña nueva en Herdr", "en la carpeta cthulhu-orchestrator", "escribe «claude» y después «retoma»"}, []string{"escríbele", "contesta", "Abre su pestaña", "dile al Orquestador"}},
}

// accionCabe fails unless texto carries the action of estado and none that cannot work in it.
func accionCabe(t *testing.T, estado, texto string) {
	t.Helper()
	a, ok := accionPorEstado[estado]
	if !ok {
		t.Fatalf("no action for state %q", estado)
	}
	for _, w := range a.debe {
		if !strings.Contains(texto, w) {
			t.Errorf("Orchestrator %s: the Owner's text lacks the action %q: %q", estado, w, texto)
		}
	}
	for _, w := range a.noPuede {
		if strings.Contains(texto, w) {
			t.Errorf("Orchestrator %s: the Owner's text asks for %q, which cannot work in this state: %q", estado, w, texto)
		}
	}
}

func pendientesOrq(t *testing.T, m *mundo) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(m.e.Raiz, "vida-orq-pendientes.md"))
	if err != nil {
		t.Fatalf("no pending file for the Orchestrator: %v", err)
	}
	return string(raw)
}

// A stall goes to the Orchestrator's pane (taken from the record named orquestador) as one
// "[vida] ..." prompt, and to its pending file as well; never to the Owner's notifier.
func TestRutaAtascoAlOrquestador(t *testing.T) {
	m := nuevoMundo(t)
	m.conOrquestador()
	m.registrarPara("builder-s2", "w1:p1", m.transcript("b", t0), "la verificación automática")
	m.panel("w1:p1", "working")
	m.ahora = t0.Add(15 * time.Minute)
	m.escribir(m.transcriptDe("orquestador"), m.ahora) // the Orchestrator itself is writing
	st, err := Vigilar(m.e)
	if err != nil || len(st) != 1 || len(m.orq) != 1 || len(m.avisos) != 0 {
		t.Fatalf("stall: want one prompt to the Orchestrator and nothing to the Owner: %+v %q %q %v", st, m.orq, m.avisos, err)
	}
	if !strings.HasPrefix(m.orq[0], "w1:p0 [vida] ") || !strings.Contains(m.orq[0], "builder-s2") || strings.Contains(m.orq[0], "\n") {
		t.Fatalf("prompt: %q", m.orq[0])
	}
	if p := pendientesOrq(t, m); !strings.Contains(p, "builder-s2") || !strings.Contains(p, "[vida]") {
		t.Fatalf("the notice is not in the Orchestrator's pending file:\n%s", p)
	}
	// Re-recording the Orchestrator on another pane moves where notices go.
	m.panel("w1:p7", "idle")
	m.registrarPara("orquestador", "w1:p7", m.transcriptDe("orquestador"), "el Orquestador")
	m.registrarPara("builder-s3", "w1:p8", m.transcript("c", m.ahora), "la prueba de la página")
	m.ahora = m.ahora.Add(time.Minute)
	if _, err := Vigilar(m.e); err != nil || len(m.orq) != 2 || !strings.HasPrefix(m.orq[1], "w1:p7 [vida] ") {
		t.Fatalf("the Orchestrator's pane is not taken from its record: %q %v", m.orq, err)
	}
}

// transcriptDe is the transcript directory a test session was recorded with.
func (m *mundo) transcriptDe(nombre string) string {
	m.t.Helper()
	regs, _ := Leer(m.e)
	for _, r := range regs {
		if r.Nombre == nombre {
			return r.Transcripts
		}
	}
	m.t.Fatalf("no record %s", nombre)
	return ""
}

// The Orchestrator's own death, block or stall goes to the Owner, once, in his words; the other
// findings of that pass wait in the Orchestrator's pending file.
func TestRutaOrquestadorCaidoVaAlOwner(t *testing.T) {
	quiere := map[string]string{"gone": orqSinPanel, "no agent": orqSinAgente, "stalled": orqAtascado, "blocked": orqBloqueado}
	for _, caso := range []string{"gone", "no agent", "stalled", "blocked"} {
		t.Run(caso, func(t *testing.T) {
			orqCaido := quiere[caso]
			m := nuevoMundo(t)
			m.conOrquestador()
			m.registrarPara("builder-s2", "w1:p1", m.transcript("b", t0), "la verificación automática")
			m.panel("w1:p1", "idle")
			switch caso {
			case "gone":
				m.quitar("w1:p0")
			case "no agent":
				m.quitar("w1:p0")
				m.herdr.paneles = append(m.herdr.paneles, terminal.PanelEstado{ID: "w1:p0", Estado: "unknown"})
			case "stalled":
				m.estado("w1:p0", "working")
			case "blocked":
				m.estado("w1:p0", "blocked")
				if _, err := Vigilar(m.e); err != nil || len(m.avisos) != 0 {
					t.Fatalf("a short block of the Orchestrator reached the Owner: %q %v", m.avisos, err)
				}
			}
			m.quitar("w1:p1") // and a builder dies in the same pass
			m.ahora = t0.Add(12 * time.Minute)
			if _, err := Vigilar(m.e); err != nil {
				t.Fatal(err)
			}
			if len(m.avisos) != 1 || m.avisos[0] != orqCaido {
				t.Fatalf("Orchestrator %s: Owner got %q, want %q", caso, m.avisos, orqCaido)
			}
			accionCabe(t, caso, m.avisos[0])
			if len(m.orq) != 0 {
				t.Fatalf("a prompt was sent to a stopped Orchestrator: %q", m.orq)
			}
			if p := pendientesOrq(t, m); !strings.Contains(p, "builder-s2") {
				t.Fatalf("the builder's death is lost:\n%s", p)
			}
			m.ahora = t0.Add(18 * time.Minute)
			if _, err := Vigilar(m.e); err != nil || len(m.avisos) != 1 {
				t.Fatalf("the Owner was told twice: %q %v", m.avisos, err)
			}
		})
	}
}

// The Orchestrator is blocked (Herdr refuses a prompt to a blocked agent): a notice for it is not
// lost, it waits in its pending file, and the Owner is not told. Its own block, once longer than
// 10 minutes, is the Owner's.
func TestRutaOrquestadorBloqueadoNoPierdeAvisos(t *testing.T) {
	m := nuevoMundo(t)
	m.conOrquestador()
	m.estado("w1:p0", "blocked")
	m.registrarPara("builder-s2", "w1:p1", m.transcript("b", t0), "la verificación automática")
	m.panel("w1:p1", "idle")
	m.ahora = t0.Add(time.Minute)
	if _, err := Vigilar(m.e); err != nil {
		t.Fatal(err)
	}
	m.quitar("w1:p1")
	m.ahora = t0.Add(2 * time.Minute)
	st, err := Vigilar(m.e)
	if err != nil || len(st) != 1 || len(m.orq) != 0 || len(m.avisos) != 0 {
		t.Fatalf("want the notice kept for the Orchestrator only: %+v %q %q %v", st, m.orq, m.avisos, err)
	}
	if p := pendientesOrq(t, m); !strings.Contains(p, "builder-s2") {
		t.Fatalf("notice lost:\n%s", p)
	}
	m.ahora = t0.Add(5 * time.Minute)
	if st, _ := Vigilar(m.e); len(st) != 0 {
		t.Fatalf("the kept notice was given twice: %+v", st)
	}
	m.ahora = t0.Add(12 * time.Minute)
	if _, err := Vigilar(m.e); err != nil || len(m.avisos) != 1 || m.avisos[0] != orqBloqueado {
		t.Fatalf("the Orchestrator blocked for more than 10 min did not reach the Owner: %q %v", m.avisos, err)
	}
}

// Condition 5, one test per state: the Orchestrator stalled (working, silent for more than 10 min).
// It is there to be written to: the action is «retoma» in its pane.
func TestAccionOrquestadorAtascado(t *testing.T) {
	m := nuevoMundo(t)
	m.conOrquestador()
	m.estado("w1:p0", "working")
	m.ahora = t0.Add(12 * time.Minute)
	if _, err := Vigilar(m.e); err != nil || len(m.avisos) != 1 {
		t.Fatalf("want one notice to the Owner: %q %v", m.avisos, err)
	}
	accionCabe(t, "stalled", m.avisos[0])
	// Owner 02/12: a silent transcript is not a confirmed block; it may be thinking.
	if m.avisos[0] != orqAtascado {
		t.Fatalf("stall wording: got %q\nwant %q", m.avisos[0], orqAtascado)
	}
}

// The Orchestrator blocked for more than 10 min is waiting for an answer: the action is to give it.
func TestAccionOrquestadorBloqueado(t *testing.T) {
	m := nuevoMundo(t)
	m.conOrquestador()
	m.estado("w1:p0", "blocked")
	m.ahora = t0.Add(time.Minute)
	if _, err := Vigilar(m.e); err != nil {
		t.Fatal(err)
	}
	m.ahora = t0.Add(12 * time.Minute)
	if _, err := Vigilar(m.e); err != nil || len(m.avisos) != 1 {
		t.Fatalf("want one notice to the Owner: %q %v", m.avisos, err)
	}
	accionCabe(t, "blocked", m.avisos[0])
}

// The Orchestrator's pane is there but holds no agent, with work still recorded: nobody to write
// to. The action starts Claude in that pane, then «retoma».
func TestAccionOrquestadorSinAgente(t *testing.T) {
	m := nuevoMundo(t)
	m.conOrquestador()
	m.trabajoVivo()
	m.quitar("w1:p0")
	m.herdr.paneles = append(m.herdr.paneles, terminal.PanelEstado{ID: "w1:p0", Estado: "unknown"})
	m.ahora = t0.Add(time.Minute)
	if _, err := Vigilar(m.e); err != nil || len(m.avisos) != 1 {
		t.Fatalf("want one notice to the Owner: %q %v", m.avisos, err)
	}
	accionCabe(t, "no agent", m.avisos[0])
}

// The Orchestrator's pane is gone, with work still recorded: there is no pane to open. The action
// opens a new one in the cthulhu-orchestrator folder, starts Claude, then «retoma».
func TestAccionOrquestadorSinPanel(t *testing.T) {
	m := nuevoMundo(t)
	m.conOrquestador()
	m.trabajoVivo()
	m.quitar("w1:p0")
	m.ahora = t0.Add(time.Minute)
	if _, err := Vigilar(m.e); err != nil || len(m.avisos) != 1 {
		t.Fatalf("want one notice to the Owner: %q %v", m.avisos, err)
	}
	accionCabe(t, "gone", m.avisos[0])
}

// A session stops while the Orchestrator cannot be told: the Owner's action is the step that brings
// the Orchestrator back, in the state it is in. No record at all reads as its pane gone. An
// Orchestrator alive whose prompt failed can still be talked to.
func TestAccionSinOrquestadorPorEstado(t *testing.T) {
	builder := func(m *mundo) {
		m.registrarPara("builder-s2", "w1:p1", m.transcript("b", t0), "la verificación automática")
		m.panel("w1:p1", "idle")
	}
	t.Run("no record", func(t *testing.T) {
		m := nuevoMundo(t)
		builder(m)
		m.quitar("w1:p1")
		m.ahora = t0.Add(time.Minute)
		if _, err := Vigilar(m.e); err != nil || len(m.avisos) != 1 {
			t.Fatalf("%q %v", m.avisos, err)
		}
		want := "Se detuvo 1 trabajo: la verificación automática; el Orquestador también se cerró junto con su pestaña. Abre una pestaña nueva en Herdr en la carpeta cthulhu-orchestrator, escribe «claude» y después «retoma»."
		if m.avisos[0] != want {
			t.Fatalf("got  %q\nwant %q", m.avisos[0], want)
		}
		accionCabe(t, "gone", m.avisos[0])
	})
	for _, caso := range []string{"gone", "no agent"} {
		t.Run("orchestrator "+caso, func(t *testing.T) {
			m := nuevoMundo(t)
			m.conOrquestador()
			builder(m)
			m.quitar("w1:p0")
			if caso == "no agent" {
				m.herdr.paneles = append(m.herdr.paneles, terminal.PanelEstado{ID: "w1:p0", Estado: "unknown"})
			}
			m.ahora = t0.Add(time.Minute)
			if _, err := Vigilar(m.e); err != nil || len(m.avisos) != 1 { // the Orchestrator's own notice
				t.Fatalf("%q %v", m.avisos, err)
			}
			m.quitar("w1:p1") // later, a builder dies while the Orchestrator is still out
			m.ahora = t0.Add(2 * time.Minute)
			if _, err := Vigilar(m.e); err != nil || len(m.avisos) != 2 {
				t.Fatalf("%q %v", m.avisos, err)
			}
			accionCabe(t, caso, m.avisos[1])
			if !strings.HasPrefix(m.avisos[1], "Se detuvo 1 trabajo: la verificación automática") {
				t.Fatalf("the stopped work is not named: %q", m.avisos[1])
			}
		})
	}
	t.Run("several, no record", func(t *testing.T) {
		m := nuevoMundo(t)
		builder(m)
		m.registrarPara("builder-s3", "w1:p2", m.transcript("c", t0), "la prueba de la página")
		m.quitar("w1:p1")
		m.ahora = t0.Add(time.Minute)
		if _, err := Vigilar(m.e); err != nil || len(m.avisos) != 1 {
			t.Fatalf("%q %v", m.avisos, err)
		}
		want := "Se detuvieron 2 trabajos: la verificación automática y la prueba de la página; el Orquestador también se cerró junto con su pestaña. Abre una pestaña nueva en Herdr en la carpeta cthulhu-orchestrator, escribe «claude» y después «retoma»."
		if m.avisos[0] != want {
			t.Fatalf("got  %q\nwant %q", m.avisos[0], want)
		}
	})
}

// When the Orchestrator cannot be reached (no record named orquestador, or the prompt fails), the
// notice goes to the Owner, in his words, with one action.
func TestRutaSinOrquestadorVaAlOwner(t *testing.T) {
	t.Run("no record", func(t *testing.T) {
		m := nuevoMundo(t)
		m.registrarPara("builder-s2", "w1:p1", m.transcript("b", t0), "la verificación automática")
		m.registrarPara("builder-s3", "w1:p2", m.transcript("c", t0), "la prueba de la página")
		m.ahora = t0.Add(time.Minute)
		if _, err := Vigilar(m.e); err != nil {
			t.Fatal(err)
		}
		want := "Se detuvieron 2 trabajos: la verificación automática y la prueba de la página; el Orquestador también se cerró junto con su pestaña. Abre una pestaña nueva en Herdr en la carpeta cthulhu-orchestrator, escribe «claude» y después «retoma»."
		if len(m.avisos) != 1 || m.avisos[0] != want {
			t.Fatalf("Owner got %q, want %q", m.avisos, want)
		}
	})
	t.Run("prompt fails", func(t *testing.T) {
		m := nuevoMundo(t)
		m.conOrquestador()
		m.orqErr = errors.New("herdr: agent_blocked")
		m.registrarPara("builder-s2", "w1:p1", m.transcript("b", t0), "la verificación automática")
		m.ahora = t0.Add(time.Minute)
		if _, err := Vigilar(m.e); err != nil {
			t.Fatal(err)
		}
		want := "Se detuvo 1 trabajo: la verificación automática. Abre Herdr y dile al Orquestador «retoma»."
		if len(m.avisos) != 1 || m.avisos[0] != want {
			t.Fatalf("Owner got %q, want %q", m.avisos, want)
		}
		m.ahora = t0.Add(6 * time.Minute)
		if _, err := Vigilar(m.e); err != nil || len(m.avisos) != 1 {
			t.Fatalf("told twice: %q %v", m.avisos, err)
		}
	})
}

// Atena's rules for every Owner-facing string: no pane id, no path, no command flag, no record
// name, at most two sentences, one action sequence (one sentence that opens Herdr, the last one,
// starting with "Abre"; Herdr named once). Every template, rendered with realistic data through the
// real paths: boot balloon and terminal line (no record, 1 and several; the Orchestrator back, its
// pane gone or with no agent, with others cut or alone), the Orchestrator in each of its four
// states, and work stopped while the Orchestrator is out of reach (no record, 1 and several; pane
// with no agent; prompt failed).
func TestTextosOwnerCumplenLasReglas(t *testing.T) {
	var textos []string
	nombres := []string{"atena-s1", "verificar-s2", "builder-front", "orquestador"}
	sesiones := func(m *mundo, n int) {
		frases := []string{"tu conversación con Atena sobre el ticket", "la verificación automática", "la página de inicio que se está construyendo"}
		for i := 0; i < n; i++ {
			m.registrarPara(nombres[i], fmt.Sprintf("w47:p6%c", 'A'+i), m.transcript(nombres[i], t0), frases[i])
		}
	}
	for _, n := range []int{1, 3} {
		m := nuevoMundo(t)
		sesiones(m, n)
		m.ahora = t0.Add(time.Hour)
		m.e.Arranque, m.e.ArranqueID = t0.Add(30*time.Minute), "boot-2"
		if _, err := RevisarArranque(m.e, false); err != nil {
			t.Fatal(err)
		}
		textos = append(textos, m.avisos...)
		textos = append(textos, strings.TrimSuffix(pendiente(t, m), "\n"))
	}
	for _, estado := range []string{"came back", "gone", "no agent", "gone, alone", "no agent, alone"} { // boot, by the Orchestrator's state
		m := nuevoMundo(t)
		trO := m.transcript("o", t0)
		m.registrarPara("orquestador", "w47:p9", trO, "el Orquestador")
		if !strings.HasSuffix(estado, "alone") {
			sesiones(m, 1)
		}
		m.ahora = t0.Add(time.Hour)
		m.e.Arranque, m.e.ArranqueID = t0.Add(30*time.Minute), "boot-2"
		switch estado {
		case "came back":
			m.panel("w47:p9", "idle")
			m.escribir(trO, t0.Add(40*time.Minute))
		case "no agent", "no agent, alone":
			m.herdr.paneles = append(m.herdr.paneles, terminal.PanelEstado{ID: "w47:p9", Estado: "unknown"})
		}
		if _, err := RevisarArranque(m.e, false); err != nil {
			t.Fatal(err)
		}
		textos = append(textos, m.avisos...)
		textos = append(textos, strings.TrimSuffix(pendiente(t, m), "\n"))
	}
	for _, n := range []int{1, 3} { // Orchestrator unreachable: no record
		m := nuevoMundo(t)
		sesiones(m, n)
		m.ahora = t0.Add(time.Minute)
		if _, err := Vigilar(m.e); err != nil {
			t.Fatal(err)
		}
		textos = append(textos, m.avisos...)
	}
	trabajoAparte := func(m *mundo) { // work still recorded, alive: the Orchestrator's end is the Owner's
		m.registrarPara(nombres[2], "w47:p6Z", m.transcript(nombres[2], t0), "la página de inicio que se está construyendo")
		m.panel("w47:p6Z", "idle")
	}
	{ // Orchestrator unreachable: its pane holds no agent (already told), then a session stops
		m := nuevoMundo(t)
		m.registrarPara("orquestador", "w47:p9", m.transcript("o", t0), "el Orquestador")
		trabajoAparte(m)
		m.herdr.paneles = append(m.herdr.paneles, terminal.PanelEstado{ID: "w47:p9", Estado: "unknown"})
		m.ahora = t0.Add(time.Minute)
		if _, err := Vigilar(m.e); err != nil {
			t.Fatal(err)
		}
		sesiones(m, 1)
		m.ahora = t0.Add(2 * time.Minute)
		if _, err := Vigilar(m.e); err != nil {
			t.Fatal(err)
		}
		textos = append(textos, m.avisos...)
	}
	{ // Orchestrator alive, its prompt failed
		m := nuevoMundo(t)
		m.registrarPara("orquestador", "w47:p9", m.transcript("o", t0), "el Orquestador")
		m.panel("w47:p9", "idle")
		m.orqErr = errors.New("herdr: refused")
		sesiones(m, 1)
		m.ahora = t0.Add(time.Minute)
		if _, err := Vigilar(m.e); err != nil {
			t.Fatal(err)
		}
		textos = append(textos, m.avisos...)
	}
	for _, estado := range []string{"gone", "no agent", "stalled", "blocked"} { // Orchestrator stopped
		m := nuevoMundo(t)
		m.registrarPara("orquestador", "w47:p9", m.transcript("o", t0), "el Orquestador")
		trabajoAparte(m)
		switch estado {
		case "no agent":
			m.herdr.paneles = append(m.herdr.paneles, terminal.PanelEstado{ID: "w47:p9", Estado: "unknown"})
		case "stalled":
			m.panel("w47:p9", "working")
		case "blocked":
			m.panel("w47:p9", "blocked")
			if _, err := Vigilar(m.e); err != nil {
				t.Fatal(err)
			}
		}
		m.ahora = t0.Add(12 * time.Minute)
		if _, err := Vigilar(m.e); err != nil {
			t.Fatal(err)
		}
		textos = append(textos, m.avisos...)
	}
	if len(textos) != 23 {
		t.Fatalf("want 23 rendered Owner texts, got %d: %q", len(textos), textos)
	}
	panel, flag := regexp.MustCompile(`w\d+:p`), regexp.MustCompile(`--`)
	fin := regexp.MustCompile(`[.!?…](\s|$)`)
	for _, x := range textos {
		t.Logf("Owner text: %s", x)
		if panel.MatchString(x) || strings.Contains(x, "/") || flag.MatchString(x) {
			t.Errorf("pane id, path or flag in an Owner text: %q", x)
		}
		for _, n := range nombres {
			if strings.Contains(x, n) {
				t.Errorf("record name %q in an Owner text: %q", n, x)
			}
		}
		for _, w := range []string{"registrad", "Detalle", "panel", "sesiones"} {
			if strings.Contains(x, w) {
				t.Errorf("%q in an Owner text: %q", w, x)
			}
		}
		frases := fin.Split(strings.TrimSpace(x), -1)
		if frases[len(frases)-1] == "" {
			frases = frases[:len(frases)-1]
		}
		if n := len(fin.FindAllString(x, -1)); n > 2 || n == 0 {
			t.Errorf("%d sentences (at most 2): %q", n, x)
		}
		// One action sequence: the last sentence, opening Herdr ("Abre", or "Si sigue igual, abre" when
		// the state is not confirmed); nothing else asks for anything.
		accion := frases[len(frases)-1]
		abre := strings.HasPrefix(accion, "Abre ") || strings.HasPrefix(accion, "Si sigue igual, abre ")
		if !abre || !strings.Contains(accion, "Herdr") ||
			strings.Count(x, "Abre ")+strings.Count(x, "abre ") != 1 || strings.Count(x, "Herdr") != 1 {
			t.Errorf("not one action sequence: %q", x)
		}
	}
}

// The phrase for the Owner is checked when recorded: no pane id, no path, no flag, one phrase.
// Without one, the purpose stands in; a purpose that breaks the rules is replaced by a plain phrase.
func TestParaOwner(t *testing.T) {
	m := nuevoMundo(t)
	for _, mala := range []string{"el panel w47:p6C", "el repo /home/x", "corre --forzar", "Dos frases. Aquí", "¿qué?", strings.Repeat("a", 121)} {
		if err := Registrar(m.e, Registro{Nombre: "x", Panel: "w1:p1", Transcripts: "/x", ParaOwner: mala}); err == nil {
			t.Errorf("phrase for the Owner %q accepted", mala)
		}
	}
	m.registrarPara("con-frase", "w1:p1", m.transcript("a", t0), "la verificación automática")
	if err := Registrar(m.e, Registro{Nombre: "sin-frase", Panel: "w1:p2", Proposito: "el resumen del día", Transcripts: m.transcript("b", t0)}); err != nil {
		t.Fatal(err)
	}
	if err := Registrar(m.e, Registro{Nombre: "proposito-tecnico", Panel: "w1:p3", Proposito: "run /tmp/x --forzar", Transcripts: m.transcript("c", t0)}); err != nil {
		t.Fatal(err)
	}
	m.ahora = t0.Add(time.Hour)
	m.e.Arranque, m.e.ArranqueID = t0.Add(30*time.Minute), "boot-2"
	if _, err := RevisarArranque(m.e, false); err != nil {
		t.Fatal(err)
	}
	want := "Se cortaron 3 trabajos por el apagado: la verificación automática, un trabajo sin descripción y el resumen del día; el Orquestador también se cortó junto con su pestaña. Abre una pestaña nueva en Herdr en la carpeta cthulhu-orchestrator, escribe «claude» y después «retoma»."
	if len(m.avisos) != 1 || m.avisos[0] != want {
		t.Fatalf("got %q\nwant %q", m.avisos, want)
	}
	regs, _ := Leer(m.e)
	if regs[0].ParaOwner != "la verificación automática" {
		t.Fatalf("phrase not kept in the record: %+v", regs[0])
	}
}

// trabajoVivo records a worker alive and idle on w1:p5: work the Orchestrator still answers for.
func (m *mundo) trabajoVivo() {
	m.t.Helper()
	m.registrarPara("builder-vivo", "w1:p5", m.transcript("vivo", t0), "la verificación automática")
	m.panel("w1:p5", "idle")
}

// --- Owner's corrections of 02/12 (night).

// Correction 1: every text that opens a new pane names the folder: the cthulhu-orchestrator folder.
func TestCarpetaNombrada(t *testing.T) {
	const carpeta = "en la carpeta cthulhu-orchestrator"
	textos := []string{
		TextoArranque(nil, OrquestadorSinPanel),
		TextoArranque([]string{"la verificación automática"}, OrquestadorSinPanel),
		TextoSinOrquestador([]string{"la verificación automática"}, OrquestadorSinPanel),
		TextoOrquestador(TipoCaida, OrquestadorSinPanel),
	}
	for _, x := range textos {
		if !strings.Contains(x, "Abre una pestaña nueva en Herdr "+carpeta+",") || strings.Contains(x, "carpeta de Cthulhu") {
			t.Errorf("the folder is not named %q: %q", carpeta, x)
		}
	}
}

// cerrarOrquestador takes the Orchestrator away in Herdr: its pane gone, or left with no agent.
func (m *mundo) cerrarOrquestador(como string) {
	m.quitar("w1:p0")
	if como == "no agent" {
		m.herdr.paneles = append(m.herdr.paneles, terminal.PanelEstado{ID: "w1:p0", Estado: "unknown"})
	}
}

// Correction 3: the Orchestrator closed while nothing is pending (no other record, no unhandled line
// in its pending file) ended normally: the Owner is not told, and the watch report says so in one line.
func TestOrquestadorCerradoSinPendientesNoAvisa(t *testing.T) {
	for _, como := range []string{"gone", "no agent"} {
		t.Run(como, func(t *testing.T) {
			m := nuevoMundo(t)
			m.conOrquestador()
			// A pending file whose lines were all handled holds only its header.
			cabecera := "# Liveness notices for the Orchestrator\n\nEach line is also prompted in the Orchestrator's pane when it can take one. Delete a line once handled.\n\n"
			if err := os.WriteFile(filepath.Join(m.e.Raiz, PendientesOrq), []byte(cabecera), 0o644); err != nil {
				t.Fatal(err)
			}
			m.cerrarOrquestador(como)
			m.ahora = t0.Add(time.Minute)
			st, err := Vigilar(m.e)
			if err != nil || len(m.avisos) != 0 || len(m.orq) != 0 {
				t.Fatalf("the Orchestrator ended with nothing pending, yet: owner %q prompts %q %v", m.avisos, m.orq, err)
			}
			if len(st) != 1 || st[0].Destino != DestinoNadie {
				t.Fatalf("want its end recorded as ended normally (%q): %+v", DestinoNadie, st)
			}
			rep := leerReporte(t, filepath.Join(m.e.Raiz, ReporteAtascos))
			if n := strings.Count(rep, "ended normally"); n != 1 {
				t.Fatalf("want one 'ended normally' line in the watch report, got %d:\n%s", n, rep)
			}
			if p := pendientesOrq(t, m); strings.Contains(p, "[vida]") {
				t.Fatalf("its own end was left as a pending line nobody handles:\n%s", p)
			}
			m.ahora = t0.Add(6 * time.Minute)
			if st, err := Vigilar(m.e); err != nil || len(st) != 0 || len(m.avisos) != 0 {
				t.Fatalf("the end was reported again: %+v %q %v", st, m.avisos, err)
			}
		})
	}
}

// Correction 3: the Orchestrator closed while a worker is still recorded: the Owner is told.
func TestOrquestadorCerradoConTrabajoVivoAvisa(t *testing.T) {
	for _, c := range []struct{ como, want string }{{"gone", orqSinPanel}, {"no agent", orqSinAgente}} {
		t.Run(c.como, func(t *testing.T) {
			m := nuevoMundo(t)
			m.conOrquestador()
			m.trabajoVivo()
			m.cerrarOrquestador(c.como)
			m.ahora = t0.Add(time.Minute)
			if _, err := Vigilar(m.e); err != nil || len(m.avisos) != 1 || m.avisos[0] != c.want {
				t.Fatalf("Owner got %q, want %q (%v)", m.avisos, c.want, err)
			}
		})
	}
}

// Correction 3: the Orchestrator closed with an unhandled line in its pending file: the Owner is told.
func TestOrquestadorCerradoConLineaPendienteAvisa(t *testing.T) {
	for _, c := range []struct{ como, want string }{{"gone", orqSinPanel}, {"no agent", orqSinAgente}} {
		t.Run(c.como, func(t *testing.T) {
			m := nuevoMundo(t)
			m.conOrquestador()
			linea := "# Liveness notices for the Orchestrator\n\nDelete a line once handled.\n\n- 2026-12-02 14:50:00 [vida] dead builder-s2 (pane w1:p1): pane w1:p1 is gone. Report: x\n"
			if err := os.WriteFile(filepath.Join(m.e.Raiz, PendientesOrq), []byte(linea), 0o644); err != nil {
				t.Fatal(err)
			}
			m.cerrarOrquestador(c.como)
			m.ahora = t0.Add(time.Minute)
			if _, err := Vigilar(m.e); err != nil || len(m.avisos) != 1 || m.avisos[0] != c.want {
				t.Fatalf("Owner got %q, want %q (%v)", m.avisos, c.want, err)
			}
		})
	}
}
