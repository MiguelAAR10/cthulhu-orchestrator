# Recap · 14A · Instrucciones de verificación coherentes · `d9532c5`

## 1. Qué cambió
Cada entrega, incluso una corrección pequeña, exige ejecutar el procedimiento de verificación que ya tenga el producto en el commit final. Si una corrección se hace en un producto sin ese procedimiento, el constructor prueba los recorridos del ticket y registra qué ejecutó, cómo terminó y qué quedó sin probar. El primer encargo incluye la revisión aprobada completa, un solo canal para preguntas y las instrucciones obligatorias de cada área.

## 2. Valor entregado
- **Para Miguel:** el recibo indica qué se comprobó y qué acciones del usuario quedaron pendientes, incluso en una corrección pequeña.
- **Medición:** el recibo registra los 11 criterios de aceptación cumplidos. Las diez pruebas de regresión confirman que las instrucciones corregidas exigen verificar las correcciones.

## 3. Patrones usados y por qué
- **Una regla de verificación:** el encargo, el recibo y la revisión piden la misma evidencia.
- **Prueba roja primero:** cada contradicción se reprodujo con las instrucciones anteriores y se comprobó otra vez tras corregirla.

## 4. Cómo sabemos que funciona
- Las diez pruebas fallaron en `c658413` con las instrucciones originales y pasaron en `d9532c5`. En ese mismo commit pasaron el CI local, las dos ejecuciones de CI en GitHub y los diez casos del examen. El PR #25 se integró en `60c1b50`.
- La revisión independiente aceptó `d9532c5` con 100/100 y cero bloqueos. El borrador #23 quedó bloqueado porque el ticket aprobado estaba solo en su rama y el examen se finalizó después de implementar. El PR #24 integró los insumos y el hash del examen antes de la nueva corrida.

## 5. Riesgos pendientes
- Queda por observar si un constructor sigue el encargo y canaliza una pregunta de bloqueo durante una corrida real. El Orquestador lo comprueba en 14B.
- La recarga y el saludo de AIRI quedan sin probar. La cobertura de ambos recorridos sigue pendiente en AIRI.

## 6. Decisiones pendientes de Miguel
Ninguna para cerrar 14A. El ticket deja abierta para otra entrega la decisión sobre cuándo sellar el examen y a qué PR aplicarlo.

## 7. Qué sigue
Se propone 14B para observar con constructores reales si usan la verificación disponible, registran los recorridos cuando falta y entregan correctamente una pregunta de bloqueo.

## Fuentes
Diff `c658413..60c1b50` · ticket `tickets/14-skill-contradictions.md` · especificación `docs/deliveries/14/delivery-spec.md` · detalle de mayor riesgo `templates/delivery/brief.md:74` · [borrador #23](https://github.com/MiguelAAR10/cthulhu-orchestrator/pull/23) · [insumos #24](https://github.com/MiguelAAR10/cthulhu-orchestrator/pull/24) · [integración y CI #25](https://github.com/MiguelAAR10/cthulhu-orchestrator/pull/25/checks).

Evidencia en `~/cthulhu-evidence/cthulhu-orchestrator/14/` · encargo `brief-d9532c5f.md` · recibo `receipt-d9532c5f.md` · examen `exam-d9532c5f.json` y `exam-d9532c5f.txt` · revisión `review-d9532c5f.md` · integración `integrated-d9532c5f.txt`.

## Metrics for this slice
| Metric | Value | Source |
|---|---|---|
| **Headline:** hours from the «aprobado» commit to the merge commit (must not rise across the 3 V1 slices) | 0.9 | `git log -1 --format=%cI 81d350e` (2026-12-14T09:42:00-05:00) y `60c1b50` (2026-12-14T10:36:56-05:00) · PR #25 |
| Acceptance command failing on the parent of the first builder commit (else the slice does not count) | Sí · A1–A10 fallaron, código 1 | `git rev-parse 7215511^` = `c658413` · `~/cthulhu-evidence/cthulhu-orchestrator/14/red.txt` |
| Owner minutes, learning and decisions (reading the ticket back, answers, the three looks; ≤ 10) | Pendiente de Miguel | Sin registro de minutos en la evidencia de 14A |
| Owner minutes, operational supervision (watching, unblocking, relaunching, fixing the environment; target 0) | Pendiente de Miguel | Sin registro de minutos en la evidencia de 14A |
| Owner's three looks: plan, receipt, riskiest hunk (`path:line`) | Plan separado no aplicó · recibo y detalle de mayor riesgo pendientes de confirmar | Encargo en Fuentes · un frente · lecturas sin registro de Miguel |
| What the Owner did not read | Pendiente de Miguel | Sin registro de lecturas en la evidencia de 14A |
| Owner interventions | Total sin registro | La aprobación consta en `81d350e` |
| Blockers in the first review | 0 en la corrida integrada | `review-d9532c5f.md` |
| Repair rounds (builder) | 0 en la corrida integrada | `git log c658413..d9532c5` · la comprobación posterior usó el mismo SHA |
| Orchestrator product commits (must be 0) | 0 en la corrida integrada | `build.log` atribuye ambos commits de `c658413..d9532c5` al constructor supervisado |
| Verification receipt from the product's verify skill | Sí · CI con código 0 en `d9532c5` | `receipt-d9532c5f.md` y `ci.txt` |
