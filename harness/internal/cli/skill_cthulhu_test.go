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

// The formal ticket path is bounded (NFR6), names only commands that exist, and needs no Herdr (NFR4).
func TestSkillCthulhu(t *testing.T) {
	skill := leerFuente(t, "../../../skills/cthulhu/tickets.md")
	cer := leerFuente(t, "../../../skills/cthulhu/ceremonies.md")
	if n := strings.Count(skill, "\n"); n > 150 {
		t.Errorf("tickets.md has %d lines; at most 150", n)
	}
	for nombre, texto := range map[string]string{"tickets.md": skill, "ceremonies.md": cer} {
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
			t.Errorf("tickets.md lacks %q", w)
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
	skill := leerFuente(t, "../../../skills/cthulhu/tickets.md")
	criterios := regexp.MustCompile(`(?m)^[1-5]\. .*$`).FindAllString(ruta, 5)
	if len(criterios) != 5 {
		t.Fatalf("orq-ruta criteria: %q", criterios)
	}
	for _, c := range criterios {
		if !strings.Contains(skill, c) {
			t.Errorf("tickets.md lacks the fix criterion %q", c)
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

func TestSkillCthulhuBusinessEvidenceGuidance(t *testing.T) {
	template := leerFuente(t, "../../../templates/ticket.md")
	ceremony := leerFuente(t, "../../../skills/cthulhu/ceremonies.md")
	const guidance = "<For a critical rule, write exactly `Business-Evidence: FR1` on its own line in a two-digit ticket. The token is reserved for that declaration throughout the approved body. Use the ID from the trusted business.json. Omit this line otherwise. The verifying agent examines variants and apparent omissions even alongside a valid declaration, judges sufficiency, and objects if needed.>"
	want := "## Acceptance criterion\n<Given real data, when an action, then an observable result>\n" + guidance + "\n"
	if !strings.Contains(template, want) || !strings.Contains(ceremony, want) || !strings.Contains(ceremony, template) {
		t.Errorf("need one line of declaration guidance under Given/When/Then in both identical layouts")
	}
	const verifier = "For a critical rule, use the declaration in the ticket layout. The verifying agent chooses checks, judges whether the evidence is sufficient, and objects even with green CI when it falls short."
	if !strings.Contains(ceremony, verifier) {
		t.Error("ceremony must tell the verifying agent to choose checks, judge sufficiency, and object even with green CI")
	}
	const judgment = "The agent examines declaration variants and apparent omissions even alongside a valid declaration, and raises questions about criticality or ambiguity with Miguel."
	if !strings.Contains(ceremony, judgment) {
		t.Error("ceremony must tell the verifying agent to examine variants and apparent omissions and raise criticality or ambiguity with Miguel")
	}
	const reserved = "`Business-Evidence` is reserved throughout the approved ticket body. Use it only on the literal declaration line, including when examples would otherwise quote it."
	if !strings.Contains(ceremony, reserved) {
		t.Error("ceremony must reserve the literal token throughout the approved body, including examples")
	}
}

// S1e: the ticket is written in the Owner's language, split by section, read from the config before
// writing; never "The ticket: English", never two translations of one sentence.
func TestSkillCthulhuIdioma(t *testing.T) {
	skill := leerFuente(t, "../../../skills/cthulhu/tickets.md")
	cer := leerFuente(t, "../../../skills/cthulhu/ceremonies.md")
	if strings.Contains(skill, "**The ticket: English**") {
		t.Error("tickets.md still writes the whole ticket in English")
	}
	for _, w := range []string{"`orq config ver`", "idioma", "Language:", "Owner-facing", "never translate", "backticks"} {
		if !strings.Contains(skill, w) {
			t.Errorf("tickets.md lacks %q", w)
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

// Check the instructions where the builder or reviewer actually encounters them.
// A correct sentence elsewhere must not mask a conflicting template.
func TestSkillCthulhuBrief14A(t *testing.T) {
	template := func(name string) string {
		return leerFuente(t, "../../../templates/delivery/"+name+".md")
	}
	brief, receipt := template("brief"), template("verification-receipt")
	plan, rubric := template("plan"), template("review-rubric")
	skill := leerFuente(t, "../../../skills/cthulhu/tickets.md")
	ceremony := leerFuente(t, "../../../skills/cthulhu/ceremonies.md")
	section := func(text, start, end string) string {
		_, rest, found := strings.Cut(text, start)
		if !found {
			return ""
		}
		body, _, _ := strings.Cut(rest, end)
		return body
	}
	require := func(t *testing.T, where, text string, patterns ...string) {
		t.Helper()
		for _, p := range patterns {
			if !regexp.MustCompile("(?i)" + p).MatchString(text) {
				t.Errorf("%s lacks %q", where, p)
			}
		}
	}
	reject := func(t *testing.T, where, text, pattern string) {
		t.Helper()
		if m := regexp.MustCompile("(?i)" + pattern).FindString(text); m != "" {
			t.Errorf("%s still permits %q", where, m)
		}
	}
	evidence := section(brief, "## Evidence", "\n## ")
	verify := section(evidence, "**Verify:**", "\n- ")
	briefReceipt := section(evidence, "**Receipt:**", "\n- ")
	receiptSkill := section(receipt, "**Verification skill:**", "\n")
	receiptInstructions := section(receipt, "\n\nFor every receipt,", "\n\n")
	rubricReceipt := section(rubric, "- [ ] The verification receipt", "\n")
	authority := section(brief, "## Authority", "\n## ")
	boundary := section(brief, "## Execution boundary", "\n## ")
	step8 := section(ceremony, "8. **Build.", "\n9. **Receipt.")
	builderReceipt := section(ceremony, "**Run by the builder.**", "**Attached on the host.**")
	step9 := section(skill, "| 9 Receipt |", "\n")
	planIntro := section(plan, "<!--", "-->")
	rubricIntro := section(rubric, "<!--", "-->")

	t.Run("A1_existing_skill", func(t *testing.T) {
		require(t, "Verify", verify, `every delivery,\s*including (a fix|fixes),\s*(runs|must run) the existing product verification skill`,
			`\.agents/skills/verify-<product>/SKILL\.md`, "final commit", `(?:^|[.!?]\s+)include CI when available[.!?]`)
		require(t, "Receipt", briefReceipt, "what ran|executed", "result|outcome")
		require(t, "Verification skill field", receiptSkill, "what ran|ran|executed|driven", "result|outcome")
		for name, text := range map[string]string{"Evidence": evidence, "Build": step8, "Receipt row": step9, "Builder receipt": builderReceipt} {
			require(t, name, text, "skill")
			reject(t, name, text, "ci`?\\s*(or\\b|\\|)|skill\\s+or\\s+`?(make )?ci|none for a fix|skip (the )?(verify )?skill")
			reject(t, name, text, "\\bci`?\\s+(?:(?:alone|by itself)\\s+)?(?:suffices|is (?:enough|sufficient))\\b")
		}
	})
	t.Run("A2_missing_skill", func(t *testing.T) {
		for name, text := range map[string]string{"Verify": verify, "Receipt row": step9, "Builder receipt": builderReceipt} {
			require(t, name, text, `\bonly for a fix without a local skill\b`)
		}
		require(t, "Verification skill field", receiptSkill, "`none` only for a fix without a local skill", "exercise the ticket's acceptance journeys directly")
		require(t, "Review rubric receipt check", rubricReceipt, "a fix on a product with no verification skill")
		for name, text := range map[string]string{
			"Verify":                      verify,
			"Receipt row":                 step9,
			"Builder receipt":             builderReceipt,
			"Receipt instructions":        receiptInstructions,
			"Review rubric receipt check": rubricReceipt,
		} {
			require(t, name, text, "exact commands", "exit codes?", "acceptance journeys?", "untested|not (tested|run|verified|exercised)|unverified", "why|reason")
			reject(t, name, text, "commands (only|alone)|or lists commands")
		}
		reject(t, "Verification skill field", receiptSkill, "commands (only|alone)|or lists commands")
	})
	t.Run("A3_question", func(t *testing.T) {
		runner := leerFuente(t, "../app/run_records.go")
		for _, literal := range []string{".cthulhu/question.md", "Kind: technical", "Kind: contract"} {
			for name, text := range map[string]string{"Authority": authority, "Build": step8, "runner": runner} {
				if !strings.Contains(text, literal) {
					t.Errorf("%s lacks %q", name, literal)
				}
			}
		}
		reject(t, "brief", brief, `\.cthulhu/questions\.md`)
		require(t, "Authority", authority, "write|update", "exact ticket line", "block ?quote", "exit[s]? `?75")
		require(t, "runner", runner, `CutPrefix\(line, "> "\)`)
		require(t, "runner", leerFuente(t, "../app/run_process.go"), "code == 75")
	})
	t.Run("A4_revision", func(t *testing.T) {
		contract := section(authority, "**Contract:**", "\n")
		require(t, "Contract", contract, "Approved revision", "full|complete|verbatim", "64[ -]hex", "start commit")
		reject(t, "Contract", contract, "first (8|eight)|8[ -](char|hex)|prefix")
		if !strings.Contains(leerFuente(t, "../ticket/ticket.go"), "[0-9a-f]{64}") {
			t.Error("check ticket revision format")
		}
	})
	t.Run("A5_area_skills", func(t *testing.T) {
		for name, text := range map[string]string{
			"Engineering criteria": section(brief, "## Engineering criteria", "\n## "),
			"Build":                section(step8, "**Engineering criteria**", "**Execution boundary**"),
		} {
			require(t, name, text, "AGENTS[.]md", "area skills?", "each|every", "protect", "none")
		}
	})
	t.Run("A6_repair_only", func(t *testing.T) {
		rules := section(brief, "Rules:", "-->")
		require(t, "brief rules", rules, "(first|initial|fresh)[^.]*fix[^.]*six sections")
		for _, title := range []string{"Intent", "Authority", "Reality", "Engineering criteria", "Execution boundary", "Evidence"} {
			if strings.Count(brief, "\n## "+title+"\n") != 1 {
				t.Errorf("expected one %s section", title)
			}
		}
		_, repair, _ := strings.Cut(brief, "\n---\n")
		reject(t, "short form", repair, "for a fix ceremony|fix or a repair")
		require(t, "short form", repair, "only", "repair", "first brief", "same|repeat|re-run", "verif", "[.]cthulhu/receipt[.]md", "new (SHA|commit)")
	})
	t.Run("A7_receipt_fields", func(t *testing.T) {
		for _, field := range []string{"Verification skill", "Verify command", "Mode"} {
			if !strings.Contains(briefReceipt, field) || !strings.Contains(receipt, "**"+field+":**") {
				t.Errorf("brief and receipt must both name %q", field)
			}
		}
	})
	t.Run("A8_supervised_builder", func(t *testing.T) {
		for name, text := range map[string]string{"Execution boundary": boundary, "plan": planIntro, "Build": step8} {
			require(t, name, text, "orq2 run[^`]*--role build[^`]*--box")
			reject(t, name, text, "orq2 builder run")
		}
		require(t, "Execution boundary", boundary, "worktree", "(deny|denied|forbid|never|must not|no )[^.]*orq2 deliver")
	})
	t.Run("A9_plan_review", func(t *testing.T) {
		for name, text := range map[string]string{"plan": planIntro, "review rubric": rubricIntro} {
			require(t, name, text, "risks?", "optional (for|with|when[^,;.]*) (a )?(single|one) front|(single|one) front[^.;,]*optional",
				"(required|mandatory) (for|with) (multiple|two or more|more than one|several|≥2|2 or more) fronts?|(multiple|two or more|more than one|several|≥2|2 or more) fronts?[^.;,]*(required|mandatory)")
			reject(t, name, text, "gates the plan with a risk list before building|at the plan gate \\(risks only\\) and at the final")
		}
	})
	t.Run("A10_brownfield", func(t *testing.T) {
		require(t, "rubric rule", section(rubricIntro, "Rule:", "A finding without"), `\bHS\b[^.]*\bBF\b|\bBF\b[^.]*\bHS\b`)
		require(t, "standards", section(rubric, "cite its id (", ")"), "`BF`")
	})
}
