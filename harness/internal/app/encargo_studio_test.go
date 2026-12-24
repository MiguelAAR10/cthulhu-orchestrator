package app

import (
	"slices"
	"strings"
	"testing"
)

func TestStudioDiceQuienTieneElTurno(t *testing.T) {
	s, id := misionPrueba(t, "", rutaMision)
	ver := func() MisionStudio {
		t.Helper()
		ms, _, err := s.Studio()
		if err != nil {
			t.Fatal(err)
		}
		return ms[slices.IndexFunc(ms, func(m MisionStudio) bool { return m.ID == id })]
	}
	if m := ver(); !m.TuTurno || m.Responsable != "Tú" || !strings.Contains(m.Proxima, "sí o no") || len(m.Evidencia) != 0 {
		t.Fatalf("%+v", m)
	}
	if err := s.Cancelar(id, "ya no hace falta"); err != nil {
		t.Fatal(err)
	}
	if m := ver(); m.TuTurno || m.Bloqueo != "ya no hace falta" || m.Estado != "Cancelada" {
		t.Fatalf("%+v", m)
	}
}

func TestStudioMuestraEvidenciaYCambios(t *testing.T) {
	s, id := misionLista(t, "")
	for _, paso := range []string{"construir", "comprobar", "revisar", "entregar"} {
		pasoMision(t, s, id, paso)
	}
	ms, _, err := s.Studio()
	if err != nil || ms[0].ID != id { // lo que espera al responsable va primero
		t.Fatal(ms, err)
	}
	m := ms[0]
	todo := strings.Join(m.Evidencia, "\n")
	if !m.TuTurno || !m.Terminada || !strings.Contains(m.Cambios, "dato") || !strings.Contains(todo, "exit 0") || !strings.Contains(todo, "Revisión: aprobar") ||
		len(m.Decisiones) != 4 || !strings.Contains(m.Proxima, "decidir si se integra") {
		t.Fatalf("%+v", m)
	}
}
