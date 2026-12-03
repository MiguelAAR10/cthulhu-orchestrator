# Ticket 02 · `orq2 deliver`: the host steps of a delivery as one guarded command

## Type and value
Class: idea
Type: feature
Language: es
Value: Miguel deja de depender de que un agente recuerde los pasos de entrega: un solo comando, `orq2 deliver`, trae la rama del builder, la publica, abre o actualiza el PR con el recibo en el cuerpo e integra solo el commit exacto que se verificó. Cuatro garantías que hoy son instrucciones a un agente pasan a ser código que se niega: INV-05, INV-06 e INV-07 completas e INV-01 en su parte de rutas (`docs/architecture/ARCHITECTURE.md:254`, `:258`, `:259`, `:260`). Repetir el comando tras un corte no crea un segundo PR ni un segundo merge.

## Functional requirements
- FR1: `orq2 deliver --ticket T --branch B --base BASE --receipt FILE --evidence DIR [--from CLONE] [--zone RUTA]... [--merge]` se ejecuta en el checkout del Orquestador. Sin los argumentos obligatorios termina con código 2 y su línea de uso; una negativa termina con 1 y una línea `refused <guardia>: <motivo>`; el éxito termina con 0. Se comprueba con A1.
- FR2: Con `--from CLONE`, primero trae la rama con `git fetch CLONE B:B` y nada más: nunca ejecuta git dentro del clon del builder. Sin `--from`, usa la rama que ya está en el checkout. Se comprueba con la prueba `TestDeliverFetchesFromCloneOnly`.
- FR3: Antes de cualquier efecto externo comprueba que el recibo nombra, en su línea `**Commit:**`, el SHA completo de la punta de la rama. Si nombra otro, o la rama avanzó después del recibo, se niega con `refused receipt-sha`, no publica la rama y no llama a `gh`. Se comprueba con A2.
- FR4: Se niega con `refused scope` si la rama cambia algún archivo bajo `tickets/` respecto de la base; con una o más `--zone`, también si cambia un archivo fuera de ellas. Se comprueba con A3 y con la prueba `TestDeliverRefusesOutsideZone`.
- FR5: Publica la rama en `origin` sin forzar, en ese SHA exacto. Abre el PR si no existe uno para esa rama y esa base, o actualiza su cuerpo si existe; el cuerpo es el recibo. Copia el recibo a `DIR/receipt-<8 primeros caracteres del SHA>.md`. Se comprueba con A4.
- FR6: Repetir el comando no duplica nada: sigue habiendo un PR y un archivo de recibo. Se comprueba con A5.
- FR7: Con `--merge`, integra solo si se cumplen las tres condiciones sobre ese SHA: el recibo lo nombra (FR3); existe en `DIR` un resultado de examen `exam-<prefijo del SHA>.txt`, no vacío y sin ninguna línea que empiece por `FAIL ` (solo en `slice` y `project`: un `fix` no tiene examen); y el ticket, leído del propio commit, pasa la misma comprobación que `orq2 ticket check --ready`. Cada condición que falla se niega con `refused exam-missing`, `refused exam-failed` o `refused ticket-not-ready`, sin integrar. Se comprueba con A6, A7 y A8.
- FR8: El merge se pide atado al SHA: `gh pr merge <número> --merge --match-head-commit <SHA>`. Se comprueba con A9.
- FR9: Solo imprime la línea `integrated <SHA>` después de traer la base de `origin` y comprobar que contiene ese commit. Si `gh` respondió bien pero la base no lo contiene, termina con 1 y `refused not-integrated`. Se comprueba con A9 y A11.
- FR10: Si la base ya contiene el commit, el comando dice `already integrated`, termina con 0 y no publica, no abre PR ni integra otra vez. Se comprueba con A10.
- FR11: Dos ejecuciones simultáneas sobre la misma rama integran una sola vez. Se comprueba con la prueba `TestDeliverConcurrentRunsMergeOnce`.
- FR12: `deliver` aparece en la lista de `orq2` sin argumentos y solo existe en `orq2`, como `builder`. La revisión lo comprueba contra `harness/internal/cli/comandos.go:25`.

