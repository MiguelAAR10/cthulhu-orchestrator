package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"orq/internal/app"
	"orq/internal/orqdir"
	"orq/internal/state"
)

type brainBinding struct{ Dir, Project string }

// Keep the path private and prevent a fresh clone at the same path from
// silently inheriting the previous project's opt-in.
func brainBindingPath(create bool) (string, error) {
	common, err := app.WorkflowGitDir()
	if err != nil {
		return "", err
	}
	id, err := orqdir.IdentidadLocal(common, create)
	if os.IsNotExist(err) && !create {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	key := sha256.Sum256([]byte(common + "\x00" + string(id)))
	return filepath.Join(state.Dir(), "brain", hex.EncodeToString(key[:])+".json"), nil
}

func configureBrain(args []string, out io.Writer) error {
	if len(args) == 1 && args[0] == "off" {
		path, err := brainBindingPath(false)
		if err != nil {
			return err
		}
		if path != "" {
			if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
				return err
			}
		}
		fmt.Fprintln(out, "Brain desactivado para este repositorio.")
		return nil
	}
	if len(args) != 2 {
		return fmt.Errorf("uso: orq2 workflow brain DIR ID | orq2 workflow brain off")
	}
	dir, err := filepath.Abs(args[0])
	if err != nil {
		return err
	}
	dir, err = filepath.EvalSymlinks(dir)
	if err != nil {
		return err
	}
	if _, err := brainCards(dir, args[1], "brain"); err != nil {
		return err
	}
	path, err := brainBindingPath(true)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	raw, err := json.Marshal(brainBinding{dir, args[1]})
	if err != nil {
		return err
	}
	if err := orqdir.WriteAtomic(path, raw); err != nil {
		return err
	}
	fmt.Fprintf(out, "Brain %s vinculado a este repositorio y sus worktrees. Para retirarlo usa orq2 workflow brain off.\n", args[1])
	return nil
}

func brainArgs(topic string) ([]string, error) {
	if topic == "" {
		return nil, nil
	}
	path, err := brainBindingPath(false)
	if err != nil || path == "" {
		return nil, err
	}
	raw, err := readBoundedFile(path, 16384)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var b brainBinding
	if err := json.Unmarshal(raw, &b); err != nil || !filepath.IsAbs(b.Dir) || !brainSlug.MatchString(b.Project) {
		return nil, fmt.Errorf("vínculo de Brain inválido")
	}
	return []string{"--brain", b.Dir, "--project", b.Project, "--topic", topic}, nil
}
