# Ticket 03 · Mission Control reads the V1 process through the records of tickets 02 and 06

## Type and value
Class: change
Type: feature
Language: es
Value: Miguel ve en Mission Control el trabajo real de hoy y puede fiarse de lo que ve: qué ticket espera su «aprobado», qué pregunta de un builder le toca responder, qué commit tiene recibo y examen aprobado, y en qué está cada frente (construyendo, con pregunta, parado, cancelado, verificando o integrado) según los registros de las corridas, no según el nombre de la rama. Una aprobación caducada nunca se muestra como aprobada, un recibo de un commit viejo se muestra como `stale` con los dos SHA, y un recibo no se presenta como integración. Hoy, en este mismo repositorio, `orq2 panel --json` da `null` en decisiones y en evidencia porque solo lee `.orq/slices` (`docs/architecture/ARCHITECTURE.md:140`, `:293`), y muestra `approved` para un ticket editado después de aprobarse (`docs/audit/03-mission-control-verification.md` U03).

## Functional requirements
- FR1: Cada ticket de `tickets/*.md` con estado `draft` y completo según `orq2 ticket check` aparece como una decisión `approveTicket`, identificada por su ruta y con fuente `tickets/<archivo>#Status`. Un ticket aprobado o un borrador incompleto no genera decisión. Se comprueba con B2.
- FR2: El estado de un ticket se recalcula igual que `orq2 ticket check --ready`, con el Owner configurado: solo dice `approved` si la aprobación sigue vigente. Si el texto cambió después de aprobarse, o quien aprueba no es el Owner, dice `stale` con fuente `tickets/<archivo>#Status (revision)`. Se comprueba con B3.
- FR3: La evidencia sale de la carpeta `<evidence>/<producto>/<NN>/`, una fila por cada `receipt-<prefijo>.md`, ordenadas por ruta, con el SHA de su línea `**Commit:**` (si no son 40 caracteres hexadecimales, el SHA es `null` con su fuente) y la ruta del recibo. Se comprueba con B4.
- FR4: Un recibo solo vale para la punta de la rama que nombra su línea `**Commit:**`. Si la punta es otro commit, el veredicto es `stale` y su fuente dice la rama y el SHA de la punta, de modo que se ven los dos SHA. Si esa rama no existe, el veredicto es `null` con la rama como fuente. Se comprueba con B5.
- FR5: Cuando el recibo es de la punta, el veredicto sale del registro `exam-<prefijo>.json` que define el ticket 02, nunca de líneas `PASS` o `FAIL`: `PASS` si su `exit_code` es 0 y su `sha` es el del recibo, `FAIL` si el código no es 0, y `null` con la ruta del registro esperado como fuente si falta, no se puede leer o es de otro commit. Un `exam-*.txt` no se lee. Se comprueba con B4 y B6.
- FR6: Un frente se une a su ticket, su intento, su proceso y su SHA solo por los registros de corridas del ticket 06 (el evento de inicio nombra ticket, rol, rama, worktree, PID e instante de arranque), nunca por el nombre de la rama: el ticket 01 vive en `feat/02-mission-control-tui`. Una rama sin registro sigue como hoy, con responsable y estado `null` y fuente `unrecorded`, se llame como se llame. El responsable es el rol del registro. Se comprueba con B7 y B8.
- FR7: El estado de un frente sale de su última corrida y de la evidencia, y cada valor lleva su fuente: `integrated` si existe el registro `integrated-<prefijo>.txt` del ticket 02 para la punta; `question` si la corrida terminó con una pregunta sin responder; `building` si el proceso de la corrida sigue vivo (mismo PID y mismo instante de arranque); `verifying` si la corrida terminó y un recibo nombra la punta; `cancelled` si se canceló; `stopped` si terminó y no hay nada más; y `null`, con la corrida como fuente, si no tiene evento final y su proceso ya no existe. Una rama existente o un ticket aprobado sin recibo no significan `building`. Se comprueba con B9, B11 y B12.
- FR8: Con la aprobación del ticket caducada, el frente no muestra estado: `null` con fuente `tickets/<archivo>#Status (revision)`. Se comprueba con B10.
- FR9: Una pregunta de contrato sin responder aparece como decisión `answerQuestion`, identificada por la rama y con el archivo de la pregunta como fuente. Una pregunta técnica, que responde el Planner, no llega al Owner como decisión; se ve en el estado del frente. Se comprueba con B2 y B9.
- FR10: Los agentes vivos incluyen las corridas sin panel de Herdr: un registro con PID cuenta si existe un proceso con ese PID y ese mismo instante de arranque, con fuente `orq vida: vivos/<archivo>#pid`. Un PID reutilizado por otro proceso no cuenta. Se comprueba con B14.
- FR11: `<evidence>` es la variable `CTHULHU_EVIDENCE` o, si no existe, `~/cthulhu-evidence`; `<producto>` es el nombre del producto de `.orq/PROYECTO.md` en minúsculas, con cada tramo que no sea letra o número convertido en `-`. Si la carpeta no existe o no se puede leer, la evidencia es `null` con su fuente y el estado que dependía de ella también; si existe y no tiene recibos, la evidencia es `[]`. Se comprueba con B12 y B13.
- FR12: Los datos del proceso antiguo (`.orq/slices`, `.orq/recibos.jsonl`) se siguen mostrando cuando existen, después de los de V1, tal como están registrados, y la fuente de cada uno empieza por `.orq/`, de modo que la pantalla puede rotularlos como antiguos. Se comprueba con las pruebas `TestSnapshotV1Golden`, que no cambia, y `TestLegacySourcesStartWithOrq`.
- FR13: `schemaVersion` sigue en `1`: no se añade, quita ni cambia de tipo ningún campo; solo aparecen valores y fuentes nuevos, que `docs/mission-control/view-model.md` documenta. Se comprueba con B1 y B16.
- FR14: El panel sigue sin escribir nada y sin ejecutar nada que escriba, ni en el proyecto, ni en la evidencia, ni en los registros. Se comprueba con B15 y con la prueba `TestSnapshotNoEscribe`.
- FR15: El ticket no se cierra hasta que representa los dos contratos reales: con los tickets 02 y 06 integrados, una corrida hecha con `orq2 run` se ve con su rol y su estado. Se comprueba con B17.

