# Ticket 04 · `orq metrics` prints the recap rows, with hours taken from git

## Type and value
Class: idea
Type: feature
Language: es
Value: Miguel ve con un solo comando, `orq2 metrics`, cuánto costó cada entrega: las diez filas de métricas de cada `docs/deliveries/*/recap-slice.md`, con las horas del commit de «aprobado» al commit de merge calculadas desde git y no copiadas de memoria. Una fila en blanco hace fallar el comando y la nombra, de modo que «la siguiente entrega no costó más» pasa a ser una comparación de dos números auditables. Hoy el comando solo lee el diario de `orq slice`, que V1 no usa, y dice que el tiempo humano no se registra (`harness/internal/cli/metricas.go:69`).

## Functional requirements
- FR1: `orq2 metrics` imprime primero `recaps: <N> (docs/deliveries/*/recap-slice.md)` y, por cada recap en orden de carpeta, una línea por fila de su tabla de métricas con la forma `<NN> · <métrica> · <valor>`, con la métrica y el valor tal como están escritos. Se comprueba con C1, C3 y C4.
- FR2: La primera fila de cada recap se imprime como `<NN> · hours aprobado→merge (git) · <horas>`: las horas son la diferencia entre la fecha de commit del merge y la del commit de «aprobado», con un decimal, y los dos commits se leen de la columna Source de esa fila. Se comprueba con C2.
- FR3: Una fila cuyo valor está vacío o sigue siendo el texto de la plantilla (`yes / no`, `yes / no, with the output path`, `read / not read, each` o un texto entre `<` y `>`) hace que el comando termine con código 1 e imprima `refused <archivo>: blank row: <métrica>`. Se comprueba con C6 y C7.
- FR4: Si las horas escritas en el recap difieren de las de git en más de 0,1, el comando termina con 1 e imprime `refused <archivo>: hours mismatch: written <X>, git <Y>`. Se comprueba con C8.
- FR5: El commit citado como «aprobado» debe cambiar un archivo `tickets/<NN>-…` de esa entrega y estar contenido en el commit de merge; si no, o si alguno de los dos commits no existe, el comando termina con 1 e imprime `refused <archivo>: not the approved commit of ticket <NN>` o `refused <archivo>: unknown commit <sha>`. Se comprueba con C9 y con la prueba `TestRecapUnknownCommitRefused`.
- FR6: Un recap rechazado no impide imprimir los demás: el comando imprime todos los correctos, todas las negativas, y termina con 1 si hubo alguna. Se comprueba con C6, donde las filas del recap 01 siguen saliendo.
- FR7: Sin ningún recap, imprime `recaps: none (docs/deliveries/*/recap-slice.md)` y termina con 0. Se comprueba con C10.
- FR8: Las líneas que `orq2 metrics` ya imprime siguen saliendo después, sin cambios, y `--json` y `--desde` no cambian. Se comprueba con C5 y C11.

## Non-functional requirements
- NFR1 (source of truth): 0 hour values are printed from the recap's own cell; every printed hour comes from `git log -1 --format=%cI` of the two commits (C2, C8).
- NFR2 (tolerance): a written value within 0.1 h of the git value passes; beyond it the command refuses (C8).
- NFR3 (read-only): 0 files written; no new recorder and no new state file (`docs/BACKLOG.md:42`).
- NFR4 (bounded): at most 1,024 recap files read, 1 MiB each; each git call under a 5 s deadline.
- NFR5 (layers): `harness/internal/cli` imports no `gitx`; `TestLosImportsSoloBajan` stays green (`harness/internal/arch_test.go:59`).
- NFR6 (compatibility): the 3 existing metrics tests of C11 stay green and the legacy lines are byte-identical.
- NFR7 (dependencies): 0 new modules in `harness/go.mod`.

