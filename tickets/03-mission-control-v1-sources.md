# Ticket 03 · Mission Control reads the V1 process: tickets, receipts and exam results

## Type and value
Class: change
Type: feature
Language: es
Value: Miguel ve en Mission Control el trabajo real de hoy y no el proceso antiguo: qué ticket espera su «aprobado», qué commit tiene recibo y resultado de examen, y qué frente está construyendo o verificando. Hoy, en este mismo repositorio, `orq2 panel --json` da `null` en decisiones y en evidencia porque solo lee `.orq/slices` (`docs/architecture/ARCHITECTURE.md:140`, `:293`); tras este ticket esos tres bloques salen de `tickets/*.md`, de la carpeta de evidencia y de git, y lo que no se sabe sigue diciendo `null` con su fuente.

## Functional requirements
- FR1: Cada ticket de `tickets/*.md` con estado `draft` y completo según `orq2 ticket check` aparece como una decisión pendiente de tipo `approveTicket`, identificada por su ruta y con fuente `tickets/<archivo>#Status`. Un ticket aprobado o un borrador incompleto no genera decisión; el incompleto sigue en el backlog como `draft`. Se comprueba con B2.
- FR2: La evidencia sale de la carpeta `<evidence>/<producto>/<NN>/`: una fila por cada `receipt-<prefijo>.md`, con el SHA de su línea `**Commit:**`, la ruta del recibo y el veredicto del `exam-<prefijo>.txt` de la misma carpeta: `FAIL` si alguna línea empieza por `FAIL `, `PASS` si hay alguna `PASS ` y ninguna `FAIL `, y `null` en otro caso. Las filas se ordenan por ruta. Se comprueba con B3.
- FR3: Un recibo sin resultado de examen muestra el veredicto `null` con la ruta del examen esperado como fuente. Se comprueba con B4.
- FR4: `<evidence>` es la variable `CTHULHU_EVIDENCE` o, si no existe, `~/cthulhu-evidence`; `<producto>` es el nombre del producto de `.orq/PROYECTO.md` en minúsculas, con cada tramo que no sea letra o número convertido en `-`. Se comprueba con B3 y B8.
- FR5: Un frente cuya rama sigue la convención `feat|fix|refactor|test|chore/<NN>-<slug>` y cuyo `tickets/<NN>-*.md` existe muestra `builder` como responsable. Su estado es `verifying` si un recibo de esa entrega nombra la punta de la rama, `building` si el ticket está aprobado y no hay tal recibo, y `null` en cualquier otro caso. Se comprueba con B5 y B6.
- FR6: Una rama fuera de esa convención sigue como hoy: responsable y estado `null` con fuente `unrecorded`. Se comprueba con B7.
- FR7: Si la carpeta de evidencia no existe o no se puede leer, la evidencia es `null` con su fuente y el estado del frente es `null` con la ruta que se esperaba leer; nunca `[]` ni `building`. Si la carpeta existe y no contiene recibos del producto, la evidencia es `[]`. Se comprueba con B6, B8 y B9.
- FR8: Los datos del proceso antiguo (`.orq/slices`, `.orq/recibos.jsonl`) se siguen mostrando cuando existen, después de los de V1, y la fuente de cada bloque nombra las dos procedencias. Se comprueba con B8 y con la prueba `TestSnapshotV1Golden`, que no cambia.
- FR9: `schemaVersion` sigue en `1`: no se añade, quita ni cambia de tipo ningún campo; solo aparecen valores nuevos (`approveTicket`, `builder`, `building`, `verifying`) y fuentes nuevas, que `docs/mission-control/view-model.md` documenta. Se comprueba con B1 y B11.
- FR10: El panel sigue sin escribir nada, ni en el proyecto ni en la carpeta de evidencia. Se comprueba con B10.

