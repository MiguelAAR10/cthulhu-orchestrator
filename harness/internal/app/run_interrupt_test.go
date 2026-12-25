package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"orq/internal/diario"
	"orq/internal/sysinfo"
	"orq/internal/vida"
)

func TestRunInterruptBeforeRelease(t *testing.T) {
	for _, heavy := range []string{"", "test"} {
		for _, tc := range []struct {
			name      string
			pending   []os.Signal
			interrupt bool
		}{
			{"ordinary", nil, false},
			{"hangup", []os.Signal{syscall.SIGHUP}, false},
			{"int", []os.Signal{syscall.SIGINT}, true},
			{"term", []os.Signal{syscall.SIGTERM}, true},
			{"hangup-term", []os.Signal{syscall.SIGHUP, syscall.SIGTERM}, true},
		} {
			t.Run(heavy+"-"+tc.name, func(t *testing.T) {
				s := runTestStore(t, 8)
				runTestTicket(t, s)
				spec := runTestSpec(t, s, "01", "topic", "build", 1)
				spec.Heavy = heavy
				marker := filepath.Join(t.TempDir(), "ran")
				spec.Command = []string{"touch", marker}
				q := make(chan os.Signal, 2)
				s.signals = q
				measure := s.machine
				s.machine = func() (sysinfo.Maquina, error) {
					for _, sig := range tc.pending {
						q <- sig
					}
					return measure()
				}
				a, err := s.admit(t.Context(), spec, nil)
				if a != nil {
					code, superviseErr := s.supervise(a, nil)
					a.close()
					if code != 0 || superviseErr != nil {
						t.Fatalf("run: %d %v", code, superviseErr)
					}
				}
				if tc.interrupt {
					if err == nil || !strings.Contains(err.Error(), "before release") {
						t.Errorf("expected interruption before release, got %v", err)
					}
					if _, err := os.Stat(marker); !os.IsNotExist(err) {
						t.Errorf("command escaped: stat %v", err)
					}
				} else if _, statErr := os.Stat(marker); err != nil || statErr != nil {
					t.Fatalf("expected marker, admission=%v stat=%v", err, statErr)
				}
				events, err := diario.Leer(s.journal())
				if err != nil || len(events) != 2 || events[1].Paso != "fin" || events[0].Op != events[1].Op {
					t.Fatalf("events %+v %v", events, err)
				}
				end := events[1]
				if tc.interrupt && (end.Resultado != "fallo" || end.Datos["exit_code"] != nil || !strings.Contains(end.Detalle, "before release")) {
					t.Errorf("end %+v", end)
				}
				if sysinfo.Vivo((recordedRun{start: events[0]}).agent()) {
					t.Fatal("child still alive")
				}
				if regs, err := vida.Leer(s.life); err != nil || len(regs) != 0 {
					t.Fatalf("reservations %+v %v", regs, err)
				}
				s.machine = measure
				spec.Attempt++
				spec.Command = []string{"true"}
				ctx, cancel := context.WithTimeout(t.Context(), time.Second)
				defer cancel()
				a, err = s.admit(ctx, spec, nil)
				if err != nil {
					t.Fatal(err)
				}
				defer a.close()
				if code, err := s.supervise(a, q); code != 0 || err != nil {
					t.Fatalf("next run: %d %v", code, err)
				}
			})
		}
	}
}

func TestRunInterruptAfterRelease(t *testing.T) {
	// Se prueba que un hijo que sale con 0 no oculta la interrupción. Con el margen real, una
	// máquina cargada lo mata antes de que pueda contestar: aquí se espera a que salga.
	// Lanzada con «&» desde un script, la prueba nace con SIGINT ignorada. El sh la heredaría así y
	// su trap no valdría. Atenderla aquí, como hace el motor, se la devuelve normal al hijo.
	atiende := make(chan os.Signal, 1)
	signal.Notify(atiende, syscall.SIGINT)
	t.Cleanup(func() { signal.Stop(atiende) })
	grace, limit := runTermGrace, runCleanupLimit
	runTermGrace, runCleanupLimit = time.Minute, time.Minute
	t.Cleanup(func() { runTermGrace, runCleanupLimit = grace, limit })
	for _, drive := range []bool{false, true} {
		for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM} {
			t.Run(fmt.Sprintf("drive=%t/%s", drive, sig), func(t *testing.T) {
				s := runTestStore(t, 8)
				spec := runTestSpec(t, s, "01", "topic", "exam", 1)
				marker := filepath.Join(t.TempDir(), "ran")
				spec.Command = []string{"sh", "-c", `trap 'exit 0' INT TERM; : > "$1"; while :; do :; done`, "sh", marker}
				a := runTestAdmit(t, s, spec)
				if drive {
					a.spec.drive = &driveGuard{}
				}
				for deadline := time.Now().Add(time.Minute); ; {
					if _, err := os.Stat(marker); err == nil {
						break
					}
					if time.Now().After(deadline) {
						t.Fatal("no marker")
					}
					time.Sleep(time.Millisecond)
				}
				q := make(chan os.Signal, 1)
				q <- sig
				code, err := s.supervise(a, q)
				rows, listErr := s.list()
				if code == 0 || err == nil || !strings.Contains(err.Error(), "effects") || listErr != nil || len(rows) != 1 || rows[0].Code != "0" || rows[0].Result != "fallo" {
					t.Fatalf("supervisor=%d %v child=%+v %v", code, err, rows, listErr)
				}
				if _, err := os.Stat(marker); err != nil || sysinfo.Vivo(a.agent) {
					t.Fatalf("marker=%v child=%v", err, a.agent)
				}
			})
		}
	}
}

