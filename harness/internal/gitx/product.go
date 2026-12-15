package gitx

import (
	"context"
	"fmt"
	"io"
)

// ProductRead never fetches missing objects from a partial clone. Bound each
// local read even when a repository contains unexpectedly large files.
func ProductRead(ctx context.Context, args ...string) ([]byte, error) {
	cmd := comando(ctx, ".", append(append([]string{}, seguro...), args...)...)
	cmd.Env = append(cmd.Env, "GIT_NO_LAZY_FETCH=1", "GIT_ALLOW_PROTOCOL=")
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	const max = 4 << 20
	data, err := io.ReadAll(io.LimitReader(out, max+1))
	out.Close()
	if e := cmd.Wait(); err != nil || e != nil || len(data) > max {
		return nil, fmt.Errorf("lectura de Git fallida o superior a 4 MiB")
	}
	return data, nil
}
