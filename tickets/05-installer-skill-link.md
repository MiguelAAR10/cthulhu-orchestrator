# Ticket 05 · The installer proves one checkout and one commit behind `orq2`, `cthulhu` and `/cthulhu`

## Type and value
Class: complaint
Type: fix
Language: es
Value: Miguel sabe, al terminar `make cthulhu`, que el binario `orq2`, el binario `cthulhu` y la skill `/cthulhu` salen del mismo checkout y del mismo commit, porque el instalador imprime la revisión de cada uno y falla si no coinciden. Hoy cada instalación reapunta la skill global al clon que la ejecuta (en la puerta R01 quedó apuntando a un clon desechable, `~/cthulhu-evidence/release/gates.md:8`), el `orq2` que va primero en el `PATH` puede ser otro más viejo sin que se diga cuál es cada uno (`docs/audit/03-mission-control-verification.md` V10), y junto a `/cthulhu` siguen instaladas entradas heredadas que reaccionan a las mismas peticiones y manejan el `orq` antiguo (`docs/audit/04-context-skills-learning.md` S03). Tras este ticket el enlace solo cambia con `--relink`, la entrada vigente es una sola, `/cthulhu`, y ninguna skill de otro proyecto se toca.

## Functional requirements
- FR1: Si no hay enlace, el instalador lo crea hacia el clon que se ejecuta, como hoy. Se comprueba con D1.
- FR2: Al final comprueba la coherencia e imprime una línea `ok   same checkout and commit: <checkout> @ <commit> · orq2 · skill · cthulhu` cuando el `orq2` recién construido, el destino del enlace de la skill y el binario `cthulhu` salen de ese checkout y de ese commit, sin cambios locales. Mientras `harness/cmd/cthulhu` no exista en el checkout, `cthulhu` se nombra como `cthulhu not built` y no cuenta como fallo. Se comprueba con D1 y D3.
- FR3: Si el enlace apunta a la carpeta `skills/cthulhu` de otro checkout que existe, el instalador no lo toca y lo cuenta como incoherencia: una línea `GAP` con el checkout de la skill, el del binario y la opción `--relink`. Se comprueba con D2.
- FR4: Con `--relink`, el instalador reapunta el enlace al clon que se ejecuta. Si el enlace ya apunta ahí, lo deja igual y no avisa. Se comprueba con D3 y D4.
- FR5: Si el enlace está roto porque su destino ya no existe, lo rehace sin pedir `--relink`. Se comprueba con D5.
- FR6: Si otro `orq2` va antes en el `PATH`, la línea `GAP` dice cuál se ejecutaría y cuál se acaba de construir, cada uno con su ruta y su versión. Se comprueba con D7.
- FR7: La entrada vigente es una sola, `/cthulhu`. Si en la misma carpeta de skills están `orq-atena`, `orq-orchestrator`, `orq-planner` u `orquestador-1`, el instalador avisa con una línea `warn legacy entry point <nombre>` por cada una y la opción `--retire-legacy`. Con `--retire-legacy` las mueve a `.retired/` dentro de esa carpeta, sin borrarlas. Ninguna otra skill se mueve ni se borra. Se comprueba con D8.
- FR8: `--relink`, `--retire-legacy` y `--fix-only` se pueden pasar juntos y en cualquier orden; una opción desconocida sigue terminando con la línea de uso, que ahora nombra las tres. Se comprueba con D6.
- FR9: Una carpeta o archivo real en el lugar del enlace se sigue rechazando como `GAP`, con cualquier opción. Se comprueba con D9.

## Non-functional requirements
- NFR1 (no silent change): 0 runs change an existing link to another existing checkout without `--relink` (D2).
- NFR2 (safety kept): only a link is ever removed, never a real folder or file (D9; `scripts/install-cthulhu.sh:67-72`); 0 skills are deleted, and 0 skills outside the four named ones are moved (D8).
- NFR3 (coherence): the install exits 0 only when the three revisions are the same commit with `modified=false`, or `cthulhu` is not built yet (D1, D2, D7).
- NFR4 (size): 4 files or fewer change.

