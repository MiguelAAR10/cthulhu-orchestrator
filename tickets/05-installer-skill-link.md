# Ticket 05 · The installer proves one checkout and one commit behind `orq2`, `cthulhu` and `/cthulhu`

## Type and value
Class: complaint
Type: fix
Language: es
Value: Miguel sabe, al terminar `make cthulhu`, que el binario `orq2`, el binario `cthulhu` y la skill `/cthulhu` salen del mismo checkout y del mismo commit, porque el instalador imprime la revisión de cada uno y falla si no coinciden. Hoy cada instalación reapunta la skill global al clon que la ejecuta (en la puerta R01 quedó apuntando a un clon desechable, `~/cthulhu-evidence/release/gates.md:8`), el `orq2` que va primero en el `PATH` puede ser otro más viejo sin que se diga cuál es cada uno (`docs/audit/03-mission-control-verification.md` V10), y junto a `/cthulhu` siguen instaladas entradas heredadas que reaccionan a las mismas peticiones y manejan el `orq` antiguo (`docs/audit/04-context-skills-learning.md` S03). Tras este ticket el enlace solo cambia con `--relink`, la entrada vigente es una sola, `/cthulhu`, las entradas heredadas solo se apartan dentro del perfil autorizado de Cthulhu y solo si son suyas de forma comprobable, y ninguna skill de otro proyecto se toca.

## Functional requirements
- FR1: Si no hay enlace, el instalador lo crea hacia el clon que se ejecuta, como hoy. Se comprueba con D1.
- FR2: Al final comprueba que `orq2`, `cthulhu` y `/cthulhu` son coherentes, e imprime una línea `ok   same checkout and commit: <checkout> @ <commit> · orq2 · skill · cthulhu` solo cuando el `orq2` recién construido, el binario `cthulhu` recién construido y el destino del enlace de la skill salen de ese checkout y de ese commit, sin cambios locales. Si falta cualquiera de los tres, o su revisión es otra, es una `GAP` que nombra cuál y con qué revisión; ya no existe la salida `cthulhu not built`, porque el ticket 01 se integra antes. Se comprueba con D1 y D3.
- FR3: Si el enlace apunta a la carpeta `skills/cthulhu` de otro checkout que existe, el instalador no lo toca y lo cuenta como incoherencia: una línea `GAP` con el checkout de la skill, el del binario y la opción `--relink`. Se comprueba con D2.
- FR4: Con `--relink`, el instalador reapunta el enlace al clon que se ejecuta. Si el enlace ya apunta ahí, lo deja igual y no avisa. Se comprueba con D3 y D4.
- FR5: Si el enlace está roto porque su destino ya no existe, lo rehace sin pedir `--relink`. Se comprueba con D5.
- FR6: Si otro `orq2` va antes en el `PATH`, la línea `GAP` dice cuál se ejecutaría y cuál se acaba de construir, cada uno con su ruta y su versión. Se comprueba con D7.
- FR7: La entrada vigente es una sola, `/cthulhu`. El instalador solo actúa dentro del perfil autorizado de Cthulhu, la carpeta `$CLAUDE_SKILLS_DIR` donde vive el enlace `cthulhu`, y nunca en otra carpeta de skills (`~/.claude/skills`, la de otro perfil o la de otro proyecto). Si ahí están `orq-atena`, `orq-orchestrator`, `orq-planner` u `orquestador-1`, avisa con una línea `warn legacy entry point <nombre>` por cada una y la opción `--retire-legacy`. Con `--retire-legacy` aparta a `.retired/`, dentro de esa misma carpeta y sin borrarla, solo la entrada que es de Cthulhu de forma comprobable: un enlace cuyo destino está dentro de un checkout del harness, uno que contiene `harness/cmd/orq`. Una entrada con uno de esos nombres que es una carpeta real, o un enlace a otro sitio, no se mueve y lo dice: `warn legacy entry point <nombre> not retired: not a link into a Cthulhu checkout`. Ninguna otra skill se mueve ni se borra. Se comprueba con D8.
- FR8: `--relink`, `--retire-legacy` y `--fix-only` se pueden pasar juntos y en cualquier orden; una opción desconocida sigue terminando con la línea de uso, que ahora nombra las tres. Se comprueba con D6.
- FR9: Una carpeta o archivo real en el lugar del enlace se sigue rechazando como `GAP`, con cualquier opción. Se comprueba con D9.
- FR10: Si otro `cthulhu` va antes en el `PATH`, es la misma incoherencia que FR6: una línea `GAP` que dice cuál se ejecutaría y cuál se acaba de construir, cada uno con su ruta y su versión. Se comprueba con D10.