## Non-functional requirements
- NFR1 (idempotence): after N ≥ 2 runs with the same inputs there is exactly 1 PR, 1 merge request and 1 receipt file (A5, A10).
- NFR2 (order of effects): 0 external effects (push, `gh` call, evidence write) happen before the receipt and scope guards pass (A2, A3).
- NFR3 (timeouts): every `git` and `gh` call runs under a deadline; default 60 s per call, no outbound call without one (`criteria/backend.md` BE2).
- NFR4 (no retries): 0 automatic retries of `gh pr create` or `gh pr merge`; a timed-out call is followed by reading the state (PR list, base ancestry), never by assuming failure (`criteria/backend.md` BE3, BE4).
- NFR5 (one implementation per rule): 0 copies of the exact-SHA, already-published and close-lock rules outside `harness/internal/slice`; `orq slice cerrar` and `orq2 deliver` call the same functions. The 4 frozen tests of A12 stay green.
- NFR6 (layers): `harness/internal/cli` imports no `gitx` and `TestLosImportsSoloBajan` stays green (`harness/internal/arch_test.go:59`).
- NFR7 (credentials): the command reads or prints 0 tokens; it uses the Orchestrator's existing `git` and `gh` sessions.
- NFR8 (dependencies): 0 new modules in `harness/go.mod`.

## Implementation criteria
- Reuse, not rewrite. The guards exist only as private methods bound to the frozen slice state: the stale-receipt and exact-SHA rule is `in.Punta != rec.Head || in.Sucio != ""` (`harness/internal/slice/cierre.go:115`), the already-published rule is the ancestry check in `publicar` (`harness/internal/slice/cierre.go:535-538`, `esAncestro` at `harness/internal/slice/caja.go:55`), the one-close-at-a-time rule is the integration lock (`harness/internal/slice/cierre.go:147`, `candado` at `harness/internal/slice/nucleo.go:65`), and `Corto` gives the 8-character SHA (`harness/internal/slice/contrato.go:204`). They cannot be called from the V1 chain as they are, because V1 has no `slice.Estado`. The builder extracts each rule into an exported, state-free function in `harness/internal/slice` that `Cerrar` itself then calls, so one implementation serves both paths and the frozen tests keep guarding it (`docs/architecture/ARCHITECTURE.md:94`, `:263`). Behaviour of `orq slice` does not change.
- The frozen tests cited by `docs/architecture/ARCHITECTURE.md:258-260` now start at `harness/internal/slice/slice_test.go:233` (`TestIntegraElSHADelRecibo`), `:150` (`TestSinProgresoBloqueaYReintentarInvalidaRecibosViejos`), `:526` (`TestDosCierresSimultaneosNoIntegranDosVeces`) and `harness/internal/slice/recuperable_test.go:192` (`TestAceptadoSoloConElCommitEnMain`); the document's line numbers are three lines off.
- Layering: the command line lives in `harness/internal/cli/deliver*.go`; git and `gh` are reached from `harness/internal/app/deliver*.go`, because the cli layer may not talk to git (`harness/internal/arch_test.go:59`). No Go code calls `gh` today (searched `harness/` for `"gh"`: no match), so the `gh` call is this ticket's one new external boundary; the Planner's module map says where it sits and which layer it gets in `arch_test.go`.
- The `gh` surface is fixed by this ticket and pinned by the acceptance fake: `gh pr list --head B --base BASE --state all --json number,state,headRefOid`, `gh pr create --base BASE --head B --title <ticket title> --body-file FILE`, `gh pr edit <number> --body-file FILE`, `gh pr merge <number> --merge --match-head-commit <SHA>`. `--match-head-commit` is taken from the `gh` manual and was not run on this machine.
- Idempotency key: the pair (branch, head SHA). The PR is found by branch and base before it is created; the merge is skipped when the base already contains the SHA; the receipt copy is one path per SHA. No new state file: the stores stay git, the PR and the evidence folder (`docs/architecture/ARCHITECTURE.md:232`).
- Receipt parsing: the first 40-hex value on the `**Commit:**` line of the receipt (`templates/delivery/verification-receipt.md:21`). Evidence names follow `skills/cthulhu/ceremonies.md:83` and `:89`; on read, `exam-<p>.txt` matches when `<p>` is a 7 to 40 character prefix of the SHA, because evidence written by hand uses 7 (`~/cthulhu-evidence/exam/cthulhu-01/red-on-parent-80ba140.txt`).
- The ready check reuses `ticket.Check` with the configured owner (`harness/internal/ticket/ticket.go:295`, `Listo` at `:43`) on the ticket text of the head commit, never on the working tree.
- Red first: each named test is committed failing before its fix and the failing output is pasted in the builder's findings (`criteria/quality-testing.md` QT4). The fake `gh` stands in for a system outside the product and its received arguments are asserted (`criteria/quality-testing.md` decision 9).
- Hard cases, each mapped to a check: receipt for another SHA (A2), branch moved after the receipt (FR3), ticket edited by the builder (A3), file outside the zone (FR4), rerun before merge (A5), missing exam (A6), failing exam (A7), draft ticket (A8), rerun after merge (A10), merge acknowledged but not on the base (A11), two concurrent runs (FR11), a `gh` timeout after the PR was created (NFR4), a fix ticket with no exam (FR7), a 7-character evidence name (FR7).
- Builder zone: `harness/internal/cli/deliver*.go`, `harness/internal/app/deliver*.go`, the exported functions in `harness/internal/slice/` and their callers there, one line each in `harness/internal/cli/cli.go`, `harness/internal/cli/comandos.go` and `harness/internal/cli/alias.go`, `harness/internal/arch_test.go` only if the module map adds a package, and the doc diff in `CTHULHU.md`, `skills/cthulhu/ceremonies.md` and `docs/architecture/ARCHITECTURE.md`. Nothing in `harness/internal/panel/**`, `harness/internal/cli/metricas.go` or `scripts/`.
- Exam: acceptance is one script with fixed expected values, so no separate Examiner. The Orchestrator copies the A0 to A12 block verbatim into `exam.sh` and hashes it before the build ends.
- Mutation: `harness/tools/mutar` on the functions that decide the receipt match, the scope refusal, the exam verdict and the already-integrated skip (`criteria/quality-testing.md` decision 4: state transitions under a `Risk:` flag).