## Non-functional requirements
- NFR1 (schema): `schemaVersion` is `1` and the golden fixture `harness/internal/panel/testdata/view-model.v1.golden.json` is byte-identical: sha256 `0f145919f0f4ab440d7d9f64517211bb21a0434783bfce9aa776c6cf18a97f4b` (B11).
- NFR2 (read-only): 0 files created or modified under the project root or the evidence folder (B10); `TestLeerNoEscribe` stays green.
- NFR3 (bounded reads): evidence files are read with the existing caps, 1 MiB per file and 1,024 entries per directory scan, opened with `O_NOFOLLOW`; at most 100 receipts are kept, the cap the receipt log already has (`docs/mission-control/view-model.md:32`).
- NFR4 (deadline): the one new git query (branch heads) runs under the 1 s deadline the worktree query already uses (`harness/internal/panel/snapshot.go:268`); 0 network calls.
- NFR5 (unknown stays unknown): 0 fields go from `null` to a value without a source that was read; a missing source keeps its label (`docs/architecture/ARCHITECTURE.md:261`, INV-08).
- NFR6 (snapshot time): `orq2 panel --json` on the acceptance fixture exits in under 2 s.

## Implementation criteria
- What exists: `buildDecisions`, `buildEvidence` and `buildWorkstreams` read only the legacy slice state (`harness/internal/panel/snapshot.go:427`, `:452`, `:372`); the owner role is `worker` only for a branch in a slice's `equipo` (`snapshot.go:411-414`) and the state of a git-only row is always null (`snapshot.go:420`). Tickets are already read for the backlog with `ticket.Check` (`snapshot.go:311-327`): reuse that read, do not add a second one.
- Evidence layout is the one the chain already writes: `<evidence>/<product>/<NN>/receipt-<short sha>.md` and `exam-<short sha>.txt` (`skills/cthulhu/ceremonies.md:83`, `:89`); `<evidence>` is `~/cthulhu-evidence` (`skills/cthulhu/ceremonies.md:79`). The receipt's SHA is the first 40-hex value on its `**Commit:**` line (`templates/delivery/verification-receipt.md:21`). A file name prefix of 7 to 40 hex characters is accepted.
- The evidence root is injected like the other host sources: `snapshot(root, meminfo, vivos, panes)` already takes them as parameters (`harness/internal/panel/snapshot.go:57`), so tests pass a temp folder and `Snapshot` resolves `CTHULHU_EVIDENCE`.
- Source labels: an evidence path is written as `<evidence>/<product>/<NN>/<file>`, with the literal prefix `<evidence>`, so a label never leaks the home folder; the `path` value is the absolute path, so the Owner can open it. Aggregate sources list V1 first, then legacy, joined with ` + ` (`docs/mission-control/view-model.md:7`).
- Null-with-source rule, unchanged: a `null` carries the source that was expected (`docs/mission-control/view-model.md:5`); a list is `[]` only when at least one of its sources was readable and held no record.
- States are derived from the stores, with no new state file (`docs/architecture/ARCHITECTURE.md:232`). Only `building` and `verifying` are derivable today: the reviewer's accept has no file, so no later state is shown.
- Red first: each new behaviour has a test committed failing before its fix, with the failing output in the builder's findings (`criteria/quality-testing.md` QT4). Expected values come from this ticket, not from a run of the code (QT2).
- Hard cases, each mapped to a test: no `tickets/` folder; an incomplete draft (B2); an approved ticket (B2); two receipts for one delivery; a receipt without a `**Commit:**` line; a receipt whose file name prefix does not match its SHA; an exam with both `PASS` and `FAIL` lines; a symlinked evidence folder (ignored, as `snapshot_test.go:126` does for sources); 1,025 files in one folder; a branch `feat/01-x` with no ticket 01; a product with no name (evidence null with its source); legacy and V1 evidence together (FR8).
- Builder zone: `harness/internal/panel/**` and `docs/mission-control/view-model.md`. Nothing in `harness/internal/cli/**`, `harness/internal/slice/**`, `harness/internal/ticket/**`, `harness/internal/missioncontrol/**` or `harness/cmd/**`.
- Exam: acceptance is one script with fixed expected values, so no separate Examiner. The Orchestrator copies the B0 to B11 block verbatim into `exam.sh` and hashes it. The script needs `jq`; if the exam box lacks it, those checks run outside on the same SHA and are reported apart.
- Mutation: `harness/tools/mutar` on the functions that decide the decision kind, the exam verdict and the workstream state.