## Non-functional requirements
- NFR1 (no silent change): 0 runs change an existing link to another existing checkout without `--relink` (D2).
- NFR2 (safety kept): only a link is ever removed, never a real folder or file (D9; `scripts/install-cthulhu.sh:67-72`); 0 skills are deleted; 0 entries are moved that are not one of the four names and a link into a Cthulhu checkout; 0 files change outside `$CLAUDE_SKILLS_DIR` and `$BIN` (D8).
- NFR3 (coherence): the install exits 0 only when the three revisions, of `orq2`, of `cthulhu` and of the skill link's checkout, are the same commit with `modified=false`, and each binary is the first of its name on PATH (D1, D2, D7, D10).
- NFR4 (size): 4 files or fewer change.

## Implementation criteria
- Dependencies and flow control: ticket 01 must be merged first, because the coherence line reads `cthulhu --version` and `harness/cmd/cthulhu` exists only on ticket 01's branch; before that merge D1 cannot pass. It edits `CTHULHU.md`, which tickets 02, 04, 06 and 07 also edit, and `harness/cmd/cthulhu/main.go`, which no other ticket edits. Flow control is provisional: at most 3 builders and 2 reviewers at once, and at most 2 deliveries waiting for review or integration. Conflicting edits to shared files (the CLI registry, `harness/internal/arch_test.go`, `skills/cthulhu/*`, `CTHULHU.md`) are serialized, not parallel.
- The link defect: the installer removes any link at the destination, whatever it points to (`scripts/install-cthulhu.sh:70`), and then links this clone (`scripts/install-cthulhu.sh:73`); its header states it as intended (`scripts/install-cthulhu.sh:3`) and so does the manual (`CTHULHU.md:5`).
- Why it matters: every `/cthulhu` session resolves `$CTHULHU`, and with it every template, criterion and script, through that link (`skills/cthulhu/SKILL.md:14`), while the skills and ceremonies call a bare `orq2` (`skills/cthulhu/ceremonies.md:64`, `:89`), so PATH order decides which binary every later step runs.
- The PATH check exists but names only paths (`scripts/install-cthulhu.sh:60-61`). Print both paths with the output of `version` of each; `orq2 version` already carries `revision=<commit> modified=<bool>` (`scripts/install-cthulhu.sh:59`).
- Revisions: the binary's from `"$BIN/orq2" version`; the skill's from `git -C <link target>/../.. rev-parse HEAD`; the clone's from `git -C "$REPO" rev-parse HEAD`. The installer builds `$BIN/cthulhu` from `harness/cmd/cthulhu` and reads `cthulhu --version`, which must print the same `revision=` form. Today neither the folder nor the flag is on `harness-v2`: the TUI is on ticket 01's branch and the installer never builds it (`docs/audit/03-mission-control-verification.md` V10), which is why ticket 01 is merged first; adding `--version` there is the fourth file. The PATH check of FR6 is done for both names.
- Legacy entry points: `cthulhu` and `orq-atena` trigger on the same requests and `orq-atena` drives the legacy `orq` with another approver (`docs/audit/04-context-skills-learning.md` S03, groups 1 and 2). The four names are a candidate list, not proof of ownership: a name can be shared with a skill of another project. What proves it is where the entry comes from. On this machine `orq-atena`, `orq-orchestrator` and `orq-planner` are links into `~/orquestador-2/skills`, a checkout that contains `harness/cmd/orq`, so they are Cthulhu's own former entries; `orquestador-1` is a real folder, so the installer warns about it and leaves it where it is, and moving it is the Owner's decision by hand. The "Resumidor v2" skills (`orq-report`, `orq-restaurar`, `orq-vigia`, `orq-cerrar-slice`), which are links into `~/.claude/skills`, and every other skill belong to other work and are never touched (`CTHULHU.md:103`). Retiring is a move inside the same folder, undone with one `mv`. No skill manager: how capabilities load per kind of task is skill text, in ticket 07.
- One folder only, the authorized Cthulhu profile: the installer works on `$CLAUDE_SKILLS_DIR`, default `~/.claude-alt/skills` (`scripts/install-cthulhu.sh:12`, `:65`). It never lists, reads or writes `~/.claude/skills` or any other skills folder, and `.retired/` is created inside that same folder.
- Arguments are parsed today as a single optional `--fix-only` (`scripts/install-cthulhu.sh:15-19`); `make cthulhu` passes `CTHULHU_ARGS` through (`Makefile:94`). Parse every argument in a loop.
- "Another existing checkout" means: the link's target is an existing directory and is not this clone's `skills/cthulhu`.
- Red first: the acceptance block below is the red test; no test harness for the installer exists (searched `harness/`, `validacion/` and `.github/` for `install-cthulhu`: no match), so the builder commits the block as `validacion/instalador-enlace.sh` failing before the fix and pastes its output (`criteria/quality-testing.md` decision 2, QT4).
- Builder zone, four files: `scripts/install-cthulhu.sh`, `validacion/instalador-enlace.sh`, the sentence of `CTHULHU.md:5`, and `harness/cmd/cthulhu/main.go` for `--version`. Nothing else in `harness/**`, and nothing in `Makefile`, `skills/**`, `.agents/skills/verify-*` or `.github/`.
- The script never runs against the real folders: it sets `CLAUDE_SKILLS_DIR` and `BIN` to a temp folder.

