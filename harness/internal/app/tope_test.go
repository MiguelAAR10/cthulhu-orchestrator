package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ponerTope(t *testing.T, s Encargos, campos string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(s.root, ".orq", "config.json"), []byte(`{"encargo":{`+campos+`}}`), 0600); err != nil {
		t.Fatal(err)
	}
}

func gasto(usd string) string {
	return `{"type":"result","modelUsage":{"m":{"inputTokens":1,` + usd + `"outputTokens":1}}}` + "\n"
}

// El tope para antes de gastar, dice cómo seguir, y subirlo basta para continuar.
func TestTopeDeGasto(t *testing.T) {
	s, e := encargoPrueba(t, "feliz")
	aprobarPrueba(t, s, e)
	log := filepath.Join(s.dir(e.ID), "1-construir.log")
	if err := os.WriteFile(log, []byte(gasto(`"costUSD":2,`)), 0600); err != nil {
		t.Fatal(err)
	}
	ponerTope(t, s, `"tope_usd":2`)
	if err := s.Ejecutar(e.ID); err == nil {
		t.Fatal("siguió por encima del tope")
	}
	v := verCola(t, s, e.ID)
	if !strings.Contains(v.Motivo, "tope de gasto") || !strings.Contains(v.Motivo, "encargo continuar "+e.ID) || v.definitivo {
		t.Fatalf("%s: %s", v.Resultado, v.Motivo)
	}
	trazaEncargo(t, "lanzar") // nadie construyó
	ponerTope(t, s, `"tope_usd":3`)
	if err := s.Continuar(e.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.Ejecutar(e.ID); err != nil {
		t.Fatal(err)
	}
	if v = verCola(t, s, e.ID); v.Resultado != "entregado" {
		t.Fatalf("%s: %s", v.Resultado, v.Motivo)
	}
}

func TestTopeCuentaLoQueConsta(t *testing.T) {
	for nombre, c := range map[string]struct{ tope, log, archivo, dice string }{
		"sin tope":                    {``, gasto(`"costUSD":99,`), "1-construir.log", ""},
		"por debajo":                  {`"tope_usd":2`, gasto(`"costUSD":1.9,`), "1-construir.log", ""},
		"sumado":                      {`"tope_usd":2`, gasto(`"costUSD":1,`) + gasto(`"costUSD":1,`), "1-construir.log", "tope de gasto"},
		"una respuesta sin coste":     {`"tope_usd":2`, gasto(`"costUSD":2,`) + gasto(""), "1-construir.log", "tope de gasto"},
		"la primera sin coste":        {`"tope_usd":2`, gasto("") + gasto(`"costUSD":2,`), "1-construir.log", "tope de gasto"},
		"la comprobación no gasta":    {`"tope_usd":2`, gasto(`"costUSD":99,`), "1-comprobar.log", ""},
		"tope negativo":               {`"tope_usd":-1`, "", "1-construir.log", "números desde 0"},
		"tope de tiempo sin empezar":  {`"tope_min":1`, "", "1-construir.log", ""},
		"registro cortado a la mitad": {`"tope_usd":2`, gasto(`"costUSD":2,`) + `{"type":"resu`, "1-construir.log", "tope de gasto"},
	} {
		t.Run(nombre, func(t *testing.T) {
			s, e := encargoPrueba(t, "")
			aprobarPrueba(t, s, e)
			e, err := s.leer(e.ID)
			if err != nil {
				t.Fatal(err)
			}
			ponerTope(t, s, c.tope)
			if err = os.WriteFile(filepath.Join(e.dir, c.archivo), []byte(c.log), 0600); err != nil {
				t.Fatal(err)
			}
			e.Etapa = "construir"
			err = s.dentroDelTope(e)
			if c.dice == "" && err != nil || c.dice != "" && (err == nil || !strings.Contains(err.Error(), c.dice)) {
				t.Fatalf("%v, esperaba %q", err, c.dice)
			}
			// Lo ya terminado se entrega aunque no quede presupuesto.
			if e.Etapa = "entregar"; s.dentroDelTope(e) != nil {
				t.Fatal("retuvo una entrega terminada")
			}
		})
	}
}

// El orquestador dura toda la misión: arranca con lo que queda, nunca con más de lo que ya tenía.
func TestTopeLimitaAlOrquestador(t *testing.T) {
	s, e := encargoPrueba(t, "")
	e.Etapa = "decidir"
	if err := os.WriteFile(filepath.Join(e.dir, "1-construir.log"), []byte(gasto(`"costUSD":1.5,`)+gasto("")), 0600); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ tope, tenia, queda string }{
		{``, "", ""},
		{`"tope_usd":2`, "", "--max-budget-usd=0.5000"},
		{`"tope_usd":2`, "--max-budget-usd=9", "--max-budget-usd=0.5000"},
		{`"tope_usd":2`, "--max-budget-usd=0.1", "--max-budget-usd=0.1"},
		{`"tope_usd":1`, "", "--max-budget-usd=0.0001"}, // agotado no es sin tope
	} {
		ponerTope(t, s, c.tope)
		antes := strings.Fields("claude " + c.tenia)
		got, err := s.conPresupuesto(e, antes)
		if want := strings.TrimSpace("claude " + c.queda); err != nil || strings.Join(got, " ") != want {
			t.Errorf("tope %q con %q: %v %v, esperaba %q", c.tope, c.tenia, got, err, want)
		}
	}
}
