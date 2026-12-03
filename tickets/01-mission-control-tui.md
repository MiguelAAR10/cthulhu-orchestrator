# Ticket 01 · Mission Control TUI accepted through the full gate

## Type and value
Class: change
Type: feature
Language: es
Value: Miguel ve el estado real de su producto (qué le toca decidir, frentes abiertos, evidencia, RAM, agentes vivos y modelos) con un solo comando, `cthulhu`, en una terminal de 80 columnas junto a sus agentes, sin abrir un navegador ni leer JSON; lo que no se sabe dice `unknown` con su fuente y nunca se inventa. Además es la primera entrega de Cthulhu V1 que pasa la compuerta completa: 9 de 9 comprobaciones de aceptación en verde sobre el commit exacto que se integra.

## Functional requirements
- FR1: `cthulhu --root DIR --once` imprime una sola pantalla con los datos de `panel.Snapshot(DIR)` y termina con código 0; sin `--once` abre la pantalla interactiva. Se comprueba con A1.
- FR2: El ancho sale de `--width` cuando se pasa; si no, de `COLUMNS`; si no, 100. Con `COLUMNS=80` ninguna línea pasa de 80 columnas y con `COLUMNS=100` la pantalla ocupa 100. Se comprueba con A2 y A3.
- FR3: La salida de `--once` hacia una tubería es texto plano, sin secuencias de escape. Se comprueba con A4.
- FR4: Un campo nulo se muestra como `unknown (<fuente>)` con la fuente completa: nunca recortada con `…`, tampoco a 80 columnas ni en la cabecera compacta ni cuando faltan los dos valores de RAM. Se comprueba con A5 y A6.
- FR5: Una lista conocida y vacía se muestra como `none (<fuente>)`, nunca como `unknown`, tanto en la lista como en la hoja de detalle que abre `Enter`. Se comprueba con A7 y con la prueba `TestSheetKnownEmptyRendersNone`.
- FR6: Solo existen cuatro colores: fondo `#0a0a09`, texto `#e9e7e1`, tenue `#8b887f` y alerta `#c1121f`. La alerta aparece únicamente en filas `[!]` y `[✗]`. Todo estado lleva su prefijo de texto: `[!]`, `[✗]`, `[✓]`, `[·]` o `[?]`, también en los títulos y las tareas de la hoja de detalle. Los colores de reserva para terminales de 16 o 256 colores son aproximaciones de esos cuatro. Se comprueba con A8 y con la prueba `TestAlertHueOnlyOnAlertRows`, que usa el camino real de pintado.
- FR7: Con la hoja de detalle abierta, `j` y `k` recorren sus tareas: en 80×24, con 12 tareas relacionadas, cada una llega a verse. `Esc` vuelve a la lista. Se comprueba con la prueba `TestSheetReachesEveryTask`.
- FR8: La tira de etapas T·C·A·D·D muestra solo la fase registrada; no marca como superada ninguna etapa que el dato no diga. Se comprueba con la prueba `TestStageStripShowsOnlyRecordedPhase`.
- FR9: La pantalla se recarga con `r` y cada 5 segundos. Hay como máximo una carga en curso; un resultado más viejo que el que ya se muestra se descarta. Se comprueba con las pruebas `TestOneSnapshotLoadInFlight` y `TestStaleSnapshotIsDropped`.
- FR10: Si una recarga falla, la pantalla conserva los últimos datos buenos y muestra `refresh error:` con el motivo. Se comprueba con la prueba `TestRefreshErrorKeepsLastFrame`.
- FR11: La fila seleccionada siempre queda visible, también con una sola línea de espacio, y ninguna línea excede el ancho de la terminal. La revisión lo comprueba contra las pruebas del paquete.

## Non-functional requirements
- NFR1 (width): at 80 columns the widest line of `--once` is exactly 80 cells; at 100 it is exactly 100 (A2, A3).
- NFR2 (bounded concurrency): at most 1 snapshot load in flight at any time; 0 frames overwritten by an older result.
- NFR3 (palette): exactly 4 colour literals in the non-test sources of `harness/internal/missioncontrol` and `harness/cmd/cthulhu` (A8).
- NFR4 (purity): `View` performs 0 reads of the environment or of the terminal; the Lip Gloss renderer and its colour profile are built in `main` and passed in.
- NFR5 (dependencies): exactly 3 direct external modules in `harness/go.mod` (Bubble Tea, Lip Gloss, Bubbles, all MIT, versions pinned with `go.sum`); 0 new ones in this ticket.
- NFR6 (read-only): 0 writes to the project root; the TUI only calls `panel.Snapshot`.
- NFR7 (first frame): `--once` on the fixture of the acceptance criterion exits in under 2 s.
- NFR8 (accessibility in a terminal): every action is reachable by keyboard and every status is readable without colour; `criteria/frontend-ux.md` FE3 is read as "80 columns and keyboard alone" and its browser budgets (decision 8, FE6) do not apply to a terminal.

