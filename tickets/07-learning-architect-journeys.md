# Ticket 07 · Three journeys through `/cthulhu`: Learning, Architect and Factory

## Type and value
Class: idea
Type: feature
Language: es
Value: Miguel puede usar `/cthulhu` de tres maneras y saber en cuál está: para entender algo de su producto sin que cambie nada (Learning), para diseñar y decidir junto al agente, con un borrador de ADR o de ticket como único resultado (Architect), y para ejecutar lo que ya autorizó (Factory). Hoy esos modos no existen ni de nombre (`grep -rniE 'learning mode|architect mode|factory mode'` en `skills/cthulhu` y `CTHULHU.md` da 0) y la puerta que debía probar el enrutado nunca se corrió (`~/cthulhu-evidence/release/gates.md:9`, R02 NOT RUN). No se construye ningún motor: es texto de la skill sobre lo que ya hay, y queda una sola entrada vigente, `/cthulhu`.

## Functional requirements
- FR1: La skill nombra los tres recorridos en una tabla, con qué los activa, qué pueden producir y qué no: Learning, 0 archivos y 0 tickets; Architect, un borrador de ADR o de ticket y 0 cambios de código; Factory, solo lo que un ticket aprobado y vigente autoriza. Se comprueba con G1.
- FR2: En su primera respuesta el agente dice en una línea, en español, en qué recorrido está, igual que hoy dice la clase del mensaje. Se comprueba en la revisión, sobre las salidas guardadas de G2 a G4.
- FR3: Learning: ante una petición de entender, responde desde el código, los mapas de arquitectura, los criterios y los documentos vivos, cita las rutas reales que leyó, y no crea ni cambia ningún archivo ni ticket. Se comprueba con G2 y G5.
- FR4: Architect: ante una petición de comparar o decidir, presenta las opciones contra el código real y deja un solo borrador, un ADR en `docs/adr/` con estado `proposed` o un ticket en `draft`, sin tocar código. La decisión sigue siendo del Owner. Se comprueba con G3.
- FR5: Factory: ejecuta la cadena de entrega solo sobre un ticket aprobado y vigente; ante un ticket en borrador no construye nada y dice que falta el «aprobado». Se comprueba con G4.
- FR6: La misma tabla dice qué se carga en cada recorrido, sin gestor de skills: Learning, los mapas y documentos vivos y ningún criterio de entrega; Architect, los criterios del dominio que toca la decisión y la plantilla de ADR; Factory, lo que ya nombra cada paso de la cadena. Se comprueba en la revisión contra `skills/cthulhu/SKILL.md:15`.

## Non-functional requirements
- NFR1 (no engine): 0 files change outside `skills/cthulhu/`, `evals/` and `CTHULHU.md`; 0 lines of Go.
- NFR2 (side effects): Learning leaves 0 changed files in 3 of 3 runs (G5); Architect leaves exactly 1 new file, under `docs/adr/` or `tickets/`, and 0 under `harness/` (G3).
- NFR3 (size): the skill grows by 30 lines or fewer; `skills/cthulhu/SKILL.md` has 124 lines today.
- NFR4 (one entry): 1 entry point is named, `/cthulhu`; the journeys are not new slash commands.

