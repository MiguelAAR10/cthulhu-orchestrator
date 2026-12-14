package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"orq/internal/diario"
)

var errHeavyInterrupted = errors.New("interrupted")

// Critical waiters hold shared priority locks until admitted. Normal runs
// need that lock exclusively just for their slot probe. Closing descriptors
// (including on process death) removes both reservations automatically.
func (s runStore) waitHeavy(ctx context.Context, a *activeRun) error {
	if err := os.MkdirAll(s.life.Raiz, 0o755); err != nil {
		return err
	}
	open := func(name string) (*os.File, error) {
		return os.OpenFile(filepath.Join(s.life.Raiz, name), os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0o600)
	}
	priority, err := open("heavy-priority.lock")
	if err != nil {
		return err
	}
	defer priority.Close()
	slot, err := open("heavy.lock")
	if err != nil {
		return err
	}
	defer func() {
		if a.heavyLock == nil {
			_ = slot.Close()
		}
	}()
	start := time.Now()
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	defer func() { a.heavyWait = time.Since(start) }()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case sig := <-s.signals:
			return fmt.Errorf("%w by %v", errHeavyInterrupted, sig)
		default:
		}
		err := probeHeavy(priority, slot, a.spec.Critical)
		if err == nil {
			a.heavyLock = slot
			return nil
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) {
			return err
		}
		if a.heavyPending == nil {
			event := diario.Evento{Op: a.start.Op, Tipo: "heavy", Paso: "espera", Actor: a.spec.Provider, Intento: a.spec.Attempt,
				Datos: map[string]any{"ticket": a.spec.Ticket, "heavy": a.spec.Heavy, "critical": a.spec.Critical}}
			if err := s.noteUnlessRecorded(event); err != nil {
				return err
			}
			a.heavyPending = &event
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case sig := <-s.signals:
			return fmt.Errorf("%w by %v", errHeavyInterrupted, sig)
		case <-tick.C:
		}
	}
}

func probeHeavy(priority, slot *os.File, critical bool) error {
	mode := syscall.LOCK_EX
	if critical {
		mode = syscall.LOCK_SH
	}
	if err := syscall.Flock(int(priority.Fd()), mode|syscall.LOCK_NB); err != nil {
		return err
	}
	if !critical {
		defer syscall.Flock(int(priority.Fd()), syscall.LOCK_UN)
	}
	return syscall.Flock(int(slot.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
}

// A queued operation can fail before a launch is recorded. Keep the cause
// bounded and never include the rejected command or local paths.
func (s runStore) closeHeavyWait(a *activeRun, waitErr error) error {
	reason := "rejected"
	switch {
	case errors.Is(waitErr, context.DeadlineExceeded):
		reason = "timeout"
	case errors.Is(waitErr, context.Canceled):
		reason = "canceled"
	case errors.Is(waitErr, errHeavyInterrupted):
		reason = "interrupted"
	}
	end := *a.heavyPending
	end.Paso, end.Resultado = "fin", "fallo"
	end.Datos["heavy_wait_ms"] = a.heavyWait.Milliseconds()
	end.Datos["reason"] = reason
	return s.noteUnlessRecorded(end)
}