## Flow
1. The Owner reads this ticket back and answers «aprobado»; `orq2 ticket check --ready tickets/02-delivery-guards.md` exits 0 and the ticket lands on `harness-v2` as a `docs(02)` commit.
2. The Planner writes the module map (where the `gh` call sits, which functions `internal/slice` exports) in `docs/deliveries/02/delivery-spec.md`; the reviewer checks it for risks before the build.
3. The Orchestrator runs the acceptance script on the base, saves the failing output, writes `exam.sh` from the acceptance criterion and records its hash.
4. The builder works on `feat/02-delivery-guards` in its own worktree: red tests, the extraction in `internal/slice`, the command, the doc diff; it runs the verify skill and fills `.cthulhu/receipt.md`.
5. This delivery is still integrated by hand, as ticket 01 was: the command cannot deliver the commit that creates it. The Orchestrator pushes, opens the PR, runs the hashed exam on the head and merges on the exact SHA.
6. A reviewer of another vendor fills the rubric on that SHA, with the Spec and Standards lists apart.
7. Close: `docs/deliveries/02/recap-slice.md` with its metric rows filled and one lesson. From the next ticket on, step 5 of every delivery is `orq2 deliver`.

## C4
- Context: the Orchestrator runs `orq2 deliver` on the host after the builder's receipt; it talks to the local git checkout, to `origin` and to GitHub through `gh`.
- Container: the existing `orq2` binary (`harness/cmd/orq`); no new binary and no service.
- Component: `harness/internal/cli/deliver*.go` (flags, exit codes) over `harness/internal/app/deliver*.go` (the sequence) over `harness/internal/slice` (the shared guards, `cierre.go:115`, `:147`, `:535`) and `harness/internal/ticket` (`ticket.go:295`).
- Stack: Go 1.25 standard library, `git`, `gh`.