## Implementation criteria
- What exists: `runMetricas` opens the project and prints the slice journal's numbers (`harness/internal/cli/metricas.go:12-31`), computed by `Repo.Metricas` from `.orq/slices.jsonl` (`harness/internal/slice/metricas.go:64-69`). The V1 chain does not run that path (`docs/architecture/ARCHITECTURE.md:85`), so the V1 record is the recap's table (`skills/cthulhu/ceremonies.md:98`), whose ten rows are `templates/delivery/recap-slice.md:50-59`.
- This is Astra's slice 3 (`.cthulhu/astra.md:23`) and backlog row S3 (`docs/BACKLOG.md:17`): it reads the rows and refuses a blank; it adds no recorder (`.cthulhu/astra.md:15`). The headline metric is the hours from the «aprobado» commit to the merge commit, taken from git (`CTHULHU.md:84`, `.cthulhu/astra.md:42`).
- The two commits are the first two hexadecimal values of 7 to 40 characters in the Source cell of the headline row, in the order the template gives them: approved, then merge (`templates/delivery/recap-slice.md:50`). `<NN>` is the name of the recap's folder.
- The table is found by its heading, which starts with `## Metrics for this slice` (`templates/delivery/recap-slice.md:47`); a recap without that table is refused as `blank row: metrics table`.
- Layering: parsing and printing in `harness/internal/cli/metricas*.go`; the git reads behind a function in `harness/internal/app/`, because the cli layer may not import `gitx` (`harness/internal/arch_test.go:59`).
- Red first: each refusal has a test committed failing before its fix, with the failing output in the builder's findings (`criteria/quality-testing.md` QT4). Expected hours come from the fixture's fixed commit dates, never from a run of the code (QT2).
- Hard cases, each mapped to a check or a test: no `docs/deliveries` (C10); a blank value (C6); a placeholder left in (C7); a wrong written value (C8); the wrong approved commit (C9); an unknown commit (FR5); a merge that does not contain the approved commit (FR5); a recap with no metrics table; a row with a `|` inside backticks; a value of exactly 0.1 h difference (NFR2); a merge earlier than the approval (negative hours are refused as `hours mismatch`); two recaps where only one is blank (FR6).
- Builder zone: `harness/internal/cli/metricas*.go`, `harness/internal/app/recaps*.go`, and the doc diff in `skills/cthulhu/ceremonies.md` (step 13, Metrics) and `CTHULHU.md` §6. Nothing in `harness/internal/slice/**`, `harness/internal/panel/**`, `harness/internal/cli/deliver*.go` or `templates/`.
- Exam: acceptance is one script with fixed expected values, so no separate Examiner. The Orchestrator copies the C0 to C11 block verbatim into `exam.sh` and hashes it.
- Mutation: `harness/tools/mutar` on the functions that decide a blank row and the hours comparison.

## Flow
1. The Owner reads this ticket back and answers «aprobado»; `orq2 ticket check --ready tickets/04-metrics-from-recaps.md` exits 0 and the ticket lands on `harness-v2` as a `docs(04)` commit.
2. The Orchestrator runs the acceptance script on the base, saves the failing output, writes `exam.sh` and records its hash.
3. The builder works on `feat/04-metrics-from-recaps` in its own worktree: red tests, the recap reader, the doc diff; it runs the verify skill and fills `.cthulhu/receipt.md`.
4. The Orchestrator does the host steps (push, PR with the receipt, hashed exam on the head) by hand, or with `orq2 deliver` if ticket 02 is already integrated.
5. A reviewer of another vendor fills the rubric on that SHA, with the Spec and Standards lists apart.
6. On accept, with checks green, the PR is merged on that exact SHA. Close: `docs/deliveries/04/recap-slice.md`, which `orq2 metrics` then prints, and one lesson.

## C4
- Context: the Owner or Atena runs `orq2 metrics` in a product repo at a close; it reads the recaps and the repo's git history.
- Container: the existing `orq2` binary; no new binary and no service.
- Component: `harness/internal/cli/metricas.go:12` (`runMetricas`) gains the recap section before the legacy lines; a new reader under `harness/internal/app/` gives it the two commit dates.
- Stack: Go 1.25 standard library, git.

## Trade-offs
| Option | For | Against | Decision |
|---|---|---|---|
| Read the recap table and compute hours from git | No new recorder; the number is auditable and cannot be typed from memory (`.cthulhu/astra.md:42`) | The recap must cite its two commits in the Source cell | chosen |
| Print the hours the recap states | Simplest reader | A typed number is what the North Star must not rest on (`docs/BACKLOG.md:44`) | rejected |
| Find the «aprobado» and merge commits without the recap | Nothing to cite by hand | Needs a rule for which merge belongs to which ticket; a wrong guess prints a wrong cost | rejected for this slice |
| A new recorder that logs each close | Machine-written rows | Astra's cut: no new recorder (`.cthulhu/astra.md:15`) | rejected |
| Add the recap section to `orq2 metrics` | One command, the one the docs already name (`skills/cthulhu/ceremonies.md:98`) | Two kinds of numbers in one output | chosen |
| A separate `orq2 recaps` command | Clean output | One more command for the same question | rejected |
| Exit 1 on a blank row | The close cannot pass with an empty metric; it backs the reviewer's rule (`CTHULHU.md:93`) | A recap in progress makes the command fail | chosen |
| Warn and exit 0 | Never blocks | A blank goes unnoticed, which is today's gap (`.cthulhu/astra.md:15`) | rejected |

