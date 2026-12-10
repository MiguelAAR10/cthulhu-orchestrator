package panel

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"orq/internal/gitx"
	"orq/internal/sysinfo"
	"orq/internal/terminal"
)

func snapshot(root, meminfo, vivos string, panes func(context.Context) ([]terminal.PanelEstado, error)) (ViewV1, error) {
	return snapshotFrom(root, snapshotSources{meminfo: meminfo, vivos: vivos, panes: panes, owner: readOwner, alive: sysinfo.Vivo})
}

func fixtureGit(t *testing.T, root string, args ...string) string {
	t.Helper()
	config := []string{"-c", "user.name=Panel Test", "-c", "user.email=panel@example.test", "-c", "commit.gpgsign=false"}
	out, err := gitx.Principal(context.Background(), root, append(config, args...)...)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func writeSnapshotFixture(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSnapshotV1Golden(t *testing.T) {
	root := t.TempDir()
	receipt := `{"attempt":"S-01","head":"0123456789abcdef0123456789abcdef01234567","resultado":"paso","ts":"2026-12-03T10:00:00Z","artefacto":".orq/salidas/exam.txt"}`
	writeSnapshotFixture(t, root, map[string]string{
		".orq/PROYECTO.md":     "# Cthulhu · ficha viva\n\n## Qué es\n- Coordinate software delivery.\n",
		".orq/config.json":     `{"roles":{"verificador":{"modelo":"sonnet"},"atena":{}}}`,
		".orq/slices/01.json":  `{"nn":"01","titulo":"Mission Control","rama":"feat/engineering","fase":"VERIFICADO","abierto":"2026-12-03T08:00:00Z","equipo":[{"nombre":"docs","rama":"feat/documentation"}],"recibo":` + receipt + `}`,
		".orq/slices.jsonl":    `{"nn":"02","titulo":"Panel","resultado":"aceptado","cerrado":"2026-12-01T13:00:00Z"}` + "\n",
		".orq/recibos.jsonl":   receipt + "\n",
		".orq/diario.jsonl":    `{"ts":"2026-12-03T11:00:00Z","tipo":"fase","slice":"01","a":"VERIFICADO"}` + "\n",
		".orq/planes/01.json":  `{"slice":"01","tareas":[{"id":"reader","que":"Read the sources","estado":"hecha","depende_de":[]},{"id":"ui","que":"Render the view","depende_de":["reader"]}]}`,
		"tickets/control.md":   "# Mission Control ticket\n\n## Status\n\ndraft\n",
		"meminfo":              "MemTotal: 4096 kB\nMemFree: 1024 kB\nMemAvailable: 2048 kB\n",
		"vivos/builder.json":   `{"name":"builder","last_seen":"2026-12-03T09:30:00Z","pane":"p1"}`,
		"vivos/old-agent.json": `{"name":"old-agent","last_seen":"2026-12-03T09:00:00Z","pane":"p2"}`,
	})
	for _, args := range [][]string{
		{"init", "--quiet"},
		{"commit", "--quiet", "--allow-empty", "-m", "Fixture"},
		{"worktree", "add", "--quiet", "-b", "feat/documentation", filepath.Join(t.TempDir(), "docs")},
	} {
		fixtureGit(t, root, args...)
	}

	before := huellaArbol(t, root)
	view, err := snapshot(root, filepath.Join(root, "meminfo"), filepath.Join(root, "vivos"), func(context.Context) ([]terminal.PanelEstado, error) {
		return []terminal.PanelEstado{{ID: "p1", Agente: "codex"}, {ID: "p2"}}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if after := huellaArbol(t, root); after != before {
		t.Fatal("snapshot changed the project")
	}
	var actual bytes.Buffer
	encoder := json.NewEncoder(&actual)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(view); err != nil {
		t.Fatal(err)
	}
	expected, err := os.ReadFile(filepath.Join("testdata", "view-model.v1.golden.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(actual.Bytes(), expected) {
		t.Fatalf("snapshot differs from the v1 contract:\n%s", actual.Bytes())
	}
}

func TestSnapshotOffersApprovalForReadyCard(t *testing.T) {
	for _, tc := range []struct {
		name  string
		state string
	}{
		{"blocked slice", `{"nn":"01","fase":"BLOQUEADO","tarjeta":{"lista":"2026-12-03T09:00:00Z"}}`},
		{"fix", `{"nn":"01","fase":"IMPLEMENTANDO","ruta":"fix","tarjeta":{"lista":"2026-12-03T09:00:00Z"}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			const source = ".orq/slices/01.json"
			writeSnapshotFixture(t, root, map[string]string{source: tc.state})
			view, err := snapshot(root, "", "", nil)
			if err != nil {
				t.Fatal(err)
			}
			want := DecisionV1{
				WorkstreamID: sourced("S-01", source),
				Kind:         sourced("approveCard", source+"#tarjeta"),
			}
			if got := view.Decisions.Value; len(got) != 1 || got[0] != want {
				t.Fatalf("decisions = %+v, want [%+v]", got, want)
			}
		})
	}
}

func TestSnapshotMissingSourceKeepsProvenance(t *testing.T) {
	root := t.TempDir()
	t.Setenv("CTHULHU_ESTADO", filepath.Join(root, "state"))
	view, err := Snapshot(root)
	if err != nil {
		t.Fatal(err)
	}
	if view.Product.Purpose.Value != nil || view.Product.Purpose.Source != ".orq/PROYECTO.md#Qué es" ||
		view.Backlog.Items.Value != nil || view.Models.Value != nil ||
		view.Models.Source != ".orq/config.json#roles.*.modelo" ||
		view.Workstreams.Value != nil || view.Resources.LiveAgents.Value != nil {
		t.Fatalf("unavailable values or provenance: %+v", view)
	}
	if _, err := os.Stat(filepath.Join(root, ".orq")); !os.IsNotExist(err) {
		t.Fatalf("snapshot created project state: %v", err)
	}
}

func TestSnapshotIgnoresSymlinkedSources(t *testing.T) {
	root := t.TempDir()
	writeSnapshotFixture(t, root, map[string]string{"other/config.json": `{"roles":{"worker":{"modelo":"outside-state"}}}`})
	if err := os.Mkdir(filepath.Join(root, ".orq"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../other/config.json", filepath.Join(root, ".orq", "config.json")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CTHULHU_ESTADO", filepath.Join(root, "state"))
	view, err := Snapshot(root)
	if err != nil {
		t.Fatal(err)
	}
	if view.Models.Value != nil {
		t.Fatalf("read a symlinked source: %+v", view.Models)
	}
}

func TestSnapshotIgnoresSymlinkedGit(t *testing.T) {
	repo := t.TempDir()
	linked := filepath.Join(t.TempDir(), "linked")
	for _, args := range [][]string{
		{"init", "--quiet"},
		{"commit", "--quiet", "--allow-empty", "-m", "Fixture"},
		{"worktree", "add", "--quiet", "-b", "feat/linked", linked},
	} {
		fixtureGit(t, repo, args...)
	}

	view, err := snapshot(linked, "", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := view.Workstreams.Value; len(got) != 1 || got[0].ID.Value != "refs/heads/feat/linked" {
		t.Fatalf("linked worktree workstreams = %+v, want refs/heads/feat/linked", got)
	}

	root := t.TempDir()
	if err := os.Symlink(filepath.Join(repo, ".git"), filepath.Join(root, ".git")); err != nil {
		t.Fatal(err)
	}
	view, err = snapshot(root, "", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := view.Workstreams.Value; got != nil {
		t.Fatalf("workstreams from symlinked .git = %+v, want nil", got)
	}
}
