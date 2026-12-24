package app

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"orq/internal/gitx"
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

// Defecto 3b-1: ni lo integrado ni lo cerrado empujan fuera lo que sigue vivo.
func TestStudioNuncaOcultaLoVivo(t *testing.T) {
	ahora := time.Now()
	var ms []MisionStudio
	for i := range maxStudio + 5 {
		ms = append(ms, MisionStudio{ID: "integrada", Terminada: true, Ultimo: ahora.Add(time.Duration(i) * time.Hour)})
	}
	soloIntegradas := slices.Clone(ms)
	for range maxStudio + 5 {
		ms = append(ms, MisionStudio{ID: "viva", Ultimo: ahora.Add(-time.Hour)})
	}
	ms = append(ms, MisionStudio{ID: "espera", TuTurno: true, Ultimo: ahora.Add(-2 * time.Hour)})
	out, sobran := elegirStudio(ms)
	vivas := 0
	for _, m := range out {
		if m.ID == "viva" {
			vivas++
		}
	}
	if out[0].ID != "espera" || vivas != maxStudio+5 || len(out)+sobran != len(ms) {
		t.Fatalf("primera %s, vivas %d, muestra %d y omite %d de %d", out[0].ID, vivas, len(out), sobran, len(ms))
	}
	out, sobran = elegirStudio(soloIntegradas)
	if len(out) != maxStudio || sobran != 5 {
		t.Fatalf("muestra %d y omite %d", len(out), sobran)
	}
}

func TestStudioSabeQueEstaIntegradaAntesDeOrdenar(t *testing.T) {
	s, id := misionLista(t, "")
	viva, err := s.Proponer("mision.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, paso := range []string{"construir", "comprobar", "revisar", "entregar"} {
		pasoMision(t, s, id, paso)
	}
	e, err := s.leer(id)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = gitx.Principal(context.Background(), s.root, "merge", "-q", "--ff-only", e.Commit); err != nil {
		t.Fatal(err)
	}
	ms, _, err := s.Studio()
	if err != nil || ms[0].ID != viva.ID {
		t.Fatalf("lo integrado sigue delante: %+v %v", ms[0], err)
	}
	if i := slices.IndexFunc(ms, func(m MisionStudio) bool { return m.ID == id }); ms[i].TuTurno || ms[i].Responsable != "Nadie" {
		t.Fatalf("%+v", ms[i])
	}
}

// Defecto 3b-7: tras un paso fallido se ve por qué, y una misión cerrada no espera a nadie.
func TestStudioDicePorQueFallo(t *testing.T) {
	s, id := misionLista(t, "")
	e, err := s.leer(id)
	if err != nil {
		t.Fatal(err)
	}
	e.Etapa, e.Resultado, e.Motivo = "decidir", porDecidir, "la prueba salió con 42"
	if v := s.vista(e); v.Bloqueo != e.Motivo {
		t.Fatalf("%+v", v)
	}
	e.Resultado, e.definitivo = "bloqueado", true
	if v := s.vista(e); !v.Terminada || v.TuTurno || v.Bloqueo != e.Motivo {
		t.Fatalf("%+v", v)
	}
}
