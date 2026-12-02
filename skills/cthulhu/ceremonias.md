# Ceremonies · what each one needs, and the ticket layout

Read on demand by `SKILL.md`. The sections each ceremony needs are decided in code (`orq ticket check`); this page repeats them so you know what to cover. **Owner** = the Owner's answer decides it (asked directly in a clear fix, through `grill-with-docs` otherwise, one frontier item per message; without it, through these phases). **Draft** = you write it from the answers and the scouts' facts, with `path:line`, without asking.

**Languages.** Before writing a new ticket, read `idioma` (es or en) in `orq config ver` and write it as `Language: es` (or `en`) under Type and value. The Owner-facing sections are written once, in that language: the `Value:` sentence, Functional requirements, Acceptance criterion and Out of scope. The technical sections stay in English: Non-functional requirements, Implementation criteria, Flow, C4, Trade-offs, ADR, Ceremony, Greenfield or brownfield, Models per role, and the `Class:` and `Type:` words. Never a second translation of a section. Values, identifiers, commands and paths stay in backticks, as written. The page takes its labels from the ticket's `Language:`, never from the config, and the check only validates `es` or `en`: an existing ticket keeps its language when the config changes (changing the line is an edit, so its approval goes stale). A section the ceremony does not need may be left out; one that is present must be filled.

On resume, `orq ticket check tickets/NN.md` lists the sections still missing or empty: cover the first of them in the order below. A section with content is answered and never asked again.

## answer
An answer makes no ticket: `orq ticket check` refuses one with `Ceremony: answer`. Answer from what is on disk (code, `tickets/`, docs) in three lines, product words, in Spanish. A demo: run the acceptance criterion of the last approved ticket with the Owner, step by step. If the answer reveals work to do, it becomes a new message: classify it again.

## fix
Needs: Type and value, Acceptance criterion, Ceremony, Greenfield or brownfield, Status. Everything else is optional.
1. **Owner** · Type and value: what is wrong today and what "right" looks like. Type is `fix` for a defect, `feature` for a small new behaviour.
2. **Owner** · Acceptance criterion: a Given/When/Then (or Dado/Cuando/Entonces) with at least one concrete value (a number, a "quoted string", a `named element`). "It works well" fails the check.
3. **Draft** · Ceremony (with the five criteria; `Risk: none`: a fix with a risk flag, or on greenfield, fails the check), Greenfield or brownfield, Status `draft`.
4. A clear fix asks only what is missing (three questions or fewer) and no architecture, services or stack questions. An open product decision or an unclear "right" → `grill-with-docs`. If a fix criterion breaks, tell the Owner in one line and move to **slice** (the answers stay).

## slice
Needs everything a fix needs, plus: Functional requirements, Non-functional requirements, Implementation criteria, Out of scope, Flow, Trade-offs. A `Risk:` flag (data, money, auth, schema, external, irreversible) adds the ADR.
1. **Owner, through `grill-with-docs`** · Type and value (the story and who gains what, measurable), Functional requirements, Non-functional requirements (with a number), Out of scope, Acceptance criterion.
2. **Draft** · Implementation criteria (asynchrony, parallelism, state on file, red test first, what to reuse), Flow, Trade-offs (at least two options and the decision), ADR when a risk is flagged, Ceremony with its `Risk:` line, Greenfield or brownfield. C4 and Models per role are optional.

## project (greenfield: architecture, services, stack)
Needs everything a slice needs, plus C4 and ADR.
1. **Owner, through `grill-with-docs`** · the slice's sections, then Architecture (who uses it and what it talks to), Services (the fewest pieces that meet the NFRs) and Stack (language, framework, database, hosting). Propose one option for each with its reason; the Owner chooses.
2. **Draft** · C4 with a `Services:` line and a `Stack:` line, each with a real value (`orq ticket check` refuses a project ticket without them or with a placeholder), ADR (the architecture decision), Implementation criteria, Flow, Trade-offs (the stack options weighed), Greenfield or brownfield (`greenfield: <what you read>`).

## Ticket layout
Written by /cthulhu, one answer at a time; the file is the truth, not the conversation. `orq ticket check tickets/NN.md` decides whether it is complete: exit 0 complete, 1 names each missing or empty section, 2 unreadable. Copy the layout below into `tickets/NN.md`, delete the sections the ceremony does not need (one that stays must be filled), and replace every `<placeholder>`; a line that is still a placeholder counts as empty. Keep the `## ` headings exactly as they are. An answer makes no ticket.

