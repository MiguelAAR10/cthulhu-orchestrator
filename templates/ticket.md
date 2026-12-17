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
- <Services: the fewest services that meet the NFRs, each named (project: written as a `Services:` line)>
- <Stack: language, framework, database, hosting (project: written as a `Stack:` line)>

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
<For a critical rule, write exactly `Business-Evidence: FR1` on its own line in a two-digit ticket. The token is reserved for that declaration throughout the approved body. Use the ID from the trusted business.json. Omit this line otherwise. The verifying agent examines variants and apparent omissions even alongside a valid declaration, judges sufficiency, and objects if needed.>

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