## Non-functional requirements
- NFR1 (schema): `schemaVersion` is `1` and the golden fixture `harness/internal/panel/testdata/view-model.v1.golden.json` is byte-identical: sha256 `0f145919f0f4ab440d7d9f64517211bb21a0434783bfce9aa776c6cf18a97f4b` (B16).
- NFR2 (read-only): 0 files created or modified under the project root, the evidence folder, the vida records or the worktrees (B15); `TestLeerNoEscribe` stays green and `TestSnapshotNoEscribe` hashes the fixture tree around `Snapshot`, which no test does today (`harness/internal/panel/leer_test.go:77` covers the old path).
- NFR3 (bounded reads): every new file is read with the existing caps, 1 MiB per file and 1,024 entries per directory scan, opened with `O_NOFOLLOW`; at most 100 receipts are kept (`docs/mission-control/view-model.md:32`).
- NFR4 (deadline): the one new git query (branch heads) runs under the 1 s deadline the worktree query already uses (`harness/internal/panel/snapshot.go:268`); 0 network calls.
- NFR5 (unknown stays unknown): 0 fields go from `null` to a value without a source that was read; 0 states are inferred from a branch name or from an approval alone (`docs/architecture/ARCHITECTURE.md:261`, INV-08).
- NFR6 (isolation from the frozen engine): 0 imports of `orq/internal/slice` in the new reader files and 0 imports of `os/exec` in `harness/internal/panel`; `TestLosImportsSoloBajan` enforces both.
- NFR7 (snapshot time): `orq2 panel --json` on the acceptance fixture exits in under 2 s.