**A ticket holds no HTML comment**, not even one of guidance: the Owner approves the whole file and the page shows no comment, so `orq ticket check` fails on each one and names its line. The guidance for each section is here, not in the ticket:

| Section | Needed by | What goes there |
|---|---|---|
| Type and value | fix, slice, project | `Class:` what the Owner's message was; `Type:` fix or feature; `Language:` es or en, the Owner's `idioma`; `Value:` who gains what, measurable, in that language |
| Functional requirements | slice, project · optional in a fix | `- FR1: …` what the product must do, and how it is checked |
| Non-functional requirements | slice, project · optional in a fix | `- NFR1 (attribute): …` with a measurable target |
| Implementation criteria | slice, project · optional in a fix | asynchrony, parallelism, state on file, red test first, what to reuse |
| Flow | slice, project · optional in a fix | numbered steps: who does what |
| C4 | project (with a `Services:` line and a `Stack:` line) · optional in a fix or slice | context, containers, components, with `path:line` when they exist |
| Trade-offs | slice, project · optional in a fix | a table of at least two options, each chosen or rejected |
| ADR | project, and a slice whose Ceremony lists a Risk flag · optional otherwise | `Status:` (proposed, accepted, rejected, deprecated, superseded), `Context:`, `Decision:`, `Consequences:` |
| Out of scope | slice, project · optional in a fix | what this ticket does not do, in one line |
| Acceptance criterion | fix, slice, project | a Given/When/Then (or Dado/Cuando/Entonces) with one concrete value: a number, a "quoted string" or a `named element` |
| Ceremony | fix, slice, project | `<fix\|slice\|project>: <why>`; `Risk:` is optional: none, or any of data, money, auth, schema, external, irreversible (fix criterion 5) |
| Greenfield or brownfield | fix, slice, project | `<greenfield\|brownfield>: <the files read that decide it>` |
| Models per role | optional in every ceremony | a suggestion the Owner may ignore: only models `orq modelos` lists as available for the role; `none · <why>` when a role is not needed |
| Status | fix, slice, project | `draft`. Only after the Owner's literal "aprobado", the whole section becomes three lines: `approved`, `Approved by: <approver>, <YYYY-MM-DD>` and `Approved revision: <revision>`, as `orq ticket check` printed them for the draft read back (SKILL.md step 8). The revision leaves this section out, so an approved one holds nothing else, and any other edit makes the approval stale. |

The layout is `templates/ticket.md` of the harness, verbatim.

````markdown
# Ticket NN · <short title in English>

## Type and value
Class: <idea|change|complaint|demo: what the Owner's message was>
Type: <fix|feature: what the work is>
Language: <es|en: the Owner's language, `idioma` in orq config ver>
Value: <who gains what, measurable: "the Owner sees X in one command instead of Y">

## Functional requirements
- <FR1: what the product must do, and how it is checked>

## Non-functional requirements
- <NFR1 (attribute): a measurable target, e.g. "under 300 ms with 5,000 rows">

## Implementation criteria
- <asynchrony, parallelism, state on file, red test first, what to reuse>

## Flow
1. <step: who does what>

## C4
- <Context: who uses it and what it talks to>
- <Container: which services or binaries, with path:line when it exists>
- <Component: which functions or modules change, with path:line>

## Trade-offs
| Option | For | Against | Decision |
|---|---|---|---|
| <option> | <for> | <against> | <chosen or rejected> |

## ADR
Status: <proposed|accepted|rejected|deprecated|superseded>
Context: <why a decision is needed now>
Decision: <what is decided>
Consequences: <what gets easier, what gets harder, how to revert>

## Out of scope
<what this ticket does not do, in one line>

## Acceptance criterion
<Given real data, when an action, then an observable result>

## Ceremony
<fix|slice|project>: <why; for fix, the five fix criteria hold>
Risk: <none|data, money, auth, schema, external, irreversible>

## Greenfield or brownfield
<greenfield|brownfield>: <the files read that decide it>

## Models per role
- plan: <model> · <why>
- build: <model> · <why>
- scout: <model> · <why>
- review: <model> · <why>

## Status
<draft|approved>
````