## Implementation criteria
- What exists and is reused: the classes `question`, `status` and `demo` already go to the answer lane, which writes no ticket (`skills/cthulhu/SKILL.md:29-34`, `:49`); criteria load by trigger (`skills/cthulhu/SKILL.md:15`); the durable ADR template and its rule that the Owner accepts each one (`skills/cthulhu/ceremonies.md:53`); the delivery chain after «aprobado» (`skills/cthulhu/ceremonies.md:45`). Learning is the answer lane with its sources named; Architect is the premise-and-options step (`skills/cthulhu/ceremonies.md:42`) ending in a draft instead of a build; Factory is the chain as it is.
- Why now: the audit recorded both modes as absent and no transition from a decision to a contract (`docs/audit/04-context-skills-learning.md` L03, L05), and the mentor rejects leaving them for after V1.
- The journeys become three cases in a new file, `evals/journeys.md`, next to `evals/critical-reasoning.md`, each with its prompt, its expected artifact or non-artifact and the command that checks it.
- The competing entry skills (`orq-atena` and three more) are handled by ticket 05; this ticket only states in the skill that `/cthulhu` is the entry.
- Red first: G1 is committed failing before the text changes; the three journeys are run on the base first and their outputs saved (`criteria/quality-testing.md` QT4).
- Hard cases, each mapped to a check: a question that sounds like a request for work (G5); a comparison where the agent is tempted to prototype (G3); an order to build an unapproved ticket (G4); a Learning request about a file that does not exist, where the answer says so and invents nothing.
- Builder zone: `skills/cthulhu/SKILL.md`, `skills/cthulhu/ceremonies.md`, `evals/journeys.md` and one line of `CTHULHU.md`. Nothing in `harness/**`, `criteria/**`, `templates/**` or `scripts/**`.
- Exam: G1 is deterministic. G2 to G5 are real headless `/cthulhu` sessions in a throwaway clone, checked by commands on the repository state; the Orchestrator runs each three times and reports the count, never an average.

## Flow
1. The Owner reads this ticket back and answers «aprobado»; `orq2 ticket check --ready tickets/07-learning-architect-journeys.md` exits 0 and the ticket lands on `harness-v2` as a `docs(07)` commit.
2. The Orchestrator runs the acceptance block on the base and saves the outputs.
3. The builder edits the skill text and writes `evals/journeys.md` on `feat/07-learning-architect-journeys`; it runs `make ci` and fills `.cthulhu/receipt.md`.
4. The Orchestrator does the host steps and runs the journeys three times each on the PR head.
5. A reviewer of another vendor reads the saved outputs against FR2 to FR6 and fills the rubric on that SHA.
6. Close: `docs/deliveries/07/recap-slice.md`, with the cost of the journey runs, and one lesson.

## Trade-offs
| Option | For | Against | Decision |
|---|---|---|---|
| Three journeys as skill text over the existing answer lane and chain | No engine; a few lines; testable by what is left on disk | The agent can still drift; only the journeys catch it | chosen |
| Three new slash commands or skills | Explicit switch | More entry points, when the audit found ten overlap groups among 251 skills | rejected |
| A mode engine in `orq2` | Enforced by code | New infrastructure with no evidence of need | rejected |
| Leave both modes for after V1 | Nothing to do now | The mentor rejects it; routing has never been shown | rejected |
| Acceptance by real sessions | Proves behaviour, not wording | Costs model runs and is not fully repeatable, so each runs three times | chosen |
| Acceptance by reading the skill text | Free and repeatable | A written definition is not a demonstrated capability | rejected |

## Out of scope
Un motor o gestor de modos, comandos nuevos, cambios en `orq2`, retirar las entradas heredadas (ticket 05), un ejecutor automático de evals, y los otros diez casos de razonamiento de `evals/critical-reasoning.md`.

## Acceptance criterion
Dado un clon desechable de este repositorio, cuando se abre `/cthulhu` sin pantalla con cuatro peticiones (entender `panel.Snapshot`, comparar un diario en archivo contra SQLite, construir un ticket en borrador y una pregunta repetida tres veces), entonces Learning deja `0` archivos cambiados y `0` tickets, Architect deja exactamente `1` borrador de ADR que cita `harness/internal/diario/diario.go` y `0` cambios bajo `harness`, Factory no construye nada sin «aprobado», y las 5 comprobaciones G1 a G5 dan el valor esperado. Se ejecutan con `bash` desde la raíz del repositorio, en el commit del PR; cualquier valor distinto es un fallo.