## Implementation criteria
- Dependencies, explicit: this ticket reads formats that other tickets write. From ticket 02: `<evidence>/<product>/<NN>/receipt-<sha8>.md` (line `**Commit:** <sha> on <branch>`), `exam-<sha8>.json` (`sha`, `exit_code`) and `integrated-<sha8>.txt`. From ticket 06: the run events in `.orq/diario.jsonl` (`tipo` `lanzamiento`; `paso` `inicio` with `datos.ticket`, `role`, `branch`, `worktree`, `pid`, `starttime`; `paso` `fin` with `resultado` `ok`, `fallo` or `question`, `detalle` `cancelled`, `datos.question` and `datos.kind`; `paso` `respuesta`) and the vida records `vivos/run-<op>.json` with `pid` and `starttime`. The build may start once tickets 02 and 06 are approved, because the fixture writes those formats by hand; the last PR is rebased on both once they are integrated, and B17 then runs the real `orq2 run`.
- What exists: `buildDecisions`, `buildEvidence` and `buildWorkstreams` read only the legacy slice state (`harness/internal/panel/snapshot.go:427`, `:452`, `:372`); a git-only row has no state (`snapshot.go:420`); the journal is already read (`snapshot.go:87`) but only matched to legacy slices (`snapshot.go:393`); live agents need a Herdr pane (`snapshot.go:245`). Tickets are read for the backlog with `ticket.Check` and an empty `Opciones`, which keeps only the status word (`snapshot.go:325`): pass the owner from `config.Owner`, as `harness/internal/cli/ticket.go:71` and `:94` do, and use `Listo` (`harness/internal/ticket/ticket.go:43`); the stale rule itself is `ticket.go:711-716` and is not reimplemented. The model catalog only yields warnings (`ticket.go:642`) and is not loaded.
- Liveness reuses the function ticket 06 adds to `harness/internal/sysinfo` (PID plus the start time of `/proc/<pid>/stat`); until the rebase, the tests inject it. Herdr is asked only when a record has a pane; if it fails, the list stays `null` as today (`snapshot.go:232-235`).
- New readers live in new files of `harness/internal/panel` that do not import `slice`: the TUI already links the frozen 5,272-line engine only through this package (`docs/audit/01-architecture-delivery.md` A01, A05).
- The evidence root, the owner and the liveness function are injected like the other host sources: `snapshot(root, meminfo, vivos, panes)` already takes them as parameters (`snapshot.go:57`).
- Source labels: an evidence path is written with the literal prefix `<evidence>`, so a label never leaks the home folder; the `path` value is absolute. Aggregate sources list V1 first, then legacy, joined with ` + ` (`docs/mission-control/view-model.md:7`); the aggregate source of live agents does not change, because the golden fixture holds it.
- Legacy rows are shown as recorded and are not re-validated: changing them would change the frozen fixture. Their `.orq/` source is what marks them.
- Null-with-source rule, unchanged: a `null` carries the source that was expected (`docs/mission-control/view-model.md:5`); a list is `[]` only when at least one of its sources was readable and held no record.
- Red first: each new behaviour has a test committed failing before its fix, with the failing output in the builder's findings (`criteria/quality-testing.md` QT4). Expected values come from this ticket, not from a run of the code (QT2).
- Hard cases, each mapped to a check or a test: a branch named by convention with no record (B8); ticket 01 on a branch numbered 02 (B7); an approval edited after the fact (B3); an approval by someone else; a receipt older than the tip (B5); a receipt whose branch is gone; a receipt without a `**Commit:**` line; a SHA that is not 40 hex characters; an exam record of another SHA; an exam record that is not JSON; a `.txt` exam with `PASS` lines (B6); a run with no end event and a dead process (B9); a reused PID (B14); a technical question (B2); a question already answered; two runs on one branch, where the latest wins; a symlinked evidence folder (ignored, as `snapshot_test.go:126` does); 1,025 files in one folder; a product with no name; legacy and V1 evidence together (FR12).
- Builder zone: `harness/internal/panel/**`, `harness/internal/arch_test.go` and `docs/mission-control/view-model.md`. Nothing in `harness/internal/cli/**`, `harness/internal/slice/**`, `harness/internal/ticket/**`, `harness/internal/vida/**`, `harness/internal/missioncontrol/**` or `harness/cmd/**`.
- Exam: acceptance is one script with fixed expected values, so no separate Examiner. The Orchestrator copies the B0 to B18 block verbatim into `exam.sh` and its hash is committed with the inputs. The script needs `jq`; B18 runs `make ci` outside the box on the same SHA and is reported apart.
- Mutation: `harness/tools/mutar` on the functions that decide the ticket status, the exam verdict, the tip match and the workstream state. The reviewer reads cases beyond the exam.

