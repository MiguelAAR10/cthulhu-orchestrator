package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"orq/internal/missioncontrol"
	"orq/internal/panel"
)

var ansiRegexp = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)

func stripANSI(s string) string {
	return ansiRegexp.ReplaceAllString(s, "")
}

func TestRunOncePrintsFrameAndExits(t *testing.T) {
	root := t.TempDir()
	t.Setenv("CTHULHU_ESTADO", filepath.Join(root, "state"))
	if err := os.MkdirAll(filepath.Join(root, ".orq"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".orq", "PROYECTO.md"), []byte("# Cthulhu · ficha viva\n\n## Qué es\n- Coordinate software delivery.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"--root", root, "--once"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run --once exited %d, stderr=%s", code, stderr.String())
	}

	plain := stripANSI(stdout.String())
	for _, want := range []string{
		"CTHULHU · Cthulhu",
		"NEEDS YOU",
		"WORKSTREAMS",
		"VERIFICATION EVIDENCE",
		"IDEA INBOX",
		"MODELS",
		"FOCUS",
	} {
		if !strings.Contains(plain, want) {
			t.Errorf("--once output missing %q:\n%s", want, plain)
		}
	}
}

func TestRunInvalidRootReturnsNonZero(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--root", filepath.Join(t.TempDir(), "missing"), "--once"}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("expected non-zero exit code for missing root")
	}
}

func TestProgramModelRefreshAndTickReloadSnapshot(t *testing.T) {
	calls := 0
	title1 := "InitialProduct"
	title2 := "UpdatedProduct"
	loader := func(root string) (panel.ViewV1, error) {
		calls++
		return panel.ViewV1{
			SchemaVersion: 1,
			Product: panel.ProductV1{
				Name: panel.Sourced[*string]{Value: &title2, Source: ".orq/PROYECTO.md#title"},
			},
		}, nil
	}

	pm := newProgramModel("/tmp/fake", panel.ViewV1{
		SchemaVersion: 1,
		Product: panel.ProductV1{
			Name: panel.Sourced[*string]{Value: &title1, Source: ".orq/PROYECTO.md#title"},
		},
	}, 100, 30, loader, 5*time.Second)

	// Press 'r' -> emits RefreshRequestedMsg -> programModel reloads snapshot.
	next, cmd := pm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("r")})
	pm = next.(programModel)
	if cmd == nil {
		t.Fatal("expected r key to produce command")
	}
	reqMsg := cmd()
	if _, ok := reqMsg.(missioncontrol.RefreshRequestedMsg); !ok {
		t.Fatalf("expected RefreshRequestedMsg, got %T", reqMsg)
	}
	next, fetchCmd := pm.Update(reqMsg)
	pm = next.(programModel)
	if fetchCmd == nil {
		t.Fatal("expected RefreshRequestedMsg to trigger snapshot fetch")
	}
	snapMsg := fetchCmd()
	next, _ = pm.Update(snapMsg)
	pm = next.(programModel)
	if calls != 1 || !strings.Contains(stripANSI(pm.View()), "UpdatedProduct") {
		t.Fatalf("expected UpdatedProduct after r refresh (calls=%d):\n%s", calls, stripANSI(pm.View()))
	}

	// 5s tickMsg also reloads snapshot and schedules the next tick.
	title3 := "TickUpdatedProduct"
	title2 = title3
	next, tickBatch := pm.Update(tickMsg(time.Now()))
	if _, ok := next.(programModel); !ok {
		t.Fatalf("tickMsg returned %T, want programModel", next)
	}
	if tickBatch == nil {
		t.Fatal("expected tickMsg to schedule snapshot reload and next tick")
	}
	batch, ok := tickBatch().(tea.BatchMsg)
	if !ok || len(batch) < 2 {
		t.Fatalf("expected tea.BatchMsg with snapshot fetch and next tick, got %T", tickBatch())
	}
	deliveredSnap := false
	for _, sub := range batch {
		if sub == nil {
			continue
		}
		// Only invoke the immediate snapshot cmd; tea.Tick sleeps 5s so identify snapshot by testing on a short-interval model below.
		_ = sub
	}
	// Verify tick behaviour end-to-end with a 1ms tick interval so both commands in BatchMsg execute fast.
	pmFast := newProgramModel("/tmp/fake", panel.ViewV1{
		SchemaVersion: 1,
		Product: panel.ProductV1{
			Name: panel.Sourced[*string]{Value: &title1, Source: ".orq/PROYECTO.md#title"},
		},
	}, 100, 30, loader, time.Millisecond)
	nextFast, fastBatchCmd := pmFast.Update(tickMsg(time.Now()))
	pmFast = nextFast.(programModel)
	fastBatch, ok := fastBatchCmd().(tea.BatchMsg)
	if !ok {
		t.Fatalf("expected tea.BatchMsg from tickMsg, got %T", fastBatchCmd())
	}
	sawNextTick := false
	for _, sub := range fastBatch {
		msg := sub()
		switch msg.(type) {
		case missioncontrol.SnapshotMsg:
			deliveredSnap = true
			n, _ := pmFast.Update(msg)
			pmFast = n.(programModel)
		case tickMsg:
			sawNextTick = true
		}
	}
	if !deliveredSnap || !sawNextTick {
		t.Fatalf("tickMsg batch deliveredSnap=%v sawNextTick=%v, want both true", deliveredSnap, sawNextTick)
	}
	if !strings.Contains(stripANSI(pmFast.View()), title3) {
		t.Fatalf("expected %q in View after tickMsg reload:\n%s", title3, stripANSI(pmFast.View()))
	}
}

