package gitx

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ImportarCommit copies the objects reachable from sha, excluding those reachable
// from base, into the destination's own object database.
func ImportarCommit(ctx context.Context, dest, objetos, sha, base string) error {
	ctx, cancel := plazo(ctx)
	defer cancel()
	pack, err := os.CreateTemp(dest, "candidate-*.pack")
	if err != nil {
		return err
	}
	defer os.Remove(pack.Name())
	defer pack.Close()

	args := []string{"pack-objects", "--stdout", "--revs", "--no-use-bitmap-index"}
	cmd := comando(ctx, dest, append(append([]string{}, seguro...), args...)...)
	// Only the pack writer reads the source objects. Refs, ancestry metadata
	// and configuration belong to dest, including when reading the source packfiles.
	cmd.Env = append(cmd.Env, "GIT_OBJECT_DIRECTORY="+objetos,
		"GIT_ALTERNATE_OBJECT_DIRECTORIES="+filepath.Join(dest, "objects"))
	cmd.Stdin = strings.NewReader(sha + "\n^" + base + "\n")
	cmd.Stdout = pack
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return sinRespuesta(args)
		}
		return fmt.Errorf("git pack-objects: %w", err)
	}
	if _, err := pack.Seek(0, 0); err != nil {
		return err
	}
	args = []string{"index-pack", "--stdin"}
	cmd = comando(ctx, dest, append(append([]string{}, seguro...), args...)...)
	cmd.Stdin = pack
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return sinRespuesta(args)
	}
	if err != nil {
		return fmt.Errorf("git index-pack: %s", strings.TrimSpace(string(out)))
	}
	return nil
}