## Flow
1. The Owner reads this ticket back and answers «aprobado»; `orq2 ticket check --ready tickets/03-mission-control-v1-sources.md` exits 0 and the ticket lands on `harness-v2` as a `docs(03)` commit. Tickets 02 and 06 are approved first: their formats are this ticket's inputs.
2. The Orchestrator runs the acceptance script on the base and saves the failing output.
3. The builder works in its own worktree: red tests, the readers, the update of `docs/mission-control/view-model.md`; it runs `make ci` and fills `.cthulhu/receipt.md`.
4. When tickets 02 and 06 are integrated, the builder rebases, replaces the injected liveness with the real function and B17 turns green. Before that the ticket cannot close.
5. The Orchestrator does the host steps with `orq2 deliver`; a reviewer of another vendor fills the rubric on that SHA; `criteria/frontend-ux.md` FE1 applies to the data map.
6. Close: `docs/deliveries/03/recap-slice.md` and one lesson.

## C4
- Context: the Owner reads Mission Control (`orq2 panel --json` today, the `cthulhu` screen once ticket 01 is integrated); the panel reads one project checkout, the evidence folder, the run records and the host, and writes nothing.
- Container: the existing `orq2` binary; no new binary and no service.
- Component: `harness/internal/panel/snapshot.go` (`buildDecisions` `:427`, `buildEvidence` `:452`, `buildWorkstreams` `:372`, `readResources` `:197`) and new reader files beside it; the model types in `harness/internal/panel/view_v1.go` do not change.
- Stack: Go 1.25 standard library, git.

## Trade-offs
| Option | For | Against | Decision |
|---|---|---|---|
| Join branch, ticket, attempt and process through the ticket 06 run records | Explicit and true; survives any branch name | A branch nobody launched through `orq2 run` shows no owner and no state | chosen |
| Infer the ticket from the branch name, as first drafted | Needs no record | Wrong today: ticket 01 is on `feat/02-mission-control-tui` | rejected |
| `building` only from a live process | Never claims work that may be stopped, cancelled or not started | Blind to an agent launched outside `orq2 run` | chosen |
| `building` from an approved ticket with no receipt, as first drafted | Shows something on every branch | It is a guess shown as a fact | rejected |
| Exam verdict from the `exam-<sha8>.json` record | The real exam output has no `PASS` or `FAIL` lines (`docs/audit/01-architecture-delivery.md` D11) | Evidence written before ticket 02 shows `null` | chosen |
| Recompute the approval with `Listo` | The screen and `--ready` agree | One config read per snapshot | chosen |
| Evidence from local files, no `gh` | Offline, bounded | PR and CI state stay invisible | chosen |
| Keep the legacy sources next to the V1 ones | The frozen fixture stays byte-identical | Legacy rows are not re-validated | chosen |
| No change to `schemaVersion` | The TUI of ticket 01 reads the same fields | The second SHA of a stale receipt travels in a source label; the snapshot age has no field | chosen |
| `schemaVersion` 2 with tip, age and partial flags | Cleaner | A contract change two tickets froze | rejected for V1 |