## Trade-offs
| Option | For | Against | Decision |
|---|---|---|---|
| One deterministic command for the host steps | Removes the Orchestrator as a conversational bottleneck; four invariants become code (`docs/architecture/ARCHITECTURE.md:203`, `:291`) | A new command to maintain; its first run is still on trust | chosen |
| Keep the steps as instructions | Nothing to build | Five of eight invariants rest on an agent following a page (`docs/architecture/ARCHITECTURE.md:263`) | rejected |
| Build it now | The Owner asked for it in the release consolidation; slice 01 is being delivered by hand today | `docs/BACKLOG.md:20` and `:47` place it after the three proof slices, and `docs/PRODUCT.md:151` says to promote it when the waits of slice 01 are measured: those waits are not measured yet | chosen by the Owner's request; the read-back names this change of order |
| Wait for slices 01 to 03 | Follows the backlog as written | The three proof slices keep depending on the instruction-only steps | rejected unless the Owner prefers the backlog order |
| Extract the slice guards and share them | One implementation, already tested (`docs/architecture/ARCHITECTURE.md:94`) | Touches the frozen package: a regression there breaks `orq slice` | chosen, with the frozen tests as the guard |
| Write new guards in the deliver code | Leaves the frozen package alone | Two copies of the same rule drift apart | rejected |
| Exact SHA enforced by GitHub (`--match-head-commit`) plus a local receipt check | The merge cannot land a commit pushed in between | Depends on a `gh` flag | chosen |
| Local merge and push of the base | No dependency on `gh` | No PR record; the Orchestrator pushes product history itself | rejected |
| Scope checked by paths (`tickets/` and `--zone`) | Cheap and deterministic; catches a builder that edits its contract (`docs/architecture/ARCHITECTURE.md:241`) | Covers only the path part of INV-01; behaviour beyond the contract is still the Spec review | chosen, stated as partial |

## ADR
Status: proposed
Context: The V1 chain pushes, opens the PR and merges by agent instruction; `docs/architecture/ARCHITECTURE.md:258-260` lists INV-05, INV-06 and INV-07 as instruction-only, and the merge of a PR cannot be undone by the command that made it.
Decision: `orq2 deliver` is the only place that performs the push, the PR and the merge of a V1 delivery. It merges only through `gh pr merge --merge --match-head-commit <SHA>` after its own guards pass, and it reports integration only after reading the base. It never force-pushes, never deletes a branch and never retries a write.
Consequences: A delivery can be re-run safely and a wrong SHA is refused by code and by GitHub. The harness gains its first call to `gh`, so a change in that CLI can break delivery. The reviewer's accept and the CI result are still read by the Orchestrator before it passes `--merge`. To revert, remove the command and its files; the exported functions in `internal/slice` stay harmless, and a merged PR is undone with a revert commit.

## Out of scope
Una caja para builders Claude o Codex, autenticar a quien aprueba, comprobar dentro del comando el visto bueno del revisor o el resultado de CI, ejecutar el examen, lanzar builders, PRs apilados en una sola llamada y reactivar `orq slice`, `orq plan` u `orq2 dispatch`.

## Acceptance criterion
Dado un proyecto de prueba con el ticket 01 aprobado, una rama `feat/01-demo` de un commit, un remoto local y un `gh` de prueba que anota cada llamada, cuando se ejecuta `orq2 deliver` con y sin `--merge`, entonces las 12 comprobaciones A1 a A12 dan el valor esperado: en particular hay exactamente `1` PR y `1` merge tras repetir el comando, y el merge lleva `--match-head-commit` con el SHA del recibo. Se ejecutan con `bash` desde la raíz del repositorio, en el commit del PR; cualquier valor distinto es un fallo.

