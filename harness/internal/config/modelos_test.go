package config

import (
	"path/filepath"
	"strings"
	"testing"
)

// The default catalog is the Owner's rule: Fable plans, Opus builds, Haiku and Sonnet scout,
// Codex only for a key decision (Sol the default, Astra the strongest), Grok and Gemini read-only.
func TestModelosDefecto(t *testing.T) {
	c, err := CargarDe()
	if err != nil {
		t.Fatal(err)
	}
	m := c.Modelos
	want := map[string]string{"plan": "claude/fable", "build": "claude/opus", "scout": "claude/haiku", "review": "claude/opus"}
	for rol, w := range want {
		p, ok := m.Proponer(rol)
		if !ok || p.Suscripcion+"/"+p.Modelo != w || p.Motivo == "" {
			t.Errorf("%s = %+v, want %s with a reason", rol, p, w)
		}
	}
	if p, _ := m.Proponer("scout"); !strings.Contains(strings.Join(p.Alternativas, " "), "claude/sonnet") {
		t.Errorf("scout alternatives %q lack sonnet", p.Alternativas)
	}
	if p, _ := m.Proponer("review"); !strings.Contains(strings.Join(p.Alternativas, " "), "grok/grok-build") ||
		!strings.Contains(strings.Join(p.Alternativas, " "), "gemini/gemini") {
		t.Errorf("review alternatives %q lack grok and gemini", p.Alternativas)
	}
	// Codex is never a routine proposal: only listed for a key decision, Sol before Astra.
	for _, rol := range RolesModelo {
		p, _ := m.Proponer(rol)
		if strings.HasPrefix(p.Suscripcion, "codex") || strings.Contains(strings.Join(p.Alternativas, " "), "codex/") {
			t.Errorf("%s proposes codex: %+v", rol, p)
		}
	}
	if dc := m.DecisionClave(); len(dc) != 2 || dc[0] != "codex/gpt-6.2-sol" || dc[1] != "codex/gpt-6.2-astra" {
		t.Errorf("key decision = %q", dc)
	}
	// Fable never builds; read-only subscriptions never build.
	for _, n := range []string{"fable", "grok", "gemini", "grok-build"} {
		if err := m.Usable(n, "build"); err == nil {
			t.Errorf("%s may build", n)
		}
	}
	if !m.Suscripciones["grok"].SoloLectura || !m.Suscripciones["gemini"].SoloLectura || m.Suscripciones["gemini"].CLI != "agy" {
		t.Errorf("grok/gemini: %+v %+v", m.Suscripciones["grok"], m.Suscripciones["gemini"])
	}
}

// Usable resolves a model name, a subscription name or sub/model, and says why it cannot be used.
func TestModelosUsable(t *testing.T) {
	c, _ := CargarDe()
	m := c.Modelos
	for _, ok := range [][2]string{{"opus", "build"}, {"claude/opus", "build"}, {"grok", "review"}, {"Haiku", "scout"}, {"gpt-6.2-sol", "review"}} {
		if err := m.Usable(ok[0], ok[1]); err != nil {
			t.Errorf("%v: %v", ok, err)
		}
	}
	if err := m.Usable("wizard", "build"); err == nil || !m.Desconocido(err) {
		t.Errorf("wizard: %v", err)
	}
	if err := m.Usable("haiku", "build"); err == nil || m.Desconocido(err) {
		t.Errorf("haiku build: %v", err)
	}
}

// The Owner switches a subscription or a model off in the user or project layer; it is no longer proposed.
func TestModelosNoDisponible(t *testing.T) {
	t.Setenv("ORQ_NOMBRE", "orq2")
	dir := t.TempDir()
	u := escribir(t, filepath.Join(dir, "u.json"), `{"modelos":{"suscripciones":{"grok":{"disponible":false},"claude":{"modelos":{"haiku":{"disponible":false}}}}}}`)
	c, err := CargarDe(u)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Modelos.Usable("grok", "review"); err == nil || !strings.Contains(err.Error(), "not available") {
		t.Errorf("grok: %v", err)
	}
	if p, _ := c.Modelos.Proponer("scout"); p.Modelo != "sonnet" {
		t.Errorf("scout without haiku = %+v", p)
	}
	if p, _ := c.Modelos.Proponer("review"); strings.Contains(strings.Join(p.Alternativas, " "), "grok") {
		t.Errorf("review still offers grok: %+v", p)
	}
	// A new model added by the Owner is available unless it says otherwise.
	u2 := escribir(t, filepath.Join(dir, "u2.json"), `{"modelos":{"suscripciones":{"claude":{"modelos":{"nuevo":{"roles":{"scout":1},"nota":"x"}}}}}}`)
	c, err = CargarDe(u2)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Modelos.Usable("nuevo", "scout"); err != nil {
		t.Errorf("nuevo: %v", err)
	}
}

// A badly written catalog is an error, not a guess; unknown fields are rejected as everywhere.
func TestModelosInvalidos(t *testing.T) {
	t.Setenv("ORQ_NOMBRE", "orq2")
	dir := t.TempDir()
	casos := map[string]string{
		"unknown field":     `{"modelos":{"suscripciones":{"claude":{"color":"red"}}}}`,
		"unknown role":      `{"modelos":{"suscripciones":{"claude":{"modelos":{"opus":{"roles":{"cook":1}}}}}}}`,
		"read-only builds":  `{"modelos":{"suscripciones":{"grok":{"modelos":{"grok-build":{"roles":{"build":1}}}}}}}`,
		"no role":           `{"modelos":{"suscripciones":{"claude":{"modelos":{"nuevo":{"nota":"x"}}}}}}`,
		"negative rank":     `{"modelos":{"suscripciones":{"claude":{"modelos":{"opus":{"roles":{"build":-1}}}}}}}`,
		"duplicate model":   `{"modelos":{"suscripciones":{"grok":{"modelos":{"opus":{"roles":{"review":1}}}}}}}`,
		"bad name":          `{"modelos":{"suscripciones":{"Mi Cuenta":{"cli":"x","modelos":{"a":{"roles":{"scout":1}}}}}}}`,
		"sub without cli":   `{"modelos":{"suscripciones":{"nueva":{"modelos":{"a":{"roles":{"scout":1}}}}}}}`,
		"sub without model": `{"modelos":{"suscripciones":{"nueva":{"cli":"nueva"}}}}`,
	}
	for nombre, js := range casos {
		if _, err := CargarDe(escribir(t, filepath.Join(dir, strings.ReplaceAll(nombre, " ", "-")+".json"), js)); err == nil {
			t.Errorf("%s: accepted", nombre)
		} else {
			t.Logf("%s: %v", nombre, err)
		}
	}
}

// orq keeps 1.0.0's schema: a modelos block in its config is rejected like any unknown field.
func TestModelosSoloEnOrq2(t *testing.T) {
	t.Setenv("ORQ_NOMBRE", "orq")
	u := escribir(t, filepath.Join(t.TempDir(), "u.json"), `{"modelos":{"suscripciones":{"grok":{"disponible":false}}}}`)
	if _, err := CargarDe(u); err == nil {
		t.Fatal("orq accepted a modelos block")
	}
	// The catalog is not part of `config ver`'s lines: its output stays as in 1.0.0.
	c, _ := CargarDe()
	for _, l := range c.Lineas() {
		if strings.HasPrefix(l.Clave, "modelos") {
			t.Fatalf("Lineas shows %s", l.Clave)
		}
	}
}