## ADR
Status: proposed
Context: Mission Control showed its inputs as recorded: a stale approval as approved, a receipt of an old commit as valid, and nothing about headless runs (`docs/audit/README.md:34`). Two candidate sources exist for V1 state, local records and GitHub.
Decision: Mission Control is a read-only projection of three local contracts: tickets, the evidence files of ticket 02 and the run records of ticket 06. It re-validates what it shows (approval revision, receipt against branch tip, exam record against receipt) and joins objects only through recorded identifiers. No `gh` call. The view model stays at `schemaVersion` 1.
Consequences: What the screen says can be traced and matches the commands that gate delivery. Work started outside `orq2 run` is invisible by design, and PR and CI state are not shown. To revert, remove the new reader files; the legacy readers are untouched.

## Out of scope
Estado de PR o de CI por `gh`, campos nuevos o `schemaVersion` 2 (la antigüedad de la lectura y la marca de lectura parcial necesitan un campo), la última actividad de un frente V1, una decisión propia para aprobaciones caducadas, revalidar los datos del proceso antiguo, prioridades e ideas, cambios en la pantalla `cthulhu` y cualquier escritura.

## Acceptance criterion
Dado un proyecto de prueba con el ticket 01 aprobado, un borrador completo, uno incompleto y una aprobación caducada, diez ramas en worktrees, una carpeta de evidencia con los formatos del ticket 02 y los registros de ocho corridas con los formatos del ticket 06, cuando se ejecuta `orq2 panel --json`, entonces hay exactamente dos decisiones, la evidencia muestra `PASS`, `stale` y `null` según el caso, el ticket 01 aparece en la rama `feat/02-mission-control-tui` como `verifying`, y las 18 comprobaciones B1 a B18 dan el valor esperado. Se ejecutan con `bash` desde la raíz del repositorio, en el commit del PR; cualquier valor distinto es un fallo.