## Flow
1. The Owner reads this ticket back and answers «aprobado»; `orq2 ticket check --ready tickets/05-installer-skill-link.md` exits 0 and the ticket lands on `harness-v2` as a `docs(05)` commit. Ticket 01 is merged first.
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
| Retire only a link into a Cthulhu checkout, inside `$CLAUDE_SKILLS_DIR` | Ownership is checked, not assumed from a name; another project's skill with the same name stays | `orquestador-1`, a real folder, is only warned about | chosen |
| Retire by name alone, as first revised | Retires all four | A name proves nothing about whose skill it is | rejected |
| Require `cthulhu` in the coherence line and merge ticket 01 first | The three entries are verified, none is waved through | This ticket waits for ticket 01 | chosen |
| Accept `cthulhu not built`, as first revised | Can be delivered before ticket 01 | Calls coherent an install where one of the three was never checked | rejected |
| Delete the legacy entries | Clean folder | Irreversible, and the names are shared with skills of other projects | rejected |
| Warn only, never move | Touches nothing | The contradiction stays installed (`docs/audit/04-context-skills-learning.md` S03) | rejected |
| Ask interactively | Explicit | `make cthulhu` runs unattended in gates and CI | rejected |

## Out of scope
Enlazar o limpiar una segunda carpeta (`~/.claude`) además de la configurada, apartar entradas heredadas que no sean un enlace a un checkout de Cthulhu, cambiar dónde se instala `orq2`, borrar cualquier skill, tocar skills de otros proyectos, un gestor de skills, fijar por huella las skills externas, y limpiar enlaces de clones borrados que nadie reinstala.

