# Ticket 05 · The installer keeps a `/cthulhu` skill link that belongs to another checkout

## Type and value
Class: complaint
Type: fix
Language: es
Value: Miguel puede ejecutar `make cthulhu` desde cualquier clon, también uno de prueba, sin que la skill global `/cthulhu` deje de apuntar a su checkout de trabajo. Hoy cada instalación la reapunta al clon que la ejecuta: en la puerta R01 quedó apuntando a un clon desechable y hubo que restaurarla a mano (`~/cthulhu-evidence/release/gates.md:8`, `~/cthulhu-evidence/release/R01-clean-clone.txt:37`). Tras el arreglo, el enlace solo cambia cuando él lo pide con `--relink`, y el instalador le dice a dónde apunta.

## Functional requirements
- FR1: Si no hay enlace, el instalador lo crea hacia el clon que se ejecuta, como hoy. Se comprueba con D1.
- FR2: Si el enlace apunta a la carpeta `skills/cthulhu` de otro checkout que existe, el instalador no lo toca, imprime una línea `warn` con el enlace, su destino actual y la opción `--relink`, y eso no cuenta como fallo. Se comprueba con D2.
- FR3: Con `--relink`, el instalador reapunta el enlace al clon que se ejecuta. Se comprueba con D3.
- FR4: Si el enlace ya apunta al clon que se ejecuta, lo deja igual y no avisa. Se comprueba con D4.
- FR5: Si el enlace está roto porque su destino ya no existe, lo rehace sin pedir `--relink`. Se comprueba con D5.
- FR6: `--relink` y `--fix-only` se pueden pasar juntos y en cualquier orden; una opción desconocida sigue terminando con la línea de uso, que ahora nombra las dos. Se comprueba con D6.
- FR7: Una carpeta o archivo real en ese lugar se sigue rechazando como `GAP`, con o sin `--relink`. Se comprueba con D7.

## Non-functional requirements
- NFR1 (no silent change): 0 runs change an existing link to another existing checkout without `--relink` (D2).
- NFR2 (safety kept): only a link is ever removed, never a real folder or file (D7; `scripts/install-cthulhu.sh:67-72`).
- NFR3 (size): 3 files or fewer change.

## Implementation criteria
- The defect: the installer removes any link at the destination, whatever it points to (`scripts/install-cthulhu.sh:70`), and then links this clone (`scripts/install-cthulhu.sh:73`); its header states it as intended (`scripts/install-cthulhu.sh:3`) and so does the manual (`CTHULHU.md:5`, "a second run rebuilds and relinks").
- Why it matters: every `/cthulhu` session resolves `$CTHULHU`, and with it every template, criterion and script, through that link (`skills/cthulhu/SKILL.md:14`); a relink to a scratch clone silently changes what the factory reads.
- One folder only: the installer links `$CLAUDE_SKILLS_DIR/cthulhu`, default `~/.claude-alt/skills` (`scripts/install-cthulhu.sh:12`, `:65`). It never touches `~/.claude` unless that variable points there, and `~/.claude/skills/cthulhu` does not exist on this machine. The rule of this ticket applies to whichever folder the variable names.
- Arguments are parsed today as a single optional `--fix-only` (`scripts/install-cthulhu.sh:15-19`); `make cthulhu` passes `CTHULHU_ARGS` through (`Makefile:94`). Parse every argument in a loop.
- "Another existing checkout" means: the link's target is an existing directory and is not this clone's `skills/cthulhu`.
- Red first: the acceptance block below is the red test; no test harness for the installer exists (searched `harness/`, `validacion/` and `.github/` for `install-cthulhu`: no match), so the builder commits the block as `validacion/instalador-enlace.sh` failing before the fix and pastes its output (`criteria/quality-testing.md` decision 2, QT4).
- Builder zone, three files: `scripts/install-cthulhu.sh`, `validacion/instalador-enlace.sh`, and the one sentence of `CTHULHU.md:5`. Nothing in `harness/**`, `Makefile` or `skills/**`.
- The script never runs against the real folders: it sets `CLAUDE_SKILLS_DIR` and `BIN` to a temp folder.

## Flow
1. The Owner reads this ticket back and answers «aprobado»; `orq2 ticket check --ready tickets/05-installer-skill-link.md` exits 0 and the ticket lands on `harness-v2` as a `docs(05)` commit.
2. The Orchestrator starts one builder on `fix/05-installer-skill-link` with a three-part fix brief: the goal, an effort cap and the verify command (the acceptance block).
3. The builder commits the failing script, then the fix and the manual's sentence, and fills `.cthulhu/receipt.md` with the commands it ran.
4. The Orchestrator pushes, opens the PR with the receipt and one recap line; a reviewer of another vendor checks the Spec and Standards blocking lists against this ticket.
5. On accept, with checks green, the PR is merged on that exact SHA; one lesson is recorded with `orq2 learn add`.

## C4
- Context: the Owner runs `make cthulhu` in a clone; the installer writes one link in the Claude skills folder.
- Container: `scripts/install-cthulhu.sh`, called by the `cthulhu` target (`Makefile:93-94`).
- Component: section 3 of the script, the skill link (`scripts/install-cthulhu.sh:63-77`), and its argument parsing (`scripts/install-cthulhu.sh:15-19`).