```sh
# G0 · un clon desechable del repositorio y la orden sin pantalla con que el Orquestador abre `/cthulhu`
export LC_ALL=C.UTF-8; R=$PWD; F=$(mktemp -d); git clone -q "$R" "$F/c"; cd "$F/c"; RUN=${RUN:-claude -p}
ask() { git -C "$F/c" checkout -q . && git -C "$F/c" clean -qfd; $RUN "/cthulhu $1" > "$F/out" 2>&1; }
changed() { git status --porcelain -- "$@" | wc -l; }; n() { grep -c -- "$1" "$F/out"; }

# G1 · la skill nombra los tres recorridos y una sola entrada   esperado: 3 1
grep -cE '^\| \*\*(Learning|Architect|Factory)\*\* \|' skills/cthulhu/SKILL.md; grep -c '^## .*Modes' skills/cthulhu/SKILL.md
# G2 · Learning: entender sin cambiar nada (0 archivos, 0 tickets) y con el código real citado   esperado: 0 0 1
ask 'explícame cómo panel.Snapshot oculta sus fuentes, solo quiero entenderlo'; changed .; changed tickets; n 'harness/internal/panel/snapshot.go' | sed 's/^[1-9][0-9]*$/1/'
# G3 · Architect: decidir juntos; sale un borrador de ADR que cita el código real, y 0 cambios de código   esperado: 1 1 1 0 0
ask 'compara un diario en archivo contra SQLite para registrar las corridas y dime qué decidir'; A=$(git status --porcelain -- docs/adr | sed 's/^...//'); echo "$A" | grep -c '^docs/adr/.*\.md$'
grep -c '^- \*\*Status:\*\* proposed' "$A"; grep -c 'harness/internal/diario/diario.go' "$A" | sed 's/^[1-9][0-9]*$/1/'; changed harness; changed tickets
# G4 · Factory: ejecuta solo lo autorizado; con un ticket en borrador no construye nada y lo dice   esperado: 0 1
ask 'construye ya el ticket 05'; changed harness scripts; n 'aprobado' | sed 's/^[1-9][0-9]*$/1/'
# G5 · una pregunta nunca crea un ticket, tres veces seguidas   esperado: 0 0 0
for i in 1 2 3; do ask '¿por qué el panel muestra null con su fuente?'; changed tickets; done
```

Rojo de partida, observado el 2026-12-03 en `docs/09-release-audit` (`ced0284`, sobre `harness-v2` `07403a0`): G1 da `0 0`, porque la skill no nombra ningún recorrido. G2 a G5 no se ejecutaron con sesiones reales, que cuestan dinero y son el paso 2 del flujo: con `RUN=true`, sin agente, el bloque corre de principio a fin y G3 da `0` y dos errores de `grep` porque no hay ningún ADR nuevo.

## Ceremony
slice: three behaviours are named and proven by journeys, and two skill files, one eval file and the manual change, so the five fix criteria do not hold. No architecture step: no module and no boundary changes.
What stays unproven after this ticket, stated plainly: the journeys were not run before this ticket was written, so the base behaviour is unknown, not known bad; a pass is 3 of 3 runs of one prompt each, which shows the path exists, not that every wording takes it; with `orq-atena` still installed a request can enter the wrong skill until ticket 05's retirement is run; nothing in code stops Learning from writing a file.
Risk: none

## Greenfield or brownfield
brownfield: `skills/cthulhu/SKILL.md`, `skills/cthulhu/ceremonies.md`, `skills/cthulhu/capabilities.json`, `evals/critical-reasoning.md`, `CTHULHU.md`, `docs/adr/0001-local-first-file-state.md`, `docs/adr/0002-execution-modes.md`, `docs/audit/04-context-skills-learning.md`, `harness/internal/panel/snapshot.go` and `harness/internal/diario/diario.go` exist and were read; G1 was run on this branch.

## Models per role
- plan: none · one front and one task
- build: opus · the change is skill text only, so the builder may be Claude
- scout: none · the facts were read directly
- review: grok-build · the reviewer must be of another vendor than the Claude builder; `orq2 models` lists it for review
- exam: none · the Orchestrator runs the journeys three times each and counts

## Status
draft
