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

	// 5s tickMsg also reloads snapshot.
	next, tickBatch := pm.Update(tickMsg(time.Now()))
	pm = next.(programModel)
	if tickBatch == nil {
		t.Fatal("expected tickMsg to schedule snapshot reload and next tick")
	}
}
