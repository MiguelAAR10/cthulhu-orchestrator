# Ticket 10 · One board shows every ticket of a product

## Owner summary
Título: Un tablero con todos los tickets
Qué cambia: Una sola página muestra todos los tickets del producto en columnas, desde la idea hasta terminado. Cada tarjeta lleva nombre, valor, tamaño, tiempo, % de avance y modelos, y abre la página del ticket.
Para quién: Para ti, que conduces el producto: ves en 10 segundos qué te toca, qué se construye y qué ya está hecho.
Cómo lo pruebas: Generas el tablero de AIRI: el ticket «nombre del asistente» aparece en «Te toca». Lo apruebas, lo vuelves a generar y pasa a «Construye».
Qué queda fuera: Mover tarjetas a mano, varios productos en un tablero y tableros en internet.
Qué decides: «aprobado 10», después de que el ticket 09 esté integrado.
Respuesta: aprobado 10
Cómo funciona:
1. Cthulhu lee todos los tickets del producto.
2. Ve en qué paso está cada uno con los registros que ya existen.
3. Llena la plantilla del tablero, sin IA.
4. Cada tarjeta abre la página de su ticket.
Cómo lo desarrollamos:
1. Pruebas rojas primero: tres tickets en pasos distintos caen en su columna.
2. Opus construye el tablero con la misma plantilla del ticket 09.
3. Grok revisa contra este ticket.
4. Tú abres el tablero de AIRI y haces el merge.
Datos: Tamaño S · Tiempo estimado 1 día · Construye Opus · Revisa Grok

## Type and value
Class: change
Type: feature
Language: es
Value: Miguel conduce el producto desde un solo lugar: ve todos los tickets por paso, qué le toca decidir, cuánto falta y quién trabaja en cada uno, y abre cualquiera en un clic. Hoy no hay tablero y pregunta a los agentes en qué va cada cosa.

## Functional requirements
- FR1: `orq2 tablero` escribe una página con todos los tickets del producto en columnas: Ticket, Te toca, Construye, Revisión, Pruebas tú, Hecho.
- FR2: Cada tarjeta muestra el nombre con el producto delante, la línea de valor, el tamaño, el tiempo estimado y el real (desde el «aprobado» hasta el merge), el % de avance (paso actual de 8) y quién construye y quién revisa.
- FR3: Cada tarjeta abre la página del ticket que genera el ticket 09.
- FR4: Arriba, una franja «Te toca» con los tickets que esperan tu decisión.
- FR5: El tablero se regenera cada vez que se genera la página de un ticket, y vive siempre en el mismo lugar.

## Non-functional requirements
- NFR1 (determinism, cost): same Go template kit as ticket 09; no model call; 0 tokens per board.
- NFR2 (local): one self-contained HTML file, no network; same Courier New look and product colour as ticket 09.
- NFR3 (compatibility): tickets without an Owner summary (01–08 of Cthulhu) still show, with their title and step.

## Implementation criteria
- Depends on ticket 09 merged: it reuses its template kit, product config, step rule and output folder.
- Red test first in `harness/internal/ticket`: three fixture tickets (draft, approved with `exam.sha256`, with `recap-slice.md`) land in Te toca, Construye and Hecho.
- Output `docs/tickets/index.html`; `orq2 ticket canvas` rewrites it after each page.
- Real time from the `aprobado` commit to the merge commit, as `recap-slice.md` already measures; blank until merged.
- Reuse only: no new package outside `ticket` and `cli`; no server, no database.

## Flow
1. The Owner or /cthulhu runs `orq2 tablero` (or it runs after `orq2 ticket canvas`).
2. It reads `tickets/*.md` and `docs/deliveries/*/` and writes `docs/tickets/index.html`.
3. The Owner opens it, sees «Te toca», clicks a card and decides.

## Trade-offs
| Option | For | Against | Decision |
|---|---|---|---|
| Generated board from the tickets and delivery records | 0 tokens, always true to git | Read-only | chosen |
| A web app or a kanban service | Drag and drop | New infrastructure, a second source of truth | rejected |
| Extend Mission Control TUI | Already exists | Terminal only, not the visual the Owner asked for | rejected |

## Out of scope
No se mueven tarjetas a mano, no se juntan varios productos en un tablero, no se publica en internet, no hay otros avisos.

## Acceptance criterion
Dado el repo de AIRI con `tickets/01-nombre-del-asistente.md` en borrador y el ticket 09 integrado,
cuando se corre `orq2 tablero`,
entonces sale con código `0`, se escribe `docs/tickets/index.html`, la tarjeta «AIRI · nombre del asistente» está en «Te toca» y en la franja de arriba con 50 % de avance, tamaño, tiempo estimado y modelos, y al hacer clic abre `docs/tickets/01-nombre-del-asistente.html`.

## Ceremony
slice: one board the Owner sees, built on ticket 09's template. Raised by the Owner 12/12 («tenemos que tener un tablero»).
Risk: none

## Greenfield or brownfield
brownfield: `harness/internal/ticket/canvas.go`, `harness/internal/cli/canvas.go` and `docs/deliveries/` exist and were read; ticket 09 provides the template kit.

## Models per role
- plan: none · one front; the ticket is the contract
- build: claude/opus · Go and template, red test first
- scout: none · the code was read for this ticket
- review: grok/grok-build · another vendor, read-only, against this ticket

## Status
draft
