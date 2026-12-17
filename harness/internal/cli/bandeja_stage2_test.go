package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"

	"orq/internal/app"
	"orq/internal/diario"
)

func turnoStage2(status string, seq, completion int) string {
	row := agenteBandeja("w1", "w1:p2", "claude", status, "worker", seq)
	if completion < 0 {
		return row
	}
	return strings.Replace(row, `"state_change_seq"`, fmt.Sprintf(`"completion_seq":%d,"state_change_seq"`, completion), 1)
}

func TestBandejaStage2SegundoTurno(t *testing.T) {
	f := nuevaBandeja(t)
	f.agents(t, turnoStage2("idle", 5, 4))
	r := delegarBandeja(t, f.delegate("a", "w1:p2"), 0)
	current := func() app.ItemBandeja { return itemReviewBandeja(t, r.ID) }
	f.agents(t, turnoStage2("done", 9, 9))
	delegarBandeja(t, accionBandeja(current(), "take", "orquestador", "tomar", "--actor", "o1", "--next", "ver"), 0)
	taken := current()
	for _, row := range []string{turnoStage2("idle", 10, 9), turnoStage2("working", 11, -1), turnoStage2("done", 12, 9), turnoStage2("working", 13, -1)} {
		f.agents(t, row)
		if item := current(); item.Rev != taken.Rev || item.Attention.State != "tomado" {
			t.Fatalf("el mismo turno desplazó el acuse: %+v", item.Attention)
		}
	}
	delegarBandeja(t, accionBandeja(current(), "continue", "orquestador", "resolver", "--actor", "o1", "--outcome", "continuar", "--ref", "en-progreso"), 0)
	before := leerVistaBandeja(t)
	if before.Items[0].Attention.State != "seguimiento" {
		t.Fatal(before)
	}
	child, output := hijoBandeja(t, f, "bandeja", "ver", "--esperar", "4s", "--desde", before.Snapshot, "--json")
	esperaMuestra(t, f)
	f.agents(t, turnoStage2("done", 15, 15))
	item := current()
	if item.Attention.State != "por_tomar" || item.Attention.Next != "pedir_informe" || item.Rev == before.Items[0].Rev {
		t.Errorf("turno 15: atención=%+v misma Rev=%t", item.Attention, item.Rev == before.Items[0].Rev)
	}
	if item.Execution.State == "terminado" || item.Execution.State == "fallo" || item.Acceptance != "pendiente" {
		t.Fatal(item)
	}
	err := child.Wait()
	if child.ProcessState.ExitCode() != 0 || !strings.Contains(output.String(), `"wait":"cambio"`) {
		t.Fatalf("el turno 15 no despertó la espera: %v %s", err, output)
	}
	esperaRound2(t, leerVistaBandeja(t).Snapshot, false, 5)
}

func TestBandejaStage2AvisoTrasDerivar(t *testing.T) {
	f := nuevaBandeja(t)
	worker := turnoStage2("idle", 5, 4)
	f.agents(t, worker, agenteBandeja("w1", "w1:p1", "codex", "idle", "consumer", 5))
	r := delegarBandeja(t, f.delegate("a", "w1:p2"), 0)
	before := leerVistaBandeja(t).Snapshot
	preparaResultadoBandeja(t, f, r, "pregunta")
	esperaRound2(t, before, true, 0)
	current := func() app.ItemBandeja { return itemReviewBandeja(t, r.ID) }
	delegarBandeja(t, accionBandeja(current(), "take", "orquestador", "tomar", "--actor", "o", "--next", "consultar"), 0)
	delegarBandeja(t, accionBandeja(current(), "refer", "orquestador", "derivar", "--actor", "o", "--to", "atena", "--decision", "alcance", "--ref", "evidencia"), 0)
	args := []string{"bandeja", "ver", "--esperar", "180ms", "--desde", before, "--avisar", "--json"}
	_, _, first := run(t, args...)
	t.Setenv("HERDR_PANE_ID", "w1:p3")
	f.agents(t, worker, agenteBandeja("w1", "w1:p3", "codex", "idle", "replacement", 5))
	_, _, replacement := run(t, args...)
	sends, err := os.ReadFile(filepath.Join(f.evidence, "sends"))
	if err != nil || first != 5 || replacement != 5 || string(sends) != "w1:p2\nw1:p1\n" {
		t.Fatalf("avisos después de derivar: envíos=%q exit=%d/%d err=%v", sends, first, replacement, err)
	}
}

