package vida

import (
	"context"
	"errors"
	"os"
	"path/filepath"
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
	avisos []string
	e      Entorno
}

var t0 = time.Date(2026, 12, 2, 15, 0, 0, 0, time.UTC)

func nuevoMundo(t *testing.T) *mundo {
	m := &mundo{t: t, ahora: t0, herdr: &herdrFalso{}}
	m.e = Entorno{
		Raiz:       t.TempDir(),
		Herdr:      m.herdr,
		Avisar:     func(texto string) error { m.avisos = append(m.avisos, texto); return nil },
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
// is reported by the watch, once, with the same notification; a live one is not.
func TestVigilarSesionCaidaSeAvisaUnaVez(t *testing.T) {
	m := nuevoMundo(t)
	m.registrar("cerrado", "w1:p1", m.transcript("a", t0))
	m.registrar("sin-agente", "w1:p2", m.transcript("b", t0))
	m.registrar("vivo", "w1:p3", m.transcript("c", t0))
	m.herdr.paneles = []terminal.PanelEstado{{ID: "w1:p2", Estado: "unknown"}}
	m.panel("w1:p3", "idle")
	m.ahora = t0.Add(time.Minute)
	st, err := Vigilar(m.e)
	if err != nil || len(st) != 2 || len(m.avisos) != 1 {
		t.Fatalf("want one notification naming two dead sessions: %+v %q %v", st, m.avisos, err)
	}
	for _, w := range []string{"cerrado", "sin-agente", "w1:p1", "w1:p2"} {
		if !strings.Contains(m.avisos[0], w) {
			t.Errorf("notification %q lacks %q", m.avisos[0], w)
		}
	}
	if strings.Contains(m.avisos[0], "vivo") {
		t.Errorf("a live session was reported: %q", m.avisos[0])
	}
	rep := leerReporte(t, filepath.Join(m.e.Raiz, ReporteAtascos))
	for _, w := range []string{"cerrado", "is gone", "sin-agente", "no agent"} {
		if !strings.Contains(rep, w) {
			t.Errorf("watch report lacks %q:\n%s", w, rep)
		}
	}
	m.ahora = t0.Add(6 * time.Minute)
	if st, err := Vigilar(m.e); err != nil || len(st) != 0 || len(m.avisos) != 1 {
		t.Fatalf("the same death was notified again: %+v %q %v", st, m.avisos, err)
	}
	// Its agent comes back in the pane, then dies again: that is a new death.
	m.panel("w1:p2", "idle")
	m.ahora = t0.Add(11 * time.Minute)
	if st, _ := Vigilar(m.e); len(st) != 0 || len(m.avisos) != 1 {
		t.Fatalf("a session alive again was reported: %+v %q", st, m.avisos)
	}
	m.herdr.paneles = []terminal.PanelEstado{{ID: "w1:p2", Estado: "unknown"}, {ID: "w1:p3", Agente: "claude", Estado: "idle"}}
	m.ahora = t0.Add(16 * time.Minute)
	if st, _ := Vigilar(m.e); len(st) != 1 || len(m.avisos) != 2 || !strings.Contains(m.avisos[1], "sin-agente") {
		t.Fatalf("a second death was not notified: %+v %q", st, m.avisos)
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
// normal. A new block after it clears is notified again.
func TestVigilarBloqueadoSeAvisaUnaVezTrasElUmbral(t *testing.T) {
	m := nuevoMundo(t)
	m.registrar("espera", "w1:p1", m.transcript("e", t0.Add(-3*time.Hour)))
	m.panel("w1:p1", "blocked")
	pasada := func(min int, quiere int) {
		t.Helper()
		m.ahora = t0.Add(time.Duration(min) * time.Minute)
		if _, err := Vigilar(m.e); err != nil || len(m.avisos) != quiere {
			t.Fatalf("minute %d: want %d notifications, got %q (%v)", min, quiere, m.avisos, err)
		}
	}
	pasada(0, 0)  // first seen blocked: never at once, however old the transcript
	pasada(5, 0)  // short block
	pasada(10, 0) // exactly 10: not more than 10
	pasada(11, 1) // blocked continuously for more than 10 minutes
	if !strings.Contains(m.avisos[0], "espera") || !strings.Contains(m.avisos[0], "bloquead") {
		t.Fatalf("notification %q does not say which session is blocked", m.avisos[0])
	}
	if rep := leerReporte(t, filepath.Join(m.e.Raiz, ReporteAtascos)); !strings.Contains(rep, "blocked") {
		t.Fatalf("watch report does not say blocked:\n%s", rep)
	}
	pasada(16, 1) // the same block: once
	pasada(40, 1)
	m.herdr.paneles = nil
	m.panel("w1:p1", "idle")
	pasada(41, 1) // cleared
	m.herdr.paneles = nil
	m.panel("w1:p1", "blocked")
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
	m.registrar("atena", "w1:p1", m.transcript("a", t0))
	m.registrar("s2", "w1:p2", m.transcript("b", t0))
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
	want := "Cthulhu: no volvieron 2 sesiones (atena, s2). Detalle: " + inf.Reporte + "\n"
	if p := pendiente(t, m); p != want {
		t.Fatalf("pending line\n got %q\nwant %q", p, want)
	}
	// A watch pass does not change what the last boot report says.
	if _, err := Vigilar(m.e); err != nil || pendiente(t, m) != want {
		t.Fatalf("the watch changed the pending line: %q %v", pendiente(t, m), err)
	}
	// atena is relaunched and recorded again: only s2 is left.
	m.panel("w1:p9", "working")
	m.registrar("atena", "w1:p9", m.transcript("a2", m.ahora))
	if p, w := pendiente(t, m), "Cthulhu: no volvió 1 sesión (s2). Detalle: "+inf.Reporte+"\n"; p != w {
		t.Fatalf("after recording atena again\n got %q\nwant %q", p, w)
	}
	// Closing a session that was not pending does not change the line.
	if err := Cerrar(m.e, "orquestador"); err != nil || !strings.Contains(pendiente(t, m), "(s2)") {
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
	m.registrar("a", "w1:p1", tr)
	m.ahora = t0.Add(time.Hour)
	m.e.Arranque, m.e.ArranqueID = t0.Add(30*time.Minute), "boot-2"
	m.e.Avisar = func(string) error { return errors.New("powershell.exe: not found") }
	if _, err := RevisarArranque(m.e, false); err == nil {
		t.Fatal("a failed notification is not an error")
	}
	if p := pendiente(t, m); !strings.Contains(p, "no volvió 1 sesión (a)") {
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