## Implementation criteria
- The link defect: the installer removes any link at the destination, whatever it points to (`scripts/install-cthulhu.sh:70`), and then links this clone (`scripts/install-cthulhu.sh:73`); its header states it as intended (`scripts/install-cthulhu.sh:3`) and so does the manual (`CTHULHU.md:5`).
- Why it matters: every `/cthulhu` session resolves `$CTHULHU`, and with it every template, criterion and script, through that link (`skills/cthulhu/SKILL.md:14`), while the skills and ceremonies call a bare `orq2` (`skills/cthulhu/ceremonies.md:64`, `:89`), so PATH order decides which binary every later step runs.
- The PATH check exists but names only paths (`scripts/install-cthulhu.sh:60-61`). Print both paths with the output of `version` of each; `orq2 version` already carries `revision=<commit> modified=<bool>` (`scripts/install-cthulhu.sh:59`).
- Revisions: the binary's from `"$BIN/orq2" version`; the skill's from `git -C <link target>/../.. rev-parse HEAD`; the clone's from `git -C "$REPO" rev-parse HEAD`. The installer builds `$BIN/cthulhu` from `harness/cmd/cthulhu` when that folder exists and reads `cthulhu --version`, which must print the same `revision=` form. Today neither the folder nor the flag is on `harness-v2`: the TUI is on ticket 01's branch and the installer never builds it (`docs/audit/03-mission-control-verification.md` V10), so that part turns on when ticket 01 is integrated, and adding `--version` there is the fourth file.
- Legacy entry points: `cthulhu` and `orq-atena` trigger on the same requests and `orq-atena` drives the legacy `orq` with another approver (`docs/audit/04-context-skills-learning.md` S03, groups 1 and 2). The four names are Cthulhu's own former entries; the "Resumidor v2" skills (`orq-report`, `orq-restaurar`, `orq-vigia`, `orq-cerrar-slice`) and every other skill belong to other work and are never touched (`CTHULHU.md:103`). Retiring is a move inside the same folder, undone with one `mv`. No skill manager: how capabilities load per kind of task is skill text, in ticket 07.
- One folder only: the installer works on `$CLAUDE_SKILLS_DIR`, default `~/.claude-alt/skills` (`scripts/install-cthulhu.sh:12`, `:65`).
- Arguments are parsed today as a single optional `--fix-only` (`scripts/install-cthulhu.sh:15-19`); `make cthulhu` passes `CTHULHU_ARGS` through (`Makefile:94`). Parse every argument in a loop.
- "Another existing checkout" means: the link's target is an existing directory and is not this clone's `skills/cthulhu`.
- Red first: the acceptance block below is the red test; no test harness for the installer exists (searched `harness/`, `validacion/` and `.github/` for `install-cthulhu`: no match), so the builder commits the block as `validacion/instalador-enlace.sh` failing before the fix and pastes its output (`criteria/quality-testing.md` decision 2, QT4).
- Builder zone, four files: `scripts/install-cthulhu.sh`, `validacion/instalador-enlace.sh`, the sentence of `CTHULHU.md:5`, and `harness/cmd/cthulhu/main.go` for `--version` once it exists. Nothing else in `harness/**`, and nothing in `Makefile`, `skills/**`, `.agents/skills/verify-*` or `.github/`.
- The script never runs against the real folders: it sets `CLAUDE_SKILLS_DIR` and `BIN` to a temp folder.

## Flow
1. The Owner reads this ticket back and answers «aprobado»; `orq2 ticket check --ready tickets/05-installer-skill-link.md` exits 0 and the ticket lands on `harness-v2` as a `docs(05)` commit.
2. The Orchestrator starts one builder on `fix/05-installer-skill-link` with a scoped brief whose verify command is `make ci` plus the acceptance block.
3. The builder commits the failing script, then the fix and the manual's sentence, and fills `.cthulhu/receipt.md` with the commands it ran.
4. The Orchestrator does the host steps; a reviewer of another vendor fills the rubric on that SHA, with the Spec and Standards lists apart.
5. On accept, with CI green on that SHA, the PR is merged on that exact SHA; one lesson is recorded with `orq2 learn add`.
6. The Owner decides apart whether to run `make cthulhu CTHULHU_ARGS=--retire-legacy` on his own machine.

## C4
- Context: the Owner runs `make cthulhu` in a clone; the installer builds the binaries, writes one link in the Claude skills folder and reports what it found there.
- Container: `scripts/install-cthulhu.sh`, called by the `cthulhu` target (`Makefile:93-94`).
- Component: section 2 of the script, the binary and the PATH check (`scripts/install-cthulhu.sh:54-61`), section 3, the skill link (`:63-77`), and its argument parsing (`:15-19`).

