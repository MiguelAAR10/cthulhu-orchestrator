# Recap · Viajes de Aprendizaje, Arquitecto y Fábrica · `074fa52`

## 1. What changed
Ahora `/cthulhu` tiene tres recorridos con límites escritos: Aprendizaje responde una pregunta sin cambiar nada, Arquitecto compara opciones y deja un solo borrador de ADR, y Fábrica solo construye con «aprobado». También entran los casos de desafío de valor contra `docs/PRODUCT.md` y `docs/BACKLOG.md`, las seis secciones del encargo al constructor y la regla de la línea `Lesson:` en los commits que cambian `criteria/`. Todo es texto del skill y de la evaluación; no se cambió código del harness. La precisión de Aprendizaje pasó su umbral por una sola frase, en una sola respuesta.

## 2. Value delivered
- **For Miguel:** `/cthulhu` ya no mezcla preguntar, diseñar y construir: cada pedido toma un recorrido y se sabe qué puede escribir. Aprendizaje, sobre una pregunta acotada a una función, es fiable en los hechos principales (ningún error material en la corrida de registro), pero no se promete para un módulo entero.
- **Measured by:** el examen sellado de `exam.sh` (hash en `docs/deliveries/07/exam.sha256`). En la cabeza `074fa52`: las 9 comprobaciones estáticas coincidieron; la repetición acotada coincidió 25/25, 6/6 y 6/6, con el veredicto de Aprendizaje `pass` (el juez contó 22 de 23 frases exactas). Los otros 7 veredictos juzgados no se volvieron a correr: son los de la cabeza `79223e9` (41/41, 34/34 y 34/34 con 8 veredictos `pass`). El CI de GitHub (`ci`) salió verde en el PR #18.

## 3. Patterns used and why
- **Un recorrido, un límite:** cada modo dice qué toma, qué carga y qué no puede hacer; así Aprendizaje no escribe archivos y Fábrica no construye sin aprobación.
- **Medir en vez de exigir cero:** el criterio L1 empezó en tolerancia cero y falló 7 de 7 corridas sobre un módulo entero; el Owner acotó la pregunta y luego lo cambió a una medición: ningún error material y al menos 90 % de frases exactas.
- **Revisión de otro proveedor:** el revisor es Grok, de xAI, distinto del constructor Claude; rechazó tres veces antes de aceptar.