func TestBandejaStage2PlazoConDiarioContendido(t *testing.T) {
	// The watchdog measures the CLI, without the race detector’s exit delay.
	t.Setenv("GORACE", strings.TrimSpace(os.Getenv("GORACE")+" atexit_sleep_ms=0"))
	for _, cancel := range []bool{false, true} {
		t.Run(fmt.Sprint(cancel), func(t *testing.T) {
			f := nuevaBandeja(t)
			f.agents(t, turnoStage2("idle", 5, 4))
			delegarBandeja(t, f.delegate("a", "w1:p2"), 0)
			snapshot := leerVistaBandeja(t).Snapshot
			lock, err := os.OpenFile(f.journal, os.O_RDWR, 0)
			if err != nil {
				t.Fatal(err)
			}
			defer lock.Close()
			if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
				t.Fatal(err)
			}
			duration, reason, want := "80ms", "plazo_agotado", 5
			if cancel {
				duration, reason, want = "10s", "interrumpido", 130
			}
			child, output := hijoBandeja(t, f, "bandeja", "ver", "--esperar", duration, "--desde", snapshot, "--json")
			if cancel {
				esperaDiarioStage2(t, child, f.journal)
				if err := child.Process.Signal(syscall.SIGTERM); err != nil {
					t.Fatal(err)
				}
			}
			awaitStage2(t, child, want)
			var view app.VistaBandeja
			if err := json.Unmarshal(output.Bytes(), &view); err != nil || view.Wait != reason {
				t.Fatal(output, err)
			}
		})
	}
}

func awaitStage2(t *testing.T, child *exec.Cmd, want int) {
	t.Helper()
	result := make(chan error, 1)
	go func() { result <- child.Wait() }()
	select {
	case err := <-result:
		var exit *exec.ExitError
		if err == nil && want == 0 || errors.As(err, &exit) && exit.ExitCode() == want {
			return
		}
		t.Fatalf("exit=%v, esperado %d", err, want)
	case <-time.After(time.Second):
		_ = child.Process.Kill()
		<-result
		t.Fatalf("la espera no retornó antes del watchdog (exit esperado %d)", want)
	}
}