## Trade-offs
| Option | For | Against | Decision |
|---|---|---|---|
| Keep the other checkout's link and report it as a `GAP` until `--relink` | The skill never moves silently, and an install whose skill and binary differ is not called ready | Installing a scratch clone against the real skills folder now fails until the Owner chooses | chosen |
| Keep the link, warn and exit 0, as first drafted | A scratch install still passes | It calls coherent an install where `/cthulhu` reads one checkout and `orq2` was built from another | rejected |
| Always relink, as today | The last install wins | A throwaway clone captures the global skill (`~/cthulhu-evidence/release/gates.md:8`) | rejected |
| Move the four legacy entries to `.retired/` on request | One current entry; reversible; nothing deleted | The Owner must pass the option once | chosen |
| Delete the legacy entries | Clean folder | Irreversible, and the names are shared with skills of other projects | rejected |
| Warn only, never move | Touches nothing | The contradiction stays installed (`docs/audit/04-context-skills-learning.md` S03) | rejected |
| Ask interactively | Explicit | `make cthulhu` runs unattended in gates and CI | rejected |

## Out of scope
Enlazar una segunda carpeta (`~/.claude`) además de la configurada, cambiar dónde se instala `orq2`, borrar cualquier skill, tocar skills de otros proyectos, un gestor de skills, fijar por huella las skills externas, y limpiar enlaces de clones borrados que nadie reinstala.

## Acceptance criterion
Dado un enlace `skills/cthulhu` que apunta al checkout `a`, cuando se ejecuta `make cthulhu` desde otro checkout `b` del mismo commit, entonces el enlace sigue apuntando a `a/skills/cthulhu`, la salida tiene `1` línea `GAP` que nombra los dos checkouts y `--relink`, y con `CTHULHU_ARGS=--relink` el enlace pasa a `b/skills/cthulhu` y la salida tiene `1` línea `ok   same checkout and commit`. Las 9 comprobaciones D1 a D9 dan el valor esperado. Se ejecutan con `bash` desde la raíz del repositorio, en el commit del PR, en una máquina con `go`, `git`, `gh` y un CLI de builder; cualquier valor distinto es un fallo.

```sh
# D0 · dos checkouts del mismo commit y una carpeta de skills de prueba (nunca la real), con una skill heredada y una de otro proyecto
export LC_ALL=C.UTF-8; R=$PWD; F=$(mktemp -d); mkdir -p "$F/bin" "$F/shadow" "$F/skills/orq-atena" "$F/skills/pr-ventia"
echo legacy > "$F/skills/orq-atena/SKILL.md"; echo other > "$F/skills/pr-ventia/SKILL.md"
git clone -q "$R" "$F/a"; git clone -q "$R" "$F/b"; C=$(git -C "$F/a" rev-parse HEAD)
run() { (cd "$F/$1" && PATH="${P:-$F/bin}:$PATH" CLAUDE_SKILLS_DIR="$F/skills" make -s cthulhu BIN="$F/bin" CTHULHU_ARGS="$2") > "$F/out" 2>&1; echo $?; }
link() { readlink "$F/skills/cthulhu" | sed "s|^$F/||"; }; n() { grep -c -- "$1" "$F/out"; }

# D1 · primera instalación desde a: enlaza a, y prueba que binario y skill salen del mismo checkout y commit   esperado: 0 a/skills/cthulhu 1
run a; link; n "^ok   same checkout and commit: $F/a @ $C · orq2 · skill"
# D2 · instalar desde b no cambia el enlace: lo dice como incoherencia y nombra los dos checkouts   esperado: 2 a/skills/cthulhu 1
run b; link; n "^GAP  skill and binary come from different checkouts: skill $F/a, orq2 $F/b .*--relink"
# D3 · con --relink sí lo cambia, y vuelve a ser coherente      esperado: 0 b/skills/cthulhu 1
run b --relink; link; n "^ok   same checkout and commit: $F/b @ $C"
# D4 · repetir desde el mismo checkout: sin aviso               esperado: 0 b/skills/cthulhu 0
run b; link; n 'relink'
# D5 · enlace roto (su checkout ya no existe): se rehace sin pedir nada   esperado: 0 a/skills/cthulhu
ln -sfn "$F/gone/skills/cthulhu" "$F/skills/cthulhu"; run a; link
# D6 · --relink y --fix-only juntos, en cualquier orden         esperado: 0 b/skills/cthulhu
run b '--fix-only --relink'; link
# D7 · otro `orq2` va primero en el PATH: dice cuál se ejecutaría y cuál acaba de construir, con sus versiones   esperado: 2 1
printf '#!/bin/sh\necho 9.9.9-shadow\n' > "$F/shadow/orq2"; chmod +x "$F/shadow/orq2"
P="$F/shadow:$F/bin" run b; n "^GAP  orq2 first on PATH is $F/shadow/orq2 (9.9.9-shadow), not the one just built: $F/bin/orq2 (.*revision=$C"
# D8 · una entrada heredada junto a /cthulhu: avisa; con --retire-legacy la aparta sin borrarla, y no toca la de otro proyecto   esperado: 0 1  /  0 1 1 1
run b; n '^warn legacy entry point orq-atena .*--retire-legacy'
run b --retire-legacy; ls "$F/skills/.retired/orq-atena/SKILL.md" 2>/dev/null | wc -l; ls "$F/skills/pr-ventia/SKILL.md" | wc -l; ls "$F/skills" | grep -c '^cthulhu$'
# D9 · una carpeta real en ese lugar se sigue rechazando (make devuelve 2 si el instalador falla)   esperado: 2 1
rm "$F/skills/cthulhu"; mkdir "$F/skills/cthulhu"; run a; n '^GAP .*is a real folder or file, not a link'
```

