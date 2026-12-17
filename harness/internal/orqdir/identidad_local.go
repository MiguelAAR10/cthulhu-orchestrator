package orqdir

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/unix"
)

// IdentidadLocal is shared by Brain and the project journal across linked
// worktrees. A reader never initializes the marker.
func IdentidadLocal(common string, create bool) ([]byte, error) {
	return IdentidadLocalContext(context.Background(), common, create)
}

func IdentidadLocalContext(ctx context.Context, common string, create bool) ([]byte, error) {
	path := filepath.Join(common, "orq2-brain-id")
	read := func() ([]byte, error) {
		f, err := os.OpenFile(path, syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		st, err := f.Stat()
		if err != nil || !st.Mode().IsRegular() {
			return nil, errors.New("identificador local inválido")
		}
		id, err := io.ReadAll(io.LimitReader(f, 65))
		if err != nil || len(id) < 16 || len(id) > 64 {
			return nil, errors.New("identificador local inválido")
		}
		return id, nil
	}
	id, err := read()
	if !errors.Is(err, os.ErrNotExist) || !create {
		return id, err
	}
	unlock, err := CandadoContext(ctx, path)
	if err != nil {
		return nil, err
	}
	defer unlock()
	id, err = read()
	if !errors.Is(err, os.ErrNotExist) {
		return id, err
	}
	id = []byte(rand.Text())
	if err := EscribirMarca(common, filepath.Base(path), id); err != nil {
		return nil, err
	}
	return id, nil
}

// EscribirMarca publishes a synced marker once. The caller serializes creation
// with its own lock and handles an existing marker.
func EscribirMarca(dir, name string, data []byte) error {
	f, err := os.CreateTemp(dir, name+".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, writeErr := f.Write(data)
	err = errors.Join(writeErr, f.Sync(), f.Close())
	if err != nil {
		return err
	}
	if err := unix.Renameat2(unix.AT_FDCWD, f.Name(), unix.AT_FDCWD, filepath.Join(dir, name), unix.RENAME_NOREPLACE); err != nil {
		return err
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	if err := d.Sync(); err != nil {
		return fmt.Errorf("sincronizar la marca local: %w", err)
	}
	return nil
}
