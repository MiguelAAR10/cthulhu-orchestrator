// Package ghx runs GitHub CLI calls with a deadline.
package ghx

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"syscall"
	"time"
)

const Limite = 60 * time.Second

var ErrSinRespuesta = errors.New("resultado desconocido")

// Salida returns stdout only. External diagnostics may contain credentials.
func Salida(ctx context.Context, dir string, limite time.Duration, args ...string) ([]byte, error) {
	if limite <= 0 {
		limite = Limite
	}
	ctx, cancel := context.WithTimeout(ctx, limite)
	defer cancel()
	cmd := exec.CommandContext(ctx, "gh", args...)
	cmd.Dir = dir
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 2 * time.Second // igual que gitx: la CPU del slice puede ir frenada
	output, err := cmd.Output()
	if ctx.Err() != nil {
		return nil, fmt.Errorf("gh: sin respuesta en %s (%w)", limite, ErrSinRespuesta)
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return nil, fmt.Errorf("gh: exit %d", exit.ExitCode())
	}
	return output, err
}