## Out of scope
Un registrador nuevo, el costo en dinero o en tokens, cambiar `--json` o `--desde`, escribir o corregir recaps, comparar entregas entre sí, y las métricas de proyectos sin `docs/deliveries`.

## Acceptance criterion
Dado un proyecto de prueba con dos entregas cuyos commits tienen fechas fijas (aprobado `2026-12-01T10:00:00Z` y merge `2026-12-01T16:30:00Z`; aprobado `2026-12-02T09:00:00Z` y merge `2026-12-02T11:12:00Z`) y sus dos recaps completos, cuando se ejecuta `orq2 metrics`, entonces imprime `01 · hours aprobado→merge (git) · 6.5` y `02 · hours aprobado→merge (git) · 2.2`, diez filas por recap, y las 11 comprobaciones C1 a C11 dan el valor esperado; con una fila en blanco termina con código `1`. Se ejecutan con `bash` desde la raíz del repositorio, en el commit del PR; cualquier valor distinto es un fallo.

```sh
# C0 · proyecto de prueba: dos entregas con fechas fijas en git y sus dos recaps completos
export LC_ALL=C.UTF-8 TZ=UTC; R=$PWD; F=$(mktemp -d); mkdir -p "$F/bin"
(cd "$R/harness" && go build -o "$F/bin/orq2" ./cmd/orq); export PATH="$F/bin:$PATH"
git init -q -b main "$F/p"; cd "$F/p"; git config user.name exam; git config user.email exam@example.invalid
at() { GIT_AUTHOR_DATE="$1" GIT_COMMITTER_DATE="$1" git "${@:2}"; }
deliver() { # NN aprobado merge → imprime "<sha aprobado> <sha merge>"
  mkdir -p tickets; echo "approved" > "tickets/$1-demo.md"; git add -A; at "$2" commit -q -m "docs($1): approved ticket"; a=$(git rev-parse HEAD)
  git checkout -q -b "feat/$1-demo"; echo "$1" > "f$1.txt"; git add -A; at "$2" commit -q -m "feat: $1"; git checkout -q main
  at "$3" merge -q --no-ff -m "merge feat/$1-demo" "feat/$1-demo"; echo "$a $(git rev-parse HEAD)"; }
recap() { # NN horas "<sha aprobado>" "<sha merge>" intervenciones
  mkdir -p "docs/deliveries/$1"; sed -n '/^## Metrics for this slice/,$p' "$R/templates/delivery/recap-slice.md" | sed \
   -e "s/^\(| \*\*Headline:\*\*[^|]*\)| |.*/\1| $2 | \`git log -1 --format=%cI $3\` and \`$4\` |/" \
   -e 's/| yes \/ no, with the output path |/| yes, red-on-parent.txt |/' -e 's/^\(| Owner minutes[^|]*\)| |/\1| 6 |/' \
   -e 's/| read \/ not read, each |/| read, read, read |/' -e 's/| <files[^|]*|/| nothing |/' -e "s/^\(| Owner interventions \)| |/\1| $5 |/" \
   -e 's/^\(| Blockers in the first review \)| |/\1| 1 |/' -e 's/^\(| Repair rounds (builder) \)| |/\1| 0 |/' \
   -e 's/^\(| Orchestrator product commits[^|]*\)| |/\1| 0 |/' -e 's/^\(| Verification receipt[^|]*\)| yes \/ no |/\1| yes |/' > "docs/deliveries/$1/recap-slice.md"; }
set -- $(deliver 01 2026-12-01T10:00:00Z 2026-12-01T16:30:00Z); A1=$1; M1=$2
set -- $(deliver 02 2026-12-02T09:00:00Z 2026-12-02T11:12:00Z); A2=$1; M2=$2
recap 01 6.5 "$A1" "$M1" 1; recap 02 2.2 "$A2" "$M2" 2
m() { orq2 metrics > "$F/out" 2>&1; echo $?; }; n() { grep -c -- "$1" "$F/out"; }

# C1 · dos recaps completos: sale bien y los cuenta           esperado: 0 1
m; n '^recaps: 2 (docs/deliveries/\*/recap-slice.md)$'
# C2 · horas tomadas de git, de «aprobado» al merge           esperado: 01 · hours aprobado→merge (git) · 6.5  /  02 · hours aprobado→merge (git) · 2.2
grep -E '^0[12] · hours' "$F/out"
# C3 · las diez filas de cada recap                           esperado: 10 10
n '^01 · '; n '^02 · '
# C4 · una fila con su valor tal como se escribió             esperado: 02 · Owner interventions · 2
grep '^02 · Owner interventions' "$F/out"
# C5 · lo anterior de `orq metrics` sigue ahí                 esperado: 1
n '^slices aceptados e integrados: '
# C6 · fila en blanco: se niega, la nombra y el otro recap sigue saliendo   esperado: 1 1 10
recap 02 2.2 "$A2" "$M2" ''; m; n '^refused docs/deliveries/02/recap-slice.md: blank row: Owner interventions$'; n '^01 · '
# C7 · fila con el texto de la plantilla: se niega            esperado: 1 1
recap 02 2.2 "$A2" "$M2" 2; sed -i 's/| yes | receipt path |/| yes \/ no | receipt path |/' docs/deliveries/02/recap-slice.md; m; n '^refused docs/deliveries/02/recap-slice.md: blank row: Verification receipt'
# C8 · horas escritas que no son las de git: se niega         esperado: 1 1
recap 02 9.9 "$A2" "$M2" 2; m; n '^refused docs/deliveries/02/recap-slice.md: hours mismatch: written 9.9, git 2.2$'
# C9 · el commit citado no es el de «aprobado» del ticket 02  esperado: 1 1
recap 02 2.2 "$M1" "$M2" 2; m; n '^refused docs/deliveries/02/recap-slice.md: not the approved commit of ticket 02'
# C10 · sin recaps: lo dice y sale bien                       esperado: 0 1
rm -r docs; m; n '^recaps: none (docs/deliveries/\*/recap-slice.md)$'
# C11 · las métricas anteriores siguen verdes                 esperado: 3
cd "$R/harness" && go test -count=1 -v ./internal/cli/ -run '^(TestMetricasCLIImprimeMediana|TestMetricasCLITarjeta|TestMetricasPorRutaEnLaLineaDeComandos)$' | grep -c '^--- PASS'
```

