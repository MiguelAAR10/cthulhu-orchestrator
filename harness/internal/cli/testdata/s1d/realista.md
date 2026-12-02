# Ticket 02 · orq status lists the tickets waiting for the Owner

## Type and value
<!-- needed by: fix, slice, project -->
Type: feature
Value: the Owner sees in one command which tickets wait for their "aprobado", so no approved idea sits unnoticed for a day (today the Owner asks the agent, which reads every file by hand).

## Functional requirements
<!-- needed by: slice, project · optional in a fix -->
- FR1: `orq status` prints one line per `tickets/NN.md` whose status is draft, oldest first, with its title and age.
- FR2: a ticket that fails `orq ticket check` is listed with "incomplete" and the first missing section.
- FR3: no `tickets/` folder prints "tickets: none".

## Non-functional requirements
<!-- needed by: slice, project · optional in a fix -->
- NFR1 (performance): 100 tickets add under 50 ms to `orq status` on the dev machine.
- NFR2 (no Herdr): works in a plain Claude Code terminal; reads only files.

## Implementation criteria
<!-- needed by: slice, project · optional in a fix -->
- Reuse `internal/ticket` (Parse and Check); no second parser.
- Red test first: `internal/cli/status_tickets_test.go` with three tickets (draft, approved, incomplete).
- Standard library only; read-only, no lock.

## Flow
<!-- needed by: slice, project · optional in a fix -->
1. The Owner runs `orq status`.
2. orq lists `tickets/*.md` in the project root and runs the ticket check on each one.
3. Drafts and incomplete tickets are printed oldest first; approved ones are counted.
4. The Owner says "aprobado" on the oldest one in /cthulhu.

## C4
<!-- needed by: project (with a "Services:" line and a "Stack:" line) · optional in a fix or slice -->
- Context: Owner → orq CLI → project files.
- Container: orq (Go, one binary) reads `tickets/NN.md` in the target repository.
- Component: `runStatus` (internal/cli/cli.go:395) calls `ticket.Check` (internal/ticket/ticket.go:170).

## Trade-offs
<!-- needed by: slice, project · optional in a fix -->
| Option | For | Against | Decision |
|---|---|---|---|
| Read the files on every status | always true, no state | reads N files | chosen |
| Keep an index in .orq | faster with thousands | a second truth that drifts | rejected |

## ADR
<!-- needed by: project, and a slice whose Ceremony lists a Risk flag · optional otherwise -->
Status: accepted
Context: approved tickets live as files (ADR-02) and nothing shows which ones wait for the Owner.
Decision: `orq status` reads `tickets/*.md` on every call and reuses the ticket check; no index.
Consequences: status gets one more section; past about 1,000 tickets an index may be needed.

## Out of scope
<!-- needed by: slice, project · optional in a fix -->
Approving from the status command, tickets in other repositories, notifications.

## Acceptance criterion
<!-- needed by: fix, slice, project · a Given/When/Then (or Dado/Cuando/Entonces) with one concrete value: a number, a "quoted string" or a `named element` -->
Given tickets 01 (approved), 02 (draft, 2 days old) and 03 (draft, missing Flow), when the Owner runs `orq status`, then it shows 02 and 03 in that order, 03 marked "incomplete: Flow", and "1 approved".

## Ceremony
<!-- needed by: fix, slice, project · Risk is optional: none, or any of data, money, auth, schema, external, irreversible (fix criterion 5) -->
slice: two layers change (status output and the ticket package) and a performance target exists, so it fails fix criterion 3 (three files or fewer).

## Greenfield or brownfield
<!-- needed by: fix, slice, project -->
brownfield: harness/go.mod, harness/internal/cli/cli.go and docs/harness-v2/ exist.

## Models per role
<!-- optional in every ceremony: a suggestion the Owner may ignore. When present, only models `orq modelos` lists as available for that role; "none · <why>" when a role is not needed. -->
- plan: fable · plans only
- build: opus · builds every slice
- scout: haiku · cheap, read-only
- review: grok · read-only reviewer

## Status
<!-- needed by: fix, slice, project · only after the Owner's literal "aprobado": replace this whole section, this comment included, with three lines: approved, "Approved by: <approver>, <YYYY-MM-DD>" and "Approved revision: <revision>", both as `orq ticket check` printed them for the draft read back. This section is left out of the revision, so an approved one holds nothing else (a comment fails too), and any other edit makes the approval stale. `--ready` proves the ticket has not changed since approval and the approver's name matches the Owner; it does not prove who wrote the approval, which rests on the skill's rule: only the Owner's literal "aprobado" in this session. -->
draft
