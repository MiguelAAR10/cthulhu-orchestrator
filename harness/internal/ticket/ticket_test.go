package ticket

import (
	"fmt"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

func TestBusinessEvidenceLiteralBody(t *testing.T) {
	const heading = "## Acceptance criterion\n"
	const declaration = "Business-Evidence: FR1"
	const list = "- ```\n  make ci\n  ```\n\n"
	const numbered = "1. ```\n   make ci\n   ```\n\n"
	const tilde = "- ~~~\n  make ci\n  ~~~\n\n"
	for _, tc := range []struct {
		name, body, id string
		badLine        int
	}{
		{"inline code", "```make ci``` must be green.\n" + declaration + "\n```make ci``` output is attached.", "FR1", 0},
		{"indented four spaces", "    ```\n" + declaration + "\n    ```", "FR1", 0},
		{"bullet lists", list + declaration + "\n\n" + list, "FR1", 0},
		{"numbered lists", numbered + declaration + "\n\n" + numbered, "FR1", 0},
		{"tilde lists", tilde + declaration + "\n\n" + tilde, "FR1", 0},
		{"list then ordinary fence", list + declaration + "\n\n```\nmake test\n```", "FR1", 0},
		{"bold between lists", list + "- **Business-Evidence**: FR1\n\n" + list, "", 6},
		{"single list", list + declaration, "FR1", 0},
		{"raw HTML", "<div>\n```\n" + declaration + "\n```\n</div>", "FR1", 0},
		{"HTML attribute", "<span aria-label=\"" + declaration + "\">Example</span>", "", 2},
		{"backtick example", "```text\n> " + declaration + "\n```", "", 3},
		{"tilde example", "~~~text\n`" + declaration + "`\n~~~", "", 3},
		{"literal line between markers", "```text\n" + declaration + "\n```", "FR1", 0},
		{"repeated token in fence after declaration", declaration + "\n~~~\n- " + declaration + "\n~~~", "", 4},
		{"unclosed marker with raw line", "```txt\n" + declaration, "FR1", 0},
		{"unclosed marker with decorated line", "~~~\n- " + declaration, "", 3},
		{"inline code quotes the token", "Use `" + declaration + "`.", "", 2},
		{"closed comment", "<!-- " + declaration + " -->", "", 2},
		{"unclosed comment", "<!-- " + declaration, "", 2},
		{"comment with another occurrence", declaration + "\n<!--\n~~~\n- " + declaration + "\n-->", "", 5},
		{"token-free Markdown", "~~~txt\nAn example mentions FR1.", "", 0},
		{"status excluded", "Given an example.\n## Status\n" + declaration, "", 0},
		{"CRLF normalization", "Given an example.\r\n" + declaration + " \t\r\n", "FR1", 0},
		{"retained CR on declaration", declaration + "\r\r\nGiven an example.", "", 2},
		{"retained CR before trailing space", declaration + "\r \t\nGiven an example.", "", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			id, err := BusinessEvidence(heading + tc.body)
			if tc.badLine != 0 {
				want := fmt.Sprintf("line %d: expected exactly one Business-Evidence: <ID> under ## Acceptance criterion", tc.badLine)
				if id != "" || err == nil || err.Error() != want {
					t.Fatalf("got (%q, %v), want (%q, %q)", id, err, "", want)
				}
			} else if id != tc.id || err != nil {
				t.Fatalf("got (%q, %v), want (%q, nil)", id, err, tc.id)
			}
		})
	}
}

func FuzzBusinessEvidenceTokenNeverAbsent(f *testing.F) {
	const token = "Business-Evidence"
	for _, seed := range []string{
		"## Acceptance criterion\n" + token + ": FR1",
		"## Acceptance criterion\n```\n- " + token + ": FR1\n```",
		"## Acceptance criterion\n<!-- " + token + " -->",
		"## Acceptance criterion\n<!--\n- " + token,
		"## Status\n" + token + ": FR1",
		"ñ" + token + "2",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, text string) {
		body := RevisionBody(text)
		for offset := 0; ; {
			index := strings.Index(body[offset:], token)
			if index < 0 {
				return
			}
			start := offset + index
			offset = start + len(token)
			left, _ := utf8.DecodeLastRuneInString(body[:start])
			right, _ := utf8.DecodeRuneInString(body[offset:])
			if unicode.IsLetter(left) || unicode.IsDigit(left) || unicode.IsLetter(right) || unicode.IsDigit(right) {
				continue
			}
			if id, err := BusinessEvidence(text); id == "" && err == nil {
				t.Fatalf("reserved token at byte %d of the approved body was treated as absent: %q", start, body)
			}
			return
		}
	})
}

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
Approved by: Miguel on 2026-11-24 10:05
Approved revision: REV
`

// aprobada is variante with its real revision.
func aprobada() string { return strings.Replace(variante, "REV", Revision(variante), 1) }

func TestVariantes(t *testing.T) {
	r := Check(aprobada(), Opciones{Modelos: todos, Owner: "Miguel"})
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
	Check(variante, Opciones{Modelos: cat})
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
	r := Check("## Notes\nType: fix\n## Random\nstuff\n", Opciones{Modelos: todos})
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

// The revision leaves the Status section out, so approving does not change it; any other edit does.
func TestRevision(t *testing.T) {
	base := "# T\n\n## Type and value\nType: fix\n\n## Status\ndraft\n"
	r := Revision(base)
	if len(r) != 64 || strings.Trim(r, "0123456789abcdef") != "" {
		t.Fatalf("revision %q is not a sha256 in hex", r)
	}
	if got := Revision(strings.Replace(base, "draft", "approved\nApproved by: Miguel, 2026-11-26\nApproved revision: "+r, 1)); got != r {
		t.Errorf("the approval block changed the revision")
	}
	if got := Revision(strings.Replace(base, "## Status", "## 14. Status", 1)); got != r {
		t.Errorf("a numbered Status heading is still the Status section")
	}
	for nombre, otro := range map[string]string{
		"edit":           strings.Replace(base, "fix", "feature", 1),
		"title":          strings.Replace(base, "# T", "# U", 1),
		"status in code": strings.Replace(base, "## Status", "```\n## Status\n```\n## Status", 1),
	} {
		if Revision(otro) == r {
			t.Errorf("%s did not change the revision", nombre)
		}
	}
}

// Rutas are the backticked paths of the Acceptance criterion and the Flow, without a :line suffix.
func TestRutas(t *testing.T) {
	texto := "## Flow\n1. Read `internal/cli/ticket.go:24` and `go.mod`.\n2. Run `orq ticket check x.md`.\n" +
		"## Acceptance criterion\nGiven `docs/a.md`, when `https://x.io/a.md`, then `runStatus` and `## Flow`.\n" +
		"## Out of scope\n`docs/fuera.md`\n"
	got := strings.Join(Rutas(texto), " ")
	if got != "docs/a.md internal/cli/ticket.go go.mod" {
		t.Fatalf("rutas %q", got)
	}
}

func TestBusinessEvidenceRetainedCRHeading(t *testing.T) {
	id, err := BusinessEvidence("## Acceptance criterion\r\r\nBusiness-Evidence: FR1\r\n")
	const want = "line 2: expected exactly one Business-Evidence: <ID> under ## Acceptance criterion"
	if id != "" || err == nil || err.Error() != want {
		t.Fatalf("got (%q, %v), want (%q, %q)", id, err, "", want)
	}
}
