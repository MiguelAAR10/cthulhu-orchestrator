# Ticket 06 · `orq2 run`: every headless agent run is admitted, recorded, owned and cancellable

## Type and value
Class: idea
Type: feature
Language: es
Value: Miguel y el Orquestador saben, sin depender de la memoria de una sesión, qué agente corre para qué ticket, en qué intento, con qué proveedor, en qué worktree y con qué permisos reales, y si sigue vivo, terminó, falló o espera una respuesta. Lanzar un agente pasa a ser `orq2 run … -- <la orden de siempre>`: la máquina admite solo los que caben (hoy, con capacidad 1, dos lanzamientos simultáneos entran los dos, `docs/audit/02-runtime-resources.md` M02), una rama tiene un solo escritor, cancelar mata a todos los hijos y lo comprueba, y si el Orquestador muere la corrida se vuelve a encontrar. Si quien muere de golpe es el propio supervisor, no se promete limpieza: el frente queda bloqueado hasta comprobar que nadie sigue escribiendo en él. No decide qué lanzar: no elige modelos, arquitectura ni prioridades.

## Functional requirements
- FR1: `orq2 run --ticket NN --attempt K --role build|review|exam|scout|plan --provider codex|agy|grok|claude --worktree DIR --log RUTA [--box] -- ORDEN ARGS...` se ejecuta en el checkout del Orquestador, arranca la orden dentro del worktree con su salida en `RUTA`, imprime primero `run <op> pid <pid>` y termina con el código de la orden. Sin los argumentos obligatorios termina con 2 y su línea de uso; una negativa termina con 1 y `refused <guardia>: <motivo>` sin arrancar nada. Se comprueba con E1 y E4.
- FR2 (RUN-02): La admisión es atómica y vale para toda la máquina: bajo un único candado compartido por todas las corridas supervisadas, cuenta las corridas vivas, pregunta a la regla de capacidad existente si cabe una más, y registra la nueva antes de soltarlo. Una corrida viva reserva su presupuesto de RAM aunque todavía no lo haya ocupado. Con capacidad 1, dos lanzamientos simultáneos admiten exactamente 1 y el otro se niega con `refused capacity`. Se comprueba con E3.
- FR3: El presupuesto provisional es de 3 builders y 2 revisores o scouts a la vez; el cuarto builder o el tercer lector se niega con `refused budget`. Además, con la máquina cargada no entra nadie, por la regla de carga que ya existe. Se comprueba con la prueba `TestRunPresupuestoTresBuildersDosLectores`.
- FR4 (RUN-01, RUN-07): Una rama tiene un solo escritor: una corrida con rol `build` toma un candado por ticket y rama durante toda su vida, y otra sobre la misma rama, del mismo o de otro proveedor, se niega con `refused branch-locked` y el identificador de quien lo tiene. El número de intento no se repite (`refused attempt`). Se comprueba con E6.
- FR5: Un builder solo se lanza sobre un ticket aprobado y vigente, lo mismo que comprueba `orq2 ticket check --ready` (`refused ticket-not-ready`). Los roles de solo lectura no lo exigen. Se comprueba con E7.
- FR6: Cada corrida deja dos eventos en el diario existente, `.orq/diario.jsonl`: el inicio, con ticket, intento, rol, proveedor, rama, worktree, PID, instante de arranque del proceso, log y modo; y el final, con código de salida o señal y resultado `ok`, `fallo` o `question`. Una corrida con inicio y sin final es de resultado desconocido, nunca un éxito. Se comprueba con E4.
- FR7 (RUN-03): La identidad de una corrida es su PID junto con el instante de arranque del proceso: un PID reutilizado por otro proceso nunca se toma por la corrida anterior, que se muestra como `unknown`. Se comprueba con E15.
- FR8: Mientras corre, la corrida tiene un registro de vida con su PID, sin panel de Herdr, y `orq2 life` la muestra viva; al terminar, el registro se cierra. Se comprueba con E5.
- FR9 (RUN-04, RUN-06): `orq2 run list` imprime una línea por corrida, `<op> <ticket> <intento> <rol> <proveedor> <rama> alive|ended|unknown [resultado código]`, leída solo de los registros. Si el Orquestador muere, la corrida sigue y se la encuentra ahí; cualquier lectura posterior, desde un proceso nuevo, da la misma identidad, estado y resultado. Se comprueba con E13 y E14.
- FR10 (RUN-05): `orq2 run cancel <op>` termina la orden y todos sus descendientes, también los que se desligaron con `nohup`, y solo dice `cancelled <op>: 0 processes hold <worktree>` después de comprobar que ningún proceso tiene su directorio de trabajo o un archivo abierto dentro del worktree. Si queda alguno que no es de la corrida, no lo mata: termina con 1 y `refused holders: <pid> <nombre>`. Deja un solo evento final. Si el supervisor de esa corrida ya no existe, `cancel` termina el proceso registrado y sus descendientes cuando su identidad coincide (FR7), pero no cierra el frente: eso lo hace la reconciliación de FR11. Se comprueba con E10 y E11.
- FR11: Lo que el supervisor (el proceso `orq2 run`) protege cuando algo muere, y lo que no, en cuatro casos; no se promete más de lo que el mecanismo da. Se comprueba con E8, E9, E10, E13 y E20.
  - Muere el Orquestador: el supervisor sobrevive y conserva la corrida, que sigue, termina y queda registrada igual (E13).
  - Cancelación normal, muerte del agente o una señal que el supervisor puede atender (SIGINT, SIGTERM): el supervisor termina todo el árbol de procesos y comprueba que ninguno sigue en el worktree (E8, E9, E10).
  - El supervisor muere de golpe por SIGKILL: ninguna limpieza puede ejecutarse. El frente queda bloqueado en estado `unknown`, y antes de admitir a un nuevo escritor un paso de reconciliación recorre `/proc` en busca de procesos cuyo directorio de trabajo o cuyos archivos abiertos estén bajo el worktree. Un superviviente mantiene el frente bloqueado y se informa: `refused front-unknown: <op>: <pid> <nombre>`. Solo cuando no queda ninguno la reconciliación cierra la corrida anterior con resultado `desconocido` y admite la nueva (E20).
  - Un proceso con acceso completo a la máquina: ningún candado cooperativo lo contiene. Puede escribir en el worktree, en el diario o en los candados sin pasar por `orq2 run`; este ticket no lo impide, y solo lo ve el recorrido de `/proc` mientras siga dentro del worktree.