## Implementation criteria
- Brownfield acceptance, not a rebuild: the code exists on `feat/02-mission-control-tui` (`2c44537`, `151b097`), built by a Gemini builder through `agy`. Round 1 was rejected by Codex; its findings are the builder's `.cthulhu/review-round1.md`. This ticket is the contract for the fix round and for the first full gate.
- Red first: each of the seven named tests is committed failing before its fix, and the failing output is pasted in the builder's findings (QT4). The acceptance commands are also shown failing on the parent (Flow step 3).
- Data map (FE1): `docs/mission-control/view-model.md` is the map; every shown field is one of its rows, with its `source`. No new field.
- States (FE2): empty (`none`), unknown (`unknown (<source>)`), error (`refresh error:`), partial (a snapshot with some null fields renders the rest), loading (the previous frame stays until the one load in flight returns).
- Layering: `missioncontrol` is a pure model, update and view over a `panel.ViewV1`; `cmd/cthulhu` wires the snapshot, the tick and the renderer. `harness/internal/arch_test.go` stays green; no new boundary guard, because the ticket names no new forbidden import.
- One function lists the selectable rows, shared by the model and the view. No unused colour or style remains.
- Async: each load carries a sequence number; `r` and the tick are ignored while a load is in flight; a result with a lower number than the frame shown is dropped.
- Hard cases, each mapped to a check: null with a long source at 80 columns (A5), both RAM values null (FR4), known-empty list and sheet (A7, FR5), 12 related tasks at 80×24 (FR7), a one-line viewport (FR11), a terminal narrower than 5 cells (FR11), an older result arriving after a newer one (FR9), `r` pressed during a load (FR9), a failed refresh (FR10), long unicode titles (A2).
- Builder zone: `harness/cmd/cthulhu/**`, `harness/internal/missioncontrol/**`, `harness/go.mod`, `harness/go.sum`, `docs/mission-control/tui.md`, and the verify skill folder it is handed. Nothing in `harness/internal/panel/**` or `harness/internal/cli/**`.
- Verify skill, first version, one command, written by Atena on the host into the builder's workspace as `.agents/skills/verify-cthulhu/SKILL.md`: `cd harness && go build ./... && go vet ./... && go test ./internal/missioncontrol/ ./cmd/cthulhu/ ./internal/`.
- Exam: acceptance is one script with fixed expected values, so no separate Examiner. The Orchestrator copies the A0 to A9 block of the acceptance criterion verbatim into `exam.sh`, records its sha256 and the contract's before it fetches the fixed branch, and runs it boxed on the PR head.
- Mutation: `harness/tools/mutar` on the changed functions that decide load ordering and row selection; each `LIVED` mutant is a finding for the builder.

## Flow
1. The Owner reads this ticket back and answers «aprobado»; `orq2 ticket check --ready tickets/01-mission-control-tui.md` exits 0.
2. The approved ticket lands on the base branch `harness-v2` as a `docs(01)` commit, before anything else moves. The builder rebases `feat/02-mission-control-tui` on it in its own workspace, so the PR head contains the ticket.
3. The Orchestrator runs the acceptance script on the parent of the first builder commit and saves the failing output as evidence. A slice whose acceptance never failed on the parent does not count.
4. The Orchestrator writes `exam.sh` from the acceptance criterion and records `exam.sha256` and `contract.sha256` in `~/cthulhu-evidence/exam/cthulhu-01/`.
5. Atena writes the verify skill into the builder's workspace. The builder finishes its fix round under a three-part fix brief (finding and ticket line quoted verbatim, effort cap, verify command), commits the skill, runs it on its final commit and fills `.cthulhu/receipt.md`.
6. The Orchestrator fetches the branch, pushes it, opens the PR with `gh pr create --base harness-v2 --head feat/02-mission-control-tui`, puts the receipt in the PR body and copies it to evidence. The receipt names the PR head SHA.
7. The Orchestrator runs the hashed exam boxed on that head SHA and saves `exam-<short sha>.txt`. A check that cannot run in the box is run outside on the same SHA and reported apart.
8. A reviewer of another vendor than the builder fills the rubric on that SHA: Spec findings quote a line of this ticket, Standards findings cite an FE or QT id. Round 1 is history, not this ticket's review.
9. On accept, with checks green, the Orchestrator merges the PR on that exact SHA. On reject, the builder fixes its own findings and steps 5 to 8 repeat; a second failed receipt starts a fresh builder from this ticket.
10. Close: `docs/deliveries/01/recap-slice.md` with hours from the `aprobado` commit to the merge commit, repair rounds and Owner minutes filled in, and one lesson.

