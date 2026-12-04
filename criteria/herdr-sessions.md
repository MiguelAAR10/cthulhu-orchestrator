# Herdr session criteria

Read by the Orchestrator before it starts an agent in Herdr, and at close. Cthulhu is terminal-agnostic: every step of the delivery chain runs in a plain terminal with files, Bash and background processes. This file adds only what changes when Herdr is the terminal.

## When it applies
- `test "${HERDR_ENV:-}" = 1` passes in the calling session, and the session is about to start, name, read or close another agent.
- Not when the check fails: start the builder in the background as `ceremonies.md` step 8 says (boxed with `orq2 builder run` only for agy; in its own git worktree for the other CLIs) and skip this file. Never control a Herdr session from outside it.

## Decisions to make
| # | Decision | Options | Criterion | Default and threshold | Not when |
|---|---|---|---|---|---|
| 1 | Use a pane at all | headless background process · Herdr pane | A pane only when someone must watch or answer the agent while it runs, or its lifecycle state (`working`, `blocked`, `done`) drives the next step | Headless: the boxed Builder, the Examiner and scouts need no pane | The Owner asked to watch the run: a pane |
| 2 | Tab per deliverable | one tab per product or slice · panes in the caller's tab | One tab per deliverable in flight, so a tab can be closed whole when it is integrated. The Herdr skill's default is a sibling pane in the current tab: the tab layout applies when the Owner runs Cthulhu in Herdr | Tab label `<product>-<NN>-<slug>` (`herdr tab create --label … --no-focus`) | One short-lived helper (a single review, a single scout): a sibling pane in the caller's tab |
| 3 | Pane per role | one role per pane | A pane hosts one role for one front. Label and agent name say which: the name matches `[a-z][a-z0-9_-]{0,31}` and is unique among live agents | Agent name `<role>-<NN>[-<front>]`, e.g. `builder-07-api`, `reviewer-07`; pane label the same (`herdr pane rename`) | — |
| 4 | Fixed panes | separate · shared | The Owner's conversation with Atena and the Orchestrator each keep their own pane, outside every deliverable tab. Only the Owner types in the conversation pane; news reaches Atena through files | Separate, never closed or prompted by another agent | — |
| 5 | Concurrency cap N | launch · queue | Before each launch run `orq2 doctor --ram` and read `RAM libre`. `N = floor((free GB − recursos.reserva_ram_gb) / recursos.ram_por_agente_gb)`, values from `orq config ver` | Launch only while N ≥ 1; with the defaults (reserve 2, 1.5 per agent) 8 GB free allows 4 | N < 1: queue the front. `doctor --ram` only suggests, it stops nothing: close what it lists as finished, or ask the Owner what to close. A browser run counts as one agent |
| 6 | Parallel fronts | parallel · in order | Parallel only for fronts the plan marks disjoint (no shared file), and only up to N | In order | Fronts that share a file or are stacked: one after the other |
| 7 | Focus | `--no-focus` · focus | Background work never moves the Owner's focus | `--no-focus` on every split, tab and move | The Owner asked to switch to it |
| 8 | Liveness record | register · none | Every agent started in a pane is registered when it starts and closed when it ends, so a status request reads one list | `orq life register NAME --panel <pane id> --purpose "…" --for-owner "…"`; `orq2 life close NAME` | A supervised headless run: `orq2 run` opens and closes its PID record automatically |
| 9 | Closing | close on done · leave open | A pane is closed when its result is on disk (receipt, review file, exam output) and its liveness entry is closed. A deliverable's tab is closed after integration | Close at once; check with `herdr agent list` that none of this delivery's names remain | A pane this session did not create is never closed without the Owner asking. A `blocked` or `unknown` agent is read first, never closed as finished |
| 10 | Reading results | file · pane scrollback | The result of a role is the file it wrote. Read the pane only to diagnose | File; `herdr agent read <name> --source recent-unwrapped` for diagnosis | — |

**Asked to the Owner:** which running work to close or delay when N < 1, as a priority question.

## References to gather
| Where | Extract |
|---|---|
| `herdr --help`, then the group without a subcommand (`herdr tab`, `herdr pane`, `herdr agent`) | the installed syntax. The binary is the authority; never run bare `herdr` to discover |
| The JSON each creating command returns | the ids to use next (`.result.tab`, `.result.pane.pane_id`). Never derive an id from order |
| `herdr agent list`, `herdr pane list --workspace "$HERDR_WORKSPACE_ID"` | what is alive before launching and after closing |
| `orq2 doctor --ram`; `orq config ver` | free RAM, the processes holding it, leftover worktrees; the `recursos.*` values |
| `orq life` | the registered sessions and what each does for the Owner |
| `docs/deliveries/NN/plan.md` | the fronts, which are disjoint, their order |

## Skills to load
| Skill (`~/.agents/skills/…`) | For |
|---|---|
| `herdr` | every Herdr command: the environment check, ids, starting and prompting an agent, waiting, reading, the safety rules |
| `principle-separate-before-serializing-shared-state` | decision 6: two agents and one file |
| `principle-prove-it-works` | decision 9: liveness read from the process, not inferred |
| `principle-guard-the-context-window` | decision 10: results as files, not pane dumps |

## Blocking conditions
These gate a launch or a close; the Reviewer checks them in the close record.
| Id | Condition | Principle |
|---|---|---|
| HS1 | An agent was started without an `orq2 doctor --ram` reading giving N ≥ 1 | explain the number |
| HS2 | Two agents wrote in the same clone, or two parallel fronts shared a file | separate before serializing shared state |
| HS3 | A pane of this delivery is still open, or its liveness entry still listed, after integration | prove it works |
| HS4 | A pane-hosted agent was never registered with `orq life register` | prove it works |
| HS5 | An agent prompted the Owner's conversation pane, or closed a pane it did not create | the Owner decides; trust boundary |
| HS6 | A delivery step depends on Herdr to complete | terminal-agnostic |
| HS7 | A result was taken from pane scrollback while its file is missing | prove it works |

## Test or evidence that proves it
- Before each launch: the `RAM libre` line of `orq2 doctor --ram` and the computed N, kept in the delivery's evidence folder.
- After each launch: `herdr agent list` shows the name of decision 3; `orq life` lists it with its purpose.
- At close: `herdr agent list` and `herdr tab list` show no name or tab of this delivery; `orq life` no longer lists them; `orq2 doctor --ram` reports no leftover worktree of it.
- The same delivery steps pass with `HERDR_ENV` unset (a plain terminal): condition HS6.
- `recap-slice.md` records the peak number of concurrent agents and any front that was queued.
