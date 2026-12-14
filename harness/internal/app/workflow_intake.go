package app

import (
	"context"
	"orq/internal/gitx"
)

// WorkflowGitDir is shared by linked worktrees. Never derive private settings
// from an ORQ_ROOT override or a tracked path.
func WorkflowGitDir() (string, error) {
	return gitx.Salida(context.Background(), ".", "rev-parse", "--path-format=absolute", "--git-common-dir")
}

// WorkflowEmptyTree checks the committed root without walking the working tree.
func WorkflowEmptyTree(sha string) (bool, error) {
	entries, err := gitx.Salida(context.Background(), ".", "ls-tree", "--full-tree", "--name-only", sha)
	return entries == "", err
}