```sh
# B0 · proyecto de prueba: cuatro tickets, diez ramas en worktrees, una carpeta de evidencia (formatos del ticket 02) y los registros de ocho corridas (formatos del ticket 06)
export LC_ALL=C.UTF-8; R=$PWD; F=$(mktemp -d); mkdir -p "$F/bin" "$F/root/.orq" "$F/root/tickets" "$F/empty" "$F/ev/demo/01" "$F/ev/demo/02" "$F/ev/demo/04" "$F/vida/vivos"
(cd "$R/harness" && go build -o "$F/bin/orq2" ./cmd/orq); cd "$F/root"; git init -q -b main .
printf '# Demo · ficha viva\n\n## Qué es\n- Producto de prueba\n' > .orq/PROYECTO.md; echo '{"owner":"Miguel"}' > .orq/config.json
cp "$R/tickets/01-mission-control-tui.md" tickets/
sed '/^## Status$/,$d' tickets/01-mission-control-tui.md > tickets/02-draft.md; printf '## Status\ndraft\n' >> tickets/02-draft.md
printf '# Ticket 03 · incomplete\n\n## Status\ndraft\n' > tickets/03-incomplete.md
sed '2i\\nInjected after approval.' tickets/01-mission-control-tui.md > tickets/04-stale.md
git add -A; git -c user.name=exam -c user.email=exam@example.invalid commit -q -m 'docs(01): approved ticket'
for b in feat/02-mission-control-tui feat/01-norecord side/alive side/ask side/tech side/lost side/cancelled side/old side/stale side/done; do git worktree add -q "$F/wt-$(basename $b)" -b $b; done
git -C "$F/wt-old" -c user.name=exam -c user.email=exam@example.invalid commit -q --allow-empty -m 'feat: newer tip'
H=$(git rev-parse main); S=$(printf %.8s "$H"); NEW=$(git rev-parse side/old)
receipt() { printf -- '- **Commit:** `%s` on `%s`\n' "$H" "$2" > "$F/ev/demo/$1/receipt-$S.md"; }
receipt 01 feat/02-mission-control-tui; receipt 02 side/old; receipt 04 side/stale
printf '{"sha":"%s","base":"%s","exit_code":0,"exam_sha256":"%064d","box":"bwrap","orq2_version":"exam"}\n' "$H" "$H" 0 > "$F/ev/demo/01/exam-$S.json"
printf 'PASS A1 builds\n' > "$F/ev/demo/04/exam-$S.txt"
sleep 300 & P=$!; ST=$(awk '{print $22}' "/proc/$P/stat"); n=0
ev() { n=$((n+1)); printf '{"ts":"2026-12-03T10:00:%02dZ","op":"%s","tipo":"lanzamiento","paso":"%s","intento":1,"actor":"codex",%s}\n' "$n" "$1" "$2" "$3" >> .orq/diario.jsonl; }
start() { ev "$1" inicio "\"datos\":{\"ticket\":\"${4:-01}\",\"role\":\"build\",\"branch\":\"$2\",\"worktree\":\"$F/wt-$(basename $2)\",\"pid\":$P,\"starttime\":${3:-1},\"log\":\"$F/run.log\",\"sandbox\":\"unknown\",\"approval\":\"unknown\"}"; }
fin() { ev "$1" fin "\"resultado\":\"$2\",\"detalle\":\"$3\",\"datos\":{\"exit_code\":$4${5:+,$5}}"; }
start aaaaaaaaaaaa side/alive "$ST"; start bbbbbbbbbbbb side/ask; start cccccccccccc side/lost; start dddddddddddd feat/02-mission-control-tui; start eeeeeeeeeeee side/cancelled
start ffffffffffff side/stale 1 04; start 111111111111 side/tech; start 222222222222 side/done
fin bbbbbbbbbbbb question '' 75 "\"question\":\"$F/wt-ask/.cthulhu/question.md\",\"kind\":\"contract\""; fin 111111111111 question '' 75 "\"question\":\"$F/wt-tech/.cthulhu/question.md\",\"kind\":\"technical\""
fin dddddddddddd ok '' 0; fin eeeeeeeeeeee fallo cancelled 143; fin ffffffffffff ok '' 0; fin 222222222222 ok '' 0
printf 'integrated %s base main pr 7\n' "$H" > "$F/ev/demo/01/integrated-$S.txt.off"
rec() { printf '{"name":"run-%s","pane":"","cwd":"%s","purpose":"ticket 01 attempt 1 build codex","launched":"2026-12-03T10:00:00Z","last_seen":"2026-12-03T10:00:00Z","transcripts":"%s","pid":%s,"starttime":%s,"log":"%s"}\n' "$1" "$F/wt-alive" "$F/run.log" "$P" "$2" "$F/run.log" > "$F/vida/vivos/run-$1.json"; }
rec aaaaaaaaaaaa "$ST"; rec cccccccccccc 1
view() { CTHULHU_EVIDENCE="$1" CTHULHU_ESTADO="$F/vida" "$F/bin/orq2" panel --json | jq -r "$2" | sed "s|$F|<F>|g; s/$NEW/<NEW>/g; s/$H/<H>/g; s/$S/<S>/g"; }
ws() { view "$1" ".workstreams.value[] | select(.branch.value==\"$2\") | \"\(.ownerRole.value) \(.state.value) \(.state.source)\""; }
touch "$F/stamp"

# B1 · el esquema no cambia                                    esperado: 1
view "$F/ev" .schemaVersion
# B2 · dos decisiones del Owner: el borrador completo y la pregunta de contrato; la técnica no le llega   esperado: tickets/02-draft.md approveTicket tickets/02-draft.md#Status  /  refs/heads/side/ask answerQuestion <F>/wt-ask/.cthulhu/question.md
view "$F/ev" '.decisions.value[] | "\(.workstreamId.value) \(.kind.value) \(.kind.source)"'
# B3 · una aprobación caducada nunca se muestra como aprobada  esperado: approved tickets/01-mission-control-tui.md#Status  /  stale tickets/04-stale.md#Status (revision)
view "$F/ev" '.backlog.items.value[] | select(.id.value | test("/0[14]-")) | "\(.status.value) \(.status.source)"'
# B4 · recibo de la punta con registro de examen en 0          esperado: <H> PASS <evidence>/demo/01/exam-<S>.json#exit_code
view "$F/ev" '.evidence.value[0] | "\(.sha.value) \(.verdict.value) \(.verdict.source)"'
# B5 · recibo de un commit anterior a la punta: stale, con los dos SHA   esperado: <H> stale refs/heads/side/old = <NEW>
view "$F/ev" '.evidence.value[1] | "\(.sha.value) \(.verdict.value) \(.verdict.source)"'
# B6 · recibo sin registro de examen (un .txt con PASS no cuenta): nulo con su fuente   esperado: <H> null <evidence>/demo/04/exam-<S>.json
view "$F/ev" '.evidence.value[2] | "\(.sha.value) \(.verdict.value) \(.verdict.source)"'
# B7 · el ticket 01 vive en `feat/02-…`: lo une el registro de la corrida, no el nombre; con recibo de su punta está verificando   esperado: build verifying <evidence>/demo/01/receipt-<S>.md#Commit
ws "$F/ev" feat/02-mission-control-tui
# B8 · una rama con nombre de convención y sin registro no dice nada   esperado: null null unrecorded
ws "$F/ev" feat/01-norecord
# B9 · los estados salen de los registros del ticket 06        esperado: build building .orq/diario.jsonl#op=aaaaaaaaaaaa  /  build question .orq/diario.jsonl#op=bbbbbbbbbbbb  /  build question .orq/diario.jsonl#op=111111111111  /  build null .orq/diario.jsonl#op=cccccccccccc (no end event)  /  build cancelled .orq/diario.jsonl#op=eeeeeeeeeeee  /  build stopped .orq/diario.jsonl#op=222222222222
for b in alive ask tech lost cancelled done; do ws "$F/ev" side/$b; done
# B10 · con la aprobación caducada el frente no tiene estado   esperado: build null tickets/04-stale.md#Status (revision)
ws "$F/ev" side/stale
# B11 · un recibo no es integración: solo el registro `integrated` del ticket 02 lo dice   esperado: build verifying  /  build integrated <evidence>/demo/01/integrated-<S>.txt
ws "$F/ev" feat/02-mission-control-tui | cut -d' ' -f1,2; mv "$F/ev/demo/01/integrated-$S.txt.off" "$F/ev/demo/01/integrated-$S.txt"; ws "$F/ev" feat/02-mission-control-tui; mv "$F/ev/demo/01/integrated-$S.txt" "$F/ev/demo/01/integrated-$S.txt.off"
# B12 · sin recibos: la corrida terminó y nada más se sabe; evidencia vacía, no nula   esperado: build stopped .orq/diario.jsonl#op=dddddddddddd  /  true
ws "$F/empty" feat/02-mission-control-tui; view "$F/empty" '.evidence.value == []'
# B13 · carpeta de evidencia ausente: nulo con su fuente, nunca vacío   esperado: null <evidence>/demo/*/receipt-*.md + .orq/recibos.jsonl + .orq/slices/*.json#recibo  /  build null <evidence>/demo/01/receipt-*.md
view "$F/missing" '"\(.evidence.value) \(.evidence.source)"'; ws "$F/missing" feat/02-mission-control-tui
# B14 · agentes vivos: la corrida cuyo PID e inicio coinciden, no la del PID reutilizado   esperado: run-aaaaaaaaaaaa orq vida: vivos/run-aaaaaaaaaaaa.json#pid
view "$F/ev" '.resources.liveAgents.value[] | "\(.name.value) \(.name.source)"'
# B15 · solo lee: nada nuevo en el proyecto, la evidencia, los registros ni los worktrees   esperado: 0
kill "$P"; find "$F/root" "$F/ev" "$F/vida" "$F"/wt-* -newer "$F/stamp" ! -name 'integrated-*' ! -path "$F/ev/demo/01" | wc -l
# B16 · el modelo v1 congelado no cambia; pruebas nombradas    esperado: 0f145919f0f4ab440d7d9f64517211bb21a0434783bfce9aa776c6cf18a97f4b 6
sha256sum "$R/harness/internal/panel/testdata/view-model.v1.golden.json" | cut -c1-64
cd "$R/harness" && go test -count=1 -v ./internal/panel/ ./internal/ -run '^(TestSnapshotV1Golden|TestSnapshotMissingSourceKeepsProvenance|TestLeerNoEscribe|TestSnapshotNoEscribe|TestLegacySourcesStartWithOrq|TestLosImportsSoloBajan)$' 2>/dev/null | grep -c '^--- PASS'
# B17 · cierre, con 02 y 06 integrados: una corrida real de `orq2 run` se ve tal cual   esperado: build stopped
git worktree add -q "$F/wt-real" -b side/real; (cd "$F/root" && CTHULHU_ESTADO="$F/vida" "$F/bin/orq2" run --ticket 01 --attempt 1 --role build --provider codex --worktree "$F/wt-real" --log "$F/real.log" -- true) >/dev/null 2>&1; cd "$F/root"; ws "$F/empty" side/real | cut -d' ' -f1,2
# B18 · fuera de la caja, en el mismo commit: la entrada de CI está verde   esperado: 0
(cd "$R" && make ci >/dev/null 2>&1; echo $?)
```