Rojo de partida, observado el 2026-12-03 en `docs/09-release-audit` (`ced0284`, sobre `harness-v2` `07403a0`): D1 da `0 a/skills/cthulhu 0`, sin línea de coherencia; D2 da `0 b/skills/cthulhu 0`, porque el enlace se reapunta a `b` sin aviso; D3 da `2 b/skills/cthulhu 0` porque `--relink` no existe y el instalador termina con su línea de uso; D7 da `2 0`: la línea `GAP` existe pero no dice las versiones; D8 da `0 0` y luego `2 0 1 1`. D4 (`0 b/skills/cthulhu 0`), D5 (`0 a/skills/cthulhu`), D6 (`0 b/skills/cthulhu`, solo porque hoy el segundo argumento se ignora) y D9 (`2 1`) ya dan el valor esperado en la base: son guardias de regresión, no parte del rojo. La carpeta real `~/.claude-alt/skills` no se tocó en la prueba.

## Ceremony
slice: the five fix criteria do not hold: three behaviours change (the coherence proof, the kept link, the legacy entry points) and four files are expected, so this is the smallest slice, with no plan and no architecture step.
What stays unproven after this ticket, stated plainly: the `cthulhu` part of the coherence line cannot be checked until ticket 01 is integrated; the script needs `go`, `git`, `gh` and a builder CLI because the installer stops before the link without them (`scripts/install-cthulhu.sh:33-36`), so it runs on the host, not in the exam box; `ln -sT` is GNU-only, as today; retiring the four entries on the Owner's machine is his own run, not part of the delivery.
Risk: none

## Greenfield or brownfield
brownfield: `scripts/install-cthulhu.sh`, `Makefile`, `CTHULHU.md`, `skills/cthulhu/SKILL.md`, `skills/cthulhu/ceremonies.md`, `docs/audit/03-mission-control-verification.md`, `docs/audit/04-context-skills-learning.md` and the folder `validacion/` exist and were read, with `~/cthulhu-evidence/release/gates.md`; `ls ~/.claude-alt/skills` shows `cthulhu`, `orq-atena`, `orq-orchestrator`, `orq-planner` and `orquestador-1` side by side; the acceptance block was run from two scratch clones against a temp skills folder.

## Models per role
- plan: none · one front and one task, so no plan and no plan review
- build: codex · a small shell change; `orq2 models` lists Codex as a key decision only, so this line is the Owner's call
- scout: none · the facts were read directly
- review: opus · a fresh read-only session of another vendor than the Codex builder
- exam: none · the acceptance block is deterministic and runs on the host, because the installer needs tools the box does not have

## Status
draft
