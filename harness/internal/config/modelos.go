package config

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// Modelos is the catalog of the Owner's subscriptions and the models each one brings, with the
// roles each model is suggested for. It does not change what orq launches (roles and workers keep
// their own blocks): /cthulhu reads it through `orq modelos` to propose one model per role in a
// ticket, and `orq ticket check` refuses a ticket that names a model the catalog does not offer.
type Modelos struct {
	Suscripciones map[string]Suscripcion `json:"suscripciones"`
}

// Suscripcion is one account the Owner pays for.
type Suscripcion struct {
	// Disponible: nil or true = the Owner has it today; false = never proposed.
	Disponible *bool  `json:"disponible,omitempty"`
	CLI        string `json:"cli,omitempty"` // the command that starts it: claude, codex, grok, agy
	// SoloLectura: its sessions only read and review; none of its models may build.
	SoloLectura bool `json:"solo_lectura,omitempty"`
	// SoloDecisionClave: used only for one key decision, never proposed for routine work.
	SoloDecisionClave bool                 `json:"solo_decision_clave,omitempty"`
	Modelos           map[string]ModeloCat `json:"modelos,omitempty"`
}

// ModeloCat is one model of a subscription.
type ModeloCat struct {
	Disponible *bool `json:"disponible,omitempty"` // nil or true = available
	// Roles maps a role (plan, build, scout, review) to its rank: 1 is proposed first; 0 = not for that role.
	Roles map[string]int `json:"roles,omitempty"`
	Nota  string         `json:"nota,omitempty"` // why this model for these roles, in one line
}

// RolesModelo are the roles a ticket proposes a model for.
var RolesModelo = []string{"plan", "build", "scout", "review"}

func si() *bool { b := true; return &b }

func activo(b *bool) bool { return b == nil || *b }

// Activa says whether the subscription is available.
func (s Suscripcion) Activa() bool { return activo(s.Disponible) }

// Activo says whether the model is available.
func (m ModeloCat) Activo() bool { return activo(m.Disponible) }

// modelosDefecto is what the Owner has and how each model is used (Owner rules, 2026-11-24).
func modelosDefecto() Modelos {
	return Modelos{Suscripciones: map[string]Suscripcion{
		"claude": {Disponible: si(), CLI: "claude", Modelos: map[string]ModeloCat{
			"fable":  {Roles: map[string]int{"plan": 1}, Nota: "plans only; never builds"},
			"opus":   {Roles: map[string]int{"build": 1, "review": 1, "plan": 2}, Nota: "builds; reviews in a fresh read-only session"},
			"sonnet": {Roles: map[string]int{"scout": 2, "review": 4}, Nota: "scouts and evaluates with hidden scenarios"},
			"haiku":  {Roles: map[string]int{"scout": 1}, Nota: "the cheapest read-only scout"},
		}},
		"codex": {Disponible: si(), CLI: "codex", SoloDecisionClave: true, Modelos: map[string]ModeloCat{
			"gpt-6.2-sol":   {Roles: map[string]int{"review": 1}, Nota: "the Codex default, medium effort; one key decision only"},
			"gpt-6.2-astra": {Roles: map[string]int{"review": 2}, Nota: "the strongest Codex model; one key decision only"},
		}},
		"grok": {Disponible: si(), CLI: "grok", SoloLectura: true, Modelos: map[string]ModeloCat{
			"grok-build": {Roles: map[string]int{"review": 2}, Nota: "read-only reviewer; never opt in to training"},
		}},
		"gemini": {Disponible: si(), CLI: "agy", SoloLectura: true, Modelos: map[string]ModeloCat{
			"gemini": {Roles: map[string]int{"review": 3}, Nota: "read-only reviewer through agy"},
		}},
	}}
}

