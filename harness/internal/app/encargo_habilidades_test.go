package app

import (
	"os"
	"path/filepath"
	"testing"

	"orq/internal/habilidades"
	"orq/internal/sysinfo"
)

// Preparar el texto de una habilidad no es usarla: cuenta solo si el agente arrancó.
func TestHabilidadCuentaSoloSiElAgenteArranca(t *testing.T) {
	s, _ := encargoPrueba(t, "")
	archivo := filepath.Join(t.TempDir(), "h.json")
	if err := os.WriteFile(archivo, []byte(`{"nombre":"mirar-antes","descripcion":"Al empezar","contenido":"Mira el diario.","origen":["nota:uno","nota:dos"]}`), 0600); err != nil {
		t.Fatal(err)
	}
	v, err := habilidades.Proponer(s.root, archivo)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = habilidades.Adoptar(s.root, v.Huella); err != nil {
		t.Fatal(err)
	}
	e := EstadoEncargo{ID: "0123456789ab"}
	e.Propuesta.HabilidadesFijas = []HabilidadTarjeta{{v.Nombre, v.Version, v.Huella}}
	usada := func() bool {
		usos, sabido := habilidades.UsosPorEncargo(s.root)
		return sabido && usos[e.ID][v.Huella]
	}
	o := &ordenEncargo{estado: &e, plazo: 1 << 40}
	texto := s.prepararHabilidades(e, o)
	if texto == "" || usada() {
		t.Fatalf("contó como usada una habilidad solo preparada (texto %d bytes)", len(texto))
	}
	o.arrancar(sysinfo.ProcesoID{}, make(chan os.Signal, 1))()
	if !usada() {
		t.Fatal("el agente arrancó con la habilidad y no consta")
	}
}
