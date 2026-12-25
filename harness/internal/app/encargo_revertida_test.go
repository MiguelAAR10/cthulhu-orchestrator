package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Se integra A, de la que depende B, y luego se revierte A: B no puede aprobarse como si A
// siguiera en la rama. Espera y dice por qué.
func TestPlanDependenciaRevertidaEspera(t *testing.T) {
	s, _ := encargoPrueba(t, "feliz")
	p, err := planPrueba(t, s, tarjetaPrueba("uno", "Ver qué pasó", ""), tarjetaPrueba("dos", "Avisar a quien toca", `,"depende_de":["uno"]`))
	if err != nil {
		t.Fatal(err)
	}
	uno, dos := p.Tarjetas[0], p.Tarjetas[1]
	if err = aprobarID(s, uno.ID); err != nil {
		t.Fatal(err)
	}
	if err = s.Ejecutar(uno.ID); err != nil {
		t.Fatal(err)
	}
	gitPrueba(t, s.root, "merge", "--ff-only", "-q", "encargo/"+uno.ID)
	gitPrueba(t, s.root, "revert", "--no-edit", "--no-gpg-sign", "HEAD")
	var campos map[string]any
	_ = json.Unmarshal([]byte(tarjetaPrueba("dos", "Avisar a quien toca", "")), &campos)
	delete(campos, "clave")
	delete(campos, "motivo")
	raw, _ := json.Marshal(campos)
	archivo := filepath.Join(t.TempDir(), "dos.json")
	if err = os.WriteFile(archivo, raw, 0600); err != nil {
		t.Fatal(err)
	}
	nueva, err := s.Renovar(dos.ID, archivo)
	if err != nil {
		t.Fatal(err)
	}
	if err = aprobarID(s, nueva.ID); err == nil || !strings.Contains(err.Error(), "espera a que se integre "+uno.ID) || !strings.Contains(err.Error(), "ya no está") {
		t.Fatalf("aprobó sobre una dependencia revertida: %v", err)
	}
	// Si vuelve a integrarse, deja de esperar.
	gitPrueba(t, s.root, "revert", "--no-edit", "--no-gpg-sign", "HEAD")
	if err = aprobarID(s, nueva.ID); err == nil || !strings.Contains(err.Error(), "renovar") {
		t.Fatalf("tras reintegrar A esperaba renovar B: %v", err)
	}
}