var nombreCat = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]*$`)

func (m Modelos) validar() error {
	visto := map[string]string{}
	for _, sn := range m.nombres() {
		s := m.Suscripciones[sn]
		donde := "modelos.suscripciones." + sn
		switch {
		case !nombreCat.MatchString(sn):
			return fmt.Errorf("%s: invalid name; use lowercase letters, digits, dots and dashes", donde)
		case strings.TrimSpace(s.CLI) == "":
			return fmt.Errorf("%s.cli is empty: name the command that starts it", donde)
		case len(s.Modelos) == 0:
			return fmt.Errorf("%s: lists no model", donde)
		}
		for mn, mc := range s.Modelos {
			dm := donde + ".modelos." + mn
			if !nombreCat.MatchString(mn) {
				return fmt.Errorf("%s: invalid name; use lowercase letters, digits, dots and dashes", dm)
			}
			if otra, ok := visto[mn]; ok {
				return fmt.Errorf("%s: model %q is already listed under %s; a ticket names models without their subscription", dm, mn, otra)
			}
			visto[mn] = sn
			alguno := false
			for rol, rango := range mc.Roles {
				switch {
				case !slices.Contains(RolesModelo, rol):
					return fmt.Errorf("%s.roles.%s: unknown role; the roles are %s", dm, rol, strings.Join(RolesModelo, ", "))
				case rango < 0:
					return fmt.Errorf("%s.roles.%s: rank %d; use 1 (first) or more, 0 to drop the role", dm, rol, rango)
				case rango > 0 && rol == "build" && s.SoloLectura:
					return fmt.Errorf("%s.roles.build: %s is read-only (solo_lectura) and never builds", dm, sn)
				}
				alguno = alguno || rango > 0
			}
			if !alguno {
				return fmt.Errorf("%s.roles: names no role (plan, build, scout, review with a rank of 1 or more)", dm)
			}
		}
	}
	return nil
}

func (m Modelos) nombres() []string {
	ns := make([]string, 0, len(m.Suscripciones))
	for n := range m.Suscripciones {
		ns = append(ns, n)
	}
	sort.Strings(ns)
	return ns
}

// Candidato is one available model for a role.
type Candidato struct {
	Suscripcion, Modelo, Nota string
	Rango                     int
}

// Nombre is sub/model.
func (c Candidato) Nombre() string { return c.Suscripcion + "/" + c.Modelo }

// candidatos are the available models for rol, best rank first; clave picks the key-decision-only ones instead.
func (m Modelos) candidatos(rol string, clave bool) []Candidato {
	var out []Candidato
	for _, sn := range m.nombres() {
		s := m.Suscripciones[sn]
		if !s.Activa() || s.SoloDecisionClave != clave {
			continue
		}
		for mn, mc := range s.Modelos {
			if r := mc.Roles[rol]; r > 0 && mc.Activo() {
				out = append(out, Candidato{Suscripcion: sn, Modelo: mn, Nota: mc.Nota, Rango: r})
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Rango != out[j].Rango {
			return out[i].Rango < out[j].Rango
		}
		return out[i].Nombre() < out[j].Nombre()
	})
	return out
}

// Propuesta is the model proposed for a role, why, and the other available ones in order.
type Propuesta struct {
	Rol, Suscripcion, Modelo, Motivo string
	Alternativas                     []string
}

// Proponer picks the best-ranked available model for rol among routine subscriptions.
func (m Modelos) Proponer(rol string) (Propuesta, bool) {
	cs := m.candidatos(rol, false)
	if len(cs) == 0 {
		return Propuesta{Rol: rol}, false
	}
	p := Propuesta{Rol: rol, Suscripcion: cs[0].Suscripcion, Modelo: cs[0].Modelo, Motivo: cs[0].Nota}
	for _, c := range cs[1:] {
		p.Alternativas = append(p.Alternativas, c.Nombre())
	}
	return p, true
}

// DecisionClave lists the available key-decision-only models, best rank first.
func (m Modelos) DecisionClave() []string {
	var out []string
	for _, rol := range RolesModelo {
		for _, c := range m.candidatos(rol, true) {
			if !slices.Contains(out, c.Nombre()) {
				out = append(out, c.Nombre())
			}
		}
	}
	return out
}

var errDesconocido = errors.New("not in the catalog")

// Desconocido says the error is a name the catalog does not know (not a known model that cannot be used).
func (Modelos) Desconocido(err error) bool { return errors.Is(err, errDesconocido) }

// Usable says whether name (model, subscription or sub/model, any case) may take rol. A subscription
// name stands for its best-ranked model for rol.
func (m Modelos) Usable(nombre, rol string) error {
	n := strings.ToLower(strings.TrimSpace(nombre))
	sn, mn := "", n
	if a, b, ok := strings.Cut(n, "/"); ok {
		sn, mn = a, b
	}
	if sn == "" {
		if _, ok := m.Suscripciones[n]; ok {
			sn, mn = n, ""
		} else {
			for _, x := range m.nombres() {
				if _, ok := m.Suscripciones[x].Modelos[n]; ok {
					sn = x
				}
			}
		}
	}
	s, ok := m.Suscripciones[sn]
	if !ok {
		return fmt.Errorf("%q: %w (see orq modelos)", nombre, errDesconocido)
	}
	if mn == "" { // a subscription: its best model for the role
		for _, c := range m.candidatos(rol, s.SoloDecisionClave) {
			if c.Suscripcion == sn {
				mn = c.Modelo
				break
			}
		}
		if mn == "" {
			if !s.Activa() {
				return fmt.Errorf("%q: subscription %s is not available", nombre, sn)
			}
			return fmt.Errorf("%q: %s has no available model for %s", nombre, sn, rol)
		}
	}
	mc, ok := s.Modelos[mn]
	switch {
	case !ok:
		return fmt.Errorf("%q: %w (see orq modelos)", nombre, errDesconocido)
	case !s.Activa():
		return fmt.Errorf("%q: subscription %s is not available", nombre, sn)
	case !mc.Activo():
		return fmt.Errorf("%q: model %s/%s is not available", nombre, sn, mn)
	case mc.Roles[rol] <= 0:
		return fmt.Errorf("%q: %s/%s is not suggested for %s (%s)", nombre, sn, mn, rol, mc.Nota)
	}
	return nil
}