func TestRunInterruptCleanupFailure(t *testing.T) {
	s := runTestStore(t, 8)
	spec := runTestSpec(t, s, "01", "topic", "exam", 1)
	spec.Command = []string{"true"}
	a := runTestAdmit(t, s, spec)
	failure := errors.New("cleanup failure")
	code, err := s.finish(a, a.cmd.Wait(), failure, false)
	rows, listErr := s.list()
	if code == 0 || !errors.Is(err, failure) || listErr != nil || len(rows) != 1 || rows[0].Code != "0" || rows[0].Result != "fallo" {
		t.Fatalf("supervisor=%d %v child=%+v %v", code, err, rows, listErr)
	}
}

// A cancellation for a recorded operation must be visible even while the
// launcher still holds the admission lock. Never signal the test runner.
func TestRunInterruptCancelDuringAdmission(t *testing.T) {
	s := runTestStore(t, 8)
	supervisor := exec.Command("sleep", "30")
	if err := supervisor.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = supervisor.Process.Kill(); _ = supervisor.Wait() }()
	id, err := sysinfo.Identidad(supervisor.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	unlock, err := s.life.Bloquear()
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if unlock != nil {
			unlock()
		}
	}()
	start := diario.Evento{Tipo: "lanzamiento", Paso: "inicio", Op: "held", Datos: map[string]any{"supervisor_pid": id.PID, "supervisor_starttime": id.Starttime}}
	if err := s.noteUnlessRecorded(start); err != nil {
		t.Fatal(err)
	}
	runs, err := s.readRuns()
	if err != nil || len(runs) != 1 {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- s.stopRecorded(runs[0]) }()
	for deadline := time.Now().Add(time.Second); ; {
		events, err := diario.Leer(s.journal())
		if err != nil {
			t.Fatal(err)
		}
		if len(events) > 1 && events[1].Op == start.Op && events[1].Paso == "cancel" {
			break
		}
		if time.Now().After(deadline) {
			t.Error("cancel hidden by admission lock")
			break
		}
		time.Sleep(time.Millisecond)
	}
	// The same release boundary used by startLocked must keep fd 3 empty.
	gate, err := os.CreateTemp(t.TempDir(), "gate")
	if err != nil {
		t.Fatal(err)
	}
	defer gate.Close()
	if err := s.releaseCommand(start.Op, gate); !errors.Is(err, errRunInterrupted) {
		t.Errorf("gate: %v", err)
	}
	if info, err := gate.Stat(); err != nil || info.Size() != 0 {
		t.Error("gate was released")
	}
	if err := s.noteUnlessRecorded(runEvent(start, "fin", "fallo")); err != nil {
		t.Fatal(err)
	}
	unlock()
	unlock = nil
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	start.Op = "next"
	if err := s.noteUnlessRecorded(start); err != nil {
		t.Fatal(err)
	}
	if err := s.stopRecorded(runs[0]); err != nil {
		t.Fatal(err)
	}
	if err := s.releaseCommand(start.Op, gate); err != nil {
		t.Fatal(err)
	}
	if !sysinfo.Vivo(id) {
		t.Fatal("late cancellation reached reused supervisor")
	}
}

