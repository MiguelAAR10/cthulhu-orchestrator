# Recap · Métricas desde los recaps · `da67a7b`

## 1. What changed
Ahora un solo comando de métricas muestra, para cada entrega, las filas de su recap junto con datos que salen de git y no de la memoria: las horas entre el commit de «aprobado» y el de merge, el tamaño del cambio, su riesgo y el valor entregado. Los dos commits tienen que ser la aprobación y el merge reales de esa entrega. Una fila en blanco hace fallar el comando y la nombra.

## 2. Value delivered
- **For Miguel:** ve cuánto costó cada entrega con un comando, con las horas calculadas por git y los minutos del Owner en dos filas separadas (aprender y decidir, y supervisión operativa).
- **Measured by:** el bloque sellado C0–C15 del ticket; resultado: 65 de 65 valores (64 dentro de la caja y 1 fuera) en la revisión final. La duración no es eficiencia, y el comando lo advierte.

## 3. Patterns used and why
- **El dato se mide, no se copia:** las horas salen de las fechas de git y la cifra escrita en el recap solo se compara.
- **Rechazar lo dudoso:** una fila en blanco, un commit que no es la aprobación real o un merge que no coincide con el PR hace fallar el comando.
- **Plazos cortos en lecturas externas:** git y GitHub tienen 5 segundos, para que el comando no se cuelgue.

## 4. How we know it works
- Bloque C0–C15 coincidió; la prueba de mutación hizo 54 mutantes, mató 53 y 1 lo rechazó el compilador, sin sobrevivientes. CI de GitHub necesitó 7 intentos por fallos de una prueba ajena, hasta quedar verde.
- Independent review: aceptada en la ronda 1 (revisor Claude independiente del constructor Codex); blocking findings: ninguno.

## 5. Risks left
- Un recap que cita el PR de otra entrega pasa si ese merge contiene la aprobación · se vería como horas infladas · Owner y Orquestador.
- El riesgo y el valor se leen con un método frágil; si cambia el formato interno del ticket pasan a «unknown» · se vería en la salida · Orquestador.
- Una celda de horas con unidad («2.2 h») se rechaza con un mensaje confuso · se vería al llenar un recap · quien lo escribe.

## 6. Decisions waiting on the Owner
Ninguna bloquea. Los minutos del Owner de cada recap solo los puede llenar el Owner: pending · Owner.

## 7. What comes next
Ticket 08: dejar de reintentar el CI a mano, porque las pruebas fallan por una carrera ajena al producto.

## Sources
Diff `24109b8..dfd4b64` · ticket `tickets/04-metrics-from-recaps.md` · receipt `~/cthulhu-evidence/cthulhu/04/receipt-final.md` · exam `~/cthulhu-evidence/cthulhu/04/exam-da67a7ba.txt` and `~/cthulhu-evidence/exam/cthulhu-04/exam-da67a7b-clean.txt` · review `~/cthulhu-evidence/cthulhu/04/review-da67a7ba.md` (original `review-0280c8e.md`) · deliver and retry logs `~/cthulhu-evidence/cthulhu/04/deliver.log`, `retry.log`; ticket 08 text for the 7 attempts

## Metrics for this slice (fill in at close; they feed the V1 pass marks in CTHULHU.md §6; the reviewer blocks on an empty row)
| Metric | Value | Source |
|---|---|---|
| **Headline:** hours from the «aprobado» commit to the merge commit (must not rise across the 3 V1 slices) | 158.5 | `git log -1 --format=%cI 24109b8` (2026-12-03T21:04:43-05:00) and `dfd4b64` (2026-12-10T11:34:52-05:00) · PR #9. Includes days waiting for tickets 02 and 03 and about 7 CI attempts on the final head (5 failed attempts in `deliver.log`, 1 failed rerun then green in `retry.log`; the race ticket 08 fixed) |
| Acceptance command failing on the parent of the first builder commit (else the slice does not count) | not recorded · the receipt records the red run on 1296498 (`.cthulhu/red.txt`), not on the parent c199c6e, and the file is not kept in the evidence folder | `git rev-parse 6c0f15a^` = c199c6e; `~/cthulhu-evidence/cthulhu/04/receipt-final.md` |
| Owner minutes, learning and decisions (reading the ticket back, answers, the three looks; ≤ 10) | pending · Owner | Owner's one-line minutes; no record of Owner minutes in `~/cthulhu-evidence/cthulhu/` (searched canal, atena, sesiones, BACKLOG.md) |
| Owner minutes, operational supervision (watching, unblocking, relaunching, fixing the environment; target 0) | pending · Owner | Owner's one-line minutes; not recorded in `~/cthulhu-evidence/cthulhu/` |
| Owner's three looks: plan, receipt, riskiest hunk (`path:line`) | pending · Owner | Owner's one-line minutes |
| What the Owner did not read | pending · Owner | Owner's one-line minutes |
| Owner interventions | not recorded | no Orchestrator log in `~/cthulhu-evidence/cthulhu/` (looked in canal, atena, sesiones, BACKLOG.md) |
| Blockers in the first review | 0 | `~/cthulhu-evidence/cthulhu/04/review-0280c8e.md` |
| Repair rounds (builder) | 0 | `git log dfd4b64^1..dfd4b64^2`: no fix commit after the review (only merges of the base) |
| Orchestrator product commits (must be 0) | not recorded | `git log --format=%an dfd4b64^1..dfd4b64^2` returns the same author (Miguel) for every commit on the branch, so Orchestrator and builder cannot be told apart by author; the Orchestrator-made commits on the branch are merges of the base |
| Verification receipt from the product's verify skill | yes · `~/cthulhu-evidence/cthulhu/04/receipt-final.md` | receipt path |
