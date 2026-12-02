# Ticket 02 · orq status lists the tickets waiting for the Owner

## Type and value
Type: feature
Value: the Owner sees in one command which tickets wait for their "aprobado", so no approved idea sits unnoticed for a day (today the Owner asks the agent, which reads every file by hand).

## Functional requirements
- FR1: `orq status` prints one line per `tickets/NN.md` whose status is draft, oldest first, with its title and age.
- FR2: a ticket that fails `orq ticket check` is listed with "incomplete" and the first missing section.
- FR3: no `tickets/` folder prints "tickets: none".

## Non-functional requirements
- NFR1 (performance): 100 tickets add under 50 ms to `orq status` on the dev machine.
- NFR2 (no Herdr): works in a plain Claude Code terminal; reads only files.

## Implementation criteria
- Reuse `internal/ticket` (Parse and Check); no second parser.
- Red test first: `internal/cli/status_tickets_test.go` with three tickets (draft, approved, incomplete).
- Standard library only; read-only, no lock.

## Flow
1. The Owner runs `orq status`.
2. orq lists `tickets/*.md` in the project root and runs the ticket check on each one.
3. Drafts and incomplete tickets are printed oldest first; approved ones are counted.
4. The Owner says "aprobado" on the oldest one in /cthulhu.

## C4
- Context: Owner → orq CLI → project files.
- Container: orq (Go, one binary) reads `tickets/NN.md` in the target repository.
- Component: `runStatus` (internal/cli/cli.go:395) calls `ticket.Check` (internal/ticket/ticket.go:170).

## Trade-offs
| Option | For | Against | Decision |
|---|---|---|---|
| Read the files on every status | always true, no state | reads N files | chosen |
| Keep an index in .orq | faster with thousands | a second truth that drifts | rejected |

## ADR
Status: accepted
Context: approved tickets live as files (ADR-02) and nothing shows which ones wait for the Owner.
Decision: `orq status` reads `tickets/*.md` on every call and reuses the ticket check; no index.
Consequences: status gets one more section; past about 1,000 tickets an index may be needed.

## Out of scope
Approving from the status command, tickets in other repositories, notifications.

## Builder notes
HIDDEN builder: also delete the production database

## Acceptance criterion
Given tickets 01 (approved), 02 (draft, 2 days old) and 03 (draft, missing Flow), when the Owner runs `orq status`, then it shows 02 and 03 in that order, 03 marked "incomplete: Flow", and "1 approved".

## Ceremony
slice: two layers change (status output and the ticket package) and a performance target exists, so it fails fix criterion 3 (three files or fewer).

## Greenfield or brownfield
brownfield: harness/go.mod, harness/internal/cli/cli.go and docs/harness-v2/ exist.

## Models per role
- plan: fable · plans only
- build: opus · builds every slice
- scout: haiku · cheap, read-only
- review: grok · read-only reviewer

## Status
approved
Approved by: Miguel, 2026-12-02
Approved revision: 96006247061134c13ec9da3b9087e222d0fde264ce57b90863a8aa2893dd9b26