## Trade-offs
| Option | For | Against | Decision |
|---|---|---|---|
| Keep the other checkout's link, warn, exit as before; `--relink` to change it | A scratch or test clone can be installed and checked without moving the Owner's skill; the R01 gate still exits 0 | The clone just installed is not the one `/cthulhu` uses, which the warn line must say clearly | chosen |
| Refuse as a `GAP` and exit 1 | Loud | A clean-clone install would fail on any machine that already has Cthulhu, breaking R01 | rejected |
| Always relink, as today | The last install wins | The finding of R01: a throwaway clone captures the global skill (`~/cthulhu-evidence/release/gates.md:8`) | rejected |
| Ask interactively | Explicit | `make cthulhu` runs unattended in gates and CI | rejected |

## Out of scope
Enlazar una segunda carpeta (`~/.claude`) además de la configurada, cambiar dónde se instala `orq2`, las skills externas, y limpiar enlaces de clones borrados que nadie reinstala.

## Acceptance criterion
Dado un enlace `skills/cthulhu` que apunta al checkout `a`, cuando se ejecuta `make cthulhu` desde otro checkout `b` del mismo commit, entonces el enlace sigue apuntando a `a/skills/cthulhu`, la salida tiene `1` línea `warn` que nombra ese destino y `--relink`, y el código de salida es `0`; con `CTHULHU_ARGS=--relink` el enlace pasa a `b/skills/cthulhu`. Las 7 comprobaciones D1 a D7 dan el valor esperado. Se ejecutan con `bash` desde la raíz del repositorio, en el commit del PR, en una máquina con `go`, `git`, `gh` y un CLI de builder; cualquier valor distinto es un fallo.

```sh
# D0 · dos checkouts del mismo commit y una carpeta de skills de prueba (nunca la real)
export LC_ALL=C.UTF-8; R=$PWD; F=$(mktemp -d); mkdir -p "$F/bin" "$F/skills"
git clone -q "$R" "$F/a"; git clone -q "$R" "$F/b"
run() { (cd "$F/$1" && PATH="$F/bin:$PATH" CLAUDE_SKILLS_DIR="$F/skills" make -s cthulhu BIN="$F/bin" CTHULHU_ARGS="$2") > "$F/out" 2>&1; echo $?; }
link() { readlink "$F/skills/cthulhu" | sed "s|^$F/||"; }; n() { grep -c -- "$1" "$F/out"; }

# D1 · primera instalación desde a: enlaza a                    esperado: 0 a/skills/cthulhu
run a; link
# D2 · instalar desde b no cambia el enlace: avisa y nombra el destino actual   esperado: 0 a/skills/cthulhu 1
run b; link; n "^warn .*skills/cthulhu -> $F/a/skills/cthulhu .*--relink"
# D3 · con --relink sí lo cambia                                esperado: 0 b/skills/cthulhu
run b --relink; link
# D4 · repetir desde el mismo checkout: sin aviso               esperado: 0 b/skills/cthulhu 0
run b; link; n '^warn .*--relink'
# D5 · enlace roto (su checkout ya no existe): se rehace sin pedir nada   esperado: 0 a/skills/cthulhu
ln -sfn "$F/gone/skills/cthulhu" "$F/skills/cthulhu"; run a; link
# D6 · --relink y --fix-only juntos, en cualquier orden         esperado: 0 b/skills/cthulhu
run b '--fix-only --relink'; link
# D7 · una carpeta real en ese lugar se sigue rechazando (make devuelve 2 si el instalador falla)   esperado: 2 1
rm "$F/skills/cthulhu"; mkdir "$F/skills/cthulhu"; run a; n '^GAP .*is a real folder or file, not a link'
```

Rojo de partida, observado el 2026-12-03 en `harness-v2` (`07403a0`): D2 da `0`, `b/skills/cthulhu` y `0`, porque el enlace se reapunta a `b` sin aviso; D3 da `2` porque `--relink` no existe y el instalador termina con su línea de uso. D1 (`0 a/skills/cthulhu`), D4 (`0 b/skills/cthulhu 0`), D5 (`0 a/skills/cthulhu`), D6 (`0 b/skills/cthulhu`, solo porque hoy el segundo argumento se ignora) y D7 (`2 1`) ya dan el valor esperado en la base: son guardias de regresión, no parte del rojo. La carpeta real `~/.claude-alt/skills/cthulhu` no se tocó en la prueba.

## Ceremony
fix: the five fix criteria hold. One observable behaviour changes (the installer keeps a link that points to another existing checkout); one repo; three files (`scripts/install-cthulhu.sh`, `validacion/instalador-enlace.sh`, `CTHULHU.md`); the Owner already knows what right looks like (the R01 finding); and it touches no personal data, money, auth, schema, external account or irreversible step.
What stays unproven after this ticket, stated plainly: the script needs `go`, `git`, `gh` and a builder CLI because the installer stops before the link without them (`scripts/install-cthulhu.sh:33-36`), so it runs on the host, not in the exam box; `ln -sT` is GNU-only, as today.
Risk: none

## Greenfield or brownfield
brownfield: `scripts/install-cthulhu.sh`, `Makefile`, `CTHULHU.md`, `skills/cthulhu/SKILL.md` and the folder `validacion/` exist and were read, with `~/cthulhu-evidence/release/gates.md` and `~/cthulhu-evidence/release/R01-clean-clone.txt`; the installer was run from two scratch clones against a temp skills folder.

## Models per role
- plan: none · a fix has one task and no plan
- build: codex · a small shell change; `orq2 models` lists Codex as a key decision only, so this line is the Owner's call, and `opus` is the listed alternative
- scout: none · the facts were read directly
- review: opus · a fresh read-only session of another vendor than the Codex builder, blocking lists only

## Status
draft
