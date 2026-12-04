package main

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"orq/internal/missioncontrol"
	"orq/internal/panel"
)

func snapshotWithProductName(name string) panel.ViewV1 {
	return panel.ViewV1{
		Product: panel.ProductV1{
			Name: panel.Sourced[*string]{Value: &name, Source: ".orq/PROYECTO.md#title"},
		},
	}
}

func pressRefresh(t *testing.T, p programModel) (programModel, tea.Cmd) {
	t.Helper()
	next, cmd := p.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	if cmd == nil {
		t.Fatal("r did not request a refresh")
	}
	next, load := next.Update(cmd())
	return next.(programModel), load
}

func TestRefreshErrorKeepsLastFrame(t *testing.T) {
	loader := func(string) (panel.ViewV1, error) {
		return snapshotWithProductName("Unusable frame"), errors.New("ledger unavailable")
	}
	p := newProgramModel(".", snapshotWithProductName("Last good frame"), 100, 24, loader, time.Millisecond)
	before := stripANSI(p.View())
	if !strings.Contains(before, "Last good frame") {
		t.Fatal("initial snapshot did not appear in the frame")
	}

	p, load := pressRefresh(t, p)
	if load == nil {
		t.Fatal("r did not start the snapshot load")
	}
	if got := stripANSI(p.View()); got != before {
		t.Fatal("starting a refresh changed the last good frame")
	}
	next, _ := p.Update(load())
	after := stripANSI(next.View())
	if !strings.Contains(after, "refresh error: ledger unavailable") {
		t.Error("failed refresh did not show refresh error: ledger unavailable")
	}
	beforeLines := strings.Split(before, "\n")
	afterLines := strings.Split(after, "\n")
	if len(afterLines) != len(beforeLines) {
		t.Fatalf("frame height changed from %d to %d after a failed refresh", len(beforeLines), len(afterLines))
	}
	for i, line := range beforeLines {
		if !strings.Contains(line, "FEED  panel.Snapshot") && afterLines[i] != line {
			t.Errorf("frame line %d changed after a failed refresh: %q → %q", i+1, line, afterLines[i])
		}
	}
}

func TestOneSnapshotLoadInFlight(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	calls := 0
	loader := func(string) (panel.ViewV1, error) {
		calls++
		if calls == 1 {
			close(started)
			<-release
		}
		return snapshotWithProductName("Refreshed frame"), nil
	}
	p := newProgramModel(".", snapshotWithProductName("Initial frame"), 80, 24, loader, time.Millisecond)
	p, load := pressRefresh(t, p)
	if load == nil {
		t.Fatal("first r did not start a load")
	}
	result := make(chan tea.Msg, 1)
	go func() { result <- load() }()
	select {
	case <-started:
	case msg := <-result:
		t.Fatalf("first load returned %T without calling the snapshot loader", msg)
	case <-time.After(5 * time.Second):
		t.Fatal("snapshot loader did not start")
	}

	p, extra := pressRefresh(t, p)
	if extra != nil {
		t.Error("r scheduled a second snapshot load while the first loader was blocked")
	}
	next, tick := p.Update(tickMsg(time.Time{}))
	if tick == nil {
		t.Fatal("tick stopped scheduling while the snapshot load was blocked")
	}
	msg := tick()
	if _, ok := msg.(tickMsg); !ok {
		t.Errorf("tick scheduled %T while the loader was blocked, want only the next tick", msg)
	}
	if got := stripANSI(next.View()); !strings.Contains(got, "Initial frame") {
		t.Error("loading hid the previous snapshot")
	}

	release <- struct{}{}
	next, _ = next.Update(<-result)
	if got := stripANSI(next.View()); !strings.Contains(got, "Refreshed frame") {
		t.Error("first completed load did not reach the view")
	}
	_, load = pressRefresh(t, next.(programModel))
	if load == nil {
		t.Fatal("a refresh after the first result did not start another load")
	}
	if _, ok := load().(missioncontrol.SnapshotMsg); !ok || calls != 2 {
		t.Errorf("expected a second snapshot result and exactly two loads, got %d loads", calls)
	}
}
