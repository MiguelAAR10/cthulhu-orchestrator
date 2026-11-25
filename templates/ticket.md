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