func TestRunOnceRespectsColumnsEnv(t *testing.T) {
	root := t.TempDir()
	t.Setenv("CTHULHU_ESTADO", filepath.Join(root, "state"))
	t.Setenv("COLUMNS", "80")
	if err := os.MkdirAll(filepath.Join(root, ".orq"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".orq", "PROYECTO.md"), []byte("# Cthulhu · ficha viva\n\n## Qué es\n- Coordinate software delivery.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"--root", root, "--once"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run --once exited %d, stderr=%s", code, stderr.String())
	}

	plain := strings.TrimSuffix(stripANSI(stdout.String()), "\n")
	lines := strings.Split(plain, "\n")
	if len(lines) == 0 {
		t.Fatal("expected non-empty --once output")
	}
	for i, line := range lines {
		if w := lipgloss.Width(line); w != 80 {
			t.Fatalf("COLUMNS=80 line %d width = %d, want 80: %q", i+1, w, line)
		}
	}
}

func TestProgramModelBoundedConcurrencyAndOrdering(t *testing.T) {
	calls := 0
	names := []string{"StaleFrame", "NewerFrame"}
	loader := func(root string) (panel.ViewV1, error) {
		idx := min(calls, len(names)-1)
		name := names[idx]
		calls++
		return panel.ViewV1{
			SchemaVersion: 1,
			Product: panel.ProductV1{
				Name: panel.Sourced[*string]{Value: &name, Source: ".orq/PROYECTO.md#title"},
			},
		}, nil
	}

	initName := "InitialFrame"
	pm := newProgramModel("/tmp/fake", panel.ViewV1{
		SchemaVersion: 1,
		Product: panel.ProductV1{
			Name: panel.Sourced[*string]{Value: &initName, Source: ".orq/PROYECTO.md#title"},
		},
	}, 100, 30, loader, time.Millisecond)

	// Start first refresh load, keep it in flight (do not deliver its result yet).
	next, cmd1 := pm.Update(missioncontrol.RefreshRequestedMsg{})
	pm = next.(programModel)
	if cmd1 == nil {
		t.Fatal("expected first RefreshRequestedMsg to start snapshot load")
	}

	// While first load is in flight, a second RefreshRequestedMsg must NOT start another load.
	next, cmd2 := pm.Update(missioncontrol.RefreshRequestedMsg{})
	pm = next.(programModel)
	if cmd2 != nil {
		t.Errorf("expected nil command for RefreshRequestedMsg while load is already in flight")
	}

	// While first load is in flight, tickMsg must only schedule the next tick, NOT start another load.
	next, tickCmd := pm.Update(tickMsg(time.Now()))
	pm = next.(programModel)
	if tickCmd != nil {
		if batch, ok := tickCmd().(tea.BatchMsg); ok {
			for _, sub := range batch {
				if _, isSnap := sub().(missioncontrol.SnapshotMsg); isSnap {
					t.Errorf("tickMsg started a second concurrent snapshot load while one was already in flight")
				}
			}
		}
	}

	// Also verify out-of-order / stale SnapshotMsg cannot overwrite a newer frame.
	if cmd2 != nil {
		// On buggy unsequenced code, cmd2 exists; evaluate cmd1 ("StaleFrame") and cmd2 ("NewerFrame") before tickCmd mutates calls, or reset calls.
		calls = 0
		msg1 := cmd1()
		msg2 := cmd2()
		next, _ = pm.Update(msg2)
		pm = next.(programModel)
		next, _ = pm.Update(msg1)
		pm = next.(programModel)
		if !strings.Contains(stripANSI(pm.View()), "NewerFrame") {
			t.Errorf("stale snapshot overwrote newer frame (got StaleFrame)")
		}
	} else {
		// Complete load #1, then start & complete load #2, then replay stale msg1.
		msg1 := cmd1()
		next, _ = pm.Update(msg1)
		pm = next.(programModel)
		next, cmdAfter := pm.Update(missioncontrol.RefreshRequestedMsg{})
		pm = next.(programModel)
		if cmdAfter == nil {
			t.Fatal("expected new RefreshRequestedMsg after in-flight load finished to start load #2")
		}
		msg2 := cmdAfter()
		next, _ = pm.Update(msg2)
		pm = next.(programModel)
		// Replay stale msg1 out of order: must be dropped!
		next, _ = pm.Update(msg1)
		pm = next.(programModel)
		if !strings.Contains(stripANSI(pm.View()), "NewerFrame") {
			t.Errorf("replayed stale snapshot overwrote newer frame:\n%s", stripANSI(pm.View()))
		}
	}
}
