# Recap · Mission Control V1 con fuentes reales · `0624028`

## 1. What changed
Mission Control ahora muestra el trabajo real de hoy leyendo los registros de las corridas, no el nombre de la rama: qué ticket espera su «aprobado», qué pregunta de un constructor te toca responder, qué commit tiene recibo y examen aprobado, y en qué está cada frente (construyendo, con pregunta, parado, cancelado, verificando o integrado). Una aprobación caducada nunca aparece como aprobada, un recibo de un commit viejo aparece como desactualizado con los dos SHA, y un recibo no se presenta como integración. Se ve en la pantalla de Mission Control, no solo en la salida técnica.

## 2. Value delivered
- **For Miguel:** puede fiarse de lo que ve en Mission Control sobre el proceso real, y cada fila de evidencia va atada a su SHA.
- **Measured by:** el bloque sellado B1–B20 del ticket; resultado: todas las líneas esperadas coincidieron en la revisión y en el recibo. Las dos pantallas de referencia del ticket 01 quedaron idénticas byte a byte.

## 3. Patterns used and why
- **Fuente registrada en cada fila:** si no hay dato, se muestra vacío con su fuente en vez de inventar.
- **Caducidad explícita:** un recibo o una aprobación viejos se marcan como tales, para que el tablero no mienta.
- **Pantallas de referencia congeladas:** el cambio no puede alterar lo que ya estaba aceptado.

## 4. How we know it works
- Examen sellado B1–B20 coincidió; lectura del estado sobre el caso sellado en 0.013–0.039 s en 5 mediciones. El primer intento de CI sobre `d4b12d1` halló una regresión que se corrigió en `78ac0a2`.
- Independent review: aceptada en la ronda 1 (Opus, otro proveedor que el constructor Codex); blocking findings: ninguno. Traspasada a `0624028` por comprobación de código (mismo parche).

## 5. Risks left
- Si no se puede identificar el ticket de una corrida, esa regla se omite en silencio · aparecería como una fila sin estado · Orquestador.
- Una configuración de Owner enlazada simbólicamente hace que toda aprobación se vea como caducada (falla cerrado) · se vería al usar un gestor de dotfiles · Owner.
- Los registros se leen en una ventana de los últimos 200 eventos; un frente muy largo vuelve a la fila sin registro · se vería en corridas largas · Orquestador.

## 6. Decisions waiting on the Owner
Ninguna bloquea. Los 7 puntos no bloqueantes de la revisión quedan como mejoras pendientes; cuáles priorizar: pending · Owner.

## 7. What comes next
Ticket 04: un comando de métricas que lea los recaps de cada entrega con las horas calculadas desde git.

## Sources
Diff `24109b8..8f73c19` · ticket `tickets/03-mission-control-v1-sources.md` · receipt `~/cthulhu-evidence/cthulhu/03/receipt-final.md` · exam `~/cthulhu-evidence/cthulhu/03/exam-06240286.txt` and `~/cthulhu-evidence/exam/cthulhu-03/exam-0624028-clean.txt` · review `~/cthulhu-evidence/cthulhu/03/review-06240286.md` (original `review-78ac0a2.md`) · deliver log `~/cthulhu-evidence/cthulhu/03/deliver.log`

## Metrics for this slice (fill in at close; they feed the V1 pass marks in CTHULHU.md §6; the reviewer blocks on an empty row)
| Metric | Value | Source |
|---|---|---|
| **Headline:** hours from the «aprobado» commit to the merge commit (must not rise across the 3 V1 slices) | 156.1 | `git log -1 --format=%cI 24109b8` (2026-12-03T21:04:43-05:00) and `8f73c19` (2026-12-10T09:08:01-05:00) · PR #8. Includes days waiting for ticket 02 to merge |
| Acceptance command failing on the parent of the first builder commit (else the slice does not count) | not recorded · the receipt says the tests were committed red (bd0ec22 and 06f2709) but no run on the parent b9b6f70 is kept; `red.txt` stayed in the builder worktree | `git rev-parse bd0ec22^` = b9b6f70; `~/cthulhu-evidence/cthulhu/03/receipt-final.md` |
| Owner minutes, learning and decisions (reading the ticket back, answers, the three looks; ≤ 10) | pending · Owner | Owner's one-line minutes; no record of Owner minutes in `~/cthulhu-evidence/cthulhu/` (searched canal, atena, sesiones, BACKLOG.md) |
| Owner minutes, operational supervision (watching, unblocking, relaunching, fixing the environment; target 0) | pending · Owner | Owner's one-line minutes; not recorded in `~/cthulhu-evidence/cthulhu/` |
| Owner's three looks: plan, receipt, riskiest hunk (`path:line`) | pending · Owner | Owner's one-line minutes |
| What the Owner did not read | pending · Owner | Owner's one-line minutes |
| Owner interventions | not recorded | no Orchestrator log in `~/cthulhu-evidence/cthulhu/` (looked in canal, atena, sesiones, BACKLOG.md) |
| Blockers in the first review | 0 | `~/cthulhu-evidence/cthulhu/03/review-78ac0a2.md` |
| Repair rounds (builder) | 0 after review; 1 fix commit after the first CI attempt (78ac0a2) | `git log 8f73c19^1..8f73c19^2`; `~/cthulhu-evidence/cthulhu/03/receipt-final.md` |
| Orchestrator product commits (must be 0) | not recorded | `git log --format=%an 8f73c19^1..8f73c19^2` returns the same author (Miguel) for every commit on the branch, so Orchestrator and builder cannot be told apart by author; the Orchestrator-made commits on the branch are merges of the base |
| Verification receipt from the product's verify skill | yes · `~/cthulhu-evidence/cthulhu/03/receipt-final.md` | receipt path |