## C4
- Context: the Owner runs `cthulhu` in a terminal next to his agents; it reads one project checkout and the host (RAM, live agents) and writes nothing.
- Container: one new binary, `harness/cmd/cthulhu`, beside the existing `harness/cmd/orq`.
- Component: `harness/internal/missioncontrol` (model, update, view, styles) over `harness/internal/panel` (`panel.Snapshot`, `panel.ViewV1`, frozen in `docs/mission-control/view-model.md`).
- Stack: Go 1.25, Bubble Tea v1.3.11, Lip Gloss v1.1.1, Bubbles v1.0.1.

## Trade-offs
| Option | For | Against | Decision |
|---|---|---|---|
| Terminal UI in the `cthulhu` binary | No browser and no server: it costs a few MB of RAM beside agents that take about 1.5 GB each; it lives where the Owner already works; `--once` makes it checkable by a command | Fixed-width text only, no images; a terminal screenshot is taken by hand | chosen, decided by the Owner, for RAM |
| Localhost web page | Richer layout, the existing web criteria and browser tools apply | A browser tab plus a server take RAM the agents need; the exam box cannot see a browser | rejected, decided by the Owner |
| Bubble Tea, Lip Gloss and Bubbles | Proven key handling, resize and styling; less code to own | The harness's first external dependencies: supply chain, upgrades and a larger binary | chosen, approved by the Owner |
| Standard library only, hand-written ANSI | Keeps the harness at zero dependencies | Rebuilds input, resize and width handling that already exist and are tested upstream | rejected |
| Acceptance script hashed by the Orchestrator | One front, fixed expected values, no extra agent | The keyboard journeys (FR5, FR7 to FR10) rest on tests the builder wrote, checked by the reviewer and by mutation rather than blind | chosen for this slice |
| Separate blind Examiner | Fully blind checks of the keyboard journeys | Needs a frozen Go interface for the model, which this slice does not freeze; one more agent | rejected for now, revisit when a journey is the acceptance |
| Fix the existing branch | Keeps working code and its two golden frames; one round of known findings | Round-1 design choices stay | chosen |
| Rebuild from the ticket | Clean start | Throws away work whose findings are specific and fixable | rejected unless a second receipt fails |

## ADR
Status: proposed
Context: The harness module had no external dependency (`harness/go.mod` on `harness-v2` holds only `module orq` and `go 1.25`). Mission Control needs keyboard input, resize and styled text in a terminal, and the Owner chose a terminal UI over a localhost page for RAM.
Decision: Allow exactly three direct external modules in the harness, Bubble Tea, Lip Gloss and Bubbles from charmbracelet (MIT), pinned in `go.mod` and `go.sum`, imported only by `harness/internal/missioncontrol` and `harness/cmd/cthulhu`. No other package of the harness may import them.
Consequences: The TUI is small and conventional. The harness now carries third-party code to audit and upgrade, and `go build` needs the module cache or network once. To revert, delete `harness/cmd/cthulhu` and `harness/internal/missioncontrol` and the three `require` lines; `orq2` is untouched.

## Out of scope
Campos de datos nuevos o cambios al modelo v1 (`harness/internal/panel`), cualquier acción que escriba (aprobar, aceptar, rechazar, lanzar), la versión web o localhost, instalar `cthulhu` en el `PATH`, y las otras dos rebanadas de V1 (texto de la landing y `orq metrics`).

## Acceptance criterion
Dado un proyecto de prueba con un frente abierto, sin decisiones pendientes, sin evidencia y sin prioridades registradas, cuando se ejecuta `COLUMNS=80 cthulhu --root DIR --once`, entonces la pantalla mide exactamente `80` columnas, muestra `unknown (unrecorded)` con la fuente completa, muestra `none (` en las dos listas vacías, y las 9 comprobaciones A1 a A9 dan el valor esperado. Se ejecutan desde la raíz del repositorio, en el commit del PR; cualquier valor distinto es un fallo.

