package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"orq/internal/diario"
	"orq/internal/gitx"
	"orq/internal/orqdir"
)

// Studio displays the commit of the current worktree, even though linked
// worktrees share the principal checkout's journal.
func WorkflowHead() (string, error) {
	return gitx.Salida(context.Background(), ".", "rev-parse", "--verify", "HEAD^{commit}")
}

func RecordWorkflow(sha, step string, data map[string]any) error {
	root, err := orqdir.Root()
	if err != nil {
		return err
	}
	dir := filepath.Join(root, ".orq")
	journal := diario.Ruta(dir)
	for _, path := range []string{dir, journal} {
		info, e := os.Lstat(path)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return e
		}
		if (path == dir && !info.IsDir()) || (path == journal && !info.Mode().IsRegular()) {
			return fmt.Errorf("ruta de diario inválida")
		}
	}
	data["sha"] = sha
	return diario.Anotar(journal, diario.Evento{Tipo: "workflow", Paso: step, Datos: data})
}

// WorkflowMerge returns the last first-parent merge reachable from the pinned commit.
func WorkflowMerge(head string) (string, error) {
	return gitx.Salida(context.Background(), ".", "rev-list", "--first-parent", "--merges", "-1", head)
}
