# Audit 02 · Runtime, headless execution and resources

- Worktree: `cthulhu-audit`, branch `docs/09-release-audit` (based on `harness-v2` `07403a0`).
- Measured on 2026-12-03 between 18:52 and 18:56 (-05:00), on the Owner's WSL2 machine, while other sessions were running.
- Scratch measurements are in `/tmp/claude-1000/s/324788346353/scratchpad/audit2/`. The `pss.sh`, `tree.sh`, `m1.txt`, `m2.txt` and `m3.txt` files hold PSS/RSS. `m02/` holds the admission race.
- Paths are relative to the repo root unless they start with `/` or `~`.
- Status counts: **VERIFIED 2 · PARTIAL 8 · FAILED 7 · NOT RUN 0** (17 questions). R10 is PARTIAL: Codex was measured both ways, but the interactive counterpart of Claude, agy and Grok was NOT RUN.

## Measurements taken (real commands, real output)

| What | Command | Output |
|---|---|---|
| Cores | `nproc` | `10` |
| Memory | `grep … /proc/meminfo` (18:52:22) | MemTotal 22,547,660 kB · MemFree 15,649,816 kB · MemAvailable 16,995,288 kB · Swap 8 GB, unused |
| Memory, later | same (18:55:22) | MemFree 14,819,676 kB · MemAvailable 16,173,628 kB |
| Load | `/proc/loadavg` | 3.76 at 18:52, then 24.56 at 18:54 and 25.63 at 18:55. The spike came from parallel `go build`/`compile` and node test processes, not from agents. |
| Capacity as orq2 sees it | `orq2 status` (orchestrator checkout) | `capacidad: 9 agentes a la vez (limita RAM): max_workers 12 · RAM 9 · CPU 9` and `workers (agentes en worktrees): 0 de 9`, while at least 3 `codex` agents ran in worktrees |
| Gate on headless launches | `orq2 gate < payload` (dry run, `m02/`, `p.json`) | `nohup codex exec …` gives exit 2, refused by the `/mnt/c` disk rule. `nohup agy -p … --dangerously-skip-permissions`, `timeout 1800 grok … --always-approve -p` and `orq2 builder run … -- agy` all give exit 0: none is seen as a launch. |
| Admission race | two `orq2 gate` calls at once, with capacity forced to 1 (`m02/`) | `capacidad: 1 agentes … RAM 1` · `launch1 exit=0` · `launch2 exit=0` |
| Orphan survival | `bash -c 'nohup sleep 300 & …; exec sleep 300'`, then kill the parent | The child keeps running. Its PPID moves from the parent to `502 Relay(503)`, the WSL subreaper. |

PSS/RSS/USS per agent process, from `/proc/<pid>/smaps_rollup`. Tree PSS is the root plus all descendants.