## Flow
1. The Owner reads this ticket back and answers «aprobado»; `orq2 ticket check --ready tickets/03-mission-control-v1-sources.md` exits 0 and the ticket lands on `harness-v2` as a `docs(03)` commit.
2. The Orchestrator runs the acceptance script on the base, saves the failing output, writes `exam.sh` and records its hash.
3. The builder works on `feat/03-mission-control-v1-sources` in its own worktree: red tests, the three readers, the update of `docs/mission-control/view-model.md`; it runs the verify skill and fills `.cthulhu/receipt.md`.
4. The Orchestrator does the host steps (push, PR with the receipt, hashed exam on the head) by hand, or with `orq2 deliver` if ticket 02 is already integrated.
5. A reviewer of another vendor fills the rubric on that SHA; `criteria/frontend-ux.md` FE1 applies to the data map, because every shown field keeps a row in `docs/mission-control/view-model.md`.
6. On accept, with checks green, the PR is merged on that exact SHA. Close: `docs/deliveries/03/recap-slice.md` and one lesson.

## C4
- Context: the Owner reads Mission Control (`orq2 panel --json` today, the `cthulhu` screen once ticket 01 is integrated); the panel reads one project checkout, the evidence folder and the host, and writes nothing.
- Container: the existing `orq2` binary; no new binary and no service.
- Component: `harness/internal/panel/snapshot.go` (`buildDecisions` `:427`, `buildEvidence` `:452`, `buildWorkstreams` `:372`, `checkedOutBranches` `:264`) and its bounded readers in `harness/internal/panel/leer.go`; the model types in `harness/internal/panel/view_v1.go` do not change.
- Stack: Go 1.25 standard library, git.

## Trade-offs
| Option | For | Against | Decision |
|---|---|---|---|
| Evidence from the receipt and exam files of the evidence folder | Local, bounded and offline; it is where the chain already puts them (`skills/cthulhu/ceremonies.md:83`, `:89`); no Go code calls `gh` today | The folder is written by the Orchestrator, so a missing copy shows as no evidence; nothing is there yet for this repo | chosen |
| PR state through `gh pr list` | Shows open PRs and check status (`docs/architecture/ARCHITECTURE.md:143`) | A network call inside a view that reloads every 5 seconds; `gh` is not used anywhere in the harness; needs a timeout and an offline answer | rejected for this slice; a later one |
| Keep the legacy sources next to the V1 ones | The frozen golden fixture and its tests stay byte-identical; a project still on `orq slice` loses nothing | Two procedences in one list | chosen |
| Replace the legacy sources | One process on screen | Breaks the v1 golden fixture and needs a schema decision | rejected |
| No change to `schemaVersion` | Only new string values and sources; the TUI of ticket 01 reads the same fields | A consumer that listed the allowed kinds must learn `approveTicket` | chosen |
| `schemaVersion` 2 with ticket fields | Could carry revision and ceremony | A model change no screen needs yet | rejected |
| Decision only for a complete draft | The Owner is asked only what he can answer with «aprobado» | An incomplete draft is visible only in the backlog | chosen |
| Decision for every draft | Nothing hidden | A draft still being written is Atena's work, not an Owner decision | rejected |
| Product folder from the product name | No new config key | A renamed product loses its evidence link until the folder is renamed | chosen |
| A new `evidence` key in `.orq/config.json` | Explicit | A config change for one reader | rejected |

## ADR
Status: proposed
Context: Mission Control must show V1 evidence, and there are two candidate sources: the files the Orchestrator copies to the evidence folder, and the PR on GitHub. `docs/architecture/ARCHITECTURE.md:143` names both as the target.
Decision: This slice reads only local files: `tickets/*.md`, `<evidence>/<product>/<NN>/receipt-*.md` and `exam-*.txt`, plus git branch heads. No `gh` call. The view model stays at `schemaVersion` 1.
Consequences: The panel keeps working offline and within its read caps, and views stay projections of file and git state (`docs/adr/0001-local-first-file-state.md`). PR and CI state are not shown until a later slice adds them under a timeout. To revert, remove the three V1 readers; the legacy readers are untouched.

## Out of scope
Estado de PR o de CI por `gh`, campos nuevos o `schemaVersion` 2, la última actividad de un frente V1, decisiones por aprobaciones caducadas, prioridades e ideas, cambios en la pantalla `cthulhu` y cualquier escritura.