Rojo de partida, observado el 2026-12-03 en `harness-v2` (`07403a0`): `orq2 metrics` no lee ningún recap. C1 da `0 0`; C2 y C4 no imprimen nada; C3 da `0 0`; C6 da `0 0 0` y C7 a C9 dan `0 0`, porque el comando termina bien y no se niega; C10 da `0 0`. C5 (`1`) y C11 (`3`) ya dan el valor esperado en la base: son guardias de regresión, no parte del rojo.

## Ceremony
slice: an existing command gains a new input and a refusal, more than three files change (the command, a reader in `harness/internal/app`, their tests, two docs), so the five fix criteria do not hold.
What stays unproven after this ticket, stated plainly: no `docs/deliveries/*/recap-slice.md` exists in this repository yet, so on real data the command prints `recaps: none` until slice 01 closes; `docs/BACKLOG.md:17` makes this slice depend on S1 and S2, and here it is proven on a fixture only; the Owner-minute rows are still typed by a person and are checked for presence, not for truth; a recap that cites two real but wrong commits of the same ticket passes.
Risk: none

## Greenfield or brownfield
brownfield: `harness/internal/cli/metricas.go`, `harness/internal/slice/metricas.go`, `harness/internal/cli/cli.go`, `harness/internal/cli/alias.go`, `harness/internal/arch_test.go`, `templates/delivery/recap-slice.md`, `skills/cthulhu/ceremonies.md`, `CTHULHU.md`, `docs/BACKLOG.md`, `docs/architecture/ARCHITECTURE.md` and `.cthulhu/astra.md` exist and were read; `orq2 metrics` was run on this repository.

## Models per role
- plan: none · one front and one task, so no plan and no plan review
- build: codex · the same builder the Owner chose for ticket 01; `orq2 models` lists Codex as a key decision only, so this line is the Owner's call
- scout: none · the facts were read directly
- review: opus · a fresh read-only session of another vendor than the Codex builder; `grok-build` is the alternative

## Status
draft
