package cli

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func leerFuente(t *testing.T, rel string) string {
	t.Helper()
	raw, err := os.ReadFile(fuente(t, rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// The /cthulhu skill is short (NFR6), names only commands that exist, and needs no Herdr (NFR4).
func TestSkillCthulhu(t *testing.T) {
	skill := leerFuente(t, "../../../skills/cthulhu/SKILL.md")
	cer := leerFuente(t, "../../../skills/cthulhu/ceremonies.md")
	if n := strings.Count(skill, "\n"); n > 150 {
		t.Errorf("SKILL.md has %d lines; at most 150", n)
	}
	for nombre, texto := range map[string]string{"SKILL.md": skill, "ceremonies.md": cer} {
		if m := noExiste(texto); len(m) > 0 {
			t.Errorf("%s names %q, which orq does not dispatch", nombre, m)
		}
		for _, herdr := range []string{"orq msg", "orq up", "orq sesion", "orq relevo", "herdr "} {
			if strings.Contains(texto, herdr) {
				t.Errorf("%s depends on %q; Herdr is optional", nombre, herdr)
			}
		}
	}
	for _, w := range []string{"**question**", "**status**", "**idea**", "**change**", "**complaint**", "**demo**",
		"**answer**", "**fix**", "**slice**", "**project**", "greenfield", "brownfield", "`orq ticket check tickets/NN.md`",
		"`orq models`", "up to 3", "MemAvailable", "one question per message", "aprobado", "Approved by: <approver>, <YYYY-MM-DD>",
		"tickets/.NN.md.tmp", "Spanish", "English", "ceremonies.md",
		// Owner adjustment 2026-11-24: the interview is grill-with-docs', external and recorded; models are a suggestion.
		"~/.agents/skills/grill-with-docs/SKILL.md", "capabilities.json", "`orq ticket check --capabilities", "suggestion",
		"Risk:", "an answer makes no ticket",
		// S0: the approval is enforceable, acceptance is grounded, the interview has one cadence.
		"Approved revision: <revision>", "`orq ticket check --ready tickets/NN.md`", "`orq ticket check --repo . tickets/NN.md`",
		"literal «aprobado»", "never write the approval", "open each file or command", "Class:", "separately from Type",
		"no change needed", "frontier", "one item at a time", "writes nothing without the Owner's OK", "missing", "own short interview"} {
		if !strings.Contains(strings.ToLower(skill), strings.ToLower(w)) {
			t.Errorf("SKILL.md lacks %q", w)
		}
	}
	for _, w := range []string{"## answer", "## fix", "## slice", "## project", "Architecture", "Services", "Stack"} {
		if !strings.Contains(cer, w) {
			t.Errorf("ceremonies.md lacks %q", w)
		}
	}
}

// The five fix criteria are orq-ruta's, word for word.
func TestSkillCthulhuCincoCriteriosDeRuta(t *testing.T) {
	ruta := leerFuente(t, "../../../skills/orq-ruta/SKILL.md")
	skill := leerFuente(t, "../../../skills/cthulhu/SKILL.md")
	criterios := regexp.MustCompile(`(?m)^[1-5]\. .*$`).FindAllString(ruta, 5)
	if len(criterios) != 5 {
		t.Fatalf("orq-ruta criteria: %q", criterios)
	}
	for _, c := range criterios {
		if !strings.Contains(skill, c) {
			t.Errorf("SKILL.md lacks the fix criterion %q", c)
		}
	}
}

// The layout the skill copies is the template, verbatim: one format, not two.
func TestSkillCthulhuPlantillaIgual(t *testing.T) {
	plantilla := leerFuente(t, "../../../templates/ticket.md")
	if !strings.Contains(leerFuente(t, "../../../skills/cthulhu/ceremonies.md"), plantilla) {
		t.Fatal("ceremonies.md does not carry templates/ticket.md verbatim")
	}
}

// S1e: the ticket is written in the Owner's language, split by section, read from the config before
// writing; never "The ticket: English", never two translations of one sentence.
func TestSkillCthulhuIdioma(t *testing.T) {
	skill := leerFuente(t, "../../../skills/cthulhu/SKILL.md")
	cer := leerFuente(t, "../../../skills/cthulhu/ceremonies.md")
	if strings.Contains(skill, "**The ticket: English**") {
		t.Error("SKILL.md still writes the whole ticket in English")
	}
	for _, w := range []string{"`orq config ver`", "idioma", "Language:", "Owner-facing", "never translate", "backticks"} {
		if !strings.Contains(skill, w) {
			t.Errorf("SKILL.md lacks %q", w)
		}
	}
	for _, w := range []string{"Language:", "idioma", "in English"} {
		if !strings.Contains(cer, w) {
			t.Errorf("ceremonies.md lacks %q", w)
		}
	}
	if !strings.Contains(leerFuente(t, "../../../templates/ticket.md"), "\nLanguage: <es|en") {
		t.Error("templates/ticket.md has no Language field in Type and value")
	}
}
