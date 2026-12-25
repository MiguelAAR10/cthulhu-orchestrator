package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"orq/internal/diario"
)

func (c chatPrueba) humano(id, texto string, cuando time.Time) {
	c.fila(map[string]any{"type": "user", "promptId": id, "origin": map[string]any{"kind": "human"}, "promptSource": "typed", "entrypoint": "cli",
		"timestamp": cuando.Format(time.RFC3339Nano), "message": map[string]any{"content": texto}})
}

func medirPrueba(t *testing.T, s Encargos, id string) MedicionMision {
	t.Helper()
	m, err := s.MedirMision(id)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestMedirTiemposDelDiario(t *testing.T) {
	s, e := encargoPrueba(t, "")
	t0 := time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)
	p := filepath.Join(e.dir, "diario.jsonl")
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	commit := strings.Repeat("a", 40)
	for _, v := range []struct {
		min                     int
		paso, de, res, det, sha string
	}{
		{0, "proponer", "", "", "", ""},
		{10, "aprobar", "aprobar", "", "", ""},
		{10, "inicio", "preparar", "", "", ""}, {11, "fin", "preparar", "ok", "", ""},
		{11, "inicio", "construir", "", "", ""}, {11, "espera", "construir", "", "carga", ""}, {16, "turno", "construir", "", "", ""}, {26, "fin", "construir", "ok", "", commit},
		{26, "inicio", "comprobar", "", "", ""}, {28, "fin", "comprobar", "ok", "", ""},
		{28, "inicio", "revisar", "", "", ""}, {31, "fin", "revisar", "corregir", "falta algo", ""},
		{31, "inicio", "reparar", "", "", ""}, {35, "fin", "reparar", "ok", "", commit},
		{35, "inicio", "comprobar", "", "", ""}, {35, "espera", "comprobar", "", "carga", ""}, {36, "fin", "comprobar", "fallo", "sin turno", ""},
		{56, "continuar", "comprobar", "", "", ""},
		{56, "inicio", "comprobar", "", "", ""}, {57, "fin", "comprobar", "ok", "", ""},
		{57, "inicio", "revisar", "", "", ""}, {59, "fin", "revisar", "ok", "", ""},
		{59, "inicio", "entregar", "", "", ""}, {60, "fin", "entregar", "ok", "", ""},
	} {
		ev := diario.Evento{TS: t0.Add(time.Duration(v.min) * time.Minute), Tipo: "encargo", Op: e.Huella, Paso: v.paso, De: v.de, Resultado: v.res, Detalle: v.det}
		if v.sha != "" {
			ev.Datos = map[string]any{"commit": v.sha}
		}
		if err := diario.Anotar(p, ev); err != nil {
			t.Fatal(err)
		}
	}
	m := medirPrueba(t, s, e.ID)
	for nombre, c := range map[string]struct {
		hay  *float64
		want float64
	}{
		"total": {m.TotalMin, 60}, "agentes": {m.AgentesMin, 19}, "comprobar": {m.ComprobarMin, 3}, "turno": {m.EsperaTurnoMin, 6},
		"tu sí": {m.EsperaTuSiMin, 10}, "detenida": {m.DetenidaMin, 20},
	} {
		if c.hay == nil || *c.hay != c.want {
			t.Errorf("%s: %v, esperaba %v", nombre, texMin(c.hay), c.want)
		}
	}
	if m.Intentos == nil || *m.Intentos != 2 || *m.Correcciones != 1 || *m.Paradas != 1 || m.Resultado != "entregado" {
		t.Errorf("%+v", m)
	}
	// Lo que no consta no es cero.
	if m.MinutosEstimados != nil || m.Mensajes != nil || m.Preguntas != nil || m.Consumo != nil {
		t.Errorf("inventó datos: %+v", m)
	}
}

func TestMedirMisionCortadaNoInventaTiempo(t *testing.T) {
	s, e := encargoPrueba(t, "")
	aprobarPrueba(t, s, e)
	e, _ = s.leer(e.ID)
	if err := s.paso(&e); err != nil {
		t.Fatal(err)
	}
	if err := e.anotar(diario.Evento{Paso: "inicio"}); err != nil {
		t.Fatal(err)
	}
	if err := e.anotar(diario.Evento{Paso: "continuar"}); err != nil {
		t.Fatal(err)
	}
	if m := medirPrueba(t, s, e.ID); m.AgentesMin != nil || !m.Incompleta || *m.Intentos != 1 {
		t.Fatalf("%+v", m)
	}
	// Una dañada se nombra y no tapa a las demás.
	if err := os.WriteFile(filepath.Join(e.dir, "propuesta.json"), []byte(`{}`), 0600); err != nil {
		t.Fatal(err)
	}
	otra, err := s.Proponer("entrada.json")
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.Medicion()
	if err != nil || len(p.Misiones) != 2 {
		t.Fatalf("%v %+v", err, p)
	}
	for _, m := range p.Misiones {
		if m.ID != otra.ID && (m.Resultado != "desconocido" || m.TotalMin != nil || m.Intentos != nil) {
			t.Fatalf("%+v", m)
		}
	}
}