```sh
# A0 · proyecto de prueba
export LC_ALL=C.UTF-8; R=$PWD; F=$(mktemp -d); mkdir -p "$F/root/.orq/slices"; cd "$F/root"
git init -q -b main .
printf '# Demo · ficha viva\n\n## Qué es\n- Producto de prueba\n' > .orq/PROYECTO.md
: > .orq/recibos.jsonl; echo '{"roles":{}}' > .orq/config.json
git -c user.name=exam -c user.email=exam@example.invalid commit -q --allow-empty -m init
git worktree add -q "$F/wt" -b feat/demo-workstream
frame() { COLUMNS=$1 "$F/cthulhu" --root "$F/root" --once; }

# A1 · compila y abre                        esperado: 0
cd "$R/harness" && go build -o "$F/cthulhu" ./cmd/cthulhu && frame 80 >/dev/null; echo $?
# A2 · 80 columnas                           esperado: 80
frame 80 | wc -L
# A3 · 100 columnas                          esperado: 100
frame 100 | wc -L
# A4 · texto plano en tubería                esperado: 0
frame 80 | grep -c "$(printf '\033')"
# A5 · ninguna fuente recortada              esperado: 0
frame 80 | grep -cE 'unknown \([^)]*(…|$)'
# A6 · lo nulo dice unknown con su fuente    esperado: 3 o más
frame 80 | grep -c 'unknown (unrecorded)'
# A7 · lo vacío dice none, no unknown        esperado: 3 y 0
frame 80 | grep -c 'none (\.orq/'; frame 80 | grep -c 'unknown (\.orq/'
# A8 · solo cuatro colores                   esperado: #0a0a09 #8b887f #c1121f #e9e7e1
ls internal/missioncontrol/*.go cmd/cthulhu/*.go | grep -v _test.go | xargs grep -ohiE '#[0-9a-f]{6}' | tr A-F a-f | sort -u | tr '\n' ' '
# A9 · recorridos de teclado y recarga       esperado: 7
go test -count=1 -v ./internal/missioncontrol/ ./cmd/cthulhu/ -run '^(TestSheetKnownEmptyRendersNone|TestSheetReachesEveryTask|TestAlertHueOnlyOnAlertRows|TestStageStripShowsOnlyRecordedPhase|TestRefreshErrorKeepsLastFrame|TestOneSnapshotLoadInFlight|TestStaleSnapshotIsDropped)$' | grep -c '^--- PASS'
```

Rojo de partida, observado el 2026-12-03: en la base `harness-v2` (`7a6af11`) no existe `harness/cmd/cthulhu`, así que A1 falla y con ella todas. En la ronda 1 (`151b097`) A2 da `100` porque `COLUMNS` se ignora, A8 da seis colores (`#0a0a0a #131313 #7d7970 #c1121f #c8bfa8 #ece7dc`) y A9 da `0` porque esas pruebas aún no existen; forzando `--width 80`, la fila del frente muestra `unknown (unr…` y A5 daría `1`.

## Ceremony
slice: an existing product gains a new binary and a new package, more than three files change, and it is the first delivery through the full gate, so the five fix criteria do not hold.
The risk flag below is for the three third-party modules, the harness's first. What stays unproven after this ticket, stated plainly: the keyboard journeys of A9 are builder-written tests, not blind checks; the PR gate, the product verify skill and the boxed exam have never run on this repo, so the first run may stall on the gate itself rather than on the code; the builder changed mid-slice from Gemini (`agy`, quota stop) to Codex, which inherits an open fix round; live agents and RAM come from the host, so they are checked for shape, not for value; no person has yet looked at the screen in a real 80-column terminal, and the receipt must carry that screenshot or an honest "not run".
Risk: external

## Greenfield or brownfield
brownfield: `harness/go.mod`, `harness/cmd/orq`, `harness/internal/panel`, `harness/internal/arch_test.go`, `docs/mission-control/view-model.md`, `criteria/frontend-ux.md`, `criteria/quality-testing.md`, `skills/cthulhu/ceremonies.md` and `.cthulhu/astra.md` exist here; on the branch `feat/02-mission-control-tui`, `harness/cmd/cthulhu/main.go`, `harness/internal/missioncontrol/view.go`, `docs/mission-control/tui.md` and the builder's `.cthulhu/brief.md`, `.cthulhu/fix-brief.md` and `.cthulhu/review-round1.md` were read.

## Models per role
- plan: none · one front and one task, so no plan and no plan review
- build: codex · `gpt-6.2-sol` at high effort, the strongest Go builder available; it takes over the existing branch from the Gemini builder, whose quota stopped the fix round, and fixes the open findings under the same fix brief; decided by the Owner («top models to close it well»)
- scout: none · the facts were read directly
- review: opus · Claude Opus 5.5, a fresh read-only session of another vendor than the Codex builder, frozen for the whole deliverable
- exam: none · the hashed acceptance script is deterministic; Grok runs one adversarial read of the PR head after the exam, as findings for the reviewer, not as a gate

## Status
approved
Approved by: Miguel, 2026-12-03
Approved revision: cc62e9364a610cd2ba5919f179223b9dc678329e815227f00edf55843fbfeecd
