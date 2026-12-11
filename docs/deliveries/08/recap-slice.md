# Recap · CI sin carrera en las pruebas · `d9577b8`

## 1. What changed
Ahora el mantenimiento automático de git, que antes quedaba vivo después de cada llamada del producto y borraba carpetas mientras las pruebas las limpiaban, termina dentro de la propia llamada. Un CI rojo vuelve a significar un defecto real y ya no hay que reintentarlo a mano. El cambio de producto es una sola línea de configuración.

## 2. Value delivered
- **For Miguel:** deja de reintentar el CI a mano. Antes del cambio, 14 de 30 ejecuciones del CI fallaban por esta causa, y una entrega necesitó 7 intentos.
- **Measured by:** el bloque de aceptación D0–D6 del ticket; resultado: los 15 valores esperados coincidieron, y el CI de GitHub salió verde al primer intento en las dos cabezas (`af4d337`: runs 48609175803 push y 48609265627 pull_request; `d9577b8`: 48615702486 push y 48615716322 pull_request; todos intento 1).

## 3. Patterns used and why
- **Esperar lo que se lanza:** ninguna llamada deja un proceso vivo después de volver, así se elimina la carrera de raíz.
- **No debilitar las pruebas:** no se quitó, saltó ni reintentó ninguna prueba; el arreglo está en el producto.
- **Prueba roja primero:** una prueba que falla sobre el código viejo demuestra el problema antes del arreglo.

## 4. How we know it works
- 15 de 15 valores del bloque en un clon limpio con Git 2.56.1; el CI del constructor salió con código 0.
- Independent review: aceptada (Grok de xAI, independiente del constructor Opus; revisión estática, no ejecutó nada); blocking findings: ninguno.

## 5. Risks left
- El costo del mantenimiento en primer plano no se midió en un repositorio real grande, solo en la prueba · se vería como llamadas lentas · Orquestador.
- Con Git anterior a 2.47 el mantenimiento no se separa, así que el arreglo no aplica igual · se vería en máquinas con Git viejo · Owner.

## 6. Decisions waiting on the Owner
Ninguna en la evidencia. La aprobación se renovó una vez por un cambio en el encabezado de la zona del constructor; no cambió el código.

## 7. What comes next
Ticket 07: viajes del Aprendizaje y del Arquitecto; su aprobación y su examen sellado se renovaron el 2026-12-10.

## Sources
Diff `1bfea45..dd1a9cd` · ticket `tickets/08-ci-fixtures-no-race.md` · receipt `~/cthulhu-evidence/cthulhu/08/receipt-final.md` · acceptance run (the ticket says exam: none) `~/cthulhu-evidence/cthulhu/08/acceptance-orchestrator-af4d3371.txt` · review `~/cthulhu-evidence/cthulhu/08/review-d9577b86.md` (original `review-af4d337.md`) · diagnosis `~/cthulhu-evidence/cthulhu/08/diagnosis.md`

## Metrics for this slice (fill in at close; they feed the V1 pass marks in CTHULHU.md §6; the reviewer blocks on an empty row)
| Metric | Value | Source |
|---|---|---|
| **Headline:** hours from the «aprobado» commit to the merge commit (must not rise across the 3 V1 slices) | 1.2 | `git log -1 --format=%cI 1bfea45` (2026-12-10T12:16:09-05:00) and `dd1a9cd` (2026-12-10T13:29:39-05:00) · PR #11. First approval; re-approved at 9511724 on 2026-12-10T13:05:13-05:00 after the zone-line fix (PRs #10 and #12 carried the ticket) |
| Acceptance command failing on the parent of the first builder commit (else the slice does not count) | yes · the red test failed on the first builder commit afc1902, whose parent 1bfea45 has the same product code; the output `.cthulhu/red.txt` is not in the evidence folder | `git rev-parse afc1902^` = 1bfea45; `~/cthulhu-evidence/cthulhu/08/receipt-final.md` |
| Owner minutes, learning and decisions (reading the ticket back, answers, the three looks; ≤ 10) | pending · Owner | Owner's one-line minutes; no record of Owner minutes in `~/cthulhu-evidence/cthulhu/` (searched canal, atena, sesiones, BACKLOG.md) |
| Owner minutes, operational supervision (watching, unblocking, relaunching, fixing the environment; target 0) | pending · Owner | Owner's one-line minutes; not recorded in `~/cthulhu-evidence/cthulhu/` |
| Owner's three looks: plan, receipt, riskiest hunk (`path:line`) | pending · Owner | Owner's one-line minutes |
| What the Owner did not read | pending · Owner | Owner's one-line minutes |
| Owner interventions | not recorded | no Orchestrator log in `~/cthulhu-evidence/cthulhu/` (looked in canal, atena, sesiones, BACKLOG.md) |
| Blockers in the first review | 0 | `~/cthulhu-evidence/cthulhu/08/review-af4d337.md` |
| Repair rounds (builder) | 0 | `git log dd1a9cd^1..dd1a9cd^2`: red test, fix, acceptance script, one merge of the base |
| Orchestrator product commits (must be 0) | not recorded | `git log --format=%an dd1a9cd^1..dd1a9cd^2` returns the same author (Miguel) for every commit on the branch, so Orchestrator and builder cannot be told apart by author; the Orchestrator-made commits on the branch are merges of the base |
| Verification receipt from the product's verify skill | yes · `~/cthulhu-evidence/cthulhu/08/receipt-final.md` | receipt path |
