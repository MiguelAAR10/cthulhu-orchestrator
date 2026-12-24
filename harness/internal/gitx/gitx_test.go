package gitx

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestGitSinRespuestaEsDesconocido(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte("#!/bin/sh\nsleep 20\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := Principal(ctx, dir, "status")
	if err == nil || !strings.Contains(err.Error(), "resultado desconocido") {
		t.Fatalf("hung git should yield an unknown result: %v", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("deadline did not stop git and its child: %s", elapsed)
	}
}

func TestEsAncestro(t *testing.T) {
	dir := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		out, err := Principal(context.Background(), dir, args...)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	git("init", "-q")
	git("config", "user.name", "exam")
	git("config", "user.email", "exam@example.invalid")
	git("commit", "-qm", "base", "--allow-empty")
	base := git("rev-parse", "HEAD")
	git("commit", "-qm", "candidate", "--allow-empty")
	head := git("rev-parse", "HEAD")
	for _, tt := range []struct {
		a, b        string
		want, fails bool
	}{{base, head, true, false}, {head, base, false, false}, {base, base, true, false}, {"invalid", base, false, true}} {
		got, err := EsAncestro(context.Background(), dir, tt.a, tt.b)
		if got != tt.want || (err != nil) != tt.fails {
			t.Errorf("EsAncestro(%s, %s) = %t, %v", tt.a, tt.b, got, err)
		}
	}
}

// Con la CPU frenada por el slice, la salida de Git puede llegar después de que Git termine.
func TestSalidaQueLlegaTardeNoSePierde(t *testing.T) {
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte("#!/bin/sh\n(sleep 0.4; echo refs/heads/x) &\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	if s, err := Principal(context.Background(), bin, "symbolic-ref", "HEAD"); err != nil || s != "refs/heads/x" {
		t.Fatalf("%q %v", s, err)
	}
}
