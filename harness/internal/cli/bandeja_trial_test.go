package cli

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"orq/internal/app"
	"orq/internal/diario"
)

func leerVistaBandeja(t *testing.T, args ...string) app.VistaBandeja {
	t.Helper()
	out, stderr, code := run(t, append([]string{"bandeja", "ver", "--json"}, args...)...)
	var got app.VistaBandeja
	if code != 0 || json.Unmarshal([]byte(out), &got) != nil || !got.Complete {
		t.Fatal(code, out, stderr)
	}
	return got
}

func (f bandejaFixture) runEvento(t *testing.T, op, step, result string, ts time.Time) {
	t.Helper()
	if err := diario.Anotar(f.journal, diario.Evento{Tipo: "lanzamiento", Op: op, Paso: step, Resultado: result, TS: ts}); err != nil {
		t.Fatal(err)
	}
}

func TestBandejaTrabajoAnterior(t *testing.T) {
	f := nuevaBandeja(t)
	f.agents(t, agenteBandeja("w1", "w1:p2", "codex", "idle", "SESSION", 10))
	past := time.Now().Add(-time.Hour)
	f.runEvento(t, "anterior", "inicio", "", past)
	f.runEvento(t, "anterior", "fin", "fallo", past)
	f.runEvento(t, "sin-fin", "inicio", "", past)
	view := leerVistaBandeja(t)
	if view.Counts.ToTake != 1 || len(view.Items) != 2 || view.Items[1].Attention.State != "anterior" || view.Items[1].Acceptance != "pendiente" {
		t.Fatalf("%+v %+v", view.Counts, view.Items)
	}
	delegarBandeja(t, f.delegate("actual", "w1:p2"), 0)
	f.runEvento(t, "posterior", "inicio", "", time.Now())
	f.runEvento(t, "posterior", "fin", "ok", time.Now())
	view = leerVistaBandeja(t)
	if view.Counts.ToTake != 2 || view.Counts.Pending != 3 || view.Items[3].ID != "run/anterior" {
		t.Fatalf("%+v %+v", view.Counts, view.Items)
	}
	out, err, rc := run(t, "bandeja", "ver")
	if rc != 0 || !strings.Contains(out, "Trabajo anterior · 1 ejecución, 1 con fallo") ||
		!strings.Contains(out, "orq2 bandeja ver --anteriores") || strings.Contains(out, "run/anterior") {
		t.Fatal(rc, out, err)
	}
	out, err, rc = run(t, "bandeja", "ver", "--anteriores")
	if rc != 0 || !strings.Contains(out, "run/anterior") || strings.Contains(out, "run/posterior") {
		t.Fatal(rc, out, err)
	}
}

func TestBandejaEdadYOrden(t *testing.T) {
	f := nuevaBandeja(t)
	f.agents(t)
	now := time.Now().UTC().Truncate(time.Millisecond)
	f.runEvento(t, "reciente", "inicio", "", now.Add(-time.Minute))
	f.runEvento(t, "viejo", "inicio", "", now.Add(-2*time.Hour))
	file, err := os.OpenFile(f.journal, os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.WriteString("{\"tipo\":\"lanzamiento\",\"op\":\"sin-hora\",\"paso\":\"inicio\"}\n"); err != nil {
		t.Fatal(err)
	}
	file.Close()
	out, stderr, code := run(t, "bandeja", "ver", "--json")
	var got struct {
		Items []struct {
			ID         string
			StateSince *time.Time `json:"state_since"`
			Age        *int64     `json:"age_seconds"`
		}
	}
	if code != 0 || json.Unmarshal([]byte(out), &got) != nil || len(got.Items) != 3 {
		t.Fatal(code, out, stderr)
	}
	if got.Items[0].ID != "run/viejo" || got.Items[0].Age == nil || *got.Items[0].Age < 7200 ||
		got.Items[0].StateSince == nil || !got.Items[0].StateSince.Equal(now.Add(-2*time.Hour)) ||
		got.Items[2].ID != "run/sin-hora" || got.Items[2].Age != nil {
		t.Fatal(out)
	}
	out, stderr, code = run(t, "bandeja", "ver")
	if code != 0 || !strings.Contains(out, "edad desconocida") || !strings.Contains(out, "desde hace 2 h") {
		t.Fatal(code, out, stderr)
	}
}

func TestBandejaPanelDoneListo(t *testing.T) {
	f := nuevaBandeja(t)
	f.agents(t, agenteBandeja("w1", "w1:p2", "codex", "done", "SESSION", 10),
		strings.Replace(agenteBandeja("w1", "w1:p3", "codex", "done", "UNREADY", 10), `"interactive_ready":true`, `"interactive_ready":false`, 1))
	if got := delegarBandeja(t, f.delegate("listo", "w1:p2"), 0); got.Dispatch != "submitted" {
		t.Fatal(got)
	}
	if got := delegarBandeja(t, f.delegate("no-listo", "w1:p3"), 4); got.Dispatch != "no_enviado" {
		t.Fatal(got)
	}
}