- FR12 (RUN-08): El modo de ejecución se registra como es, no como se pretendía: en el inicio, lo que la orden declara (`sandbox` y `approval`, o `unknown` si no lo declara; `bwrap` con `--box`); en el final, lo que el propio CLI dijo en las primeras líneas de su log (`sandbox_observed`, `approval_observed`, o `unknown`). Nunca se escribe un valor por defecto. Se comprueba con E12.
- FR13: Pregunta que bloquea: si el builder escribe `.cthulhu/question.md` durante la corrida, con una línea `Kind: technical|contract` y una cita textual de la línea ambigua del ticket, y sale con el código 75, la corrida termina con resultado `question`, la ruta del archivo y su tipo, y Mission Control puede mostrarla (ticket 03). Sin esa cita, o con un archivo anterior a la corrida, no es una pregunta: es un fallo. Se comprueba con E16.
- FR14: `orq2 run answer <op> --by planner|owner --file RUTA` registra la respuesta en el diario, con quién la dio y la huella del archivo. Una pregunta técnica, dentro de la autoridad delegada, la responde el Planner y no llega al Owner; una de contrato solo la responde el Owner (`refused not-delegated`). Una respuesta que cambia requisitos, restricciones o aceptación se escribe en el ticket, lo que anula su aprobación como siempre, y FR5 impide relanzar al builder hasta el nuevo «aprobado». Se comprueba con E17.
- FR15: Con `--box`, la orden corre en la caja de builder que ya existe. Dentro de ella solo se puede escribir en el worktree y en el perfil propio del agente que esa caja ya monta (`harness/internal/sandbox/builder.go:65-71`, `EnHome`); nunca en el estado del Owner. Se comprueba con E19.

## Non-functional requirements
- NFR1 (atomic admission): with capacity 1, N = 2 concurrent launches admit exactly 1 (E3); 0 launches happen outside the admission lock.
- NFR2 (single writer): at most 1 live `build` run per ticket and branch (E6).
- NFR3 (no orphans, where cleanup can run): after the agent is killed, after `orq2 run` receives SIGTERM, and after `cancel`, 0 descendant processes remain and the worktree file stops growing within 1 s (E8, E9, E10). After a SIGKILL of the supervisor nothing is promised about the descendants.
- NFR4 (one record per fact): exactly 1 start event and at most 1 end event per run (E3, E10).
- NFR5 (no new infrastructure): 0 daemons, 0 schedulers, 0 new stores, 0 required host services and 0 new modules in `harness/go.mod`; the journal file, the vida records and their lock, the capacity rule, the box and the `/proc` readers are the existing ones.
- NFR6 (honest mode): 0 mode values written that were neither parsed from the command nor read from the log (E12).
- NFR7 (provisional budget): at most 3 `build` runs and 2 runs of the other roles alive at once (FR3).
- NFR8 (layers): `harness/internal/cli/run*.go` imports neither `gitx` nor `os/exec`; `TestLosImportsSoloBajan` stays green.
- NFR9 (unknown blocks): 0 writers are admitted on a front whose previous run has no end event while at least 1 process has its working directory or an open file under the worktree (E20); reconcile kills 0 processes.