```sh
# A0 · proyecto de prueba: remoto local, ticket 01 aprobado, ramas del builder, recibo y un `gh` de prueba
export LC_ALL=C.UTF-8; R=$PWD; F=$(mktemp -d); mkdir -p "$F/bin" "$F/ev"
(cd "$R/harness" && go build -o "$F/bin/orq2" ./cmd/orq)
git init -q --bare -b main "$F/remote.git"; git init -q -b main "$F/p"; cd "$F/p"
git config user.name exam; git config user.email exam@example.invalid
mkdir -p tickets .orq; echo '{"owner":"Miguel"}' > .orq/config.json
cp "$R/tickets/01-mission-control-tui.md" tickets/
sed '/^## Status$/,$d' tickets/01-mission-control-tui.md > tickets/02-draft.md; printf '## Status\ndraft\n' >> tickets/02-draft.md
git add -A; git commit -q -m 'docs(01): approved ticket'; git remote add origin "$F/remote.git"; git push -q origin main
branch() { git checkout -q -b "$1" main; echo "$1" >> "$2"; git add -A; git commit -q -m "feat: $1"; git rev-parse HEAD; git checkout -q main; }
H=$(branch feat/01-demo a.txt); S=$(printf %.8s "$H")
H2=$(branch feat/01-scope tickets/01-mission-control-tui.md)
H3=$(branch feat/01-noop b.txt); S3=$(printf %.8s "$H3")
receipt() { printf '# Verification receipt · delivery 01\n\n- **Commit:** `%s` on `feat/01-demo`\n' "$1" > "$F/receipt.md"; }
cat > "$F/bin/gh" <<'EOF'
#!/bin/sh
# gh de prueba: un PR por rama (número 7); cada llamada queda en $GH_LOG
echo "$*" >> "$GH_LOG"
head=$(echo "$*" | sed -n 's/.*--head \([^ ]*\).*/\1/p')
case "$1 $2" in
"pr list") cat "$GH_DIR/$(echo "$head" | tr / _)" 2>/dev/null || echo '[]' ;;
"pr create") printf '[{"number":7,"state":"OPEN","headRefOid":"%s"}]\n' "$(git --git-dir="$REMOTE" rev-parse "refs/heads/$head")" > "$GH_DIR/$(echo "$head" | tr / _)"; echo https://example.invalid/pull/7 ;;
"pr edit") ;;
"pr merge") [ -n "$GH_NOOP" ] || git --git-dir="$REMOTE" update-ref refs/heads/main "$(echo "$*" | sed -n 's/.*--match-head-commit \([0-9a-f]*\).*/\1/p')" ;;
*) exit 1 ;;
esac
EOF
chmod +x "$F/bin/gh"; mkdir "$F/gh"; export PATH="$F/bin:$PATH" GH_LOG="$F/gh.log" GH_DIR="$F/gh" REMOTE="$F/remote.git"; : > "$GH_LOG"
d() { orq2 deliver --ticket "${T:-tickets/01-mission-control-tui.md}" --branch "${B:-feat/01-demo}" --base main --receipt "$F/receipt.md" --evidence "$F/ev" "$@" > "$F/out" 2>&1; echo $?; }
n() { grep -c -- "$1" "$2"; }

# A1 · el comando existe y sin argumentos es un error de uso        esperado: 2
orq2 deliver >/dev/null 2>&1; echo $?
# A2 · recibo de otro commit: se niega, no publica, no llama a gh   esperado: 1 1 0 0
receipt 0000000000000000000000000000000000000000
d; n 'refused receipt-sha' "$F/out"; git --git-dir="$REMOTE" branch --list 'feat/*' | wc -l; wc -l < "$GH_LOG"
# A3 · la rama toca tickets/: se niega y no publica                 esperado: 1 1 0
receipt "$H2"; B=feat/01-scope d; n 'refused scope' "$F/out"; git --git-dir="$REMOTE" branch --list 'feat/*' | wc -l
# A4 · primera corrida: rama en el SHA exacto, un PR, recibo copiado  esperado: 0 1 1 1
receipt "$H"; d; git --git-dir="$REMOTE" rev-parse refs/heads/feat/01-demo | grep -c "^$H$"; n '^pr create' "$GH_LOG"; ls "$F/ev" | grep -c "^receipt-$S\.md$"
# A5 · repetir no duplica: sigue un PR y un recibo                  esperado: 0 1 1
d; n '^pr create' "$GH_LOG"; ls "$F/ev" | wc -l
# A6 · --merge sin resultado de examen de ese SHA: se niega         esperado: 1 1 0
d --merge; n 'refused exam-missing' "$F/out"; n '^pr merge' "$GH_LOG"
# A7 · examen con una línea FAIL: se niega                          esperado: 1 1 0
printf 'PASS A1 builds\nFAIL A2 width: 100\n' > "$F/ev/exam-$S.txt"; d --merge; n 'refused exam-failed' "$F/out"; n '^pr merge' "$GH_LOG"
# A8 · ticket sin aprobar: se niega                                 esperado: 1 1 0
printf 'PASS A1 builds\n' > "$F/ev/exam-$S.txt"; T=tickets/02-draft.md d --merge; n 'refused ticket-not-ready' "$F/out"; n '^pr merge' "$GH_LOG"
# A9 · todo en regla: un merge atado al SHA exacto y comprobado en la base   esperado: 0 1 1
d --merge; n "^pr merge 7 --merge --match-head-commit $H$" "$GH_LOG"; n "^integrated $H" "$F/out"
# A10 · repetir tras integrar: ni otro merge ni otro PR             esperado: 0 1 1 1
d --merge; n '^pr merge' "$GH_LOG"; n '^pr create' "$GH_LOG"; n 'already integrated' "$F/out"
# A11 · gh dice que integró pero la base no tiene el commit: no lo declara integrado   esperado: 1 1 0
git fetch -q origin main; git merge -q --ff-only origin/main; receipt "$H3"; printf 'PASS A1 builds\n' > "$F/ev/exam-$S3.txt"
B=feat/01-noop GH_NOOP=1 d --merge; n 'refused not-integrated' "$F/out"; n "^integrated $H3" "$F/out"
# A12 · las guardias congeladas siguen verdes y las capas se respetan   esperado: 5
cd "$R/harness" && go test -count=1 -v ./internal/slice/ ./internal/ -run '^(TestIntegraElSHADelRecibo|TestSinProgresoBloqueaYReintentarInvalidaRecibosViejos|TestDosCierresSimultaneosNoIntegranDosVeces|TestAceptadoSoloConElCommitEnMain|TestLosImportsSoloBajan)$' | grep -c '^--- PASS'
```

