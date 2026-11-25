package ticket

import (
	"strings"
	"testing"
)

// todos accepts every model name: these tests are about the format, not the catalog.
func todos(string, string) (bool, error) { return false, nil }

// variante writes the format the way a person might: numbered headings, aliases, bold labels,
// ### subfields, a table of models.
const variante = `# Ticket 07 · something

Intro text before the first section is not a section.

## 1. Type & value
- **Type:** fix
- **Value:** the Owner stops retyping the context every session.

## Functional requirements (FR)
FR1: one thing.

## NFR
NFR1: under 1 s.

## Implementation criteria
Red test first.

## Flow
` + "```mermaid\nflowchart LR\n  A --> B\n```" + `

## Architecture (C4)
Context: Owner → CLI.

## Tradeoffs
A over B because it is cheaper.

## ADR-03 · Files over messages
### Status
Accepted
### Context
Messages get lost.
### Decision
Files.
### Consequences
Herdr is optional.

## Out of scope
Nothing else.

## Acceptance criteria
Given the note "x", when y, then z.

## Ceremony
**Ceremony:** fix — one file, criteria 1-5 hold.

## Greenfield or brownfield
Brownfield (go.mod exists).

## Models per role
| Role | Model | Why |
|---|---|---|
| plan | Claude Opus | plans the fix |
| build | opus | builds |
| scout | none | no scouts in a fix |
| review | sonnet (fresh session) | reviews |

## Status
Status: approved
Approved by: Owner on 2026-11-24 10:05
`

func TestVariantes(t *testing.T) {
	r := Check(variante, todos)
	if !r.Completo() {
		t.Fatalf("%v", r.Hallazgos)
	}
	if r.Estado != "approved" || r.Ceremonia != "fix" {
		t.Fatalf("estado %q ceremonia %q", r.Estado, r.Ceremonia)
	}
}

// The model check gets the words before the reason, first known one decides.
func TestModeloPrimeraPalabraConocida(t *testing.T) {
	var vistos []string
	cat := func(n, rol string) (bool, error) {
		vistos = append(vistos, rol+"="+n)
		return !strings.EqualFold(n, "opus") && !strings.EqualFold(n, "sonnet"), nil
	}
	Check(variante, cat)
	got := strings.Join(vistos, " ")
	for _, w := range []string{"plan=Claude", "plan=Opus", "build=opus", "review=sonnet"} {
		if !strings.Contains(got, w) {
			t.Errorf("asked %q, missing %s", got, w)
		}
	}
	if strings.Contains(got, "fresh") || strings.Contains(got, "plans") || strings.Contains(got, "scout=") {
		t.Errorf("asked about reason words or none: %q", got)
	}
}

// Without a readable ceremony only the floor every ticket needs (a fix's sections) is asked.
func TestSeccionesFueraDelFormatoNoCuentan(t *testing.T) {
	r := Check("## Notes\nType: fix\n## Random\nstuff\n", todos)
	var got []string
	for _, h := range r.Hallazgos {
		if !strings.HasPrefix(h.Problema, "missing") {
			t.Errorf("%v", h)
		}
		got = append(got, h.Seccion)
	}
	if want := "Type and value|Acceptance criterion|Ceremony|Greenfield or brownfield|Status"; strings.Join(got, "|") != want {
		t.Fatalf("findings %q", got)
	}
}

func TestTodoYTBDSonVacios(t *testing.T) {
	for _, l := range []string{"TODO", "- TBD", "<x>", "1. <step>", "| <a> | <b> |", "**:**"} {
		if !vacio(l) {
			t.Errorf("%q is not empty", l)
		}
	}
	for _, l := range []string{"1. open the page", "- x", "Given 3 rows"} {
		if vacio(l) {
			t.Errorf("%q is empty", l)
		}
	}
}
