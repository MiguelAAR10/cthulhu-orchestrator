# Ceremonies · phases and ticket layout

Read on demand by `SKILL.md`. Each ceremony lists its phases in order. **Ask** = one question to the Owner, in Spanish, one per message; the answer goes into the named section at once. **Draft** = you write it in English from the answers and the scouts' facts, with `path:line`, without asking.

On resume, `orq ticket check tickets/NN.md` lists the sections still missing or empty: the next phase is the first of them in this order. A section with content is answered and never asked again.

## answer
No ticket. Answer from what is on disk (code, `tickets/`, docs) in three lines, product words, in Spanish. A demo: run the acceptance criterion of the last approved ticket with the Owner, step by step. If the answer reveals work to do, it becomes a new message: classify it again.

## fix (three questions or fewer)
1. **Ask** · Type and value: what is wrong today and what "right" looks like, as one given/when/then with real data. Type is `fix` for a defect, `feature` for a small new behaviour.
2. **Ask** · Out of scope: what must not change. Skip it when the answer to 1 already says it.
3. **Ask** (only if 1 left it open) · Acceptance criterion: how the Owner will check it, two steps or fewer.
4. **Draft** · Functional requirements (one or two), Non-functional requirements (at least "no other behaviour changes"), Implementation criteria (red test first, the three files or fewer), Flow, C4 (only the component that changes, with `path:line`), Trade-offs (fix in place vs. the alternative), ADR (short; `Status: accepted` once approved), Greenfield or brownfield, Models per role.
5. No architecture, services or stack questions. If a fix criterion breaks while drafting, tell the Owner in one line and move to **slice** (the answers stay).

## slice
1. **Ask** · Type and value: the story ("Como … quiero … para …") and who gains what, measurable.
2. **Ask** · Functional requirements: what it must do; offer the scouts' facts as options.
3. **Ask** · Non-functional requirements: speed, volume, accessibility, cost, privacy, with a number.
4. **Ask** · Out of scope.
5. **Ask** · Acceptance criterion: given/when/then with real data, and a demo of three steps or fewer the Owner runs alone.
6. **Ask** (when the scouts flagged it) · the missing piece the Owner does not know about: personal or health data, money, failure modes, external accounts, how they will test it.
7. **Draft** · Implementation criteria (asynchrony, parallelism, state on file, red test first, what to reuse), Flow, C4 (context, containers, components with `path:line`), Trade-offs (at least two options and the decision), ADR, Greenfield or brownfield, Models per role.

## project (greenfield: architecture, services, stack)
1–6. The **slice** phases, in the same order.
7. **Ask** · Architecture: who uses it and what it talks to (people, other systems, accounts). Offer one simple option first.
8. **Ask** · Services: which pieces run (one app, an API and a database, a worker…). Propose the fewest that meet the NFRs.
9. **Ask** · Stack: language, framework, database, hosting. Propose one with its reason (what the Owner already uses, what the NFRs need); the Owner chooses.
10. **Draft** · C4 with a `Services:` line and a `Stack:` line (`orq ticket check` refuses a project ticket without them), Implementation criteria, Flow, Trade-offs (the stack options weighed), ADR (the architecture decision), Greenfield or brownfield (`greenfield: <what you read>`), Models per role.

## Ticket layout
Copy this into `tickets/NN.md` and replace every `<placeholder>`; a line that is still a placeholder counts as empty. It is `templates/ticket.md` of the harness, verbatim.

````markdown
# Ticket NN · <short title in English>

<!--
Written by /cthulhu, one answer at a time; the file is the truth, not the conversation.
`orq ticket check tickets/NN.md` decides whether it is complete: exit 0 complete, 1 names each
missing or empty section, 2 unreadable. Replace every <placeholder>; a line that is still a
placeholder counts as empty. Keep the `## ` headings exactly as they are.
-->

## Type and value
Type: <fix|feature>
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
<!-- Ceremony project (greenfield): also a "Services:" line and a "Stack:" line. -->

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
<answer|fix|slice|project>: <why; for fix, the five fix criteria hold>

## Greenfield or brownfield
<greenfield|brownfield>: <the files read that decide it>

## Models per role
- plan: <model> · <why>
- build: <model> · <why>
- scout: <model> · <why>
- review: <model> · <why>
<!-- Only models `orq modelos` lists as available for that role; "none · <why>" when a role is not needed. -->

## Status
<draft|approved>
<!-- On "aprobado": approved, plus the line "Approved by: <who>, <YYYY-MM-DD>". -->
````