## Acceptance criterion
Dado un proyecto de prueba con el ticket 01 aprobado, un borrador completo `tickets/02-draft.md`, un borrador incompleto, un frente `feat/01-demo` en un worktree y una carpeta de evidencia con un recibo y un examen de ese commit, cuando se ejecuta `orq2 panel --json`, entonces hay exactamente una decisión `approveTicket`, la evidencia muestra ese SHA con veredicto `PASS`, el frente dice `builder` y `verifying`, y las 11 comprobaciones B1 a B11 dan el valor esperado. Se ejecutan con `bash` desde la raíz del repositorio, en el commit del PR; cualquier valor distinto es un fallo.

```sh
# B0 · proyecto de prueba: tres tickets, dos frentes en worktrees y una carpeta de evidencia
export LC_ALL=C.UTF-8; R=$PWD; F=$(mktemp -d); mkdir -p "$F/bin" "$F/root/.orq" "$F/root/tickets" "$F/empty" "$F/ev/demo/01" "$F/ev/demo/02"
(cd "$R/harness" && go build -o "$F/bin/orq2" ./cmd/orq); cd "$F/root"; git init -q -b main .
printf '# Demo · ficha viva\n\n## Qué es\n- Producto de prueba\n' > .orq/PROYECTO.md; echo '{"owner":"Miguel"}' > .orq/config.json
cp "$R/tickets/01-mission-control-tui.md" tickets/
sed '/^## Status$/,$d' tickets/01-mission-control-tui.md > tickets/02-draft.md; printf '## Status\ndraft\n' >> tickets/02-draft.md
printf '# Ticket 03 · incomplete\n\n## Status\ndraft\n' > tickets/03-incomplete.md
git add -A; git -c user.name=exam -c user.email=exam@example.invalid commit -q -m 'docs(01): approved ticket'
git worktree add -q "$F/wt1" -b feat/01-demo; git worktree add -q "$F/wt2" -b side/experiment
H=$(git rev-parse feat/01-demo); S=$(printf %.8s "$H"); Z=1111111111111111111111111111111111111111
printf -- '- **Commit:** `%s` on `feat/01-demo`\n' "$H" > "$F/ev/demo/01/receipt-$S.md"; printf 'PASS A1 builds\nPASS A2 width\n' > "$F/ev/demo/01/exam-$S.txt"
printf -- '- **Commit:** `%s` on `feat/02-x`\n' "$Z" > "$F/ev/demo/02/receipt-11111111.md"
view() { CTHULHU_EVIDENCE="$1" "$F/bin/orq2" panel --json | jq -r "$2"; }
touch "$F/stamp"

# B1 · el esquema no cambia                              esperado: 1
view "$F/ev" .schemaVersion
# B2 · una sola decisión: el borrador completo           esperado: tickets/02-draft.md approveTicket tickets/02-draft.md#Status
view "$F/ev" '.decisions.value[] | "\(.workstreamId.value) \(.kind.value) \(.kind.source)"'
# B3 · evidencia del SHA exacto, con veredicto del examen   esperado: <H> PASS <evidence>/demo/01/receipt-<S>.md#Commit
view "$F/ev" '.evidence.value[0] | "\(.sha.value) \(.verdict.value) \(.sha.source)"' | sed "s/$H/<H>/; s/$S/<S>/"
# B4 · recibo sin examen: veredicto nulo con su fuente   esperado: 1111111111111111111111111111111111111111 null <evidence>/demo/02/exam-11111111.txt
view "$F/ev" '.evidence.value[1] | "\(.sha.value) \(.verdict.value) \(.verdict.source)"'
# B5 · el frente del ticket 01: builder, verificando     esperado: feat/01-demo builder verifying
view "$F/ev" '.workstreams.value[] | select(.branch.value=="feat/01-demo") | "\(.branch.value) \(.ownerRole.value) \(.state.value)"'
# B6 · sin recibo de ese SHA: construyendo, y evidencia vacía, no nula   esperado: building true
view "$F/empty" '(.workstreams.value[] | select(.branch.value=="feat/01-demo") | .state.value), (.evidence.value == [])'
# B7 · una rama fuera de la convención sigue sin dueño ni estado   esperado: null unrecorded null unrecorded
view "$F/ev" '.workstreams.value[] | select(.branch.value=="side/experiment") | "\(.ownerRole.value) \(.ownerRole.source) \(.state.value) \(.state.source)"'
# B8 · carpeta de evidencia ausente: nulo con su fuente, nunca vacío   esperado: null <evidence>/demo/*/receipt-*.md + .orq/recibos.jsonl + .orq/slices/*.json#recibo
view "$F/missing" '"\(.evidence.value) \(.evidence.source)"'
# B9 · y entonces el estado del frente es desconocido, no «construyendo»   esperado: null <evidence>/demo/01/receipt-*.md
view "$F/missing" '.workstreams.value[] | select(.branch.value=="feat/01-demo") | "\(.state.value) \(.state.source)"'
# B10 · solo lee: nada nuevo en el proyecto ni en la evidencia   esperado: 0
find "$F/root" "$F/ev" -newer "$F/stamp" | wc -l
# B11 · el modelo v1 congelado no cambia y sus pruebas siguen verdes   esperado: 0f145919f0f4ab440d7d9f64517211bb21a0434783bfce9aa776c6cf18a97f4b 3
sha256sum "$R/harness/internal/panel/testdata/view-model.v1.golden.json" | cut -c1-64
cd "$R/harness" && go test -count=1 -v ./internal/panel/ -run '^(TestSnapshotV1Golden|TestSnapshotMissingSourceKeepsProvenance|TestLeerNoEscribe)$' | grep -c '^--- PASS'
```