func TestRunInterruptClosureFailure(t *testing.T) {
	for _, failure := range []string{"journal", "life"} {
		t.Run(failure, func(t *testing.T) {
			s := runTestStore(t, 8)
			spec := runTestSpec(t, s, "01", "topic", "exam", 1)
			spec.Command = []string{"true"}
			a := runTestAdmit(t, s, spec)
			completed := a.cmd.Wait()
			if failure == "journal" {
				if err := os.Rename(s.journal(), s.journal()+".old"); err != nil {
					t.Fatal(err)
				}
				if err := os.Mkdir(s.journal(), 0700); err != nil {
					t.Fatal(err)
				}
			} else {
				path := filepath.Join(s.life.Raiz, vida.DirVivos, "run-"+a.start.Op+".json")
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
				if err := os.Mkdir(path, 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(path, "busy"), nil, 0600); err != nil {
					t.Fatal(err)
				}
			}
			code, err := s.finish(a, completed, nil, false)
			if code == 0 || err == nil {
				t.Errorf("expected failed closure, got %d %v", code, err)
			}
			if failure == "life" {
				rows, listErr := s.list()
				if listErr != nil || len(rows) != 1 || rows[0].Result != "fallo" || rows[0].Code != "0" {
					t.Fatalf("rows %+v %v", rows, listErr)
				}
			}
		})
	}
}

func TestRunInterruptCancelRacesClosure(t *testing.T) {
	for _, closure := range []string{"ok", "missing-fin"} {
		t.Run(closure, func(t *testing.T) {
			s := runTestStore(t, 8)
			t.Setenv("ORQ_ROOT", s.root)
			t.Setenv("CTHULHU_ESTADO", s.life.Raiz)
			sup := exec.Command("sleep", "30")
			if err := sup.Start(); err != nil {
				t.Fatal(err)
			}
			defer func() { _ = sup.Process.Kill(); _ = sup.Wait() }()
			id, err := sysinfo.Identidad(sup.Process.Pid)
			if err != nil {
				t.Fatal(err)
			}
			unlock, err := s.life.Bloquear()
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if unlock != nil {
					unlock()
				}
			}()
			start := diario.Evento{Tipo: "lanzamiento", Paso: "inicio", Op: "A", Datos: map[string]any{"supervisor_pid": id.PID, "supervisor_starttime": id.Starttime, "worktree": t.TempDir()}}
			if err := s.noteUnlessRecorded(start); err != nil {
				t.Fatal(err)
			}
			type result struct {
				out string
				err error
			}
			done := make(chan result, 1)
			go func() { out, err := CancelRun("A"); done <- result{out, err} }()
			// The supervisor already checked for cancellation. Hold its lock
			// until the request is recorded but cannot yet signal the PID.
			for deadline := time.Now().Add(2 * time.Second); ; {
				r, err := s.currentRun("A")
				if err != nil {
					t.Fatal(err)
				}
				if r.cancelled {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("no request")
				}
				time.Sleep(time.Millisecond)
			}
			if closure == "ok" {
				if err := s.noteUnlessRecorded(runEvent(start, "fin", "ok")); err != nil {
					t.Fatal(err)
				}
			}
			// The batch moved on, even if appending A's fin failed after
			// removal of its reservation. Only B now owns this supervisor.
			start.Op = "B"
			if err := s.noteUnlessRecorded(start); err != nil {
				t.Fatal(err)
			}
			if err := vida.RegistrarConCandado(s.life, vida.Registro{Nombre: "run-B", PID: id.PID, Starttime: id.Starttime, Supervisor: &id}); err != nil {
				t.Fatal(err)
			}
			unlock()
			unlock = nil
			got := <-done
			if closure == "ok" && (got.err != nil || got.out != "already ended A") {
				t.Errorf("success misreported as cancellation: %+v", got)
			}
			if closure == "missing-fin" && got.err == nil {
				t.Errorf("uncertain closure reported as %+v", got)
			}
			if !sysinfo.Vivo(id) {
				t.Error("cancelling A interrupted B")
			}
		})
	}
}

func TestRunInterruptCancelMissingOutcome(t *testing.T) {
	s := runTestStore(t, 8)
	t.Setenv("ORQ_ROOT", s.root)
	t.Setenv("CTHULHU_ESTADO", s.life.Raiz)
	start := diario.Evento{Tipo: "lanzamiento", Paso: "inicio", Op: "orphan", Datos: map[string]any{"worktree": t.TempDir()}}
	if err := s.noteUnlessRecorded(start); err != nil {
		t.Fatal(err)
	}
	if out, err := CancelRun(start.Op); err == nil {
		t.Fatalf("no fin and no surviving agent: %q", out)
	}
}
