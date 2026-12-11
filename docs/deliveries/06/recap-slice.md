# Recap · Corridas sin cabeza (orq2 run) · `ecc85ae`

## 1. What changed
Ahora lanzar un agente se hace con una orden controlada que registra qué agente corre para qué ticket, en qué intento, con qué proveedor, en qué carpeta de trabajo y con qué permisos reales, y si sigue vivo, terminó, falló o espera una respuesta. La orden admite solo los agentes que caben en la máquina, permite un solo escritor por rama, y cancelar detiene a todos los procesos hijos y lo comprueba. Si el Orquestador muere, la corrida se vuelve a encontrar.

## 2. Value delivered
- **For Miguel y el Orquestador:** saben qué corre sin depender de la memoria de una sesión.
- **Measured by:** el bloque sellado E1–E20 del ticket; resultado: coincidió con todos los valores esperados en un clon limpio de `b40c2ca` y se repitió en la cabeza entregada `c96f899`.

## 3. Patterns used and why
- **Un solo escritor por rama:** dos agentes escribiendo la misma rama se pisarían el trabajo.
- **Admisión con capacidad:** la máquina solo acepta los lanzamientos que caben, para que dos simultáneos no la saturen.
- **Reconciliar sin destruir evidencia:** tras un corte nunca se admite otro escritor mientras el registrado siga vivo, y el registro de salida no se trunca.

## 4. How we know it works
- Sellado E1–E20 coincidió en clon limpio; el comando de aceptación fallaba antes sobre el padre del primer commit del constructor.
- Independent review: 2 rondas con Opus (otro proveedor que el constructor Codex). Ronda 1 rechazada (3 bloqueantes: un archivo de trabajo rastreado, un segundo escritor posible y un registro que podía truncarse); ronda 2 aceptada con 0 bloqueantes, repitiendo las pruebas de la primera.

## 5. Risks left
- Un registro de salida puede añadir texto a un enlace duro hacia un archivo importante (no destruye nada) · se vería en una configuración muy especial · Orquestador.
- Dos clones separados del Orquestador pueden arrancar la misma carpeta de trabajo; el candado es por copia · se vería con dos Orquestadores a la vez · Owner.
- El revisor dejó 15 puntos no bloqueantes.

## 6. Decisions waiting on the Owner
Ninguna bloquea. Cuáles de los 15 puntos priorizar: pending · Owner.

## 7. What comes next
Ticket 02: el comando de entrega que integra solo con las comprobaciones en verde.

## Sources
Diff `24109b8..b9b6f70` · ticket `tickets/06-headless-runs.md` · receipt PR #5 body, `~/cthulhu-evidence/cthulhu/06/pr-body.md` (builder `.cthulhu/receipt.md` not kept in evidence) · exam `~/cthulhu-evidence/exam/cthulhu-06/exam-b40c2ca-clean.txt` and `exam-c96f899-clean.txt` · review `~/cthulhu-evidence/cthulhu/06/review-b40c2ca.md` (round 1 `review-7c6a1a5.md`)

## Metrics for this slice (fill in at close; they feed the V1 pass marks in CTHULHU.md §6; the reviewer blocks on an empty row)
| Metric | Value | Source |
|---|---|---|
| **Headline:** hours from the «aprobado» commit to the merge commit (must not rise across the 3 V1 slices) | 14.4 | `git log -1 --format=%cI 24109b8` (2026-12-03T21:04:43-05:00) and `b9b6f70` (2026-12-04T11:28:18-05:00) · PR #5. First approval; re-approved at e8e8a97 on 2026-12-03T21:32:46-05:00 after the builder questions |
| Acceptance command failing on the parent of the first builder commit (else the slice does not count) | yes · `~/cthulhu-evidence/exam/cthulhu-06/red-on-parent-08f82ef.txt` | `git rev-parse 8b123ae^` = 08f82ef and the run |
| Owner minutes, learning and decisions (reading the ticket back, answers, the three looks; ≤ 10) | pending · Owner | Owner's one-line minutes; no record of Owner minutes in `~/cthulhu-evidence/cthulhu/` (searched canal, atena, sesiones, BACKLOG.md) |
| Owner minutes, operational supervision (watching, unblocking, relaunching, fixing the environment; target 0) | pending · Owner | Owner's one-line minutes; not recorded in `~/cthulhu-evidence/cthulhu/` |
| Owner's three looks: plan, receipt, riskiest hunk (`path:line`) | pending · Owner | Owner's one-line minutes |
| What the Owner did not read | pending · Owner | Owner's one-line minutes |
| Owner interventions | not recorded | no Orchestrator log in `~/cthulhu-evidence/cthulhu/` (looked in canal, atena, sesiones, BACKLOG.md) |
| Blockers in the first review | 3 (spec 2 · standards 1) | `~/cthulhu-evidence/cthulhu/06/review-7c6a1a5.md` |
| Repair rounds (builder) | 1 | `git log b9b6f70^1..b9b6f70^2`: reviews on 7c6a1a5 (reject) and b40c2ca (accept) |
| Orchestrator product commits (must be 0) | not recorded | `git log --format=%an b9b6f70^1..b9b6f70^2` returns the same author (Miguel) for every commit on the branch, so Orchestrator and builder cannot be told apart by author; the Orchestrator-made commits on the branch are merges of the base |
| Verification receipt from the product's verify skill | yes · builder `.cthulhu/receipt.md` (the round 2 review quotes it); the file is not in the evidence folder | `~/cthulhu-evidence/cthulhu/06/review-b40c2ca.md`, `~/cthulhu-evidence/cthulhu/06/pr-body.md` |
