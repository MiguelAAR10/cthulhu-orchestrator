package app

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"orq/internal/diario"
)

func TestRunHeavyPriorityAcrossProjects(t *testing.T) {
	holder, normal, critical := runTestStore(t, 24), runTestStore(t, 24), runTestStore(t, 24)
	normal.life, critical.life = holder.life, holder.life
	spec := runTestSpec(t, holder, "01", "topic", "scout", 1)
	spec.Heavy = "test"
	active := runTestAdmit(t, holder, spec)
	if active.start.Datos["heavy"] != "test" {
		t.Fatal(active.start.Datos)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	type outcome struct {
		a   *activeRun
		err error
	}
	results := make(chan outcome, 2)
	enqueue := func(s runStore, priority bool) {
		a := &activeRun{spec: RunSpec{Heavy: "build", Critical: priority}, start: diario.Evento{Op: diario.NuevaOp()}}
		go func() { results <- outcome{a, s.waitHeavy(ctx, a)} }()
		for {
			events, err := diario.Leer(s.journal())
			if err != nil {
				t.Fatal(err)
			}
			if len(events) > 0 && events[0].Paso == "espera" {
				return
			}
			select {
			case r := <-results:
				t.Fatalf("early admission: %v", r.err)
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			case <-time.After(time.Millisecond * 5):
			}
		}
	}
	enqueue(normal, false)
	enqueue(critical, true)
	runTestAdmit(t, normal, runTestSpec(t, normal, "02", "light", "review", 1))
	if err := active.cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = active.cmd.Wait()
	active.close()
	for _, priority := range []bool{true, false} {
		r := <-results
		if r.err != nil {
			t.Fatal(r.err)
		}
		r.a.heavyLock.Close()
		if r.a.spec.Critical != priority || r.a.heavyWait <= 0 {
			t.Fatalf("wrong order or missing wait: %+v", r.a)
		}
	}
}

func TestRunHeavyCancelTimeoutAndFailure(t *testing.T) {
	s := runTestStore(t, 24)
	spec := runTestSpec(t, s, "01", "a", "review", 1)
	spec.Heavy = "browser"
	holder := runTestAdmit(t, s, spec)
	spec.Critical = true
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if _, err := s.admit(ctx, spec, nil); err == nil || !strings.Contains(err.Error(), "deadline") {
		t.Fatalf("timeout: %v", err)
	}
	events, err := diario.Leer(s.journal())
	if err != nil || len(events) != 3 || events[2].Paso != "fin" || events[2].Datos["reason"] != "timeout" || events[2].Op != events[1].Op {
		t.Fatalf("timeout not recorded: %+v %v", events, err)
	}
	signals := make(chan os.Signal, 1)
	signals <- os.Interrupt
	s.signals = signals
	if _, err := s.admit(t.Context(), spec, nil); err == nil || !strings.Contains(err.Error(), "interrupt") {
		t.Fatalf("signal: %v", err)
	}
	_ = holder.cmd.Process.Kill()
	_ = holder.cmd.Wait()
	holder.close()
	spec.Attempt = 2
	spec.Command = []string{"missing-command-orq-heavy-test"}
	ctx2, stop := context.WithTimeout(t.Context(), time.Second)
	defer stop()
	for _, priority := range []bool{true, false} {
		spec.Critical = priority
		_, err := s.admit(ctx2, spec, nil)
		runCheckRefusal(t, err, "command")
	}
}

func TestRunHeavySurvivingAgent(t *testing.T) {
	s, other := runTestStore(t, 24), runTestStore(t, 24)
	other.life = s.life
	spec := runTestSpec(t, s, "01", "topic", "scout", 1)
	spec.Heavy = "test"
	holder := runTestAdmit(t, s, spec)
	// Simulate losing the supervisor's file descriptors while its agent lives.
	holder.close()
	spec.Command = []string{"true"}
	a, err := other.admit(t.Context(), spec, nil)
	if a != nil {
		_ = a.cmd.Wait()
		a.close()
	}
	runCheckRefusal(t, err, "heavy")
}

func TestRunHeavyRejectsChangedBranch(t *testing.T) {
	s := runTestStore(t, 24)
	wt := t.TempDir()
	t.Chdir(s.root)
	git := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	for _, dir := range []string{s.root, wt} {
		git(dir, "init", "-q", "-b", "initial")
	}
	spec := runTestSpec(t, s, "01", "initial", "review", 1)
	spec.Worktree = wt
	spec.Heavy = "test"
	spec.Command = []string{"true"}
	spec, err := s.prepare(t.Context(), spec)
	if err != nil {
		t.Fatal(err)
	}
	git(wt, "switch", "-qc", "different")
	a, err := s.admit(t.Context(), spec, nil)
	if a != nil {
		_ = a.cmd.Wait()
		a.close()
	}
	runCheckRefusal(t, err, "worktree")
}

func TestRunHeavyWaitEndsWithoutLaunch(t *testing.T) {
	for _, reason := range []string{"interrupted", "canceled", "rejected"} {
		t.Run(reason, func(t *testing.T) {
			s := runTestStore(t, 24)
			holder := &activeRun{}
			if err := s.waitHeavy(t.Context(), holder); err != nil {
				t.Fatal(err)
			}
			defer holder.heavyLock.Close()
			signals := make(chan os.Signal, 1)
			s.signals = signals
			spec := runTestSpec(t, s, "01", "a", "review", 1)
			spec.Heavy, spec.Critical = "browser", true
			spec.Command = []string{"invalid-heavy-test-command"}
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			done := make(chan error, 1)
			go func() { _, err := s.admit(ctx, spec, nil); done <- err }()
			for {
				events, err := diario.Leer(s.journal())
				if err != nil {
					t.Fatal(err)
				}
				if len(events) > 0 {
					break
				}
				select {
				case err := <-done:
					t.Fatalf("early exit: %v", err)
				case <-ctx.Done():
					t.Fatal(ctx.Err())
				case <-time.After(5 * time.Millisecond):
				}
			}
			switch reason {
			case "interrupted":
				signals <- os.Interrupt
			case "canceled":
				cancel()
			case "rejected":
				holder.heavyLock.Close()
			}
			if err := <-done; err == nil {
				t.Fatal("unexpected launch")
			}
			events, err := diario.Leer(s.journal())
			if err != nil || len(events) != 2 || events[0].Paso != "espera" {
				t.Fatalf("wait not closed: %+v %v", events, err)
			}
			end := events[1]
			wait, ok := end.Datos["heavy_wait_ms"].(float64)
			if end.Op != events[0].Op || end.Tipo != "heavy" || end.Paso != "fin" || end.Resultado != "fallo" || end.Datos["reason"] != reason || end.Datos["heavy"] != "browser" || end.Datos["critical"] != true || !ok || wait < 0 {
				t.Fatalf("unexpected end: %+v", end)
			}
		})
	}
}