Rojo de partida, observado el 2026-12-03 en `harness-v2` (`07403a0`): `orq2 deliver` no existe, así que A1 da `1` (la ayuda general) en vez de `2`; A2 y A3 dan `1 0 0 0` y `1 0 0` porque ninguna negativa se imprime; A4 da `1`, luego `fatal: ambiguous argument 'refs/heads/feat/01-demo'` y `0 0 0` porque nada se publica; A5 a A11 dan `1` con todos los conteos en `0`. A12 ya da `5` en la base: es una guardia de regresión, no parte del rojo.

## Ceremony
slice: an existing product gains a command, more than three files change, it touches the frozen `internal/slice` package and it adds the harness's first call to `gh`, so the five fix criteria do not hold.
What stays unproven after this ticket, stated plainly: the fake `gh` proves the arguments sent, not GitHub's behaviour, so the first real `--merge` is the first live run of `--match-head-commit`; the reviewer's accept and CI are not checked by the command; INV-01 is covered for paths only; a builder outside the box can still write the receipt file itself, so INV-04 is unchanged (`docs/architecture/ARCHITECTURE.md:257`); the fixture depends on `tickets/01-mission-control-tui.md` staying approved.
Risk: external, irreversible

## Greenfield or brownfield
brownfield: `harness/internal/slice/cierre.go`, `harness/internal/slice/contrato.go`, `harness/internal/slice/caja.go`, `harness/internal/slice/nucleo.go`, `harness/internal/slice/slice_test.go`, `harness/internal/slice/recuperable_test.go`, `harness/internal/cli/builder.go`, `harness/internal/cli/cli.go`, `harness/internal/cli/comandos.go`, `harness/internal/arch_test.go`, `harness/internal/ticket/ticket.go`, `docs/architecture/ARCHITECTURE.md`, `docs/BACKLOG.md`, `docs/PRODUCT.md`, `skills/cthulhu/ceremonies.md`, `templates/delivery/verification-receipt.md`, `criteria/backend.md` and `criteria/quality-testing.md` exist and were read.

## Models per role
- plan: opus · one module map for the new `gh` boundary and the functions `internal/slice` exports; no Fable
- build: codex · the same builder the Owner chose for ticket 01; `orq2 models` lists Codex as a key decision only, so this line is the Owner's call
- scout: none · the facts were read directly
- review: opus · a fresh read-only session of another vendor than the Codex builder; `grok-build` is the alternative

## Status
draft