func TestMinutosActivosDeMensajesTecleados(t *testing.T) {
	s, e := encargoPrueba(t, "")
	t0 := time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)
	min := func(n int) time.Time { return t0.Add(time.Duration(n) * time.Minute) }
	c := nuevoChat(t)
	c.humano("p1", "secreto: necesito algo", min(0)) // antes de la tarjeta: cuenta para la primera que salga
	c.asistente(citada(e))
	c.humano("p2", "sí", min(6))
	c.fila(map[string]any{"type": "user", "promptId": "n1", "origin": map[string]any{"kind": "task-notification"}, "promptSource": "system", "entrypoint": "cli",
		"timestamp": min(30).Format(time.RFC3339Nano), "message": map[string]any{"content": "<task-notification>fin</task-notification>"}})
	c.humano("p3", "¿cómo va?", min(60))
	aviso := PromptChat{Sesion: "11111111-2222", Transcripcion: c.path, Evento: "UserPromptSubmit", PromptID: "p4", Carpeta: s.root}
	AnotarHoras(aviso)
	AnotarHoras(aviso)            // repetir no duplica
	if os.Remove(c.path) != nil { // Claude borra las conversaciones viejas
		t.Fatal("sin transcripción")
	}
	m := medirPrueba(t, s, e.ID)
	// 10:00 a 10:06 más el margen, y 11:00 más el margen.
	if m.Mensajes == nil || *m.Mensajes != 3 || m.MinutosEstimados == nil || *m.MinutosEstimados != 10 {
		t.Fatalf("mensajes %v minutos %v", m.Mensajes, m.MinutosEstimados)
	}
	_ = filepath.WalkDir(filepath.Join(s.root, ".orq", "medicion"), func(p string, d os.DirEntry, _ error) error {
		if raw, _ := os.ReadFile(p); strings.Contains(string(raw), "secreto") || strings.Contains(string(raw), "cómo va") {
			t.Errorf("%s guarda texto", p)
		}
		return nil
	})
	if err := s.CorregirMinutos(e.ID, 4, true); err != nil {
		t.Fatal(err)
	}
	if m = medirPrueba(t, s, e.ID); *m.MinutosCorregidos != 4 || *m.MinutosEstimados != 10 || *m.Minutos() != 4 {
		t.Fatalf("no conserva las dos cifras: %+v", m)
	}
}

func TestMedirAceptadoNoEsEntregado(t *testing.T) {
	s, e := entregadaPrueba(t)
	if err := s.CorregirMinutos(e.ID, 8, true); err != nil {
		t.Fatal(err)
	}
	p, err := s.Medicion()
	if err != nil || p.Resumen.Aceptadas != 0 || p.Resumen.MinutosPropiosPorAceptada != nil || p.Misiones[0].Aceptacion != "pendiente" {
		t.Fatalf("contó lo entregado: %v %+v", err, p)
	}
	if err = s.Aceptar(e.ID); err != nil {
		t.Fatal(err)
	}
	if err = s.AnotarAMano(e.ID, 30, "lo mismo en otro módulo", true); err != nil {
		t.Fatal(err)
	}
	p, _ = s.Medicion()
	r := p.Resumen
	if r.Aceptadas != 1 || r.MinutosPropiosPorAceptada == nil || *r.MinutosPropiosPorAceptada != 8 || p.Misiones[0].Aceptacion != "aceptada" ||
		r.Comparadas != 1 || *r.AManoMin != 30 || *r.ConCthulhuMin != 8 || !strings.Contains(r.Nota, "Pocos casos") {
		t.Fatalf("%+v", r)
	}
	gitPrueba(t, s.root, "merge", "-q", "--ff-only", e.Rama)
	if m := medirPrueba(t, s, e.ID); m.Aceptacion != "integrada" {
		t.Fatal(m.Aceptacion)
	}
	abierta, _ := s.Proponer("entrada.json")
	if s.Aceptar(abierta.ID) == nil {
		t.Fatal("aceptó algo sin entregar")
	}
}

func TestMedirConsumoSoloSiConsta(t *testing.T) {
	s, e := entregadaPrueba(t)
	sobre := `{"is_error":false,"modelUsage":{"modelo-x":{"inputTokens":10,"outputTokens":5,"cacheReadInputTokens":100,"cacheCreationInputTokens":7,"costUSD":0.5}},"structured_output":{}}`
	if err := os.WriteFile(filepath.Join(e.dir, "04-revisar.log"), []byte("aviso\n"+sobre+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	m := medirPrueba(t, s, e.ID)
	if len(m.Consumo) != 1 || m.Consumo[0].Modelo != "modelo-x" || m.Consumo[0].Entrada != 117 || m.Consumo[0].Salida != 5 || !m.ConsumoParcial {
		raw, _ := json.Marshal(m)
		t.Fatalf("%s", raw)
	}
}

func texMin(v *float64) any {
	if v == nil {
		return "desconocido"
	}
	return *v
}

func TestParadaSeCuentaUnaVez(t *testing.T) {
	t0 := time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)
	var desde time.Time
	var total time.Duration
	veces := 0
	for i, parada := range []bool{false, true, true, false, true, false} { // el segundo true es algo anotado durante la parada
		sumarParada(&desde, &total, &veces, t0.Add(time.Duration(i)*time.Minute), parada)
	}
	if veces != 2 || total != 3*time.Minute {
		t.Fatal(veces, total)
	}
}

// Lo que está a medias no es cero, y lo que se sabe que no hubo no es desconocido.
func TestMedirPasoEnCurso(t *testing.T) {
	s, e := encargoPrueba(t, "")
	aprobarPrueba(t, s, e)
	e, _ = s.leer(e.ID)
	for range 2 {
		if err := s.paso(&e); err != nil {
			t.Fatal(err)
		}
	}
	if m := medirPrueba(t, s, e.ID); m.ComprobarMin == nil || *m.ComprobarMin != 0 || m.OrquestadorMin == nil || *m.OrquestadorMin != 0 || *m.AgentesMin == 0 {
		t.Fatalf("aún sin comprobar y sin orquestador: %+v", m)
	}
	if err := e.anotar(diario.Evento{Paso: "inicio"}); err != nil {
		t.Fatal(err)
	}
	if m := medirPrueba(t, s, e.ID); m.ComprobarMin != nil {
		t.Fatalf("comprobación en curso contada como %v", *m.ComprobarMin)
	}
}
