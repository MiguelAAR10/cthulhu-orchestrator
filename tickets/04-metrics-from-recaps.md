# Ticket 04 · `orq metrics` prints the recap rows, with hours taken from git

## Type and value
Class: idea
Type: feature
Language: es
Value: Miguel ve con un solo comando, `orq2 metrics`, cuánto costó cada entrega: las filas de métricas de cada `docs/deliveries/*/recap-slice.md`, con las horas del commit de «aprobado» al commit de merge calculadas desde git y no copiadas de memoria, y junto a ellas el tamaño del cambio, su riesgo, el valor que entregó, las rondas de reparación y los minutos del Owner en dos filas separadas: los que dedicó a aprender y decidir, y los que se le fueron en supervisión operativa. Los dos commits tienen que ser la aprobación y el merge de verdad de esa entrega, no cualquier commit que se les parezca. Una fila en blanco hace fallar el comando y la nombra. La duración no es eficiencia: el comando nunca ordena las entregas por horas, y «la siguiente entrega no costó más» se lee con todas esas cifras a la vista. Hoy el comando solo lee el diario de `orq slice`, que V1 no usa, y dice que el tiempo humano no se registra (`harness/internal/cli/metricas.go:69`).

## Functional requirements
- FR1: `orq2 metrics` imprime primero `recaps: <N> (docs/deliveries/*/recap-slice.md)` y, por cada recap en orden de carpeta, una línea por fila de su tabla de métricas con la forma `<NN> · <métrica> · <valor>`, con la métrica y el valor tal como están escritos. Se comprueba con C1, C3 y C4.
- FR2: La primera fila de cada recap se imprime como `<NN> · hours aprobado→merge (git) · <horas>`: las horas son la diferencia entre la fecha de commit del merge y la del commit de «aprobado», con un decimal, y los dos commits se leen de la columna Source de esa fila. Se comprueba con C2.
- FR3: Una fila cuyo valor está vacío o sigue siendo el texto de la plantilla (`yes / no`, `yes / no, with the output path`, `read / not read, each` o un texto entre `<` y `>`) hace que el comando termine con código 1 e imprima `refused <archivo>: blank row: <métrica>`. Se comprueba con C8 y C9.
- FR4: Si las horas escritas en el recap difieren de las de git en más de 0,1, el comando termina con 1 e imprime `refused <archivo>: hours mismatch: written <X>, git <Y>`. Se comprueba con C10.
- FR5: Los dos commits citados deben ser la aprobación y el merge reales. El de «aprobado» es el commit que cambia el `Status` del ticket `tickets/<NN>-…` a aprobado con la revisión que le corresponde: en ese commit el ticket pasa lo mismo que `orq2 ticket check --ready`, y en su padre el archivo no existe, no está aprobado o lo está con otra revisión; si no, `refused <archivo>: not the approved commit of ticket <NN>`. El merge es el commit de merge del PR tal como lo registra el propio PR (`gh pr view <N> --json mergeCommit`) cuando la celda Source nombra `PR #<N>`; cuando no hay PR, la celda nombra `head <sha>`, la punta entregada, y el merge es el commit cuyo segundo padre es ese SHA. Nunca vale «cualquier commit con dos padres». En cualquier otro caso, también si la celda no nombra ni PR ni punta o si el PR no se puede leer, `refused <archivo>: not the merge commit of ticket <NN>`. El merge debe contener el commit de «aprobado». Si alguno no existe, `refused <archivo>: unknown commit <sha>`. Estas comprobaciones van antes que la de horas, y en todos los casos termina con 1. Se comprueba con C11, C12 y con las pruebas `TestRecapUnknownCommitRefused` y `TestRecapApprovedCommitIsTheStatusChange`.
- FR6: Un recap rechazado no impide imprimir los demás: el comando imprime todos los correctos, todas las negativas, y termina con 1 si hubo alguna. Se comprueba con C8, donde las filas del recap 01 siguen saliendo.
- FR7: Sin ningún recap, imprime `recaps: none (docs/deliveries/*/recap-slice.md)` y termina con 0. Se comprueba con C13.
- FR8: Las líneas que `orq2 metrics` ya imprime siguen saliendo después, sin cambios, y `--json` y `--desde` no cambian. Se comprueba con C7 y C14.
- FR9: Tras la fila de horas imprime tres líneas que no salen del recap: `<NN> · size (git) · <F> files, +<A> −<D>`, el tamaño del cambio entre el commit de «aprobado» y el de merge; `<NN> · risk (ticket) · <riesgo>`, la línea `Risk:` del ticket en el commit de merge; y `<NN> · value (ticket) · <valor>`, su línea `Value:`. Las intervenciones del Owner y las rondas de reparación ya son filas del recap y se imprimen como están. Se comprueba con C5.
- FR10: La salida va en orden de carpeta, nunca ordenada ni puntuada por horas, y termina la sección con la línea `note: hours are duration, not efficiency; read them with size, risk, Owner minutes and repair rounds`. Se comprueba con C6.
- FR11: El tiempo del Owner va en dos filas, nunca sumado: `Owner minutes, learning and decisions` (leer el ticket, responder preguntas, decidir, las tres miradas) y `Owner minutes, operational supervision` (vigilar agentes, desbloquear, relanzar, arreglar el entorno). Un recap con una sola fila `Owner minutes`, o sin alguna de las dos, se niega con `refused <archivo>: blank row: <la fila que falta>`. Se comprueba con C4 y con la prueba `TestRecapRequiresBothOwnerTimeRows`.

