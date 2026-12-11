# Recap · Instalador y enlace de la skill · `23c84dc`

## 1. What changed
Ahora, al terminar la instalación de Cthulhu, el programa dice de qué copia y de qué commit salen el binario de orq2, el binario de cthulhu y la skill, y falla si no coinciden. Si hay una diferencia, nombra la brecha y cómo arreglarla. Solo actúa dentro del perfil de Cthulhu, solo mueve enlaces que apuntan a una copia de Cthulhu y nunca borra una skill.

## 2. Value delivered
- **For Miguel:** sabe que lo que ejecuta es lo mismo que está en el repositorio, y no queda una skill apuntando a una copia desechable ni un orq2 viejo primero en el camino sin avisar.
- **Measured by:** el bloque sellado D1–D10 del ticket; resultado: 33 de 33 valores en un clon limpio de `291928c`.

## 3. Patterns used and why
- **Coherencia comprobada, no supuesta:** el instalador imprime la revisión de cada pieza y se niega si difieren.
- **Mover solo lo propio:** solo se reapuntan enlaces que ya apuntaban a Cthulhu, así no se rompe nada ajeno.
- **Retirar en vez de borrar:** las entradas heredadas se apartan, no se destruyen.

## 4. How we know it works
- Examen sellado 33 de 33 en un clon limpio; el comando de CI del constructor salió con código 0 según su recibo; CI de GitHub sobre la cabeza entregada.
- Independent review: aceptada en la ronda 1 (Opus, otro proveedor que el constructor Codex); blocking findings: ninguno (0 de contrato y 0 de estándares).

## 5. Risks left
- Una marca de git puede ocultar un cambio en la skill a la comprobación · se vería como una skill editada que pasa por coherente · Orquestador.
- Un mensaje de brecha puede nombrar la carpeta equivocada si el enlace apunta fuera de una copia de Cthulhu · se vería al leer el mensaje · quien instala.
- Hay una caché de compilación de unos 163 MB sin documentar · se vería en el disco · Owner.

## 6. Decisions waiting on the Owner
Ninguna bloquea. Los 7 puntos no bloqueantes de la revisión quedan como mejoras; cuáles priorizar: pending · Owner.

## 7. What comes next
Ticket 06: lanzar agentes por una orden controlada que registra quién corre, con qué permisos y si sigue vivo.

## Sources
Diff `24109b8..ff678e9` · ticket `tickets/05-installer-skill-link.md` · receipt PR #4 body, `~/cthulhu-evidence/cthulhu/05/pr-body.md` (builder `.cthulhu/receipt.md` not kept in evidence) · exam `~/cthulhu-evidence/exam/cthulhu-05/exam-291928c-clean.txt` · review `~/cthulhu-evidence/cthulhu/05/review-291928c.md`

## Metrics for this slice (fill in at close; they feed the V1 pass marks in CTHULHU.md §6; the reviewer blocks on an empty row)
| Metric | Value | Source |
|---|---|---|
| **Headline:** hours from the «aprobado» commit to the merge commit (must not rise across the 3 V1 slices) | 14.3 | `git log -1 --format=%cI 24109b8` (2026-12-03T21:04:43-05:00) and `ff678e9` (2026-12-04T11:21:13-05:00) · PR #4. Approved once, never re-approved |
| Acceptance command failing on the parent of the first builder commit (else the slice does not count) | yes · the PR body records «Red on parent: FAIL as expected» but the output file (`.cthulhu/red.txt`) is not in the evidence folder | `git rev-parse 75ca026^` = 6302abd; `~/cthulhu-evidence/cthulhu/05/pr-body.md` |
| Owner minutes, learning and decisions (reading the ticket back, answers, the three looks; ≤ 10) | pending · Owner | Owner's one-line minutes; no record of Owner minutes in `~/cthulhu-evidence/cthulhu/` (searched canal, atena, sesiones, BACKLOG.md) |
| Owner minutes, operational supervision (watching, unblocking, relaunching, fixing the environment; target 0) | pending · Owner | Owner's one-line minutes; not recorded in `~/cthulhu-evidence/cthulhu/` |
| Owner's three looks: plan, receipt, riskiest hunk (`path:line`) | pending · Owner | Owner's one-line minutes |
| What the Owner did not read | pending · Owner | Owner's one-line minutes |
| Owner interventions | not recorded | no Orchestrator log in `~/cthulhu-evidence/cthulhu/` (looked in canal, atena, sesiones, BACKLOG.md) |
| Blockers in the first review | 0 (spec 0 · standards 0) | `~/cthulhu-evidence/cthulhu/05/review-291928c.md` |
| Repair rounds (builder) | 0 | `git log ff678e9^1..ff678e9^2`: red test, fix, one cache fix before the review, no fix after it |
| Orchestrator product commits (must be 0) | not recorded | `git log --format=%an ff678e9^1..ff678e9^2` returns the same author (Miguel) for every commit on the branch, so Orchestrator and builder cannot be told apart by author; the Orchestrator-made commits on the branch are merges of the base |
| Verification receipt from the product's verify skill | yes · builder `.cthulhu/receipt.md` named in the PR body; the file is not in the evidence folder | `~/cthulhu-evidence/cthulhu/05/pr-body.md` |
