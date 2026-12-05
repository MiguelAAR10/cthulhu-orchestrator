package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"orq/internal/gitx"
)

func (d *delivery) newHistory() (string, error) {
	parent, err := filepath.Abs(os.TempDir())
	if err == nil {
		parent, err = filepath.EvalSymlinks(parent)
	}
	if err != nil || !d.outsideWorktree(parent) {
		parent = "/tmp"
		if !d.outsideWorktree(parent) {
			return "", fmt.Errorf("no temporary directory outside Git checkouts")
		}
	}
	dir, err := os.MkdirTemp(parent, "orq-deliver-")
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(d.ctx, d.Timeout)
	defer cancel()
	if _, err := gitx.Principal(ctx, dir, "init", "--bare", "--template=", "--object-format=sha1"); err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	return dir, nil
}

func (d *delivery) outsideWorktree(dir string) bool {
	for {
		if dir == d.root || dir == d.commonDir {
			return false
		}
		if _, err := os.Lstat(filepath.Join(dir, ".git")); !os.IsNotExist(err) {
			return false
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return true
		}
		dir = parent
	}
}

func (d *delivery) originURL() (string, error) {
	url, err := d.git("remote", "get-url", "origin")
	if err != nil {
		return "", err
	}
	if url == "" || strings.ContainsRune(url, '\n') {
		return "", fmt.Errorf("expected one origin fetch URL")
	}
	return url, nil
}

func (d *delivery) fetchHistory(candidate bool) (string, error) {
	url := d.origin
	// A relative local origin is relative to the checkout that configured it.
	first, _, _ := strings.Cut(url, "/")
	if !filepath.IsAbs(url) && !strings.ContainsRune(first, ':') {
		url = d.root + string(filepath.Separator) + url
	}
	args := []string{"fetch", "--atomic", "--no-tags", "--recurse-submodules=no", "--no-auto-maintenance", "--", url, deliveryRefspec(d.Base)}
	if candidate {
		args = append(args, deliveryRefspec(d.Branch))
	}
	if _, err := d.historyGit(args...); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(d.ctx, d.Timeout)
	defer cancel()
	if err := gitx.RechazarSuperficial(ctx, d.history); err != nil {
		return "", err
	}
	return d.historyGit("rev-parse", "--verify", remoteDeliveryRef(d.Base)+"^{commit}")
}

func remoteDeliveryRef(branch string) string {
	return "refs/remotes/origin/" + branch
}

func deliveryRefspec(branch string) string {
	return "+refs/heads/" + branch + ":" + remoteDeliveryRef(branch)
}

func (d *delivery) importCandidate() error {
	ctx, cancel := context.WithTimeout(d.ctx, d.Timeout)
	defer cancel()
	return gitx.ImportarCommit(ctx, d.authority, filepath.Join(d.commonDir, "objects"), d.SHA, d.baseSHA)
}

func (d *delivery) historyGit(args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(d.ctx, d.Timeout)
	defer cancel()
	return gitx.Principal(ctx, d.history, args...)
}

func (d *delivery) authorityBytes(args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(d.ctx, d.Timeout)
	defer cancel()
	return gitx.Bytes(ctx, d.authority, args...)
}

func (d *delivery) ancestor(a, b string) (bool, error) {
	ctx, cancel := context.WithTimeout(d.ctx, d.Timeout)
	defer cancel()
	return gitx.EsAncestro(ctx, d.history, a, b)
}

func (d *delivery) integratedAt(base string) *DeliverResult {
	integrated, err := d.ancestor(d.SHA, base)
	if err != nil {
		result := d.refuse(guard("base-unreadable", "could not check the candidate against origin/"+d.Base))
		return &result
	}
	if integrated {
		result := d.alreadyIntegrated()
		return &result
	}
	return nil
}