## Acceptance criterion
Dado un enlace `skills/cthulhu` que apunta al checkout `a`, cuando se ejecuta `make cthulhu` desde otro checkout `b` del mismo commit, entonces el enlace sigue apuntando a `a/skills/cthulhu`, la salida tiene `1` línea `GAP` que nombra los dos checkouts y `--relink`, y con `CTHULHU_ARGS=--relink` el enlace pasa a `b/skills/cthulhu` y la salida tiene `1` línea `ok   same checkout and commit` que nombra `orq2`, `skill` y `cthulhu`. Con `--retire-legacy` solo se aparta la entrada heredada que es un enlace a un checkout de Cthulhu; la carpeta real del mismo nombre, la skill de otro proyecto y la otra carpeta de skills quedan intactas. Las 10 comprobaciones D1 a D10 dan el valor esperado. Se ejecutan con `bash` desde la raíz del repositorio, en el commit del PR, con el ticket 01 ya integrado, en una máquina con `go`, `git`, `gh` y un CLI de builder; cualquier valor distinto es un fallo.

```sh
# D0 · dos checkouts del mismo commit y una carpeta de skills de prueba (nunca la real): una entrada heredada que es un enlace a un checkout de Cthulhu, otra del mismo tipo de nombre que es una carpeta real, una skill de otro proyecto y una segunda carpeta de skills que no es el perfil
export LC_ALL=C.UTF-8; R=$PWD; F=$(mktemp -d); mkdir -p "$F/bin" "$F/shadow" "$F/skills/orq-planner" "$F/skills/pr-ventia" "$F/other/skills/orq-atena"
echo real-folder > "$F/skills/orq-planner/SKILL.md"; echo other > "$F/skills/pr-ventia/SKILL.md"; echo other-profile > "$F/other/skills/orq-atena/SKILL.md"
git clone -q "$R" "$F/a"; git clone -q "$R" "$F/b"; C=$(git -C "$F/a" rev-parse HEAD); ln -s "$F/a/skills/cthulhu" "$F/skills/orq-atena"; touch "$F/stamp"
run() { (cd "$F/$1" && PATH="${P:-$F/bin}:$PATH" CLAUDE_SKILLS_DIR="$F/skills" make -s cthulhu BIN="$F/bin" CTHULHU_ARGS="$2") > "$F/out" 2>&1; echo $?; }
link() { readlink "$F/skills/cthulhu" | sed "s|^$F/||"; }; n() { grep -c -- "$1" "$F/out"; }

# D1 · primera instalación desde a: enlaza a, y prueba que `orq2`, la skill y `cthulhu` salen del mismo checkout y commit   esperado: 0 a/skills/cthulhu 1
run a; link; n "^ok   same checkout and commit: $F/a @ $C · orq2 · skill · cthulhu$"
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
# D8 · entradas heredadas junto a /cthulhu: avisa; con --retire-legacy aparta, sin borrarla, solo la que es un enlace a un checkout de Cthulhu; la carpeta real del mismo tipo de nombre, la skill de otro proyecto y la otra carpeta de skills quedan intactas   esperado: 0 1  /  0 0 1 1 1 1 0
run b; n '^warn legacy entry point orq-atena .*--retire-legacy'
run b --retire-legacy; [ -L "$F/skills/.retired/orq-atena" ]; echo $?; ls "$F/skills/orq-planner/SKILL.md" 2>/dev/null | wc -l; n '^warn legacy entry point orq-planner not retired: not a link into a Cthulhu checkout'; ls "$F/skills/pr-ventia/SKILL.md" | wc -l; ls "$F/skills" | grep -c '^cthulhu$'; find "$F/other" -newer "$F/stamp" | wc -l
# D9 · una carpeta real en ese lugar se sigue rechazando (make devuelve 2 si el instalador falla)   esperado: 2 1
rm "$F/skills/cthulhu"; mkdir "$F/skills/cthulhu"; run a; n '^GAP .*is a real folder or file, not a link'
# D10 · otro `cthulhu` va primero en el PATH: también es una incoherencia, con las dos rutas y sus versiones   esperado: 2 1
rmdir "$F/skills/cthulhu"; rm "$F/shadow/orq2"; printf '#!/bin/sh\necho 9.9.9-shadow\n' > "$F/shadow/cthulhu"; chmod +x "$F/shadow/cthulhu"
P="$F/shadow:$F/bin" run b; n "^GAP  cthulhu first on PATH is $F/shadow/cthulhu (9.9.9-shadow), not the one just built: $F/bin/cthulhu (.*revision=$C"
```