| PID | Kind | TTY | Age | RSS MB | PSS MB | USS MB | Tree PSS MB (procs) |
|---|---|---|---|---|---|---|---|
| 8554 | `claude` interactive (this Orchestrator's session) | pts/2 | 10.3 h | 549 | 430 | 388 | 853 (15) |
| 15576 / 17527 / 24436 | `claude` interactive (other projects) | pts | ~10 h | 449–463 | 336–343 | 299–302 | 569–613 (6–9) |
| 7437 | `agy` interactive | pts/15 | 10.3 h | 361 | 359 | 359 | 359 (1) |
| 1487871 | `codex` interactive TUI, `-m gpt-6.2-sol` | pts/3 | 3.2 h | 299 | 152–155 | 113 | 160–165 (3) |
| 2117331 | `codex` interactive TUI, `-m gpt-6.2-sol` | pts/4 | 5–8 min | 282 | 136–140 | 98 | 159 → 258 (7–8) |
| 2128208 | `codex exec resume` headless, `-m gpt-6.2-astra` | none | 10 s → 182 s | 225–228 | 97–105 | 74–78 | 114 → 420 (3 → 7; it spawned `uv`/tools) |
| 2014373 | `grok -p --always-approve` headless | none | 28.7 min | 166–169 | 166–169 | 166–169 | 168 (2) |
| 9603 | `codex app-server` (Claude plugin broker) | none | 10.3 h | 503 | 375 | 348 | 421 (19, including 16 `mcp-server` children aged 1.8–10.3 h) |

Sum of the agent trees above at 18:52 is about 4.5 GB PSS.

---

## Runtime and headless execution

### R01 · How a headless launch is recorded

- **Current implementation:** Nothing records it. The Orchestrator runs `nohup …` or a background Bash call. The only traces are:
  - the PID in that Claude session's memory;
  - the agent's own log under `<worktree>/.cthulhu/`;
  - the branch.

  `vida` refuses a record without a Herdr pane, and the criteria tell the Orchestrator not to register a plain-terminal session. The `diario.jsonl` journal has a `lanzamiento` type, but only the frozen `orq slice` path writes it. Nothing links ticket, attempt, provider, worktree and PID.
- **Evidence:**
  - `harness/internal/vida/vida.go:197` (`if r.Panel == "" { return errors.New("a record needs the Herdr pane…") }`).
  - `criteria/herdr-sessions.md:19`: "A plain-terminal session: not registered".
  - `skills/cthulhu/ceremonies.md:64`: `orq life register` is required only "when it launches the builder in a Herdr pane".
  - `harness/internal/diario/diario.go:1-5, 21-35`: `Tipo lanzamiento`, `Intento`, `Resultado desconocido`.
  - Writers of `diario.Anotar` exist only in `harness/internal/slice/*` (`grep -rn diario.Anotar`).
  - The `cthulhu-c-experience/.cthulhu/` listing has `agy-fix1.log`, `agy-fix2.log` and `codex-fix2.log`, but no file maps a log to a PID, an attempt or an exit code. The attempt number lives only in the file name.
- **Status:** FAILED
- **Risk:** After a restart nobody knows which run produced which commit, or whether a run is still writing. Provider handoffs (R11) and cost metrics (ticket 04) have no source.
- **Minimal corrective action:** A new ticket 06, the launch record described in the last section. Ticket 02 explicitly excludes "lanzar builders" (`tickets/02-delivery-guards.md:82`).

### R02 · How we know a run is alive, finished, failed or interrupted

- **Current implementation:** Only the Orchestrator's own process knows. It loops on `while kill -0 PID`, or Claude Code notifies when a background task exits. The exit code is never written to disk. `kill -0` cannot tell "finished OK" from "crashed" or "killed by timeout". It also gives a false positive if the PID is reused, because no start time is checked. The old `~/cthulhu-evidence/s2/monitor.sh` uses machine-wide `pgrep -f '^grok '`, which matches any run.
- **Evidence:**
  - Live case today. The headless `grok` 2014373 ran under `timeout 1800` (`ps -p 2014372` showed `timeout 1800 grok --cwd …/exam-c50c59c… --always-approve -p …`, elapsed 1723 s at 18:52:38). It was gone by about 18:54.
  - Its log `…/scratchpad/exam-c50c59c…/grok-run.log` (959 bytes, 18:51) ends with "The review is still open. I'll run the remaining probes…". No result file, no exit code anywhere.
  - So an interrupted review looks the same as a finished one, except by reading prose.
- **Status:** FAILED
- **Risk:** A truncated review or build is treated as done, or a done one is waited on forever.
- **Minimal corrective action:** Ticket 06: the wrapper writes the end event with the exit code and the signal, and records `pid` plus `starttime` (field 22 of `/proc/<pid>/stat`) so liveness is never fooled by PID reuse.

### R03 · What happens if the Orchestrator dies while Codex runs

- **Current implementation:**
  - The `nohup` or background child keeps running, is reparented to the WSL subreaper, finishes, commits on its branch and writes its log.
  - Nobody collects the result, and nothing tells the next Orchestrator that the run exists.
  - Headless `grok` was a child of the Orchestrator's `claude` (8554 → zsh 2014332 → timeout → grok, with its own SID 2014332). So it does not get the TTY's SIGHUP.
  - Whether Claude Code kills its background tasks on a normal exit was not tested here: I did not kill a session I did not start.
- **Evidence:** Orphan test (table above): the child survived with PPID `502 Relay(503)`. Parent chain from `ps -o pid,ppid,pgid,sid` for 2014373.
- **Status:** FAILED. No recovery path. The survival itself was verified by the experiment.
- **Risk:**
  - A second Orchestrator relaunches the same front while the first builder is still committing: two writers on one branch.
  - Or a finished build sits unnoticed.
- **Minimal corrective action:** Ticket 06: the launch record plus a boot or resume read (`orq2 life` lists headless records with alive/ended).

### R04 · How we avoid duplicate builders after a restart

- **Current implementation:**
  - The only real guard is git itself: one branch cannot be checked out in two worktrees.
  - Nothing stops a second agent in the same existing worktree, or a second provider on the same branch.
  - The orq2 worker count does not see linked worktrees, so it reports 0 while builders run.
- **Evidence:**
  - Scratch test: `git worktree add ../wt2 feat/x` → `fatal: 'feat/x' is already used by worktree at …/wt1`, exit 128.
  - `harness/internal/app/capacidad.go:33-38`: under orq2, `EsWorkerContable` is `gate.EsWorkerPropio`, which counts only clones carrying orq's marker (`harness/internal/gate/gate.go:286-300`).
  - `orq2 status` printed `workers (agentes en worktrees): 0 de 9` while codex agents ran in `~/.herdr/worktrees/…` and in `.claude/worktrees/…`.
- **Status:** PARTIAL
- **Risk:** Two writers on one branch after a restart or a provider handoff (R11).
- **Minimal corrective action:** Ticket 06: the wrapper takes `flock` on `.orq/runs/<ticket>-<branch>.lock` for the life of the child. The kernel releases it on death, so it never goes stale. A second launch for the same ticket and branch is refused with the holder's run id.

### R05 · How we cancel a run and verify no child is still writing

- **Current implementation:**
  - **Trusted Local** has no cancel command. `kill PID` reaches only the root. Its children run in their own process groups, and some in their own sessions, so neither `kill -PID` nor a group kill catches them.
  - **Isolated** (`orq2 builder run`) is better: bwrap runs with `--unshare-all --die-with-parent`, so killing the `orq2` process ends the whole PID namespace. `correrEnCaja` forwards SIGINT and SIGTERM through its context.
  - No command verifies that zero processes still have the worktree as cwd or hold an open file in it.
- **Evidence:**
  - `ps --ppid 2128208` shows `mcp-server` with PGID 2128555, `codex-code-mode` with PGID 2129328 and `uv` with PGID and SID 2134640, while codex itself has PGID 2127747.
  - `ps --ppid 9603` shows 17 children (16 `mcp-server`, 1 `codex-code-mode`), each in its own PGID, aged 1.8–10.3 h. These are leaked children of a long-lived broker.
  - `harness/internal/sandbox/sandbox.go:308`; `harness/internal/cli/sandbox.go:152-160`.
- **Status:** PARTIAL. Isolated is correct by code, not run. Trusted Local FAILED.
- **Risk:**
  - A "cancelled" builder's tool child keeps writing in the worktree while the next attempt starts.
  - Leaked `mcp-server` processes accumulate RAM: 17 under one broker.
- **Minimal corrective action:** Ticket 06:
  - the wrapper calls `prctl(PR_SET_CHILD_SUBREAPER)` and starts the child with `Setsid`;
  - cancel sends SIGTERM, then SIGKILL, to every descendant found by walking PPIDs in `sysinfo.ListProcs`;
  - verification passes only when no process has cwd, or an `/proc/*/fd` link, under the worktree. `ListProcs` already reads cwd.

### R06 · Where logs and results remain, and what dies with `/tmp`

- **Current implementation:**
  - Builder logs, briefs, receipts and reviews sit in `<worktree>/.cthulhu/`. That is on disk and git-excluded, so it survives the session. It is lost when a worktree is removed (`git worktree remove`).
  - Formal evidence goes to `~/cthulhu-evidence/` (durable).
  - The exam clones, the Grok review clone and its log, and the build binaries live in the Claude session scratchpad under `/tmp`.
- **Evidence:**
  - `.cthulhu/` is excluded: `git check-ignore -v` → `cthulhu-orchestrator/.git/info/exclude:18:.cthulhu/`.
  - `cthulhu-c-experience/.cthulhu/` holds 19 files: `codex-fix2.log` (386 KB), `receipt.md`, `review-opus-c50c59c.md` and others.
  - Lost if `/tmp` is deleted:
    - `/tmp/claude-1000/s/324788346353/scratchpad/exam-c50c59c…/grok-run.log`, the only output of today's Grok review, untracked (`?? grok-run.log`);
    - the exam clone itself (32 MB, commit c50c59c, which is present in the orchestrator repo);
    - `r01-clean` (44 MB, `dff74bf`, clean);
    - `exclone` (dirty, 1 untracked);
    - the `orq`, `orq2`, `orq2b`, `cthulhu-bin` and `mutar` binaries.
  - `/tmp` bundles: `fix-04-ci-green` (89ef786), `mission-control-fixes` (7d2420b) and `fix-08-ci-git-maintenance` (1f20706) are present in the orchestrator repo, so they are safe.
  - `/tmp/orq-ingesta-1496405217/w.bundle` (`slice/01` 27b4aae) and `/tmp/verificar.Cvbyyg/entrega.bundle` (ca2a844) are MISSING from it. Their names match go-test temp directories, so they are probably test fixtures, not deliveries. That is not proven.
- **Status:** PARTIAL
- **Risk:** The Grok adversarial review output, which is evidence for R08 in the release gates, is lost on `/tmp` cleanup or reboot.
- **Minimal corrective action:**
  - Ticket 06: the launch record's `log` field points under `~/cthulhu-evidence/<product>/<NN>/runs/`, never `/tmp`.
  - Until then, one ceremony line: reviewer logs go to the evidence folder.

### R07 · No recent activity vs really blocked

- **Current implementation:**
  - `vida.Vigilar` tells stall from blocked only for Herdr panes. "blocked" is Herdr's pane state. A "stall" is a `working` pane whose transcript has been silent for more than `Umbral` (10 min).
  - For headless runs there is only the log file's mtime, read by hand. A headless agent waiting on an approval prompt cannot exist with `--always-approve` or `-p`, so "blocked" for headless really means one of three things: a provider wait (429 or retry), a long tool call, or a hang.
  - None of the three is told apart.
- **Evidence:**
  - `harness/internal/vida/vida.go:44-52` (`Umbral`, `TipoAtasco`); `vida.go:693-713` (blocked uses `v.Panel.Estado`; stall uses `UltimaEscritura`).
  - The Grok log above went silent for minutes during auto-compaction ("Auto-compacting conversation (81% full)…").
- **Status:** FAILED
- **Risk:** Healthy long runs get killed, and hung runs get waited on.
- **Minimal corrective action:** Ticket 06: register headless runs in `vida` with the log file as `Transcripts`. `UltimaEscritura` already accepts a single file (`vida.go:450-466`), so `Vigilar`'s stall rule applies unchanged. Add a CPU-time delta from `/proc/<pid>/stat` as the second signal: log silent and CPU flat means stalled; log silent and CPU moving means working.

### R08 · Permissions per run

- **Current implementation:**

  | Mode | What it can do | Evidence |
  |---|---|---|
  | Trusted Local · Codex | Today's real run was **not** `workspace-write`. Its header says `approval: never`, `sandbox: danger-full-access`. It runs as the Owner's user with the Owner's whole environment and `$HOME`. Its worktree's `.git` is the orchestrator's `.git/worktrees/…`, so it can move any ref of the main repo. The interactive codex TUIs in other projects run with `--dangerously-bypass-approvals-and-sandbox`. | `cthulhu-c-experience/.cthulhu/codex-fix2.log:7-8`; `cthulhu-c-experience/.git` → `gitdir: …/cthulhu-orchestrator/.git/worktrees/cthulhu-c-experience`; `ps` args of 1487871 and 2117331 |
  | Trusted Local · agy / Grok | `--dangerously-skip-permissions` and `--always-approve`, unboxed. Grok's cwd was a `/tmp` clone, but nothing confines it to that clone. `agy-fix2` ran in the linked worktree `cthulhu-c-experience`, not in a plain clone. **Inference:** it was unboxed, because the box mounts only the clone read-write (`sandbox/builder.go:65`) and the worktree's gitdir sits outside it. The launch command is not recorded (R01). | `ps` args of 2014373; `harness/internal/sandbox/builder.go:65` |
  | Isolated (`orq2 builder run`) | Only `--clone` is read-write; `$HOME` is read-only; the forbidden list masks `.ssh`, `.config`, `.claude`, `.codex`, `.grok`, `~/cthulhu-evidence` and the rc files. `--unshare-all` with `--share-net`, so network is on. Only `TERM` and `LANG` are passed in. agy only: `.codex` is forbidden, so Codex cannot authenticate in the box. | `harness/internal/sandbox/builder.go:32-39,60-76`; `harness/internal/cli/sandbox.go:146-151`; `skills/cthulhu/ceremonies.md:67` ("box profiles for other CLIs are not built yet") |
  | GitHub token | Not opened (out of scope by rule). The box receives no environment variables and masks `~/.config`, so the token is out of reach inside it. Every Trusted Local run inherits the Owner's environment and readable `~/.config`, so whatever `gh` and `git push` can do on the host, the builder can do. The gate's push rule (`pushPermitido`, `harness/internal/gate/gate.go:209-233`) applies only to Claude sessions where the hook is installed, and the hook is **not** installed in `~/.claude/settings.json` or `~/.claude-alt/settings.json`: `grep -l 'orq2 gate'` matched nothing. | grep result; `harness/internal/cli/sandbox.go:146-151` |

- **Status:** PARTIAL. The split is verified by code and logs. The token reach in Trusted Local is inferred, not exercised.
- **Risk:** A Trusted Local builder can push, rewrite the orchestrator repo's refs, or read credentials. The brief is the only boundary (`ceremonies.md:67`).
- **Minimal corrective action:**
  - Post-V1. Per the Owner's decision, credential isolation is not a Cthulhu ticket.
  - Cheap now (ticket 06): record `sandbox` and `approval` per run in the launch record, so the receipt states the real permission mode instead of the claimed one.

### R09 · Which `vida` pieces to reuse without a Herdr pane

- **Current implementation:**
  - **Reusable as-is:**
    - the record store `vivos/<name>.json`, written atomically under `vida.lock` (`flock`) (`vida.go:159-191`);
    - `UltimaEscritura` on a single file (`vida.go:450-466`);
    - `Vigilar`'s stall rule and its notification path (`vida-atascos.md`, `vida-orq-pendientes.md`, `AvisarOrquestador`) (`vida.go:647-769`);
    - the boot check `RevisarArranque` (`vida.go:530`);
    - the `ParaOwner` phrase rules.
  - **Not reusable:**
    - `Registrar` requires `Panel` (`vida.go:197`);
    - `Mirar` and `Vigilar` decide "dead" from Herdr's pane list (`vida.go:477-496, 672-690`);
    - `noVolvio` needs a pane (`vida.go:508-528`).
  - Mission Control's `LiveAgents` comes only from vida records joined with Herdr panes (`harness/internal/panel/snapshot.go:197-240`), so headless agents are invisible there today.
- **Evidence:** the line references above.
- **Status:** PARTIAL
- **Risk:** Without the change, headless, which is the product decision, has no liveness signal and Mission Control shows no running builders.
- **Minimal corrective action:** Ticket 06:
  - add `PID int`, `Inicio uint64` (starttime) and `Log string` to `Registro`;
  - in `Registrar`, accept a record with `Panel` or `PID`;
  - in `Mirar`, a PID record is alive when `/proc/<pid>/stat` exists with the same starttime, with no Herdr call.

  Everything else in `Vigilar` stays as it is. Ticket 03 can later read the same records.

### R10 · RAM: headless vs interactive, same model

- **Current implementation:** No mechanism measures it. Measured here from `smaps_rollup` (table at the top).
- **Evidence:**
  - Codex root process: headless `codex exec` 97–105 MB PSS (2128208, `gpt-6.2-astra`) against interactive TUI 136–155 MB PSS (1487871 and 2117331, `gpt-6.2-sol`). That is about 35–55 MB less per root process.
  - **Caveats:** the models differ (the model runs remotely, so the local footprint is the CLI's), the ages differ (3 min vs 3 h), and the workloads differ.
  - Whole-tree PSS is dominated by the tools each agent spawns. The headless tree went from 114 to 420 MB in 3 minutes once it started `uv` and tools. So the saving of headless is small next to what a build or test run adds.
  - Claude: no headless `claude -p` was running (`pgrep -f '^claude .*(-p|--print)'` matched only an interactive session), so NOT RUN.
  - agy: interactive 359 MB, no headless running. NOT RUN.
  - Grok: headless 166–169 MB, no interactive running. NOT RUN.
- **Status:** PARTIAL. The Codex comparison is not same-model. Claude, agy and Grok are NOT RUN.
- **Risk:** Capacity decisions assume a saving that is not established. The 1.5 GB per-agent budget is not derived from a measurement.
- **Minimal corrective action:** Post-V1: one controlled pair per CLI (same model, same prompt, sampled at t+60 s and t+5 min, tree PSS). The wrapper in ticket 06 can log peak tree PSS per run at no extra cost.

### R11 · Quota exhaustion or provider failure, and context handoff

- **Current implementation:** No provider-failure handling in code. The handoff is a manual Owner decision:
  1. Gemini (agy) failed with 429.
  2. The ticket was edited ("builder changed to Codex") and re-approved by the Owner (`07403a0`, 18:10).
  3. The Orchestrator rebased the branch onto it (reflog `rebase (start): checkout 07403a0` at 18:10).
  4. Codex got a written brief `.cthulhu/fix-brief-2.md` and committed `cf99d61` (red, 18:14) and `c50c59c` (fix, 18:16).

  Context passes through files (the brief, the receipt and the branch), not through the agent's conversation. That is the right pattern.

  Two writers were avoided by luck and timing:
  - agy's log is 2 lines, so it exited at once;
  - no commit landed between 17:58 and 18:10;
  - the 18:10 rebase needs a clean tree, which shows agy left no uncommitted edits.

  Nothing checked that agy's process was dead before Codex started.
- **Evidence:**
  - `cthulhu-c-experience/.cthulhu/agy-fix2.log:1-2` (error lines only): `error: Individual quota reached… Resets in 1h22m9s.` and `AGY_ERROR: {"short_error":"RESOURCE_EXHAUSTED (code 429)…","error_code":429,…,"retryable":true,…}`.
  - `git log` and `git reflog` of `feat/02-mission-control-tui` as quoted above.
- **Status:** PARTIAL. The handoff worked once; nothing guarantees it.
- **Risk:**
  - A 429 marked `retryable: true` invites an automatic retry by the same CLI while a second provider is launched: two writers.
  - The provider swap needs an Owner re-approval each time, because the model per role is part of the approved ticket (ticket 01 `## Models per role`).
- **Minimal corrective action:** Ticket 06:
  - the launch record carries `provider` and `attempt`;
  - a new attempt on the same ticket and branch requires the previous record to be `ended` (exit code written) and the lock from R04 to be free;
  - the end event stores the provider's error class (the first line matching `429|RESOURCE_EXHAUSTED|quota`) so the Orchestrator can propose the swap with evidence.

## Resource engineering

### M01 · Is `recursos.Calcular()` used to admit launches?

- **Current implementation:** It is only advisory in practice. The callers are:
  - `app.Capacidad`, used by `orq2 status`, which displays it;
  - `app.CapacidadPara`, used by `runGate` through `env.Capacidad`, which can refuse.

  `runGate` runs only as a Claude Code PreToolUse hook, and:
  1. The hook is not installed in either Claude config the Owner uses (`grep -l 'orq2 gate'` matched nothing).
  2. The launch detector knows `codex`, `claude -p/--print`, `herdr …` and `orca …` only. It does not know `agy`, `grok` or `orq2 builder run`; see the dry run: exit 0 for all three.
  3. `orq2 builder run`, the V1 boxed path, has no admission call at all.
- **Evidence:**
  - `harness/internal/recursos/recursos.go:34-57`;
  - `harness/internal/app/capacidad.go:42-68`;
  - `harness/internal/cli/cli.go:380-381, 482`;
  - `harness/internal/gate/gate.go:112-118, 165-179`;
  - `harness/internal/gate/reglas.go:219-237`;
  - `~/cthulhu-evidence/release/R10-ram-admission.txt` and `gates.md` row R10 ("the V1 path `orq2 builder run` has no RAM admission").
- **Status:** FAILED
- **Risk:** The machine admits any number of headless agents. With the real default `carga_max 1.5`, the load of 25.6 measured at 18:55 would have refused every launch if the gate were active, which shows the rule and the reality have diverged unseen.
- **Minimal corrective action:** Ticket 06: the launch wrapper calls `app.CapacidadPara` before it starts the child, so every CLI goes through one code path. No hook is needed.

### M02 · Two concurrent launches and one reserve

- **Current implementation:** Nothing prevents it:
  - each gate call reads `MemAvailable` fresh, with no lock, no reservation and no in-flight count;
  - an agent reaches its size seconds to minutes after launch (the headless codex tree grew from 114 to 420 MB in 3 minutes);
  - under orq2, worktree agents are not counted at all (R04).
- **Evidence:** the measured race in `scratchpad/audit2/m02/`. Project config `ram_por_agente_gb 10, reserva 2` (with `carga_max 100` to isolate RAM, because the real load was 24.6) gave `capacidad: 1 agentes a la vez (limita RAM)`, then two simultaneous `orq2 gate` calls: `launch1 exit=0`, `launch2 exit=0`. Code: `harness/internal/app/capacidad.go:56-68` (no lock).
- **Status:** FAILED
- **Risk:** An over-commit on a 22.5 GB machine where the measured agent trees already sum to about 4.5 GB PSS, before builds.
- **Minimal corrective action:** Ticket 06: admission runs under one `flock` (`.orq/runs/admission.lock`). It counts the launch records still alive at the per-agent budget, not their current RSS, then writes its own record before releasing the lock.

### M03 · What we measure: RSS, PSS, available, or fixed estimates

- **Current implementation:**

  | Place | What it reads | What that means |
  |---|---|---|
  | `recursos` (admission and `status`) | `MemAvailable` and a fixed estimate of 1.5 GB per agent plus a 2 GB reserve | MemAvailable is the kernel's estimate of what can be allocated without swapping: free memory plus reclaimable cache. The per-agent cost is a guess from config, not a measurement. |
  | `doctor --ram` | `VmRSS` per process, top 8, not per tree | RSS is resident pages, with shared pages counted fully in every process, so it over-states shared Node/V8 pages. Children are ignored, so it under-states a whole agent. Its header prints "RAM libre" but the value is MemAvailable. |
  | Mission Control | `MemFree` and `MemTotal` | MemFree is pages unused right now. It excludes reclaimable cache, so it is always ≤ MemAvailable. |
  | Nowhere | PSS | PSS divides each shared page among its sharers, so the sum over processes equals real use. It is the right number for the cost of one agent. |

  Also, GB is computed as kB/1e6 (`maquina.go:50`), while `/proc/meminfo` kB are KiB. That understates by 2.4 %; 16,995,288 kB is printed as 17.0 GB but is 17.4 GB.
- **Evidence:**
  - `harness/internal/sysinfo/maquina.go:16,46-50`;
  - `harness/internal/recursos/recursos.go:36`;
  - `harness/internal/config/config.go:265` (defaults);
  - `harness/internal/sysinfo/ram.go:19-57` (VmRSS);
  - `harness/internal/cli/doctor_ram.go:28`;
  - `harness/internal/panel/snapshot.go:199,215`.
  - Measured: for process 8554, RSS 549 MB, PSS 430 MB and USS 388 MB. RSS over-states it by 28 % against PSS.
- **Status:** VERIFIED
- **Risk:** Three different "free RAM" numbers on three screens. The Owner sees "RAM libre 16.8" in doctor and a lower number in Mission Control at the same moment.
- **Minimal corrective action:** Post-V1: one tree-PSS reader in `sysinfo`, used by doctor and by the run record. Fix the doctor label to "disponible" in ticket 01 or 03 only if either already touches that line; otherwise post-V1.

### M04 · Why Mission Control uses MemFree and resources use MemAvailable

- **Current implementation:** No recorded reason. The panel contract was frozen with `MemFree` in the commit that introduced it, and the view model documents the field without any rationale. `recursos` documents MemAvailable as "lo que el kernel estima que se puede pedir sin intercambiar". Ticket 03 freezes the v1 model (B11, a sha256 of the model), so changing it is a contract change.
- **Evidence:**
  - `harness/internal/panel/snapshot.go:199` (`"/proc/meminfo#MemFree"`) and `:215` (`case "MemFree:"`);
  - `harness/internal/sysinfo/maquina.go:16,46`;
  - `docs/mission-control/view-model.md:27`;
  - `git log -S MemFree`: `cb770cb docs(panel): freeze the Mission Control v1 JSON contract`, `c124b78 feat(panel): expose bounded Mission Control snapshots`. Neither states a reason.
  - Measured gap: MemFree 15.65 GB against MemAvailable 17.00 GB at 18:52, and 14.82 against 16.17 at 18:55. That is about 1.35 GB, or 8–9 %. It grows with page cache after builds.
- **Status:** VERIFIED (the divergence is real and unexplained)
- **Risk:** Mission Control under-reports headroom, and the Owner and the gate disagree.
- **Minimal corrective action:** Post-V1: add `ramAvailableBytes` in a v2 contract, keeping `ramFreeBytes` for compatibility. Do not change it inside ticket 01 or 03, because both freeze the v1 model.

### M05 · RAM, CPU and concurrency budget for this machine

- **Current implementation:**
  - Config defaults: 1.5 GB and 1 core per agent, reserve 2 GB and 1 core, `carga_max 1.5`. That gives 9 slots by RAM and 9 by CPU (`orq2 status`).
  - `criteria/herdr-sessions.md:16` uses the same formula on "RAM libre".
- **Evidence:**
  - Machine: 10 cores, 22.5 GB total, MemAvailable 15.3–17.0 GB, swap unused.
  - Agents now: about 4.5 GB tree PSS across 10 agent trees. Per agent: interactive Claude 0.57–0.85 GB, Codex 0.10–0.42 GB, agy 0.36 GB, Grok 0.17 GB.
  - The 1.5 GB/agent budget is about 2× the largest measured agent tree, so RAM is not the binding limit.
  - CPU is the limit. Load reached 24.6–25.6 on 10 cores at 18:54–18:55 from `go build`/`compile` and node test children. Each builder that runs `go test ./...` or a verify skill uses all cores for a while. `cpu_por_agente 1` budgets an idle agent, not its test runs.
- **Derived budget (from these numbers, not a benchmark):**
  - RAM: (16 − 2) / 1.5 ≈ 9 agents.
  - CPU: with builds, about 2–3 builders at once on 10 cores keeps 1-minute load under 15. That is an estimate, not load-tested.
  - Recommended cap: **3 builders + 2 read-only reviewers or scouts**, with `carga_max 1.5` kept as the brake.
- **Status:** PARTIAL. Measured, but peak load per builder was not measured in isolation.
- **Risk:** The formula admits 9 on RAM while CPU saturates at about 3 concurrent builds. Builds slow each other and timeouts (e.g. `timeout 1800` on Grok) fire.
- **Minimal corrective action:** Post-V1: measure one isolated builder's peak tree PSS and load. Until then, set `max_workers` to 5 in `limits.json` (a config change, no code).

### M06 · What stops new launches when review or integration is saturated

- **Current implementation:** Nothing in the V1 path. `max_slices` (default 4) limits open slices only in the frozen `orq slice` path, which V1 does not run. `PausaGlobal` is part of the same frozen path. No rule counts branches waiting for review or PRs waiting to integrate.
- **Evidence:**
  - `harness/internal/slice/slice.go:244, 269-277`;
  - `harness/internal/limits/limits.go:38-39`;
  - `harness/internal/slice/historia.go:158-165`;
  - `docs/architecture/ARCHITECTURE.md:85` (`internal/slice` frozen);
  - `tickets/02-delivery-guards.md:82` (`deliver` does not launch, so it cannot gate launches).
- **Status:** FAILED
- **Risk:** Builders outrun the single Opus reviewer and the Owner's approvals. Branches pile up and go stale against the base, which caused today's 2 rebases at 17:58 and 18:10.
- **Minimal corrective action:** Post-V1: a work-in-progress limit in the launch wrapper (ticket 06's admission). Refuse a new build while N branches have a receipt but no exam or merge, with N=2. The data source is the one ticket 03 already reads.

---

## Root causes (≤ 6)

1. **There is no launch record.** Headless runs exist only in the Orchestrator's shell memory (R01, R02, R03, R07, R11). → **New ticket 06** (not covered by 01–05; 02 excludes launching).
2. **Nothing owns the processes.** `nohup` and background shells have no supervisor, children escape the PGID and the SID, and there is no cancel-and-verify (R03, R05). → **Ticket 06**.
3. **Admission is advisory and racy.** The gate hook is not installed, the detector misses agy, Grok and `builder run`, there is no reservation, and worktree agents are not counted (M01, M02, R04, M06). → **Ticket 06** (admission in the wrapper). The work-in-progress limit (M06) is **post-V1**.
4. **Liveness is tied to Herdr.** `vida` requires a pane, so Mission Control's live agents are blind to headless runs (R09, R07). → **Ticket 06**, and later **ticket 03** reads the records.
5. **Memory metrics disagree and are not measured.** There are three "free" numbers, no PSS, a per-agent cost that is a guess, and a CPU budget that ignores builds (M03, M04, M05, R10). → **Post-V1**, because the v1 panel contract is frozen by tickets 01 and 03.
6. **Trusted Local has full privilege and storage is ephemeral.** `danger-full-access`, unboxed agy and Grok, the Owner's environment and token, and review logs in `/tmp` (R06, R08). → **Post-V1** by the Owner's decision (security is not a gate). The log location goes into ticket 06's record.

## Minimal extension that closes R01–R05 without a second orchestrator

One subcommand, `orq2 run`. It wraps whatever the Orchestrator already launches; it does not plan, schedule or decide. Its parts reuse what exists.

```
orq2 run --ticket NN --attempt K --provider codex|agy|grok|claude --worktree DIR --log PATH [--box] -- CMD ARGS...
```

1. **Admission (M01, M02).**
   - Take `flock` on `.orq/runs/admission.lock`.
   - Call `app.CapacidadPara`, with live = the records in `vivos/` whose PID+starttime are alive.
   - Take `flock` on `.orq/runs/<NN>-<branch>.lock`, held for the run's life (R04).
   - Release the admission lock after the record is written.
2. **Record (R01).**
   - Append one event to the existing `.orq/diario.jsonl` with `diario.Anotar`. It already has `Tipo:"lanzamiento"`, `Op`, `Intento`, `Actor`, `Resultado` and `Datos`, and its stated purpose is "saber qué pasó tras una interrupción" (`diario.go:1-5`).
   - `Datos` holds `ticket`, `provider`, `worktree`, `branch`, `pid`, `starttime`, `log`, `sandbox`, `approval` and `cmd`.
   - At the end, a second event with the same `Op` carries `exit_code` or `signal` and `Resultado ok|fallo` (R02).
   - An `Op` with a start and no end is "desconocido", which is exactly the journal's existing semantics.
3. **Liveness (R02, R07, R09).**
   - Call `vida.Registrar` with the new PID fields instead of `Panel`, and `Transcripts=--log`.
   - `vida vigilar` then reports dead and stalled headless runs through the existing notice path.
   - Mission Control picks them up from `vivos/*.json`, the source it already reads.
4. **Ownership and cancel (R03, R05).**
   - The wrapper is the child's parent: `Setsid` plus `PR_SET_CHILD_SUBREAPER`. It survives the Orchestrator because it is `nohup`'d, and the record lets a restarted Orchestrator re-find it.
   - `orq2 run cancel <op>` sends TERM, then KILL, to all descendants.
   - It verifies that no process has cwd, or an open fd, under the worktree, using `sysinfo.ListProcs` plus `/proc/*/fd`.
   - With `--box`, the wrapper calls the existing `sandbox.Builder` path, which keeps `--die-with-parent` and the PID namespace.

**Why this is minimal:**
- It adds no daemon, no scheduler and no new store. It reuses the journal file, vida's records and lock, the capacity function, the box and the `/proc` readers.
- The Orchestrator still decides what to launch. It only types `orq2 run … --` in front of the command it already uses.
- The Owner's rules say "Go for guarantees when a need is shown"; the need is shown by R01–R05 and M02.

**Ticket:** it needs a **new ticket 06**. Tickets 01 and 03 are read-only Mission Control, 04 is metrics, 05 is the installer, and 02 explicitly puts "lanzar builders" out of scope (`tickets/02-delivery-guards.md:82`). After 06, ticket 03 or its successor can read the run records for the workstream state, and ticket 04 can take run duration from the journal.
