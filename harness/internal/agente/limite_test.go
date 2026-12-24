package agente

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// Defecto 4: lo que no pasa por «run» no lanza nada cuando el binario es cthulhu.
func TestPreguntarNoLanzaFueraDelLimite(t *testing.T) {
	bin := t.TempDir()
	corrio := filepath.Join(bin, "corrio")
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte("#!/bin/sh\ntouch "+corrio+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	viejo, cgroup := os.Args[0], enSlice
	t.Cleanup(func() { os.Args[0], enSlice = viejo, cgroup })
	enSlice = func() bool { return false }

	os.Args[0] = "/x/cthulhu"
	if _, err := Preguntar(context.Background(), "m", "p", nil); err == nil {
		t.Error("cthulhu lanzó fuera del slice")
	}
	if _, err := os.Stat(corrio); err == nil {
		t.Error("claude corrió")
	}
	enSlice = func() bool { return true }
	if _, err := Preguntar(context.Background(), "m", "p", nil); err != nil {
		t.Error("dentro del slice sí vale:", err)
	}
	enSlice = func() bool { return false }
	os.Args[0] = "/x/orq"
	if _, err := Preguntar(context.Background(), "m", "p", nil); err != nil {
		t.Error("orq no cambia:", err)
	}
}
