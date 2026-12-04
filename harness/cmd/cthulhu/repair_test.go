package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"orq/internal/missioncontrol"
	"orq/internal/panel"
)

func TestRefreshErrorAcrossTerminalSizes(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "internal", "panel", "testdata", "view-model.v1.golden.json"))
	if err != nil {
		t.Fatal(err)
	}
	var good panel.ViewV1
	if err := json.Unmarshal(raw, &good); err != nil {
		t.Fatal(err)
	}
	for _, size := range []struct {
		width, height int
		reason        string
	}{
		{80, 24, "ledger unavailable"},
		{80, 20, "ledger unavailable"},
		{80, 12, "ledger unavailable"},
		{100, 23, "ledger unavailable"},
		{80, 2, "ledger unavailable"},
		{80, 1, "ledger unavailable"},
		{80, 20, "permission denied reading " + strings.Repeat("project-state-", 7) + "ledger.jsonl; retry after restoring access"},
	} {
		t.Run(fmt.Sprintf("%dx%d/error-%d", size.width, size.height, len(size.reason)), func(t *testing.T) {
			nextLoad := func(string) (panel.ViewV1, error) {
				return snapshotWithProductName("Unusable frame"), errors.New(size.reason)
			}
			p := newProgramModel(".", good, size.width, size.height, nextLoad, time.Millisecond)
			before := stripANSI(p.View())
			p, load := pressRefresh(t, p)
			if load == nil || stripANSI(p.View()) != before {
				t.Fatal("starting the refresh did not keep the original frame")
			}
			next, _ := p.Update(load())
			frame := stripANSI(next.View())
			if strings.Contains(frame, "Unusable frame") || !strings.Contains(frame, "▌ [!] S-01") {
				t.Errorf("failed refresh lost the original selection or showed failed data:\n%s", frame)
			}
			lines := strings.Split(frame, "\n")
			if len(lines) != size.height {
				t.Errorf("frame height = %d, want %d", len(lines), size.height)
			}
			for _, line := range lines {
				if w := lipgloss.Width(line); w != size.width {
					t.Errorf("line width = %d, want %d: %q", w, size.width, line)
				}
			}
			for i, line := range lines {
				lines[i] = strings.TrimSpace(line)
			}
			// Ignore padding and line breaks, including breaks inside a long path.
			collapsed := strings.Join(strings.Fields(strings.Join(lines, "")), "")
			if !strings.Contains(collapsed, strings.ReplaceAll("refresh error: "+size.reason, " ", "")) {
				t.Errorf("failed refresh omitted the complete reason:\n%s", frame)
			}
			if size.height >= 12 && !strings.Contains(frame, "CTHULHU · Cthulhu") {
				t.Errorf("failed refresh lost the original product:\n%s", frame)
			}

			p = next.(programModel)
			p.load = func(string) (panel.ViewV1, error) { return good, nil }
			p, load = pressRefresh(t, p)
			if load == nil {
				t.Fatal("retry did not start after failed refresh")
			}
			next, _ = p.Update(load())
			if got := stripANSI(next.View()); got != before {
				t.Errorf("successful retry did not restore the normal frame:\n%s", got)
			}
		})
	}
}

func TestTickLoadBlocksRefreshUntilCompletion(t *testing.T) {
	calls := 0
	loader := func(string) (panel.ViewV1, error) {
		calls++
		return snapshotWithProductName(fmt.Sprintf("Snapshot %d", calls)), nil
	}
	p := newProgramModel(".", snapshotWithProductName("Initial frame"), 80, 24, loader, time.Millisecond)
	next, cmd := p.Update(tickMsg(time.Time{}))
	if cmd == nil {
		t.Fatal("tick did not start a load")
	}
	batch, ok := cmd().(tea.BatchMsg)
	if !ok || len(batch) != 2 {
		t.Fatal("tick must schedule both the load and the next tick")
	}
	var result missioncontrol.SnapshotMsg
	var tick tickMsg
	for _, run := range batch {
		switch msg := run().(type) {
		case missioncontrol.SnapshotMsg:
			result = msg
		case tickMsg:
			tick = msg
		}
	}
	if tick == (tickMsg{}) || result.Seq != 1 || calls != 1 {
		t.Fatalf("first tick produced sequence %d and %d loads, next tick %v", result.Seq, calls, tick)
	}
	p, extra := pressRefresh(t, next.(programModel))
	if extra != nil {
		t.Error("r scheduled another load before the tick result was delivered")
	}
	next, cmd = p.Update(tick)
	if cmd == nil {
		t.Fatal("active load stopped the next tick from being scheduled")
	}
	if _, ok := cmd().(tickMsg); !ok {
		t.Error("a second tick scheduled another load before the first result")
	}
	next, _ = next.Update(result)
	if !strings.Contains(stripANSI(next.View()), "Snapshot 1") {
		t.Fatal("tick result was not shown")
	}
	p, cmd = pressRefresh(t, next.(programModel))
	if cmd == nil {
		t.Fatal("r did not start another load after the tick result")
	}
	second := cmd().(missioncontrol.SnapshotMsg)
	if second.Seq != 2 || calls != 2 {
		t.Fatalf("got sequence %d with %d loads, want 2 and 2", second.Seq, calls)
	}
	for _, seq := range []uint64{0, result.Seq, second.Seq + 1} {
		next, _ = p.Update(missioncontrol.SnapshotMsg{Seq: seq, View: snapshotWithProductName("Unexpected frame")})
		if got := stripANSI(next.View()); !strings.Contains(got, "Snapshot 1") || strings.Contains(got, "Unexpected frame") {
			t.Errorf("unexpected sequence %d changed the frame", seq)
		}
		p, extra = pressRefresh(t, next.(programModel))
		if extra != nil {
			t.Fatalf("unexpected sequence %d released the current load", seq)
		}
	}
	next, _ = p.Update(second)
	if !strings.Contains(stripANSI(next.View()), "Snapshot 2") {
		t.Fatal("second result was not shown")
	}
}
