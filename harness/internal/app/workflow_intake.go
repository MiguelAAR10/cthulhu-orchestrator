package app

import (
	"context"
	"orq/internal/gitx"
)

// WorkflowGitDir is shared by linked worktrees. Never derive private settings
// from an ORQ_ROOT override or a tracked path.
func WorkflowGitDir() (string, error) {
	return GitDirDe(".")
}

// GitDirDe da el directorio Git común a todos los worktrees del repositorio que contiene dir.
func GitDirDe(dir string) (string, error) {
	return gitx.Salida(context.Background(), dir, "rev-parse", "--path-format=absolute", "--git-common-dir")
}

// WorkflowEmptyTree checks the committed root without walking the working tree.
func WorkflowEmptyTree(sha string) (bool, error) {
	entries, err := gitx.Salida(context.Background(), ".", "ls-tree", "--full-tree", "--name-only", sha)
	return entries == "", err
}
