# Ticket 08 · CI: test fixtures never race their own cleanup

## Type and value
Class: complaint
Type: fix
Language: es
Value: Miguel deja de reintentar a mano el `ci` de GitHub: un fallo rojo vuelve a significar un defecto real. Hoy, desde que el commit `1e877d0` entró en cada rama, 14 de 30 ejecuciones de `make ci` fallan (10 de 22 en `push`, 4 de 8 en `pull_request`) con `TempDir RemoveAll cleanup: unlinkat …/tienda/.git/objects/pack: directory not empty`, y el commit `da67a7b` necesitó 7 intentos. La causa está probada y está en código de producto, no en los tests: cada `git fetch`, `git merge` y `git commit` que lanza `harness/internal/gitx/gitx.go` deja un `git maintenance run --auto --quiet --detach` vivo después de devolver, que reempaqueta `.git/objects/pack` mientras Go borra la carpeta del test. Tras este ticket ninguna orden de Git lanzada por `orq` sigue escribiendo en el repositorio cuando la llamada ya volvió: el mantenimiento automático sigue ocurriendo, pero dentro de la llamada.

## Functional requirements
- FR1: Cuando una llamada de `gitx` vuelve, todos los procesos de Git que arrancó han terminado; ninguno queda escribiendo en `.git`. Se comprueba con D1 (rojo en la base) y D2.
- FR2: `TestFueraDeAlcanceSeAnotaUnaVezPorSlice` y `TestSinProgresoBloqueaYReintentarInvalidaRecibosViejos` pasan con el detector de carreras 100 y 200 veces seguidas, sin ningún `TempDir RemoveAll cleanup`. Se comprueba con D3 y D4.
- FR3: Los tres paquetes afectados pasan enteros 3 veces seguidas con el detector de carreras. Se comprueba con D5.
- FR4: Ningún test se borra, se salta, se envuelve en reintentos ni pierde una aserción, y la receta de CI no cambia. Se comprueba con D6.

## Non-functional requirements
- NFR1 (lifecycle): 0 Git processes started by a `gitx` call exit after that call returned, measured with `GIT_TRACE2_EVENT` over 3 fetches that trigger a repack (D1, D2).
- NFR2 (reliability): 0 `TempDir RemoveAll cleanup` lines in 100 + 200 single-test runs and 3 whole-package runs under `-race` on Git 2.47 or newer (D3, D4, D5). On the base the first test fails 10 of 50 and the second 2 of 50, so 100 clean runs happen by chance less than once in 10^9 and 200 clean runs about once in 3500.
- NFR3 (no weakening): 0 test functions removed, 0 skips added, 0 lines changed in `Makefile` or `.github/` (D6).
- NFR4 (size): 3 files or fewer change, one of them product code, by one line.

## Implementation criteria
- Root cause, proven (`~/cthulhu-evidence/cthulhu/08/diagnosis.md`): `comando` removes `GIT_CONFIG_COUNT` from the environment of every Git it starts (`harness/internal/gitx/gitx.go:25-34`, added by `1e877d0`). That is the variable that carries the three no-maintenance settings the tests export from `TestMain` (`harness/internal/gitx/mantenimiento.go:6`, `harness/internal/testgit/entorno.go:11-17`), so the earlier fix `1f20706` stopped reaching any Git started through `gitx`. Git 2.56.1 on the runner then runs `git maintenance run --auto --quiet --detach` after each fetch, merge and commit; on the second fetch of a slice into `tienda` it runs `git repack -d -l -q --cruft --write-midx`, which writes `.git/objects/pack/.tmp-*-pack` about 12 ms after the fetch returned.
- This is a product change, stated explicitly: the defect is in product code. `orq` leaves a detached Git process in the Owner's repository after its own command has returned, outside the 60 s limit and the process-group kill of `comando` (`harness/internal/gitx/gitx.go:17`, `:37-38`). The tests only make it visible because they delete the repository right after.
- The fix is the lifecycle, in one place: `comando` passes `-c maintenance.autoDetach=false -c gc.autoDetach=false` next to the two `-c` it already passes (`harness/internal/gitx/gitx.go:22`). Git then runs the same maintenance in the foreground, inside the call, and the launcher waits for what it launched. Do not put `GIT_CONFIG_COUNT` back in the environment: scrubbing it is the intent of `1e877d0`.
- Red first: commit `harness/internal/gitx/vida_test.go` with `TestNingunProcesoGitSobreviveALaLlamada` before the fix and paste its failing output. It fetches three one-commit bundles through `gitx.Principal` with `GIT_TRACE2_EVENT` set to a temp folder, waits until every traced process has exited and none appeared for 300 ms, and fails for each child process whose `atexit` time is later than the `atexit` of the top-level command that started it, with the message `after the call that started it returned`. The wait is part of the test: it must not race its own cleanup while red.
- The red needs Git 2.47 or newer: on the Owner's Git 2.43 the maintenance is not detached and the test passes on the base. Run the acceptance block on the CI runner or with a newer Git first in `PATH`; the diagnosis has the 3-minute build recipe.
- Reuse: no new helper package. `harness/internal/testgit` and the `TestMain` calls stay as they are; they still cover Git started outside `gitx`.
- Builder zone: three files, `harness/internal/gitx/gitx.go` (the one argument list in `comando`), `harness/internal/gitx/vida_test.go` (new), and `validacion/fixtures-no-race.sh` (new, the acceptance block). Nothing in `harness/internal/app`, `harness/internal/slice`, `Makefile` or `.github/`.

