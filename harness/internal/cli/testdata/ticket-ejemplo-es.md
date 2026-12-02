# Ticket 02 · orq status lista los tickets que esperan al Owner

## Type and value
Class: idea
Type: feature
Language: es
Value: el Owner ve con un solo comando qué tickets esperan su «aprobado», para que ninguna idea se quede un día sin que nadie la mire (hoy se lo pregunta al agente, que lee cada archivo a mano).

## Functional requirements
- FR1: con `orq status` ves una línea por cada `tickets/NN.md` en borrador, el más antiguo primero, con su título y su edad.
- FR2: un ticket que no pasa `orq ticket check` aparece marcado "incomplete", con la primera sección que le falta.
- FR3: si no hay carpeta `tickets/`, ves "tickets: none".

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
Aprobar desde el comando de estado, los tickets de otros repositorios y las notificaciones.

## Acceptance criterion
Dado que existen los tickets 01 (aprobado), 02 (borrador, de hace 2 días) y 03 (borrador, sin la sección `Flow`), cuando el Owner ejecuta `orq status`, entonces ve el 02 y el 03 en ese orden, el 03 marcado "incomplete: Flow", y la línea "1 approved".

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
draft