## Implementation criteria
- Source: `docs/audit/02-runtime-resources.md`, section "Minimal extension that closes R01–R05 without a second orchestrator". One subcommand that wraps what the Orchestrator already launches. It does not plan, schedule, route or choose.
- Dependencies and flow control: no other ticket has to be merged first, so this ticket can be built beside ticket 02; ticket 03 reads the records it writes. It edits the CLI registry, `harness/internal/arch_test.go`, `skills/cthulhu/ceremonies.md` and `CTHULHU.md`, which tickets 02, 04, 05 and 07 also edit. Flow control is provisional: at most 3 builders and 2 reviewers at once, and at most 2 deliveries waiting for review or integration. Conflicting edits to shared files (the CLI registry, `harness/internal/arch_test.go`, `skills/cthulhu/*`, `CTHULHU.md`) are serialized, not parallel. FR3 enforces the first two numbers for runs started through `orq2 run`; the limit of 2 waiting deliveries is the Orchestrator's rule, not code (see Out of scope).
- Admission reuses `app.CapacidadPara` (`harness/internal/app/capacidad.go:56`) unchanged. Why a lock alone is not enough: `recursos.Calcular` adds to the live count the agents that fit in the memory available now (`harness/internal/recursos/recursos.go:36-37`), and an agent launched a second ago has not taken its memory yet. So the `Medir` passed in (`capacidad.go:15`) subtracts from the available memory, for each live run, its per-agent budget minus the resident memory its process tree already holds, never below 0; the live count is the number of live run records.
- The admission lock is machine-wide: vida's existing `flock`, `vida.lock` in the state folder (`harness/internal/vida/vida.go:65`, `:159`), because capacity belongs to the machine while `.orq/` belongs to one project. The audit proposed `.orq/runs/admission.lock`; that is one lock per project and lets two projects over-commit. The per-branch lock is `.orq/runs/<NN>-<branch slug>.lock`, held with `flock` for the life of the child and released by the kernel on death, so it never goes stale; the holder's `op` is written inside it.
- Limit to state, in the command's help and in `CTHULHU.md`: a file lock stops only runs started through `orq2 run`. An agent launched any other way is neither counted nor stopped; the gate hook that could catch it is not installed (`docs/audit/02-runtime-resources.md` M01).
- Record: `diario.Anotar` on `.orq/diario.jsonl` (`harness/internal/diario/diario.go:51`), `Tipo` `lanzamiento`, `Paso` `inicio`, `fin` or `respuesta`, `Op` from `diario.NuevaOp` (`diario.go:42`), `Intento`, `Actor` the provider, `Resultado`, and the rest in `Datos` (`diario.go:22-36`): `ticket`, `role`, `branch`, `worktree`, `pid`, `starttime`, `log`, `sandbox`, `approval`, `cmd`; at the end `exit_code` or `signal`, `sandbox_observed`, `approval_observed`, `error_class` (the first log line matching `429|RESOURCE_EXHAUSTED|quota`), `question`, `kind`. The `Slice` field stays empty: the panel uses it to attach events to legacy slices (`harness/internal/panel/snapshot.go:393`). These names are the contract ticket 03 reads.
- Reconcile, the step FR11 names. At the admission of every `build` run, under the admission lock and after the branch lock is free, a previous run of the same ticket and branch with a start event and no end event is `unknown`. The kernel releases the branch `flock` when the supervisor dies, so the lock alone would admit a second writer beside a surviving child: the missing end event is what keeps the front blocked. Reconcile scans `/proc` once: every process whose `cwd`, or a target of `/proc/<pid>/fd/*`, is under the worktree is a survivor. With a survivor it refuses and names each one; it kills nothing, because a dead supervisor proves no ownership (`orq2 run cancel <op>` terminates the recorded tree when the PID and start time still match). With none it writes the end event, `Resultado` `desconocido`, the journal's own meaning of an attempt without a result (`diario.go:4-5`), `Detalle` `reconciled`, and admission goes on. `orq2 run list` shows the run as `unknown` meanwhile. Limit: a survivor that left the worktree and holds no file there is not seen.
- Optional containment, detected, never required. When `systemd-run --user --scope` works, the supervisor starts the child inside a transient scope and records `containment` `cgroup` with the scope name in the start event; cancel and reconcile then also read the scope's `cgroup.procs`, which names survivors that left the worktree or lost their parent. When it does not work, the run starts the same way and records `containment` `none`; no check of this ticket depends on it and the detector is injected in `TestRunContencionCgroupEsOpcional`. Checked on this WSL2 machine on 2026-12-03: PID 1 is `systemd`, `systemctl --user is-system-running` prints `running` and `systemd-run --user --scope --quiet true` exits 0, so it is available here. It is still cooperative: a process with full host access can move itself out of the scope.
- Liveness: `vida.Registro` gains `pid`, `starttime` and `log` (`vida.go:80`); `Registrar` accepts a record with a pane or a PID (`vida.go:197` refuses one without a pane today); `Mirar`, `Vigilar` and `RevisarArranque` judge a PID record by `/proc` alone and never by Herdr's pane list (`vida.go:477-496`, `:647`, `:530`). `sysinfo` gains the liveness check (PID plus field 22 of `/proc/<pid>/stat`), the descendant walk over `ListProcs` (`harness/internal/sysinfo/sysinfo.go:31`) and the open-file check; `Usan` already gives the processes whose working directory is under a folder (`sysinfo.go:162`).
- Ownership: the wrapper starts the child in its own session and marks itself as child subreaper through `syscall` (`PR_SET_CHILD_SUBREAPER`, no new module), so detached children are re-parented to it; it forwards SIGINT and SIGTERM as `correrEnCaja` does (`harness/internal/cli/sandbox.go:152`). With `--box` it reuses `sandbox.Builder` and `sandbox.Command` (`harness/internal/sandbox/builder.go:44`, `sandbox.go:58`), which keep `--unshare-all --die-with-parent` (`sandbox.go:308`).
- Declared mode comes from a small table of known flags per CLI (for example `-s`, `--sandbox`, `--dangerously-bypass-approvals-and-sandbox`, `--dangerously-skip-permissions`, `--always-approve`); observed mode from lines `sandbox: <value>` and `approval: <value>` in the first 50 lines of the log, which Codex prints (`docs/audit/02-runtime-resources.md` R08). The receipt's mode line (ticket 02) is filled from the observed value.
- A log path under the temp folder is allowed but the start event marks it `log_ephemeral`, and the command warns: the only output of one review was lost that way (`docs/audit/02-runtime-resources.md` R06).
- Resources, stated without overclaiming: the measured headless and interactive Codex processes ran different models and ages, so no RAM saving of headless is claimed (`docs/audit/02-runtime-resources.md` R10). CPU, not RAM, is the limit on this machine; the budget of FR3 is provisional and `carga_max` is the brake when builds saturate the cores (`recursos.go:50`, M05).
- Red first: each named test is committed failing before its fix, with the failing output in the builder's findings (`criteria/quality-testing.md` QT4).
- Hard cases, each mapped to a check or a test: two launches at once (E3); a third at once; a second writer on one branch, same and other provider (E6); a repeated attempt (E6); a draft ticket (E7); a detached child after the agent is killed (E8); SIGTERM to the wrapper (E9); SIGKILL to the supervisor with a surviving child, where nothing is cleaned and the front stays blocked until reconcile finds no process in the worktree (E20); SIGKILL to the supervisor with no survivor, where the next launch reconciles and is admitted; a machine without a user `systemd`; a foreign process in the worktree (E11); a declared mode that the log contradicts (E12); the Orchestrator killed (E13); a reused PID (E15); a question without a ticket quote (E16); a stale question file, written before the run (E16); a contract question answered by the Planner (E17); a provider quota error; a previous attempt with no end event.
- Builder zone: `harness/internal/cli/run*.go`, `harness/internal/app/run*.go`, `harness/internal/vida/**`, `harness/internal/sysinfo/**`, one line each in `harness/internal/cli/cli.go`, `harness/internal/cli/comandos.go` and `harness/internal/cli/alias.go`, `harness/internal/arch_test.go` (NFR8), and the doc diff: `skills/cthulhu/ceremonies.md` step 8 (`:64`, builders, reviewers and examiners are started through `orq2 run`; the question protocol goes in the builder brief), `criteria/herdr-sessions.md:19` and `CTHULHU.md`. Nothing in `harness/internal/slice/**`, `harness/internal/gate/**`, `harness/internal/recursos/**`, `harness/internal/sandbox/**` or `harness/internal/panel/**`.
- Exam: acceptance is one script with fixed expected values, so no separate Examiner. The Orchestrator copies the E0 to E20 block verbatim into `exam.sh` and its hash is committed with the inputs. E19 needs `bwrap` and `make ci`, so it runs outside the box on the same SHA and is reported apart.
- Mutation: `harness/tools/mutar` on the functions that decide admission, the reservation, the branch lock, liveness, the descendant walk, the reconcile scan and the question check.