Rojo de partida, observado el 2026-12-03 en `harness-v2` (`07403a0`): B2 falla con `jq: error (at <stdin>:176): Cannot iterate over null (null)` porque las decisiones son `null`; B3 y B4 dan `null null null`; B5 da `feat/01-demo null null`; B6 da `null` y `false`; B8 da `null .orq/recibos.jsonl + .orq/slices/*.json#recibo`, sin la carpeta de evidencia en la fuente; B9 da `null unrecorded`. B1 (`1`), B7 (`null unrecorded null unrecorded`), B10 (`0`) y B11 (ese sha256 y `3`) ya dan el valor esperado en la base: son guardias de regresión, no parte del rojo.

## Ceremony
slice: an existing package gains three readers and a new host source, more than three files change (the reader, its tests, the view-model document), and the meaning of two fields grows, so the five fix criteria do not hold.
What stays unproven after this ticket, stated plainly: this repository has no receipt or exam result under `~/cthulhu-evidence/cthulhu/<NN>/` yet (that folder holds `BACKLOG.md`, `CLAUDE.md`, `atena`, `canal` and `sesiones`), so the Owner sees `[]` there until a delivery copies them; `builder` is inferred from the branch name and its ticket, not recorded by anyone; the `cthulhu` screen of ticket 01 is not on `harness-v2`, so how it draws the new values `approveTicket`, `building` and `verifying` is not checked here; PR and CI state stay invisible.
Risk: none

## Greenfield or brownfield
brownfield: `harness/internal/panel/snapshot.go`, `harness/internal/panel/view_v1.go`, `harness/internal/panel/snapshot_test.go`, `harness/internal/panel/testdata/view-model.v1.golden.json`, `harness/internal/ticket/ticket.go`, `docs/mission-control/view-model.md`, `docs/architecture/ARCHITECTURE.md`, `docs/BACKLOG.md`, `skills/cthulhu/ceremonies.md`, `templates/delivery/verification-receipt.md`, `.orq/PROYECTO.md` and `criteria/quality-testing.md` exist and were read; `orq2 panel --json` was run on this repository.

## Models per role
- plan: none · one front in one package, so no plan and no plan review
- build: codex · the same builder the Owner chose for ticket 01, and the one that built this package (`docs/PRODUCT.md:41`); `orq2 models` lists Codex as a key decision only, so this line is the Owner's call
- scout: none · the facts were read directly
- review: opus · a fresh read-only session of another vendor than the Codex builder; `grok-build` is the alternative

## Status
draft