Rojo de partida, observado el 2026-12-03 en `docs/09-release-audit` (`4456388`, sobre `harness-v2` `07403a0`), con el bloque ya corregido por las precisiones del mentor: D1 da `0 a/skills/cthulhu 0`, sin línea de coherencia; D2 da `0 b/skills/cthulhu 0`, porque el enlace se reapunta a `b` sin aviso; D3 da `2 b/skills/cthulhu 0` porque `--relink` no existe y el instalador termina con su línea de uso; D7 da `2 0`: la línea `GAP` existe pero no dice las versiones; D8 da `0 0` y luego `2 1 1 0 1 1 0`: no avisa, `--retire-legacy` no existe y nada se aparta; D10 da `0 0`, porque el instalador no construye ni comprueba `cthulhu`. D4 (`0 b/skills/cthulhu 0`), D5 (`0 a/skills/cthulhu`), D6 (`0 b/skills/cthulhu`, solo porque hoy el segundo argumento se ignora) y D9 (`2 1`) ya dan el valor esperado en la base: son guardias de regresión, no parte del rojo. La carpeta real `~/.claude-alt/skills` no se tocó en la prueba: su enlace `cthulhu` era el mismo antes y después.

## Ceremony
slice: the five fix criteria do not hold: three behaviours change (the coherence proof of the three entries, the kept link, the legacy entry points) and four files are expected, so this is the smallest slice, with no plan and no architecture step.
What stays unproven after this ticket, stated plainly: the acceptance block cannot pass until ticket 01 is integrated, because the coherence line needs `cthulhu --version`; the ownership rule sees links only, so a legacy entry that was copied instead of linked is warned about and never retired; the script needs `go`, `git`, `gh` and a builder CLI because the installer stops before the link without them (`scripts/install-cthulhu.sh:33-36`), so it runs on the host, not in the exam box; `ln -sT` is GNU-only, as today; retiring the four entries on the Owner's machine is his own run, not part of the delivery.
Risk: none

## Greenfield or brownfield
brownfield: `scripts/install-cthulhu.sh`, `Makefile`, `CTHULHU.md`, `skills/cthulhu/SKILL.md`, `skills/cthulhu/ceremonies.md`, `docs/audit/03-mission-control-verification.md`, `docs/audit/04-context-skills-learning.md` and the folder `validacion/` exist and were read, with `~/cthulhu-evidence/release/gates.md`; `ls -la ~/.claude-alt/skills` shows `cthulhu`, `orq-atena`, `orq-orchestrator`, `orq-planner` and `orquestador-1` side by side, the three `orq-*` as links into `~/orquestador-2/skills` (which holds `harness/cmd/orq`) and `orquestador-1` as a real folder; the acceptance block was run from two scratch clones against a temp skills folder, again after the mentor's precisions.

## Models per role
- plan: none · one front and one task, so no plan and no plan review
- build: codex · a small shell change; `orq2 models` lists Codex as a key decision only, so this line is the Owner's call
- scout: none · the facts were read directly
- review: opus · a fresh read-only session of another vendor than the Codex builder
- exam: none · the acceptance block is deterministic and runs on the host, because the installer needs tools the box does not have

## Status
approved
Approved by: Miguel, 2026-12-03
Approved revision: b96a8779dfc62f86d68fb2be61b87dda7b0c90e5cac9c6e23bbc3939f283d694