## Flow
1. The Owner reads this ticket back and answers «aprobado»; `orq2 ticket check --ready tickets/06-headless-runs.md` exits 0 and the ticket lands on `harness-v2` as a `docs(06)` commit.
2. The Orchestrator runs the acceptance script on the base and saves the failing output.
3. The builder works on `feat/06-headless-runs` in its own worktree: red tests, the wrapper, the vida and sysinfo changes, the doc diff; it runs `make ci` and fills `.cthulhu/receipt.md`.
4. The Orchestrator does the host steps with `orq2 deliver` if ticket 02 is integrated, or by hand on the exact SHA with CI green.
5. A reviewer of another vendor fills the rubric on that SHA, with the Spec and Standards lists apart.
6. Close: `docs/deliveries/06/recap-slice.md` and one lesson. From then on every headless agent of a delivery is started through `orq2 run`.

## C4
- Context: the Orchestrator types `orq2 run … --` in front of the command it already uses; the wrapper talks to the kernel (`/proc`, signals, `flock`), to the project's journal and to vida's state folder.
- Container: the existing `orq2` binary; no daemon, no service, no new binary.
- Component: `harness/internal/cli/run*.go` (flags, exit codes) over `harness/internal/app/run*.go` (admission, record, supervision, cancel) over `app.CapacidadPara` (`capacidad.go:56`), `diario.Anotar` (`diario.go:51`), `vida` (`vida.go:193`), `sysinfo` (`sysinfo.go:31`, `:162`), `sandbox.Builder` (`builder.go:44`) and `ticket.Check` (`harness/internal/ticket/ticket.go:295`).
- Stack: Go 1.25 standard library, Linux `/proc`.

