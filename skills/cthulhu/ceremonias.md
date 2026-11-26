# Ceremonies · what each one needs, and the ticket layout

Read on demand by `SKILL.md`. The sections each ceremony needs are decided in code (`orq ticket check`); this page repeats them so you know what to cover. **Owner** = the Owner's answer decides it (asked directly in a clear fix, through `grill-with-docs` otherwise, one frontier item per message; without it, through these phases). **Draft** = you write it in English from the answers and the scouts' facts, with `path:line`, without asking. A section the ceremony does not need may be left out; one that is present must be filled.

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
Copy this into `tickets/NN.md`, delete the sections the ceremony does not need, and replace every `<placeholder>`; a line that is still a placeholder counts as empty. It is `templates/ticket.md` of the harness, verbatim.

````markdown
# Ticket NN · <short title in English>

<!--
Written by /cthulhu, one answer at a time; the file is the truth, not the conversation.
`orq ticket check tickets/NN.md` decides whether it is complete: exit 0 complete, 1 names each
missing or empty section, 2 unreadable. Each section says which ceremonies need it. A section a
ceremony does not need may be deleted; one that stays must be filled. Replace every <placeholder>;
a line that is still a placeholder counts as empty. Keep the `## ` headings exactly as they are.
An answer makes no ticket.
-->

## Type and value
<!-- needed by: fix, slice, project -->
Class: <idea|change|complaint|demo: what the Owner's message was>
Type: <fix|feature: what the work is>
Value: <who gains what, measurable: "the Owner sees X in one command instead of Y">

## Functional requirements
<!-- needed by: slice, project · optional in a fix -->
- <FR1: what the product must do, and how it is checked>

## Non-functional requirements
<!-- needed by: slice, project · optional in a fix -->
- <NFR1 (attribute): a measurable target, e.g. "under 300 ms with 5,000 rows">

## Implementation criteria
<!-- needed by: slice, project · optional in a fix -->
- <asynchrony, parallelism, state on file, red test first, what to reuse>

## Flow
<!-- needed by: slice, project · optional in a fix -->
1. <step: who does what>

## C4
<!-- needed by: project (with a "Services:" line and a "Stack:" line) · optional in a fix or slice -->
- <Context: who uses it and what it talks to>
- <Container: which services or binaries, with path:line when it exists>
- <Component: which functions or modules change, with path:line>

## Trade-offs
<!-- needed by: slice, project · optional in a fix -->
| Option | For | Against | Decision |
|---|---|---|---|
| <option> | <for> | <against> | <chosen or rejected> |

## ADR
<!-- needed by: project, and a slice whose Ceremony lists a Risk flag · optional otherwise -->
Status: <proposed|accepted|rejected|deprecated|superseded>
Context: <why a decision is needed now>
Decision: <what is decided>
Consequences: <what gets easier, what gets harder, how to revert>

## Out of scope
<!-- needed by: slice, project · optional in a fix -->
<what this ticket does not do, in one line>

## Acceptance criterion
<!-- needed by: fix, slice, project · a Given/When/Then (or Dado/Cuando/Entonces) with one concrete value: a number, a "quoted string" or a `named element` -->
<Given real data, when an action, then an observable result>

## Ceremony
<!-- needed by: fix, slice, project · Risk is optional: none, or any of data, money, auth, schema, external, irreversible (fix criterion 5) -->
<fix|slice|project>: <why; for fix, the five fix criteria hold>
Risk: <none|data, money, auth, schema, external, irreversible>

## Greenfield or brownfield
<!-- needed by: fix, slice, project -->
<greenfield|brownfield>: <the files read that decide it>

## Models per role
<!-- optional in every ceremony: a suggestion the Owner may ignore. When present, only models `orq modelos` lists as available for that role; "none · <why>" when a role is not needed. -->
- plan: <model> · <why>
- build: <model> · <why>
- scout: <model> · <why>
- review: <model> · <why>

## Status
<!-- needed by: fix, slice, project · only after the Owner's literal "aprobado": replace this whole section, this comment included, with three lines: approved, "Approved by: <approver>, <YYYY-MM-DD>" and "Approved revision: <revision>", both as `orq ticket check` printed them for the draft read back. This section is left out of the revision, so an approved one holds nothing else (a comment fails too), and any other edit makes the approval stale. `--ready` proves the ticket has not changed since approval and the approver's name matches the Owner; it does not prove who wrote the approval, which rests on the skill's rule: only the Owner's literal "aprobado" in this session. -->
<draft|approved>
````