## Non-functional requirements
- NFR1 (source of truth): 0 hour values are printed from the recap's own cell; every printed hour comes from `git log -1 --format=%cI` of the two commits (C2, C10).
- NFR2 (tolerance): a written value within 0.1 h of the git value passes; beyond it the command refuses (C10).
- NFR3 (read-only): 0 files written; no new recorder and no new state file (`docs/BACKLOG.md:42`).
- NFR4 (bounded): at most 1,024 recap files read, 1 MiB each; each `git` call under a 5 s deadline; at most 1 `gh` call per recap that cites a PR, read-only, under the same deadline, and 0 for a recap that cites a head.
- NFR5 (layers): `harness/internal/cli/metricas*.go` imports neither `gitx` nor `os/exec`, and `TestLosImportsSoloBajan` enforces it: the layer guard today accepts a cli file that runs git through `os/exec` (`docs/audit/01-architecture-delivery.md` A04; `harness/internal/arch_test.go:59`).
- NFR6 (compatibility): the 3 existing metrics tests of C14 stay green and the legacy lines are byte-identical.
- NFR7 (dependencies): 0 new modules in `harness/go.mod`.
- NFR8 (no ranking): 0 lines sort, rank or score deliveries by hours; the output order is the folder order (C6).
- NFR9 (real commits): 0 recaps pass on a merge commit that is neither the PR's recorded merge commit nor the commit whose second parent is the delivered head (C12); 0 pass on an approved commit that does not itself change the ticket's `Status` to approved (C11).