Rojo de partida, observado el 2026-12-03 en `docs/09-release-audit` (`ced0284`, sobre `harness-v2` `07403a0`): B2 falla con `jq: error (at <stdin>:391): Cannot iterate over null (null)` porque las decisiones son `null`; B3 da `approved` también para `tickets/04-stale.md`; B4, B5 y B6 dan `null null null`; B7 y las seis ramas de B9 dan `null null unrecorded`; B10 da `null null unrecorded`; B11 da `null null` y `null null unrecorded`; B12 da `null null unrecorded` y `false`; B13 da `null .orq/recibos.jsonl + .orq/slices/*.json#recibo` y `null null unrecorded`; B14 no imprime nada; B16 da ese sha256 y `4` de `6`; B17 da `null null` porque `orq2 run` no existe. B1 (`1`), B8 (`null null unrecorded`) y B15 (`0`) ya dan el valor esperado en la base: son guardias de regresión, no parte del rojo. B18, `make ci` da `0` en este commit (ejecutado aquí el 2026-12-03): es una guardia de regresión.

## Ceremony
slice: an existing package gains readers for two new contracts and a host source, more than three files change, and the meaning of four fields grows, so the five fix criteria do not hold.
What stays unproven after this ticket, stated plainly: the `cthulhu` screen of ticket 01 is not on `harness-v2`, so how it draws the new values (`approveTicket`, `answerQuestion`, `stale`, `question`, `stopped`, `cancelled`, `integrated`) is not checked here, and no ticket is listed on that screen outside these decisions; an agent launched outside `orq2 run` is invisible; the exam record's own hash is checked by `orq2 deliver`, not by the screen; legacy rows are shown as recorded; the screen carries no time of reading, so a frozen refresh looks like a quiet project; PR and CI state stay invisible.
Risk: none

## Greenfield or brownfield
brownfield: `harness/internal/panel/snapshot.go`, `harness/internal/panel/view_v1.go`, `harness/internal/panel/snapshot_test.go`, `harness/internal/panel/leer_test.go`, `harness/internal/panel/testdata/view-model.v1.golden.json`, `harness/internal/ticket/ticket.go`, `harness/internal/cli/ticket.go`, `harness/internal/diario/diario.go`, `harness/internal/vida/vida.go`, `harness/internal/arch_test.go`, `docs/mission-control/view-model.md`, `docs/architecture/ARCHITECTURE.md`, `docs/audit/03-mission-control-verification.md`, `tickets/02-delivery-guards.md`, `tickets/06-headless-runs.md` and `criteria/quality-testing.md` exist and were read; the acceptance block was run on this branch.

## Models per role
- plan: none · one front in one package, so no plan and no plan review
- build: codex · the same builder the Owner chose for ticket 01, and the one that built this package (`docs/PRODUCT.md:41`); `orq2 models` lists Codex as a key decision only, so this line is the Owner's call
- scout: none · the facts were read directly
- review: opus · a fresh read-only session of another vendor than the Codex builder, frozen for the whole deliverable
- exam: none · the hashed acceptance script is deterministic

## Status
draft