## Flow
1. The Owner reads this ticket back and answers «aprobado»; `orq2 ticket check --ready` on the ticket exits 0 and it lands on `harness-v2` as a `docs(08)` commit.
2. The Orchestrator starts one builder on `fix/08-fixtures-no-race` with a fix brief: the goal, an effort cap, and the verify command, `make ci` plus the acceptance block.
3. The builder commits the failing test, then the one-line fix, and fills `.cthulhu/receipt.md` with the commands it ran and the Git version it ran them on.
4. A reviewer of another vendor fills the rubric on that SHA, both blocking lists.
5. On accept, with CI green on that SHA at the first attempt, the Orchestrator merges that exact SHA.

## C4
- Context: `orq` runs Git in the Owner's main repository to ingest, verify and close a slice; the tests do the same in a `t.TempDir()` repository named `tienda`.
- Container: the `orq2` binary; Git as a child process.
- Component: `comando` in `harness/internal/gitx/gitx.go:20-41`, the only place that starts the Git binary for `orq`; its callers that write, `harness/internal/slice/clones.go:192` (fetch of the worker's bundle) and `harness/internal/slice/cierre.go:552` (fast-forward merge).

## Trade-offs
| Option | For | Against | Decision |
|---|---|---|---|
| `comando` passes `maintenance.autoDetach=false` and `gc.autoDetach=false` | The launcher waits for what it launched; maintenance still runs; one line; covers fetch, merge and commit at once; the process is inside the 60 s limit and the group kill | A fetch that triggers a repack returns later (12 ms in the fixture; more on a large repository, bounded by the 60 s limit) | chosen |
| `comando` passes `maintenance.auto=false` | Nothing extra ever runs | `orq` stops maintaining the Owner's repository, which gains one pack per ingest: a behaviour removed, not a lifecycle fixed | rejected |
| Stop scrubbing `GIT_CONFIG_COUNT` | The `1f20706` settings reach Git again | Undoes the isolation `1e877d0` added on purpose; fixes the tests and leaves the product detaching | rejected |
| `--no-auto-maintenance` on each fetch, as `harness/internal/app/deliver_history.go:71` does | Explicit per call | Merge and commit have no such flag; the next caller forgets it | rejected |
| Each test waits or polls before returning | No product change | The cause is not in the tests; about 40 tests would need it and the product keeps the defect | rejected |
| Retry the cleanup, rerun the job, or skip the two tests | Green today | Hides a real defect and breaks the rule that red means a defect | rejected |

## Out of scope
Cambiar qué mantenimiento hace Git o cada cuánto, tocar los tests de `app` y `slice` o sus ayudantes, fijar la versión de Git del runner, añadir reintentos al CI, y el Git que los workers ejecutan dentro de su caja, que ya recibe los ajustes por `entornoGitClon`.

## Acceptance criterion
Dado un repositorio de prueba con Git 2.47 o posterior, cuando `gitx` trae tres bundles seguidos, entonces `0` procesos de Git terminan después de que su llamada volvió, y los dos tests que fallaban en CI pasan `100` y `200` veces seguidas con `-race` sin ningún `TempDir RemoveAll cleanup`. Las 7 comprobaciones D0 a D6 dan el valor esperado. Se ejecutan con `bash` desde la raíz del repositorio, en el commit del PR, con `B` igual al commit base (`8f73c19` por defecto); cualquier valor distinto es un fallo.

```sh
# D0 · the block only means something where Git detaches its automatic maintenance (2.47 or newer; the CI runner has 2.56.1)   esperado: 1
export LC_ALL=C.UTF-8; R=$PWD; B=${B:-8f73c19}; F=$(mktemp -d); T=TestNingunProcesoGitSobreviveALaLlamada
git --version | awk '{split($3,v,"."); print (v[1]>2 || (v[1]==2 && v[2]>=47)) ? 1 : 0}'
run() { (cd "$1/harness" && shift && go test -race "$@") > "$F/out" 2>&1; echo $?; }; n() { grep -c -- "$1" "$F/out"; }

# D1 · red first: the new test on the base's `gitx.go` fails for the real behaviour, a Git process that ends after the call returned   esperado: 1 1
git worktree add -q --detach "$F/rojo" HEAD; git -C "$F/rojo" checkout -q "$B" -- harness/internal/gitx/gitx.go
run "$F/rojo" ./internal/gitx -run "$T" -count=1; n 'after the call that started it returned' | awk '{print ($1>0) ? 1 : 0}'
git worktree remove --force "$F/rojo"
# D2 · green: with the fix no Git process outlives the gitx call, 20 times in a row   esperado: 0 0
run "$R" ./internal/gitx -run "$T" -count=20; n 'after the call that started it returned'
# D3 · the test that failed in CI, 100 times with the race detector: no cleanup failure   esperado: 0 0
run "$R" ./internal/app -run 'TestFueraDeAlcanceSeAnotaUnaVezPorSlice$' -count=100; n 'TempDir RemoveAll cleanup'
# D4 · the second test that failed in CI, 200 times   esperado: 0 0
run "$R" ./internal/slice -run 'TestSinProgresoBloqueaYReintentarInvalidaRecibosViejos$' -count=200; n 'TempDir RemoveAll cleanup'
# D5 · the three affected packages whole, 3 times   esperado: 0 0
run "$R" ./internal/gitx ./internal/app ./internal/slice -count=3; n 'TempDir RemoveAll cleanup'
# D6 · nothing weakened: files changed outside the zone, tests removed, skips added, `-count` or retry added to the CI recipe   esperado: 0 0 0 0
git diff --name-only "$B" HEAD | grep -cv -e '^harness/internal/gitx/gitx.go$' -e '^harness/internal/gitx/vida_test.go$' -e '^tickets/08-' -e '^validacion/fixtures-no-race.sh$'
git diff "$B" HEAD -- harness | grep -c '^-func Test'; git diff "$B" HEAD -- harness | grep -c -e '^+.*t\.Skip' -e '^+.*SkipNow'; git diff "$B" HEAD -- Makefile .github | grep -c '^[+-][^+-]'
```

Rojo de partida, observado el 2026-12-10 en una copia temporal de `8f73c19` con Git 2.56.1 construido desde su fuente: el test nuevo falla 20 de 20 veces con líneas como `git pack-objects --local --quiet … .git/objects/pack/.tmp-796309-pack … exited at 16:38:37.521340Z, after the call that started it returned (16:38:37.513255Z)`; `TestFueraDeAlcanceSeAnotaUnaVezPorSlice` falla 10 de 50 con `-race` y `TestSinProgresoBloqueaYReintentarInvalidaRecibosViejos` 2 de 50. Con la línea del arreglo aplicada en esa copia: el test nuevo pasa 20 de 20, y los otros dos 100 de 100 y 200 de 200. Con el Git 2.43 de la máquina del Owner la base pasa 50 de 50: por eso no se reproducía en local.

## Ceremony
fix: the five fix criteria hold. One observable behaviour changes (a `gitx` call returns only after every Git process it started has exited); one repo; three files; "right" is known and proven red and green; it touches no data, money, auth, schema, external account or anything irreversible.
What stays unproven after this ticket, stated plainly: the cost of foreground maintenance on a large real repository was not measured, only on the fixture; the fix was tried on a temp copy with a locally built Git 2.56.1, not yet on the GitHub runner; a Git older than 2.47 ignores both settings and never detached, so the block proves nothing there.
Risk: none

## Greenfield or brownfield
brownfield: `harness/internal/gitx/gitx.go`, `harness/internal/gitx/mantenimiento.go`, `harness/internal/testgit/entorno.go`, `harness/internal/slice/clones.go`, `harness/internal/slice/cierre.go`, `harness/internal/app/alertas_test.go`, `harness/internal/app/app_test.go`, `harness/internal/slice/slice_test.go`, `Makefile` and `.github/workflows/ci.yml` exist and were read, with the logs of 13 failed CI attempts and the commits `1f20706` and `1e877d0`.

## Models per role
- plan: none · one front and one task, so no plan and no plan review
- build: claude/opus · one product line and one test; `orq2 models` proposes it for build
- scout: none · the facts are in the diagnosis
- review: grok/grok-build · a fresh read-only session of another vendor than the builder
- exam: none · the acceptance block is deterministic and runs on the host or the runner

## Status
approved
Approved by: Miguel, 2026-12-10
Approved revision: 6c062bc7a6da83daf2d4b1de66df6220074c001c0901db6fdff744ff8568ffc2