## Implementation criteria
- What exists: `runMetricas` opens the project and prints the slice journal's numbers (`harness/internal/cli/metricas.go:12-31`), computed by `Repo.Metricas` from `.orq/slices.jsonl` (`harness/internal/slice/metricas.go:64-69`). The V1 chain does not run that path (`docs/architecture/ARCHITECTURE.md:85`), so the V1 record is the recap's table (`skills/cthulhu/ceremonies.md:98`), whose ten rows are `templates/delivery/recap-slice.md:50-59`. This ticket splits the row `Owner minutes: the three looks only (≤ 10)` (`:52`) into `Owner minutes, learning and decisions (reading the ticket back, answers, the three looks; ≤ 10)` and `Owner minutes, operational supervision (watching, unblocking, relaunching, fixing the environment; target 0)`, so the table has eleven rows. Why: learning and deciding is the Owner's job and is meant to stay; supervision is the cost the factory must drive to 0, and one summed number hides which of the two moved.
- Dependencies and flow control: ticket 02 must be merged first, because the PR's merge commit is read through its `gh` adapter, `harness/internal/ghx`, and this ticket adds no second one. It edits `harness/internal/arch_test.go`, `skills/cthulhu/ceremonies.md` and `CTHULHU.md`, which tickets 02, 05, 06 and 07 also edit. Flow control is provisional: at most 3 builders and 2 reviewers at once, and at most 2 deliveries waiting for review or integration. Conflicting edits to shared files (the CLI registry, `harness/internal/arch_test.go`, `skills/cthulhu/*`, `CTHULHU.md`) are serialized, not parallel.
- This is Astra's slice 3 (`.cthulhu/astra.md:23`) and backlog row S3 (`docs/BACKLOG.md:17`): it reads the rows and refuses a blank; it adds no recorder (`.cthulhu/astra.md:15`). The headline metric is the hours from the «aprobado» commit to the merge commit, taken from git (`CTHULHU.md:84`, `.cthulhu/astra.md:42`).
- The two commits are the first two hexadecimal values of 7 to 40 characters in the Source cell of the headline row, in the order the template gives them: approved, then merge (`templates/delivery/recap-slice.md:50`). After them the cell names where the merge is recorded: `PR #<N>`, or `head <sha>` when there is no PR; the template's Source cell gains that part. `<NN>` is the name of the recap's folder.
- The approved commit, exactly: at the cited commit, `ticket.Check` with the configured owner passes `Listo` on `tickets/<NN>-*.md` (`harness/internal/ticket/ticket.go:295`, `:43`), so the status is approved and `Approved revision` equals the text's revision (`ticket.go:711-716`); at its first parent the same check does not pass, or the approved revision differs. A later commit that leaves the ticket as it is, is not the approval.
- The merge commit, exactly: with `PR #<N>`, `gh pr view <N> --json mergeCommit` through `ghx`, and the cited merge must equal `.mergeCommit.oid`; a failed or empty read is a refusal, never a pass. With `head <sha>`, `git rev-parse <merge>^2` must equal that SHA. «It has two parents» proves nothing: any later merge into the base also has two parents and also contains the approval.
- The table is found by its heading, which starts with `## Metrics for this slice` (`templates/delivery/recap-slice.md:47`); a recap without that table is refused as `blank row: metrics table`.
- Size is `git diff --shortstat <approved>..<merge>`; risk and value are the `Risk:` and `Value:` lines of `tickets/<NN>-*.md` read at the merge commit with `ticket.Parse`, never from the working tree. The approval is checked on the ticket text of the cited commit and of its parent, never on the working tree.
- Duration is not efficiency (the mentor's rule): a 2-hour delivery of one file is not better than a 6-hour delivery of a risky schema change. The command prints the figures side by side and makes no comparison.
- Later, not here: the run journal of ticket 06 can give build time per attempt (`docs/audit/02-runtime-resources.md`, last section).
- Layering: parsing and printing in `harness/internal/cli/metricas*.go`; the git reads behind a function in `harness/internal/app/`, because the cli layer may not import `gitx` (`harness/internal/arch_test.go:59`).
- Red first: each refusal has a test committed failing before its fix, with the failing output in the builder's findings (`criteria/quality-testing.md` QT4). Expected hours come from the fixture's fixed commit dates, never from a run of the code (QT2).
- Hard cases, each mapped to a check or a test: no `docs/deliveries` (C10); a blank value (C8); a placeholder left in (C9); a wrong written value (C10); the wrong approved commit (C11); a cited merge that is a plain commit (C12); a cited merge that is a real two-parent merge of something else and contains the approval (C12); a PR whose recorded merge commit is another one (C12); a PR that cannot be read; a Source cell with neither `PR #` nor `head`; a later commit that touches the approved ticket without approving it (`TestRecapApprovedCommitIsTheStatusChange`); a recap with one summed `Owner minutes` row (FR11); an approved commit whose ticket is still a draft (FR5); an unknown commit (FR5); a merge that does not contain the approved commit (FR5); a ticket with no `Risk:` line (printed as `unrecorded`); a recap with no metrics table; a row with a `|` inside backticks; a value of exactly 0.1 h difference (NFR2); a merge earlier than the approval (negative hours are refused as `hours mismatch`); two recaps where only one is blank (FR6).
- Builder zone: `harness/internal/cli/metricas*.go`, `harness/internal/app/recaps*.go`, `templates/delivery/recap-slice.md` (the two Owner-time rows and the Source cell of the headline row), and the doc diff in `skills/cthulhu/ceremonies.md` (step 13, Metrics) and `CTHULHU.md` §6. `harness/internal/arch_test.go` for the `os/exec` rule. Nothing in `harness/internal/slice/**`, `harness/internal/panel/**`, `harness/internal/ghx/**`, `harness/internal/cli/deliver*.go` or the other templates.
- Exam: acceptance is one script with fixed expected values, so no separate Examiner. The Orchestrator copies the C0 to C15 block verbatim into `exam.sh` and its hash is committed with the inputs. C15 runs `make ci` outside the box on the same SHA and is reported apart.
- Mutation: `harness/tools/mutar` on the functions that decide a blank row, the hours comparison, the approved-commit rule and the merge-commit rule.

## Flow
1. The Owner reads this ticket back and answers «aprobado»; `orq2 ticket check --ready tickets/04-metrics-from-recaps.md` exits 0 and the ticket lands on `harness-v2` as a `docs(04)` commit. Ticket 02 is merged first.
2. The Orchestrator runs the acceptance script on the base, saves the failing output, writes `exam.sh` and records its hash.
3. The builder works on `feat/04-metrics-from-recaps` in its own worktree: red tests, the recap reader, the doc diff; it runs `make ci` and fills `.cthulhu/receipt.md`.
4. The Orchestrator does the host steps (push, PR with the receipt, hashed exam on the head) with `orq2 deliver`: ticket 02 is merged before this build starts.
5. A reviewer of another vendor fills the rubric on that SHA, with the Spec and Standards lists apart.
6. On accept, with checks green, the PR is merged on that exact SHA. Close: `docs/deliveries/04/recap-slice.md`, which `orq2 metrics` then prints, and one lesson.

## C4
- Context: the Owner or Atena runs `orq2 metrics` in a product repo at a close; it reads the recaps, the repo's git history and, for a recap that cites a PR, that PR's merge commit through `gh`.
- Container: the existing `orq2` binary; no new binary and no service.
- Component: `harness/internal/cli/metricas.go:12` (`runMetricas`) gains the recap section before the legacy lines; a new reader under `harness/internal/app/` gives it the two commit dates and checks the two commits, over `harness/internal/ghx` of ticket 02.
- Stack: Go 1.25 standard library, `git`, `gh` (read-only).

## Trade-offs
| Option | For | Against | Decision |
|---|---|---|---|
| Read the recap table and compute hours from git | No new recorder; the number is auditable and cannot be typed from memory (`.cthulhu/astra.md:42`) | The recap must cite its two commits in the Source cell | chosen |
| Print the hours the recap states | Simplest reader | A typed number is what the North Star must not rest on (`docs/BACKLOG.md:44`) | rejected |
| Find the «aprobado» and merge commits without the recap | Nothing to cite by hand | Needs a rule for which merge belongs to which ticket; a wrong guess prints a wrong cost | rejected for this slice |
| Merge = the PR's recorded merge commit, or the commit whose second parent is the delivered head | It is the delivery's merge and no other | One read-only `gh` call per recap with a PR; depends on ticket 02's adapter | chosen |
| Merge = any commit with two parents, as first revised | No `gh` | Any later merge into the base passes, and the hours grow with it | rejected |
| Approved = the commit that changes `Status` to approved with the matching revision | One commit, the one the Owner's «aprobado» produced | Two ticket reads per recap | chosen |
| Approved = any commit where the ticket is approved | One read | Every later commit qualifies, so the start of the clock can be moved | rejected |
| Owner time in two rows: learning and decisions, operational supervision | Shows which one moved; supervision is the cost to remove, learning is not | One more row to fill | chosen |
| One row of Owner minutes, as today | Shorter | A delivery where the Owner learned a lot looks as costly as one he had to babysit | rejected |
| A new recorder that logs each close | Machine-written rows | Astra's cut: no new recorder (`.cthulhu/astra.md:15`) | rejected |
| Add the recap section to `orq2 metrics` | One command, the one the docs already name (`skills/cthulhu/ceremonies.md:98`) | Two kinds of numbers in one output | chosen |
| A separate `orq2 recaps` command | Clean output | One more command for the same question | rejected |
| Print size, risk and value next to the hours | Hours alone reward small or easy deliveries; the reader sees what the time bought | Three more lines per delivery; value is the ticket's sentence, not a number | chosen |
| Rank or score deliveries by hours | One number to watch | Duration is not efficiency; it would push towards trivial slices | rejected |
| Exit 1 on a blank row | The close cannot pass with an empty metric; it backs the reviewer's rule (`CTHULHU.md:93`) | A recap in progress makes the command fail | chosen |
| Warn and exit 0 | Never blocks | A blank goes unnoticed, which is today's gap (`.cthulhu/astra.md:15`) | rejected |

## Out of scope
Un registrador nuevo, el costo en dinero o en tokens, cambiar `--json` o `--desde`, escribir o corregir recaps, comparar u ordenar entregas entre sí, el tiempo de construcción por intento (sale del diario del ticket 06), y las métricas de proyectos sin `docs/deliveries`.

## Acceptance criterion
Dado un proyecto de prueba con dos entregas cuyos commits tienen fechas fijas (aprobado `2026-12-01T10:00:00Z` y merge `2026-12-01T16:30:00Z`; aprobado `2026-12-02T09:00:00Z` y merge `2026-12-02T11:12:00Z`) sus dos recaps completos (el primero cita su PR, el segundo su punta entregada) y un `gh` de prueba, cuando se ejecuta `orq2 metrics`, entonces imprime `01 · hours aprobado→merge (git) · 6.5` y `02 · hours aprobado→merge (git) · 2.2`, catorce líneas por recap (sus once filas más tamaño, riesgo y valor), con los minutos del Owner en dos filas, y las 15 comprobaciones C1 a C15 dan el valor esperado; con una fila en blanco, o con un merge que no es el del PR ni tiene la punta entregada como segundo padre, termina con código `1`. Se ejecutan con `bash` desde la raíz del repositorio, en el commit del PR; cualquier valor distinto es un fallo.

```sh
# C0 · proyecto de prueba: dos entregas con fechas fijas en git, un tercer merge que no es de ninguna, sus dos recaps completos y un `gh` de prueba
export LC_ALL=C.UTF-8 TZ=UTC; R=$PWD; F=$(mktemp -d); mkdir -p "$F/bin"
(cd "$R/harness" && go build -o "$F/bin/orq2" ./cmd/orq); export PATH="$F/bin:$PATH"
git init -q -b main "$F/p"; cd "$F/p"; git config user.name exam; git config user.email exam@example.invalid; mkdir .orq; echo '{"owner":"Miguel"}' > .orq/config.json
at() { GIT_AUTHOR_DATE="$1" GIT_COMMITTER_DATE="$1" git "${@:2}"; }
deliver() { # NN aprobado merge → imprime "<sha aprobado> <sha merge>"
  mkdir -p tickets; cp "$R/tickets/01-mission-control-tui.md" "tickets/$1-demo.md"; git add -A; at "$2" commit -q -m "docs($1): approved ticket"; a=$(git rev-parse HEAD)
  git checkout -q -b "feat/$1-demo"; echo "$1" > "f$1.txt"; git add -A; at "$2" commit -q -m "feat: $1"; git checkout -q main
  at "$3" merge -q --no-ff -m "merge feat/$1-demo" "feat/$1-demo"; echo "$a $(git rev-parse HEAD) $(git rev-parse "feat/$1-demo")"; }
recap() { # NN horas "<sha aprobado>" "<sha merge>" intervenciones "PR #N | head <sha>"
  mkdir -p "docs/deliveries/$1"; sed -n '/^## Metrics for this slice/,$p' "$R/templates/delivery/recap-slice.md" | sed \
   -e "s/^\(| \*\*Headline:\*\*[^|]*\)| |.*/\1| $2 | \`git log -1 --format=%cI $3\` and \`$4\` · $6 |/" \
   -e 's/| yes \/ no, with the output path |/| yes, red-on-parent.txt |/' -e 's/^\(| Owner minutes, learning[^|]*\)| |/\1| 6 |/' -e 's/^\(| Owner minutes, operational[^|]*\)| |/\1| 3 |/' \
   -e 's/| read \/ not read, each |/| read, read, read |/' -e 's/| <files[^|]*|/| nothing |/' -e "s/^\(| Owner interventions \)| |/\1| $5 |/" \
   -e 's/^\(| Blockers in the first review \)| |/\1| 1 |/' -e 's/^\(| Repair rounds (builder) \)| |/\1| 0 |/' \
   -e 's/^\(| Orchestrator product commits[^|]*\)| |/\1| 0 |/' -e 's/^\(| Verification receipt[^|]*\)| yes \/ no |/\1| yes |/' > "docs/deliveries/$1/recap-slice.md"; }
set -- $(deliver 01 2026-12-01T10:00:00Z 2026-12-01T16:30:00Z); A1=$1; M1=$2
set -- $(deliver 02 2026-12-02T09:00:00Z 2026-12-02T11:12:00Z); A2=$1; M2=$2; B2=$3
git checkout -q -b side; echo s > s.txt; git add -A; at 2026-12-02T12:00:00Z commit -q -m 'chore: side'; git checkout -q main
at 2026-12-02T12:00:00Z merge -q --no-ff -m 'merge side' side; M3=$(git rev-parse HEAD)   # dos padres y contiene la aprobación de 02, pero no es su merge
cat > "$F/bin/gh" <<'EOF'
#!/bin/sh
# gh de prueba: solo responde `pr view N --json mergeCommit`, con el merge que el PR registra
case "$1 $2" in "pr view") printf '{"mergeCommit":{"oid":"%s"}}\n' "${GH_MERGE:-$GH_M1}" ;; *) exit 1 ;; esac
EOF
chmod +x "$F/bin/gh"; export GH_M1=$M1
recap 01 6.5 "$A1" "$M1" 1 'PR #7'; recap 02 2.2 "$A2" "$M2" 2 "head $B2"
m() { orq2 metrics > "$F/out" 2>&1; echo $?; }; n() { grep -c -- "$1" "$F/out"; }

# C1 · dos recaps completos: sale bien y los cuenta           esperado: 0 1
m; n '^recaps: 2 (docs/deliveries/\*/recap-slice.md)$'
# C2 · horas tomadas de git, de «aprobado» al merge           esperado: 01 · hours aprobado→merge (git) · 6.5  /  02 · hours aprobado→merge (git) · 2.2
grep -E '^0[12] · hours' "$F/out"
# C3 · las once filas de cada recap, más tamaño, riesgo y valor   esperado: 14 14
n '^01 · '; n '^02 · '
# C4 · una fila con su valor tal como se escribió, y el tiempo del Owner en dos filas, no sumado   esperado: 02 · Owner interventions · 2  /  1 1
grep '^02 · Owner interventions' "$F/out"; n '^02 · Owner minutes, learning and decisions.* · 6$'; n '^02 · Owner minutes, operational supervision.* · 3$'
# C5 · tamaño desde git, riesgo y valor desde el ticket aprobado   esperado: 02 · size (git) · 1 files, +1 −0  /  02 · risk (ticket) · external  /  1
grep -E '^02 · (size|risk)' "$F/out"; n '^02 · value (ticket) · Miguel ve el estado real'
# C6 · la duración no es eficiencia: lo dice, y no ordena por horas   esperado: 1 01 02
n '^note: hours are duration, not efficiency'; grep -E '^0[12] · hours' "$F/out" | cut -c1-2 | tr '\n' ' '; echo
# C7 · lo anterior de `orq metrics` sigue ahí                 esperado: 1
n '^slices aceptados e integrados: '
# C8 · fila en blanco: se niega, la nombra y el otro recap sigue saliendo   esperado: 1 1 14
recap 02 2.2 "$A2" "$M2" '' "head $B2"; m; n '^refused docs/deliveries/02/recap-slice.md: blank row: Owner interventions$'; n '^01 · '
# C9 · fila con el texto de la plantilla: se niega            esperado: 1 1
recap 02 2.2 "$A2" "$M2" 2 "head $B2"; sed -i 's/| yes | receipt path |/| yes \/ no | receipt path |/' docs/deliveries/02/recap-slice.md; m; n '^refused docs/deliveries/02/recap-slice.md: blank row: Verification receipt'
# C10 · horas escritas que no son las de git: se niega         esperado: 1 1
recap 02 9.9 "$A2" "$M2" 2 "head $B2"; m; n '^refused docs/deliveries/02/recap-slice.md: hours mismatch: written 9.9, git 2.2$'
# C11 · el commit citado no es el de «aprobado» del ticket 02  esperado: 1 1
recap 02 2.2 "$M1" "$M2" 2 "head $B2"; m; n '^refused docs/deliveries/02/recap-slice.md: not the approved commit of ticket 02'
# C12 · el merge citado no es el de esa entrega: un commit normal, otro commit con dos padres, o uno que el PR no registra   esperado: 1 1 1 1 1 1
recap 02 2.2 "$A2" "$B2" 2 "head $B2"; m; n '^refused docs/deliveries/02/recap-slice.md: not the merge commit of ticket 02'
recap 02 2.2 "$A2" "$M3" 2 "head $B2"; m; n '^refused docs/deliveries/02/recap-slice.md: not the merge commit of ticket 02'
recap 02 2.2 "$A2" "$M2" 2 "head $B2"; GH_MERGE=$M3 m; n '^refused docs/deliveries/01/recap-slice.md: not the merge commit of ticket 01'
# C13 · sin recaps: lo dice y sale bien                       esperado: 0 1
rm -r docs; m; n '^recaps: none (docs/deliveries/\*/recap-slice.md)$'
# C14 · las métricas anteriores y las capas siguen verdes     esperado: 4
cd "$R/harness" && go test -count=1 -v ./internal/cli/ ./internal/ -run '^(TestMetricasCLIImprimeMediana|TestMetricasCLITarjeta|TestMetricasPorRutaEnLaLineaDeComandos|TestLosImportsSoloBajan)$' 2>/dev/null | grep -c '^--- PASS'
# C15 · fuera de la caja, en el mismo commit: la entrada de CI está verde   esperado: 0
(cd "$R" && make ci >/dev/null 2>&1; echo $?)
```

Rojo de partida, observado el 2026-12-03 en `docs/09-release-audit` (`4456388`, sobre `harness-v2` `07403a0`), con el bloque ya corregido por las precisiones del mentor: `orq2 metrics` no lee ningún recap. C1 da `0 0`; C2 no imprime nada; C3 da `0 0`; C4 no imprime la fila y da `0 0`; C5 solo imprime `0`; C6 da `0` y una línea vacía; C8 da `0 0 0`, C9 a C11 dan `0 0` y C12 da `0 0 0 0 0 0`, porque el comando termina bien y no se niega; C13 da `0 0`. C7 (`1`) y C14 (`4`) ya dan el valor esperado en la base: son guardias de regresión, no parte del rojo. En la base la plantilla aún tiene una sola fila `Owner minutes`, así que el recap de prueba la deja en blanco hasta que el builder la parte en dos. C15, `make ci` da `0` en este commit (ejecutado aquí el 2026-12-03): es una guardia de regresión.

## Ceremony
slice: an existing command gains a new input and a refusal, more than three files change (the command, a reader in `harness/internal/app`, their tests, the recap template, two docs), so the five fix criteria do not hold.
What stays unproven after this ticket, stated plainly: no `docs/deliveries/*/recap-slice.md` exists in this repository yet, so on real data the command prints `recaps: none` until slice 01 closes; `docs/BACKLOG.md:17` makes this slice depend on S1 and S2, and here it is proven on a fixture only; the two Owner-minute rows are still typed by a person and are checked for presence, not for truth or for the right split between them; the fake `gh` proves the argument sent and the field read, not GitHub's behaviour, so the first real recap with a PR is the first live read of `mergeCommit`; a recap that cites `head` is only as good as the head SHA it names.
Risk: none

## Greenfield or brownfield
brownfield: `harness/internal/cli/metricas.go`, `harness/internal/slice/metricas.go`, `harness/internal/cli/cli.go`, `harness/internal/cli/alias.go`, `harness/internal/arch_test.go`, `templates/delivery/recap-slice.md`, `skills/cthulhu/ceremonies.md`, `CTHULHU.md`, `docs/BACKLOG.md`, `docs/architecture/ARCHITECTURE.md` and `.cthulhu/astra.md` exist and were read; `orq2 metrics` was run on this repository and the acceptance block was run on this branch, again after the mentor's precisions.

## Models per role
- plan: none · one front and one task, so no plan and no plan review
- build: codex · the same builder the Owner chose for ticket 01; `orq2 models` lists Codex as a key decision only, so this line is the Owner's call
- scout: none · the facts were read directly
- review: opus · a fresh read-only session of another vendor than the Codex builder, frozen for the whole deliverable
- exam: none · the hashed acceptance script is deterministic

## Status
approved
Approved by: Miguel, 2026-12-03
Approved revision: 42c832fe0329f8b5791b7137ea0a3c1ea4f1eb987a22a1eeedeceba0d6e7e528