## 4. How we know it works
- `make ci` del constructor en `074fa52`: código 0; GitHub `ci`: verde; integrado por `orq2 deliver --merge` (PR #18, merge `20ae170`, mismo árbol que `074fa52`); instalado con `make cthulhu`, código 0.
- Independent review: aceptada (Grok de xAI, independiente del constructor Claude; leyó el código y la evidencia en un checkout del commit y corrió órdenes de lectura de git; no re-ejecutó el examen); blocking findings: ninguno. Su propio conteo de L1 fue 21/23 exactas (91,3 %), ninguna material; el juez contó 22/23.
- Antes de esto, tres revisiones rechazaron: `79223e9` (2 bloqueos), `ada08dc` ronda 1 (1 bloqueo) y `ada08dc` ronda 2, esta última con 17/19 (89,5 %) bajo el umbral del 90 %.

## 5. Risks left
- La precisión de Aprendizaje es una sola respuesta juzgada en esta cabeza: 91,3 % contra el umbral de 90 %, un margen de una frase · se vería en una explicación con una frase inexacta de más · Owner.
- Juez y revisor son del mismo proveedor (Grok). Un conteo ciego de Codex sobre la cabeza anterior dio 18/20 con una inexactitud material; dos lectores no coinciden en el total ni en qué es material · se vería como un veredicto que cambia según quién cuenta · Owner.
- Los 7 veredictos que no son de Aprendizaje no se re-corrieron en `074fa52` (repetición acotada, NFR5); son los de `79223e9` · se vería si un cambio posterior los afecta sin que nadie lo note · Orquestador.
- Aprendizaje sobre un módulo entero sigue siendo insuficiente: falló 7 de 7 corridas juzgadas; no se afirma · se vería como una explicación larga con errores · Owner.
- Las reglas son instrucciones del agente: nada en el código impide que Aprendizaje escriba un archivo ni autentica un «override», y ningún hook obliga la línea `Lesson:` · se vería como una escritura o un commit sin la regla · Orquestador.
- La primera pasada de la repetición duró 2296 s porque el reloj del equipo saltó unos 25 minutos (probable suspensión) · se vería como una duración atípica en el registro · Orquestador.

## 6. Decisions waiting on the Owner
- Abrir o no un ticket de precisión de Aprendizaje con una medición rediseñada. La propuesta de etapa 1 está en `~/cthulhu-evidence/cthulhu/09-learning-accuracy/etapa-1-negocio.md` y no está aprobada.

## 7. What comes next
Los tres recorridos de punta a punta del Owner; la brecha de skills externos en el instalador (R01: en un perfil vacío `make cthulhu` sale con código 2 por 10 skills externos que nada instala); y Decision Studio.

## Sources
Diff `bec353f..20ae170` (candidato `074fa52c7eaa605486d949fae40ff670a88b4371`) · ticket `tickets/07-learning-architect-journeys.md`, revisión `728fe7ed8b4ca5ffb62f6853ea2aa5d54f3f5d977116be11fb453c9d43d44baf` · receipt `~/cthulhu-evidence/cthulhu/07/receipt-074fa52c.md` · integración `~/cthulhu-evidence/cthulhu/07/integrated-074fa52c.txt` · examen `~/cthulhu-evidence/cthulhu/07/exam-074fa52c.json`, `exam-074fa52c-outside-box.txt` y, para los 7 veredictos acarreados, `exam-79223e9f-outside-box.txt` · review `~/cthulhu-evidence/cthulhu/07/review-074fa52c.md` (rechazos previos `review-79223e9f-REJECT.md`, `review-ada08dcc-round1-REJECT.md`, `review-ada08dcc-round2-REJECT.md`) · gates `~/cthulhu-evidence/release/gates.md`

## Metrics for this slice (fill in at close; they feed the V1 pass marks in CTHULHU.md §6; the reviewer blocks on an empty row)
| Metric | Value | Source |
|---|---|---|
| **Headline:** hours from the «aprobado» commit to the merge commit (must not rise across the 3 V1 slices) | 169.3 | `git log -1 --format=%cI e9d6c18` (2026-12-03T21:16:55-05:00) and `20ae170` (2026-12-10T22:33:18-05:00) · PR #18. First approval; the ticket was re-approved four more times: `0f8820a` (2026-12-03) and, on 2026-12-10, `8737165` (PR #13), `b70d924` (PR #14) and `9a97d0e` (PR #15); the clock runs from the first approval |
| Acceptance command failing on the parent of the first builder commit (else the slice does not count) | yes · the red G1 check (`G1: 0 0 (esperado: 3 1)`, exit 1) was committed in `79fb7a8`, whose parent `0f8820a` has the same product text; the output `.cthulhu/red.txt` is not in the evidence folder | `git rev-parse 79fb7a8^` = `0f8820a`; builder receipt in `~/cthulhu-evidence/cthulhu/07/receipt-074fa52c.md` |
| Owner minutes, learning and decisions (reading the ticket back, answers, the three looks; ≤ 10) | pending · Owner | Owner's one-line minutes; no record of Owner minutes in `~/cthulhu-evidence/cthulhu/07/` |
| Owner minutes, operational supervision (watching, unblocking, relaunching, fixing the environment; target 0) | pending · Owner | Owner's one-line minutes; not recorded in `~/cthulhu-evidence/cthulhu/07/` |
| Owner's three looks: plan, receipt, riskiest hunk (`path:line`) | pending · Owner | Owner's one-line minutes |
| What the Owner did not read | pending · Owner | Owner's one-line minutes |
| Owner interventions | not recorded | no Orchestrator log in `~/cthulhu-evidence/cthulhu/07/`; the ticket was changed and re-approved by the Owner four times after the first approval (git log above), which is the only trace |
| Blockers in the first review | 2 | `~/cthulhu-evidence/cthulhu/07/review-79223e9f-REJECT.md` (`## Blockers`: 2), the first review of the final contract line. An earlier review of `b824b78` (`review-b824b78.md`, ACCEPT, 0 blockers) was of another builder and an older contract revision `cdde9970`. Later rejections: `ada08dc` round 1: 1; round 2: 1 decision on one statement (`review-ada08dcc-round1-REJECT.md`, `review-ada08dcc-round2-REJECT.md`) |
| Repair rounds (builder) | 7 | the builder receipt in `~/cthulhu-evidence/cthulhu/07/receipt-074fa52c.md` lists rounds 1 to 8: round 1 is the baseline at `5a77daa`, rounds 2 to 8 are repairs (7); counting the baseline it is 8 rounds. Branch commits: `git log bec353f..074fa52` and `git log 20ae170^1..20ae170^2` (18 commits, merges of the base included) |
| Orchestrator product commits (must be 0) | not recorded | `git log --format=%an 20ae170^1..20ae170^2` returns the same author (Miguel) for all 18 commits, so Orchestrator and builder cannot be told apart by author; the receipt says rounds 1-2 were Codex and rounds 3-8 Claude (Opus) builders |
| Verification receipt from the product's verify skill | yes · `~/cthulhu-evidence/cthulhu/07/receipt-074fa52c.md` | receipt path |