func esperaDiarioStage2(t *testing.T, child *exec.Cmd, path string) {
	t.Helper()
	fdDir := fmt.Sprintf("/proc/%d/fd", child.Process.Pid)
	for deadline := time.Now().Add(time.Second); time.Now().Before(deadline); {
		files, _ := os.ReadDir(fdDir)
		for _, file := range files {
			target, _ := os.Readlink(filepath.Join(fdDir, file.Name()))
			if target == path {
				return
			}
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("el hijo no abrió el diario contendido")
}

func TestBandejaStage2RelevoCombinado(t *testing.T) {
	f := nuevaBandeja(t)
	worker := turnoStage2("idle", 5, 4)
	consumer := func(status string) string { return agenteBandeja("w1", "w1:p1", "codex", status, "original", 5) }
	f.agents(t, worker, consumer("working"))
	r := delegarBandeja(t, f.delegate("a", "w1:p2"), 0)
	stale := leerVistaBandeja(t).Snapshot
	question := preparaResultadoBandeja(t, f, r, "pregunta")
	current := func() app.ItemBandeja { return itemReviewBandeja(t, r.ID) }
	first := current()
	child, out := hijoBandeja(t, f, "bandeja", "ver", "--esperar", "3s", "--desde", stale, "--avisar", "--json")
	esperaMuestra(t, f)
	take := accionBandeja(first, "take", "orquestador", "tomar", "--actor", "old", "--next", "consultar")
	delegarBandeja(t, take, 0)
	claimed := current()
	delegarBandeja(t, accionBandeja(claimed, "refer", "orquestador", "derivar", "--actor", "old", "--to", "atena", "--decision", "alcance", "--ref", "pregunta"), 0)
	referred := current()
	if first.ResultID == "" || referred.ResultID != first.ResultID || referred.ResultRef != first.ResultRef || referred.Rev == claimed.Rev || referred.Attention.Owner != "atena" {
		t.Fatal(referred)
	}
	f.agents(t, worker, consumer("idle"))
	_ = child.Wait()
	if child.ProcessState.ExitCode() != 5 {
		t.Errorf("la pregunta tomada y derivada despertó al consumidor: %s", out)
	}
	assertAvisosStage2(t, f, 0, "w1:p2\n")

	f.agents(t, worker, agenteBandeja("w1", "w1:p3", "codex", "idle", "replacement", 5))
	t.Setenv("HERDR_PANE_ID", "w1:p3")
	writeBandeja(t, filepath.Join(f.evidence, "a.md"), "salida", 0600)
	writeBandeja(t, question+".final", fmt.Sprintf(`{"v":1,"project":%q,"id":%q,"result":"terminado"}`, r.Project, r.ID), 0600)
	writeBandeja(t, filepath.Join(f.evidence, "send-mode"), "lost", 0600)
	final := esperaRound2(t, stale, true, 4).Items[0]
	if final.ResultID == "" || final.ResultID == first.ResultID || final.ResultRef == first.ResultRef || final.ResultRef != question+".final" || final.ID != r.ID ||
		final.Attention.Owner != "atena" || final.Attention.State != "por_tomar" || final.Notice != "entrega_incierta" ||
		final.Acceptance != "pendiente" || final.Verification != "sin_dictamen" {
		t.Fatal(final)
	}
	esperaRound2(t, stale, true, 5)
	replayed := delegarBandeja(t, take, 0)
	if !replayed.Replay || current().Rev != final.Rev {
		t.Fatal(replayed, current())
	}
	staleResolve := accionBandeja(claimed, "resolve-old", "orquestador", "resolver", "--actor", "old", "--outcome", "continuar", "--ref", "pregunta")
	currentTake := accionBandeja(final, "take-final", "atena", "tomar", "--actor", "new", "--next", "revisar")
	old, _ := hijoBandeja(t, f, staleResolve...)
	next, _ := hijoBandeja(t, f, currentTake...)
	salidaHijoBandeja(t, old, 3)
	salidaHijoBandeja(t, next, 0)
	view := leerVistaBandeja(t)
	if len(view.Items) != 1 || view.Counts.Pending != 1 || view.Items[0].ID != r.ID ||
		view.Items[0].ResultID != final.ResultID || view.Items[0].ResultRef != final.ResultRef || view.Items[0].Attention.Actor == nil || *view.Items[0].Attention.Actor != "new" {
		t.Fatal(view)
	}
	assertAvisosStage2(t, f, 1, "w1:p2\nw1:p3\n")
}

func TestBandejaStage2CorteAviso(t *testing.T) {
	// The watchdog measures the CLI, without the race detector’s exit delay.
	t.Setenv("GORACE", strings.TrimSpace(os.Getenv("GORACE")+" atexit_sleep_ms=0"))
	for _, cut := range []string{"before", "after", "crash", "deadline"} {
		t.Run(cut, func(t *testing.T) {
			f := nuevaBandeja(t)
			f.agents(t, turnoStage2("idle", 5, 4), agenteBandeja("w1", "w1:p1", "codex", "idle", "consumer", 5))
			r := delegarBandeja(t, f.delegate("a", "w1:p2"), 0)
			before := leerVistaBandeja(t).Snapshot
			preparaResultadoBandeja(t, f, r, "pregunta")
			sends := "w1:p2\n"
			barrier := "sample-held"
			if cut == "after" {
				writeBandeja(t, filepath.Join(f.evidence, "send-mode"), "hang", 0600)
				sends += "w1:p1\n"
				barrier = "sent-to-consumer"
			} else {
				t.Setenv("BANDEJA_HOLD_SAMPLE", "3")
			}
			defer writeBandeja(t, filepath.Join(f.evidence, "release"), "", 0600)
			window := "10s"
			if cut == "deadline" {
				window = "600ms"
			}
			child, output := hijoBandeja(t, f, "bandeja", "ver", "--esperar", window, "--desde", before, "--avisar", "--json")
			esperaArchivoStage2(t, filepath.Join(f.evidence, barrier))
			assertAvisosStage2(t, f, 1, sends)
			switch cut {
			case "crash":
				if err := child.Process.Kill(); err != nil {
					t.Fatal(err)
				}
				_ = child.Wait()
			case "deadline":
				awaitStage2(t, child, 5)
				if !strings.Contains(output.String(), `"notice":"entrega_incierta"`) {
					t.Errorf("el plazo perdió la reserva: %s", output)
				}
			default:
				if err := child.Process.Signal(syscall.SIGTERM); err != nil {
					t.Fatal(err)
				}
				awaitStage2(t, child, 130)
				if !strings.Contains(output.String(), `"notice":"entrega_incierta"`) {
					t.Errorf("el corte perdió la reserva: %s", output)
				}
			}
			if item := itemReviewBandeja(t, r.ID); item.Notice != "entrega_incierta" || item.Attention.State != "por_tomar" {
				t.Errorf("la reserva no se recuperó: %+v", item)
				return
			}
			esperaRound2(t, before, true, 5)
			assertAvisosStage2(t, f, 1, sends)
		})
	}
}

func assertAvisosStage2(t *testing.T, f bandejaFixture, wantReservations int, wantSends string) {
	t.Helper()
	rows, err := diario.LeerEstricto(f.journal)
	if err != nil {
		t.Fatal(err)
	}
	var reservations int
	for _, row := range rows {
		if row.Tipo == "relevo" && row.Paso == "aviso_registro" {
			reservations++
		}
	}
	sends, err := os.ReadFile(filepath.Join(f.evidence, "sends"))
	if reservations != wantReservations || err != nil || string(sends) != wantSends {
		t.Errorf("reservas=%d (esperadas %d), envíos=%q (esperados %q), error=%v", reservations, wantReservations, sends, wantSends, err)
	}
}

func esperaArchivoStage2(t *testing.T, path string) {
	t.Helper()
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); {
		if _, err := os.Stat(path); err == nil {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("no se alcanzó la barrera", filepath.Base(path))
}

func TestBandejaStage2ArranqueSinAcuse(t *testing.T) {
	guide := leerFuente(t, "../../../skills/cthulhu/ceremonies.md")
	for _, phrase := range []string{"evidence that startup finished", "same live session", "withhold input", "before rearming"} {
		if !strings.Contains(guide, phrase) {
			t.Errorf("falta la comprobación de arranque %q", phrase)
		}
	}
	f := nuevaBandeja(t)
	f.agents(t, turnoStage2("idle", 5, 4))
	args := f.delegate("a", "w1:p2")
	out, stderr, exit := run(t, args[:len(args)-1]...)
	if exit != 0 || !strings.Contains(out, "enviado a Herdr · recepción sin confirmar") {
		t.Errorf("exit=%d, salida=%q, error=%q", exit, out, stderr)
	}
	v := leerVistaBandeja(t)
	if len(v.Items) != 1 || v.Items[0].Dispatch != "submitted" || v.Items[0].Execution.State != "registrado" ||
		v.Items[0].ResultRef != "" || v.Items[0].Acceptance != "pendiente" {
		t.Fatal(v)
	}
}

func TestBandejaStage2InformeInvalidoYConflicto(t *testing.T) {
	f := nuevaBandeja(t)
	f.agents(t, turnoStage2("idle", 5, 4))
	r := delegarBandeja(t, f.delegate("a", "w1:p2"), 0)
	report := preparaResultadoBandeja(t, f, r, "pregunta")
	first := itemReviewBandeja(t, r.ID)
	delegarBandeja(t, accionBandeja(first, "take", "orquestador", "tomar", "--actor", "o", "--next", "ver"), 0)
	writeBandeja(t, report+".final", `{"v":1,"project":"foreign","id":"foreign","result":"terminado"}`, 0600)
	out, stderr, exit := run(t, "bandeja", "ver", "--json")
	var view app.VistaBandeja
	if exit != 4 || json.Unmarshal([]byte(out), &view) != nil || len(view.Items) != 1 {
		t.Fatal(exit, out, stderr)
	}
	item := view.Items[0]
	if item.ResultRef != first.ResultRef || item.Execution.State != "pregunta" || item.ReportStatus != "invalido" || item.Acceptance != "pendiente" {
		t.Fatal(item)
	}
	if err := os.Remove(report + ".final"); err != nil {
		t.Fatal(err)
	}
	preparaResultadoBandeja(t, f, r, "fallo")
	item = leerVistaBandeja(t).Items[0]
	if item.ResultRef != first.ResultRef || item.Execution.State != "pregunta" || item.ReportStatus != "cambio" || item.Acceptance != "pendiente" {
		t.Fatal(item)
	}
}

func TestBandejaStage2DiarioPublicadoYDano(t *testing.T) {
	for _, damage := range []string{"paso", "version", "fila"} {
		t.Run(damage, func(t *testing.T) {
			f := nuevaBandeja(t)
			f.agents(t, turnoStage2("idle", 5, 4))
			f.runEvento(t, "legacy", "inicio", "", time.Now())
			f.runEvento(t, "legacy", "fin", "fallo", time.Now())
			released, err := diario.Leer(f.journal)
			if err != nil || len(released) != 2 {
				t.Fatal(released, err)
			}
			old := itemReviewBandeja(t, "run/legacy")
			r := delegarBandeja(t, f.delegate("a", "w1:p2"), 0)
			current := itemReviewBandeja(t, "run/legacy")
			if current.Execution != old.Execution || current.Attention != old.Attention || current.Acceptance != old.Acceptance {
				t.Fatal(old, current)
			}
			preparaResultadoBandeja(t, f, r, "pregunta")
			action := accionBandeja(itemReviewBandeja(t, r.ID), "take", "orquestador", "tomar", "--actor", "o", "--next", "ver")
			delegarBandeja(t, action, 0)
			got, err := diario.Leer(f.journal)
			if err != nil || len(got) != 5 || !reflect.DeepEqual(got[:2], released) {
				t.Fatal(got, err)
			}

			row := `{"tipo":"relevo","op":"unknown","paso":"futuro","datos":{"v":2}}` + "\n"
			switch damage {
			case "version":
				row = `{"tipo":"relevo","op":"unknown","paso":"registro","datos":{"v":1}}` + "\n"
			case "fila":
				row = `{"tipo":"relevo","op":"unknown","paso":"tomar"` + "\n"
			}
			file, err := os.OpenFile(f.journal, os.O_WRONLY|os.O_APPEND, 0)
			if err != nil {
				t.Fatal(err)
			}
			_, writeErr := file.WriteString(row)
			if err := errors.Join(writeErr, file.Close()); err != nil {
				t.Fatal(err)
			}
			before, err := os.ReadFile(f.journal)
			if err != nil {
				t.Fatal(err)
			}
			out, stderr, exit := run(t, "bandeja", "ver", "--json")
			var view app.VistaBandeja
			if exit != 4 || json.Unmarshal([]byte(out), &view) != nil || view.Complete ||
				view.Coverage.Journal != "partial" || view.Coverage.Orquestador != "desconocida" ||
				len(view.Items) != 2 || view.Counts.Pending != 1 || view.Items[0].ID != r.ID ||
				view.Items[0].Attention.State != "tomado" || view.Items[0].Execution.State != "pregunta" {
				t.Fatal(exit, out, stderr)
			}
			delegarBandeja(t, action, 4)
			delegarBandeja(t, f.delegate("other", "w1:p3"), 4)
			after, err := os.ReadFile(f.journal)
			sends, sendErr := os.ReadFile(filepath.Join(f.evidence, "sends"))
			if err != nil || string(after) != string(before) || sendErr != nil || string(sends) != "w1:p2\n" {
				t.Fatal(err, sendErr, string(sends))
			}
		})
	}
}

func TestBandejaStage2PlazoIncluyeProyecto(t *testing.T) {
	// The watchdog measures the CLI, without the race detector’s exit delay.
	t.Setenv("GORACE", strings.TrimSpace(os.Getenv("GORACE")+" atexit_sleep_ms=0"))
	f := nuevaBandeja(t)
	f.agents(t, turnoStage2("idle", 5, 4))
	delegarBandeja(t, f.delegate("a", "w1:p2"), 0)
	snapshot := leerVistaBandeja(t).Snapshot
	gitDir := t.TempDir()
	if err := syscall.Mkfifo(filepath.Join(f.evidence, "git-gate"), 0600); err != nil {
		t.Fatal(err)
	}
	writeBandeja(t, filepath.Join(gitDir, "git"), `#!/bin/sh
: > "$BANDEJA_TEST/git-started"
read -r unused < "$BANDEJA_TEST/git-gate"
`, 0700)
	t.Setenv("PATH", gitDir+":"+os.Getenv("PATH"))
	child, output := hijoBandeja(t, f, "bandeja", "ver", "--esperar", "450ms", "--desde", snapshot, "--json")
	esperaArchivoStage2(t, filepath.Join(f.evidence, "git-started"))
	awaitStage2(t, child, 5)
	var view app.VistaBandeja
	if err := json.Unmarshal(output.Bytes(), &view); err != nil || view.Wait != "plazo_agotado" ||
		view.Complete || view.Coverage.Orquestador != "interrumpida" {
		t.Fatal(output, err)
	}
}

func TestBandejaStage2SalidaCambiadaConservaResultado(t *testing.T) {
	f := nuevaBandeja(t)
	f.agents(t, turnoStage2("idle", 5, 4))
	r := delegarBandeja(t, f.delegate("a", "w1:p2"), 0)
	preparaResultadoBandeja(t, f, r, "terminado")
	path := filepath.Join(f.evidence, "a.md")
	writeBandeja(t, path, "salida inicial", 0600)
	result := itemReviewBandeja(t, r.ID)
	delegarBandeja(t, accionBandeja(result, "take", "orquestador", "tomar", "--actor", "o", "--next", "revisar"), 0)
	claimed := itemReviewBandeja(t, r.ID)
	delegarBandeja(t, accionBandeja(claimed, "resolve", "orquestador", "resolver", "--actor", "o", "--outcome", "devuelto", "--ref", "salida"), 0)
	handled := leerVistaBandeja(t)
	writeBandeja(t, path, "salida sustancialmente distinta", 0600)
	view := esperaRound2(t, handled.Snapshot, false, 0)
	item := view.Items[0]
	if item.Attention.State != "por_tomar" || item.Attention.Next != "comprobar_salida" ||
		item.ResultID != result.ResultID || item.Rev == handled.Items[0].Rev || item.Acceptance != "pendiente" {
		t.Fatal(item)
	}
	delegarBandeja(t, accionBandeja(item, "retake", "orquestador", "tomar", "--actor", "o", "--next", "comprobar"), 0)
	if taken := itemReviewBandeja(t, r.ID); taken.Attention.State != "tomado" || taken.ResultID != result.ResultID {
		t.Fatal(taken)
	}
}