## Trade-offs
| Option | For | Against | Decision |
|---|---|---|---|
| A wrapper subcommand the Orchestrator puts in front of its own command | No daemon, no scheduler; reuses the journal, vida, the capacity rule and the box | Only runs started through it are seen | chosen |
| A supervisor daemon | Sees and restarts everything | New infrastructure and a second orchestrator, which the Owner ruled out | rejected |
| Install the existing gate hook instead | Already written | Claude-only, and blind to `agy`, `grok` and `orq2 builder run` (`docs/audit/02-runtime-resources.md` M01); still no record and no owner | rejected |
| Machine-wide admission lock (vida's) | Capacity is per machine; one lock for every project | Runs of unrelated projects wait a few milliseconds on each other | chosen |
| One admission lock per project, as the audit sketched | Simple path | Two projects admit past the machine's capacity | rejected |
| After a SIGKILL of the supervisor, keep the front `unknown` and blocked until a `/proc` scan finds no process in the worktree | Promises only what can be checked; a surviving child never gets a second writer beside it | The Owner or the Orchestrator must end the survivor before the front reopens | chosen |
| Close the dead run automatically and admit the next attempt, as first revised | No manual step | The kernel has already released the lock, so two writers can share one branch | rejected |
| cgroup scope through `systemd-run --user --scope`, optional and detected | Names every descendant, also the detached ones | Not on every machine; still cooperative | chosen as optional |
| Require cgroup containment | Stronger on this machine | A hard dependency on a user `systemd`, which the audit did not ask for | rejected |
| Reserve the budget of young runs | Closes the measured race | A run that never grows holds its budget until it ends | chosen |
| The existing journal for run events | One append-only file with the right semantics; Mission Control already reads it | The journal lives in `.orq/`, so a product without it gets the folder on its first run | chosen |
| A new run store | Cleaner schema | A second source of truth | rejected |
| Declared and observed mode, `unknown` otherwise | Never states a mode nobody saw | Only Codex prints its mode today | chosen |
| Exit code 75 plus a file for a blocking question | Needs no chat between agents; the question is a record | The builder must follow the protocol in its brief | chosen |
| Every question goes to the Owner | Simple | Technical questions inside delegated authority would cost Owner minutes | rejected |

## ADR
Status: proposed
Context: Headless runs have no record, no owner and no real admission: nothing links a run to its ticket, attempt, provider or worktree, children escape their process group, and two launches both pass a capacity of 1 (`docs/audit/README.md:19-20`).
Decision: Every supervised agent run of a delivery starts through `orq2 run`, which admits it under one machine-wide lock, holds a per-branch lock for writers, records start and end in the project journal, registers liveness by PID and start time in vida, owns its descendants and can cancel and verify them. A front whose supervisor died without an end event stays `unknown` and blocked until reconcile finds no process in its worktree. It records the mode it can observe. It makes no choice about models, architecture or priorities.
Consequences: A restarted Orchestrator can find, wait for or cancel a run, and Mission Control and the metrics get a source. Honest limits: the locks and the count cover only runs started through the command; in Trusted Local the builder can write to the journal itself; a supervisor killed with SIGKILL cleans nothing, so that case is handled by blocking the front, not by cleanup; no cooperative lock contains a process with full host access; cgroup containment is optional and used only where detected; the budget of 3 and 2 is provisional, not measured in isolation. To revert, remove the subcommand and the PID fields; Herdr records keep working as before.

## Out of scope
Un demonio o supervisor, un planificador que decida qué lanzar, elegir modelos o proveedores, conversación entre agentes, Herdr, reintentos o relevos automáticos, detectar atascos, medir la RAM real por corrida, el límite de trabajo en curso por revisiones pendientes, cajas para Codex o Claude, y vigilar agentes lanzados fuera de `orq2 run`.

## Acceptance criterion
Dado un proyecto de prueba con el ticket 01 aprobado, un borrador, tres worktrees y un presupuesto de RAM en el que cabe exactamente `1` agente, cuando se lanzan corridas con `orq2 run`, entonces dos lanzamientos simultáneos admiten exactamente `1`, una rama tiene un solo escritor, matar al agente o terminar `orq2 run` con SIGTERM deja `0` procesos escribiendo en el worktree, un SIGKILL al supervisor deja el frente bloqueado hasta que la reconciliación no encuentra ningún proceso en el worktree, y las 20 comprobaciones E1 a E20, que incluyen RUN-01 a RUN-08, dan el valor esperado. Se ejecutan con `bash` desde la raíz del repositorio, en el commit del PR; cualquier valor distinto es un fallo.

```sh
# E0 · proyecto de prueba: ticket 01 aprobado, un borrador, tres worktrees y un presupuesto de RAM en el que cabe exactamente 1 agente
export LC_ALL=C.UTF-8; R=$PWD; F=$(mktemp -d); mkdir -p "$F/bin" "$F/vida" "$F/root/.orq" "$F/root/tickets"
(cd "$R/harness" && go build -o "$F/bin/orq2" ./cmd/orq); cp "$R/templates/limits-orq2.json" "$F/limits.json"
export PATH="$F/bin:$PATH" CTHULHU_ESTADO="$F/vida" ORQ_LIMITS="$F/limits.json" ORQ_CONFIG="$F/user.json" ORQ_STATE="$F/state"
cd "$F/root"; git init -q -b main .; git config user.name exam; git config user.email exam@example.invalid
cp "$R/tickets/01-mission-control-tui.md" tickets/
sed '/^## Status$/,$d' tickets/01-mission-control-tui.md > tickets/02-draft.md; printf '## Status\ndraft\n' >> tickets/02-draft.md
cfg() { printf '{"owner":"Miguel","recursos":{"ram_por_agente_gb":%s,"reserva_ram_gb":0,"cpu_por_agente":0.1,"reserva_cpus":0,"carga_max":100}}\n' "$1" > .orq/config.json; }
cfg "$(awk '/^MemAvailable:/{printf "%.1f", $2/1e6*0.7}' /proc/meminfo)"
git add -A; git commit -q -m 'docs(01): approved ticket'
for w in a b c; do git worktree add -q "$F/wt-$w" -b "feat/01-$w"; done
printf '#!/bin/sh\necho "sandbox: danger-full-access"; echo "approval: never"\n' > "$F/bin/codex"; chmod +x "$F/bin/codex"
r() { orq2 run --ticket "${T:-01}" --attempt "${K:-1}" --role "${ROLE:-build}" --provider "${PV:-codex}" --worktree "$F/wt-$2" --log "$F/$1.log" -- "${@:3}" > "$F/$1.out" 2>&1; echo $? > "$F/$1.rc"; }
J=.orq/diario.jsonl; j() { jq -r "$1" "$J"; }; n() { grep -c -- "$1" "$2"; }
last() { j "select(.paso==\"$1\") | $2" | tail -n 1; }
holders() { for p in /proc/[0-9]*; do readlink "$p/cwd"; done 2>/dev/null | grep -c "^$F/wt-$1"; }
grows() { a=$(wc -l < "$F/wt-$1/orphan.txt"); sleep 1; echo $(( $(wc -l < "$F/wt-$1/orphan.txt") - a )); }
loop='nohup sh -c "while :; do date >> orphan.txt; sleep 0.2; done" >/dev/null 2>&1 & exec sleep 60'

# E1 · el comando existe y sin argumentos es un error de uso                     esperado: 2
orq2 run >/dev/null 2>&1; echo $?
# E2 · la máquina de prueba admite exactamente 1 agente                          esperado: 1
orq2 status 2>/dev/null | grep -c '^capacidad: 1 agentes'
# E3 · RUN-02 · admisión atómica: dos lanzamientos a la vez con capacidad 1, se admite uno   esperado: 0 1  /  1  /  1
r a a sleep 3 & r b b sleep 3 & wait; sort "$F/a.rc" "$F/b.rc" | tr '\n' ' '; echo; cat "$F/a.out" "$F/b.out" | grep -c '^refused capacity'; j 'select(.paso=="inicio") | .op' | wc -l
# E4 · el inicio y el final quedan en el diario, con quién, dónde y cómo         esperado: lanzamiento 1 codex 01 build feat/01-x true true unknown unknown  /  ok 0
last inicio '[.tipo,.intento,.actor,.datos.ticket,.datos.role,.datos.branch,(.datos.pid>0),(.datos.starttime>0),.datos.sandbox,.datos.approval] | join(" ")' | sed 's/01-[ab]/01-x/'; last fin '[.resultado,.datos.exit_code] | join(" ")'
# E5 · mientras corre hay un registro de vida con su PID vivo; al terminar, ninguno   esperado: 1 0 0
K=2 r c a sleep 3 & sleep 1; ls "$F/vida/vivos" | grep -c '^run-'; kill -0 "$(jq -r .pid "$F"/vida/vivos/run-*.json)"; echo $?; wait; ls "$F/vida/vivos" | grep -c '^run-'
# E6 · RUN-01 y RUN-07 · un solo escritor por rama, también al cambiar de proveedor; los intentos no se repiten   esperado: 1 1  /  1 1  /  0 agy
cfg 0.1; K=3 r d a sleep 3 & sleep 1; K=4 PV=agy r e a true; cat "$F/e.rc"; n '^refused branch-locked: held by [0-9a-f]' "$F/e.out"; wait
K=3 PV=agy r e a true; cat "$F/e.rc"; n '^refused attempt' "$F/e.out"; K=4 PV=agy r e a true; cat "$F/e.rc"; last inicio .actor
# E7 · sin ticket aprobado y vigente no se lanza un builder; un scout sí puede leer   esperado: 1 1 0  /  0
T=02 r t b true; cat "$F/t.rc"; n '^refused ticket-not-ready' "$F/t.out"; j 'select(.paso=="inicio" and .datos.ticket=="02") | .op' | wc -l; T=02 ROLE=scout r t b true; cat "$F/t.rc"
# E8 · matan al agente y deja un hijo con nohup: 0 huérfanos escribiendo en el worktree   esperado: 137 0 0  /  fallo 9
r k c sh -c "$loop" & sleep 2; kill -KILL "$(last inicio .datos.pid)"; wait; cat "$F/k.rc"; grows c; holders c; last fin '[.resultado,.datos.signal] | join(" ")'
# E9 · terminan a `orq2 run` con SIGTERM, una señal que puede atender: tampoco quedan huérfanos   esperado: 143 0 0  /  fallo 15
K=2 r l c sh -c "$loop" & sleep 2; kill -TERM "$(ps -o ppid= -p "$(last inicio .datos.pid)" | tr -d ' ')"; wait; cat "$F/l.rc"; grows c; holders c; last fin '[.resultado,.datos.signal] | join(" ")'
# E10 · RUN-05 · cancelar una corrida con hijos: todos terminan, el worktree queda libre y hay un solo final   esperado: 0 1 0 0 1  /  0 1
K=3 r m c sh -c "$loop" & sleep 2; OP=$(last inicio .op); orq2 run cancel "$OP" > "$F/cancel.out" 2>&1; echo $?; n "^cancelled $OP: 0 processes hold " "$F/cancel.out"; wait; grows c; holders c; j "select(.paso==\"fin\" and .op==\"$OP\") | .op" | wc -l
orq2 run cancel "$OP" > "$F/cancel.out" 2>&1; echo $?; n "^already ended $OP" "$F/cancel.out"
# E11 · si otro proceso sigue dentro del worktree, cancelar lo dice y no lo mata   esperado: 1 1 0
(cd "$F/wt-c" && exec sleep 30) & Q=$!; K=4 r o c sleep 60 & sleep 2; orq2 run cancel "$(last inicio .op)" > "$F/cancel.out" 2>&1; echo $?; n "^refused holders: $Q " "$F/cancel.out"; kill -0 "$Q"; echo $?; kill "$Q"; wait
# E12 · RUN-08 · el modo real, no el pretendido: lo declarado en la orden y lo que el CLI dijo en su log   esperado: workspace-write unknown  /  danger-full-access never  /  1
K=5 r p c codex exec -s workspace-write hola; last inicio '[.datos.sandbox,.datos.approval] | join(" ")'; last fin '[.datos.sandbox_observed,.datos.approval_observed] | join(" ")'; n '^sandbox: danger-full-access$' "$F/p.log"
# E13 · RUN-04 · muere el Orquestador y la corrida sigue: se la vuelve a encontrar viva, y luego terminada con su resultado   esperado: 1  /  1
(K=6 r s c sleep 4 & echo $! > "$F/orq.pid"; wait) & sleep 1; kill -KILL "$(cat "$F/orq.pid")" $! 2>/dev/null; OP=$(last inicio .op); orq2 run list | grep -c "^$OP 01 6 build codex feat/01-c alive$"; sleep 5; orq2 run list | grep -c "^$OP 01 6 build codex feat/01-c ended ok 0$"
# E14 · RUN-06 · otra lectura, desde cero, da la misma identidad, estado y resultado   esperado: 0 1
orq2 run list > "$F/l1"; orq2 run list > "$F/l2"; cmp -s "$F/l1" "$F/l2"; echo $?; grep -c "^$OP " "$F/l1"
# E15 · RUN-03 · un PID reutilizado no pasa por una corrida anterior             esperado: 0 1
sleep 30 & Q=$!; printf '{"ts":"2026-12-03T10:00:00Z","op":"999999999999","tipo":"lanzamiento","paso":"inicio","intento":9,"actor":"codex","datos":{"ticket":"01","role":"build","branch":"feat/01-b","worktree":"%s","pid":%s,"starttime":1,"log":"%s"}}\n' "$F/wt-b" "$Q" "$F/x.log" >> "$J"
orq2 run list | grep -c '^999999999999 .* alive'; orq2 run list | grep -c '^999999999999 01 9 build codex feat/01-b unknown$'; kill "$Q"
# E16 · pregunta que bloquea: el builder la escribe dentro de la corrida, cita la línea del ticket y sale con 75; un archivo anterior a la corrida, o sin cita, no es una pregunta   esperado: 75 question contract 1  /  75 fallo  /  75 fallo
QS='mkdir -p .cthulhu; printf "Kind: %s\n\n> %s\n\n¿80 o 100 columnas por defecto?\n" "$1" "$2" > .cthulhu/question.md; exit 75'; FR2=$(grep -m1 '^- FR2:' tickets/01-mission-control-tui.md)
K=10 r q b sh -c "$QS" sh contract "$FR2"; cat "$F/q.rc"; last fin '[.resultado,.datos.kind] | join(" ")'; last fin .datos.question | grep -c "^$F/wt-b/.cthulhu/question.md$"
K=11 r q b sh -c 'exit 75'; cat "$F/q.rc"; last fin .resultado
K=12 r q b sh -c "$QS" sh contract 'una línea que el ticket no tiene'; cat "$F/q.rc"; last fin .resultado
# E17 · una pregunta técnica la responde el Planner y queda registrada; una de contrato solo el Owner   esperado: 0 planner  /  1 1
K=13 r q b sh -c "$QS" sh technical "$FR2"; OP=$(last inicio .op); echo 'usa --width' > "$F/ans.md"
orq2 run answer "$OP" --by planner --file "$F/ans.md" >/dev/null 2>&1; echo $?; j "select(.paso==\"respuesta\" and .op==\"$OP\") | .actor"
K=14 r q b sh -c "$QS" sh contract "$FR2"; orq2 run answer "$(last inicio .op)" --by planner --file "$F/ans.md" > "$F/ans.out" 2>&1; echo $?; n '^refused not-delegated' "$F/ans.out"
# E18 · pruebas nombradas, las de vida y las capas                               esperado: 11
cd "$R/harness" && go test -count=1 -v ./internal/app/ ./internal/vida/ ./internal/sysinfo/ ./internal/ -run '^(TestRunAdmiteUnoConCapacidadUno|TestRunReservaElPresupuestoDeLosVivos|TestRunPresupuestoTresBuildersDosLectores|TestRunIntentoAnteriorSinFinalQuedaDesconocido|TestRunFrenteDesconocidoBloqueaHastaReconciliar|TestRunContencionCgroupEsOpcional|TestRegistrarPorPID|TestVigilarNoJuzgaPorPanelUnRegistroConPID|TestVivoPorInicio|TestDescendientes|TestLosImportsSoloBajan)$' 2>/dev/null | grep -c '^--- PASS'
# E19 · fuera de la caja, en el mismo commit: `--box` corre en la caja existente, y la entrada de CI está verde   esperado: 1 0
go test -count=1 -v ./internal/cli/ -run '^TestRunBoxUsaLaCajaDelBuilder$' 2>/dev/null | grep -c '^--- PASS'; (cd "$R" && make ci >/dev/null 2>&1; echo $?)
# E20 · SIGKILL al supervisor: no hay limpieza y no se promete; el frente queda `unknown` y un segundo lanzamiento se niega mientras un superviviente siga en el worktree; sin supervivientes, la reconciliación cierra la corrida y admite   esperado: 1 1  /  1 1 0  /  0 desconocido reconciled
cd "$F/root"; K=20 r u a sh -c "$loop" & sleep 2; OP=$(last inicio .op); kill -KILL "$(ps -o ppid= -p "$(last inicio .datos.pid)" | tr -d ' ')"; wait; holders a | sed 's/^[1-9][0-9]*$/1/'; orq2 run list | grep -c "^$OP 01 20 build codex feat/01-a unknown$"
K=21 r v a true; cat "$F/v.rc"; n "^refused front-unknown: $OP: [0-9][0-9]* " "$F/v.out"; j "select(.paso==\"fin\" and .op==\"$OP\") | .op" | wc -l
for p in /proc/[0-9]*; do case "$(readlink "$p/cwd" 2>/dev/null)" in "$F/wt-a"*) kill -KILL "${p#/proc/}" ;; esac; done; sleep 1
K=21 r v a true; cat "$F/v.rc"; j "select(.paso==\"fin\" and .op==\"$OP\") | [.resultado,.detalle] | join(\" \")"
```

Rojo de partida, observado el 2026-12-03 en `docs/09-release-audit` (`4456388`, sobre `harness-v2` `07403a0`), con el bloque ya corregido por las precisiones del mentor: `orq2 run` no existe, así que E1 da `1` (la ayuda general) en vez de `2`; E3 da `1 1`, `0` y `jq: error: Could not open file .orq/diario.jsonl`; de E4 a E17 cada lanzamiento da `1`, no hay diario ni registros de vida (`ls: cannot access '…/vida/vivos'`), no existe `orphan.txt` y `orq2 run list`, `cancel` y `answer` imprimen la ayuda general; E18 da `1` de `11` (`TestLosImportsSoloBajan`). E20 da `0 0`, luego `1 0 0` y luego `1` sin la línea `desconocido reconciled`: no hay supervisor que matar (`kill: not a pid`), ningún frente queda `unknown` y el segundo lanzamiento falla por la ayuda general, no por `refused front-unknown`. E2 ya da `1` en la base: comprueba que la máquina de prueba tiene capacidad 1 y es una guardia, no parte del rojo. La carrera real está en `docs/audit/02-runtime-resources.md` M02: con capacidad 1, `launch1 exit=0` y `launch2 exit=0`. E19 da `0` en su primera parte; `make ci` da `0` en este commit (ejecutado aquí el 2026-12-03): es una guardia de regresión.

Rojo de E16 y E17 corregidas, observado el 2026-12-03 en `docs/09-release-audit` sobre `7e4da9e`, ejecutando solo E0, E16 y E17: E16 da `1` y `0` en su primera línea, y `1` en la segunda y en la tercera, en vez de `75 question contract 1`, `75 fallo` y `75 fallo`; E17 da `1` sin actor y luego `1 0`, en vez de `0 planner` y `1 1`. Cada lectura del diario da `jq: error: Could not open file .orq/diario.jsonl`: `orq2 run` no existe y la orden del builder no llega a ejecutarse. Aparte, la orden que escribe la pregunta se ejecutó sola en una carpeta vacía: sale con `75` y deja `.cthulhu/question.md` con su línea `Kind:` y la cita.

## Ceremony
slice: an existing product gains a command with four subcommands, two packages change their records, more than three files change, and it starts and kills processes, so the five fix criteria do not hold.
What stays unproven after this ticket, stated plainly: the checks use `sleep` and shell stand-ins, not real `codex`, `agy`, `grok` or `claude` sessions, whose child processes detach in their own ways (`docs/audit/02-runtime-resources.md` R05); observed mode is proven for Codex's log format only; the reservation rule uses resident memory, which over-counts shared pages; the 3 and 2 budget is an estimate; nothing stops an agent started outside the command, and no lock here contains a process with full host access; after a SIGKILL of the supervisor the `/proc` scan sees only processes still inside the worktree, so a survivor that moved elsewhere is missed unless the optional cgroup scope was in use; the cgroup path is proven by a test with an injected detector, not by a real scope; RUN-06 is proven here for `orq2 run list`, and for the Mission Control screen only by ticket 03.
Risk: irreversible

## Greenfield or brownfield
brownfield: `harness/internal/app/capacidad.go`, `harness/internal/recursos/recursos.go`, `harness/internal/diario/diario.go`, `harness/internal/vida/vida.go`, `harness/internal/sysinfo/sysinfo.go`, `harness/internal/sandbox/builder.go`, `harness/internal/sandbox/sandbox.go`, `harness/internal/cli/sandbox.go`, `harness/internal/cli/builder.go`, `harness/internal/cli/cli.go`, `harness/internal/cli/comandos.go`, `harness/internal/panel/snapshot.go`, `harness/internal/arch_test.go`, `docs/audit/02-runtime-resources.md`, `skills/cthulhu/ceremonies.md`, `criteria/herdr-sessions.md` and `templates/limits-orq2.json` exist and were read; the acceptance block was run on this branch, again after the mentor's precisions, and `systemd-run --user --scope --quiet true` was run on this machine.

## Models per role
- plan: none · one front, and the audit's minimal extension is the design
- build: codex · the same builder the Owner chose for ticket 01; `orq2 models` lists Codex as a key decision only, so this line is the Owner's call
- scout: none · the facts were read directly
- review: opus · a fresh read-only session of another vendor than the Codex builder, frozen for the whole deliverable
- exam: none · the hashed acceptance script is deterministic

## Status
approved
Approved by: Miguel, 2026-12-03
Approved revision: 72abb4ee91e2f7cb5a3ede9c63fc36f5a5020cb3d7d5889055865c591bc69515
