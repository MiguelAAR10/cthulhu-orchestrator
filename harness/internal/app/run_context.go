package app

import (
	"context"
	"strings"

	"orq/internal/ticket"
)

// ResolveContext reads a previously selected set. It cannot grant approval.
// Bind it at admission, after resource waits, with the same contract as the build.
type ResolveContext func(body, need, digest string) (string, error)

func (s runStore) bindContext(ctx context.Context, a *activeRun) error {
	need, pin, err := ticket.BrainContext(a.contract)
	if err != nil {
		return refused("context", err.Error())
	}
	if pin == "" && a.spec.Resolve == nil {
		return nil
	}
	if a.spec.Resolve == nil {
		return refused("context", "no context reader")
	}
	if pin != "" {
		common, err := runGitDir(ctx, s.root)
		if err != nil || common != a.spec.gitDir {
			return refused("context", "expected linked project worktree")
		}
	}
	text, err := a.spec.Resolve(ticket.RevisionBody(a.contract), need, pin)
	if pin == "" {
		if err != nil {
			return refused("context", "check required Brain obligations and pin Brain-Context before approval")
		}
		return nil
	}
	if err != nil || text == "" || len(text) > 65536 || strings.ContainsRune(text, 0) {
		return refused("context", "missing, stale or incomplete selection")
	}
	a.contextDigest, a.contextText = pin, text
	return nil
}

func withoutBusinessContext(env []string) []string {
	clean := make([]string, 0, len(env))
	for _, v := range env {
		if !strings.HasPrefix(v, "ORQ_BUSINESS_CONTEXT=") {
			clean = append(clean, v)
		}
	}
	return clean
}
