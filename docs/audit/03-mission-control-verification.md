# Audit 03 · Mission Control and verification

- **Scope.** The `harness-v2` panel (`orq2 panel`, `panel.Snapshot`) and the Mission Control TUI candidate `feat/02-mission-control-tui` at `c50c59c596c3a2ed66f1f65bb3974ec9086fd8f5`.
- **What I read.** The clean clone at `/tmp/claude-1000/s/324788346353/scratchpad/exam-c50c59c…` (called `$C` below), `~/cthulhu-evidence/{exam/cthulhu-01,cthulhu/01,release}`, both versions of `verify-cthulhu`, and `tickets/01–05` on this branch.
- **Panel code.** `git diff --stat 07403a0 c50c59c` shows no change under `harness/internal/panel/`. Panel findings therefore hold on both `harness-v2` and the candidate.
- **Binaries and probes.** Built from `$C/harness` with `go build -o $S/bin/{cthulhu,orq,orq2}`, where `S=/tmp/claude-1000/s/324788346353/scratchpad/audit3`. Every fixture, capture and log cited below is in `$S`.
- **What I changed.** Nothing in either repo. The panel benchmark ran in a scratch copy (`$S/bench`). The full `make ci` with gofmt applied ran in a second scratch clone (`$S/ci-fmt`).

Status counts: **VERIFIED 1 · PARTIAL 10 · FAILED 9 · NOT RUN 0**.

---

## Mission Control

### U01 · Authoritative source of each visible field

**Current implementation.** `panel.Snapshot` (`harness/internal/panel/snapshot.go:38-103`) builds every field as `Sourced{value, source}`. The TUI (`internal/missioncontrol`) only formats a `panel.ViewV1` and does no I/O (`model.go:90-91`).

**Evidence.** Each row of `docs/mission-control/view-model.md`, checked against the code:

| view-model row | Code | Matches doc |
|---|---|---|
| `product.name` | `snapshot.go:155-156`: first line `# `, suffix ` · ficha viva` removed | yes |
| `product.purpose` | `snapshot.go:158-175`: first nonblank line under `## Qué es`, where `(sin datos)` gives null | yes |
| `priorities`, `ideas` | `snapshot.go:94,101`: null with `unrecorded` | yes |
| `backlog.items` | `snapshot.go:300-370`: tickets, open slices, closed slices (latest `Cerrado` wins, open wins), plan tasks, sorted by ID | yes |
| `backlog.items[].status` | `snapshot.go:325`: `ticket.Check(raw, ticket.Opciones{}).Estado`, the recorded word only | yes, as documented. See U03. |
| `backlog.items[].dependencies` | `snapshot.go:356-363`, qualified `S-nn/dep` | yes |
| `workstreams` | `snapshot.go:372-425` and `checkedOutBranches` `:264-291` (skips the primary worktree via `records[1:]`, detached heads and prunable worktrees) | yes |
| `workstreams[].ownerRole` | `:411-414`: `worker` only from `equipo[].rama` | yes |
| `workstreams[].lastActivity` | `:387-396`: `abierto`, `recibo.ts`, journal events filtered by attempt | yes |
| `decisions` | `:427-450`: `approveCard` when `tarjeta.lista` is set and `aprobada` is zero; `acceptOrReject` when `fase == "VERIFICADO"`; slices with `cierre` skipped | yes |
| `evidence` | `:452-485`: receipt log first, de-duplicated on (attempt, head, ts, verdict) | yes |
| `resources.ram*` | `:197-221`: `/proc/meminfo` `MemFree`/`MemTotal` | yes. But `orq2 doctor --ram` uses `MemAvailable` (`internal/sysinfo/maquina.go:46`), so the screen and the admission advice show two different "free RAM" numbers. Today `MemFree` is 15351268 kB and `MemAvailable` is 16292528 kB. |
| `resources.liveAgents` | `:222-254`: a `vivos/*.json` record counts only when `herdr pane list` reports an agent in its pane | yes. The records are host-wide, not per project: a throwaway fixture repo (`$S/u08`) shows `AGENTS 1 LIVE · live: orquestador`. |
| `models` | `:179-195` | yes |

**What the TUI shows.** The TUI renders four sections: NEEDS YOU, WORKSTREAMS, VERIFICATION EVIDENCE and IDEA INBOX (`docs/mission-control/tui.md` in the candidate). `backlog.items` appears only as "Task" lines inside a workstream dossier, and only when the item ID equals the workstream ID or starts with `wsID/` (`view.go:843-865`). Ticket rows (`tickets/*.md`) can never match, so **no V1 ticket is visible in the TUI**. Running `cthulhu --once --root <audit worktree>` with five tickets in `tickets/` shows none of them (`$S/u10-once80.out`). The FEED label `panel.Snapshot v1` is a hard-coded string (`view.go:221`), not data.

**Status.** PARTIAL.

**Risk.** Each value is traceable to its source. The screen still omits the main V1 object (tickets), and the RAM figure differs from the admission figure.

**Minimal corrective action.**
- **Ticket 03:** add the V1 sources.
- **Ticket 01 follow-up, or post-V1:** add a ticket or backlog section to the TUI. Ticket 03 lists "cambios en la pantalla `cthulhu`" as out of scope (`tickets/03-mission-control-v1-sources.md:77`), so ticket 03 alone does not make tickets visible.
- **Post-V1:** switch the panel to `MemAvailable`, or label the field `MemFree`.

### U02 · Historical `slice` data versus current V1 tickets

**Current implementation.** There is no field, epoch or source tag that marks a record as legacy or V1. Every backlog row's ID is either `tickets/<file>.md` or `S-<nn>` (`snapshot.go:320,331,340`), and legacy and V1 rows are merged and sorted in one list (`:366-368`). Decisions, evidence, workstream state and `lastActivity` read **only** the legacy process (`.orq/slices`, `.orq/recibos.jsonl`, `.orq/diario.jsonl`).

**Evidence.**
- On this repo, `orq2 panel --json` gives `decisions: null (.orq/slices/*.json)` and `evidence: null (.orq/recibos.jsonl + .orq/slices/*.json#recibo)`, while 5 V1 tickets are present.
- `~/cthulhu-evidence/release/gates.md:19` (R12 PARTIAL) records "decisions/evidence read legacy `.orq/slices`".
- The TUI does not show the tickets at all (U01).

**Status.** FAILED.

**Risk.** The Owner sees `[?] unknown` for evidence and decisions on exactly the deliveries that have a receipt and an exam (`~/cthulhu-evidence/cthulhu/01/receipt-c50c59c.md`). If legacy slices still existed, they would show as current work.

**Minimal corrective action.** **Ticket 03.** FR8 already says "datos del proceso antiguo… después de los de V1, y la fuente de cada bloque nombra las dos procedencias". Add one assertion that a legacy row's source always starts with `.orq/`, so the TUI can label it "legacy".

### U03 · Stale approval when the ticket text still says approved

**Current implementation.** The panel calls `ticket.Check(raw, ticket.Opciones{})` and keeps only `.Estado` (`snapshot.go:325`). `Estado` is the status word as written (`internal/ticket/ticket.go:706`). The staleness check, which compares the approved revision with the recomputed revision (`ticket.go:711-716`), only appends a problem, and the panel discards problems. `orq2 ticket check --ready` uses the same `Check` and fails on that problem.

**Evidence.** I ran this test.
- I copied `tickets/01-mission-control-tui.md`, which is approved at revision `cc62e936…`, into `$S/u03/tickets/01.md`.
- I inserted one line in its body: `sed -i '2i\\nInjected after approval: also build a web UI.'`.

```
$ orq2 ticket check --ready tickets/01.md        ($S/u03-check.txt)
  Status: approval stale: the ticket changed after it was approved (approved cc62e9364a61…, now 67671df9d44c…) …
rc=1
$ orq2 panel --json | … status                    ($S/u03-panel.txt)
tickets/01.md | {'value': 'approved', 'source': 'tickets/01.md#Status'}
```

**Status.** FAILED.

**Risk.** Mission Control reports `approved` for a contract that is no longer the one the Owner approved. The CLI and the panel disagree.

**Minimal corrective action.**
- **Ticket 03.** Ticket 03 FR5 sets `building` whenever "el ticket está aprobado", and "decisiones por aprobaciones caducadas" is out of scope (`tickets/03…:77`). Add one FR: the ticket status shown is `approved` only when `Resultado.Listo()` (`ticket.go:43`) is true. Otherwise show `stale`, with source `tickets/<f>#Status (revision)`.
- The panel already has the owner name available through `config`. Pass `Opciones{Owner: …}` so the approver check also matches `--ready`.

### U04 · PR created, exam passed, review accepted, change integrated

**Current implementation.** The view model has none of these four states. The only "proof" field is `evidence[]` with `sha`, `verdict` and `path` from legacy receipts (`view_v1.go:54-58`). There is no PR number, exam result, review verdict or merge/containment check anywhere in `internal/panel` (`grep -n 'gh \|pull\|merge\|exam\|review' snapshot.go` finds no reader).

**Evidence.**
- `view_v1.go:11-21` lists the top-level fields.
- Ticket 03 adds the exam verdict to evidence (FR2) but puts "Estado de PR o de CI por `gh`" out of scope (`tickets/03…:77`).
- Ticket 02 adds `orq2 deliver`, which only prints `integrated <SHA>` after checking that the base contains the commit (FR9). That is CLI output, not a panel field.

**Status.** FAILED.

**Risk.** The four stages collapse into one `[✓]`. The Owner cannot tell "receipt says PASS" from "merged".

**Minimal corrective action.**
- **Ticket 03:** add the exam verdict.
- **Ticket 02:** record the PR, merge and integrated SHA in the evidence folder (it already copies the receipt to `DIR/receipt-<sha>.md`). Add a one-line `integrated-<sha>.txt` that ticket 03's reader can show.
- **Post-V1:** add the review verdict (the `review-<sha>.md` "Verdict" line).

### U05 · Can a receipt for an earlier SHA appear as valid evidence for a new candidate?

**Current implementation.** `buildEvidence` (`snapshot.go:452-485`) lists every receipt with its recorded `head`. It never compares the receipt with the branch tip or the workstream, and never checks that the head is a valid SHA. The TUI prints the verdict prefix from the recorded verdict (`model.go:476-491`).

**Evidence.** I ran this test (`$S/u05.txt`): a repo with two commits and a receipt in `.orq/recibos.jsonl` naming the older one.

```
OLD=ab3537a1e18a… NEW(main head)=8fd165a85562…
  · VERIFICATION EVIDENCE (1)   ARTIFACT          VERDICT
    ab3537a1e18a                old.txt           [✓] verificado
```

In my first, malformed attempt the receipt held the literal string `HEAD` as its `head`, and the TUI rendered it as `HEAD  old.txt  [✓] verificado`.

**Status.** FAILED.

**Risk.** A green check for code that is not the current candidate. This is the exact failure ticket 02 FR3 guards against at merge time, but the screen does not guard against it.

**Minimal corrective action.** **Ticket 03.** FR5 already uses "un recibo… nombra la punta de la rama" for the state. Extend it to evidence rows: add an `[?] older than tip` prefix, or a separate `matchesTip` value under the existing `verdict` source, and reject a `head` that is not 40 hex characters. Ticket 02 FR3 is the guard at merge time.

### U06 · Process disappears, read fails, source goes stale

**Current implementation and evidence.**

- **Read failure leads to null with a source (good).**
  - `chmod 000 tickets/` gives `backlog.items: {value: null, source: 'tickets/*.md + …'}`.
  - With `herdr` absent (`PATH=/usr/bin:/bin`), the frame shows `AGENTS unknown (orq vida: vivos/*.json + herdr pane list)` (`$S/u06-noherdr.txt`).
  - Code: `readObjects` and `readLog` return nil on error (`snapshot.go:110-144`), and `readResources` sets `LiveAgents=nil` when Herdr fails (`:232-235`).
- **Partial failure is silent.**
  - If `git worktree list` fails or times out after 1 s (`snapshot.go:268-272`) while open slices exist, the Git rows disappear. The source still says `… + git worktree list --porcelain -z` and nothing marks the result as partial.
  - Likewise, an unreadable `tickets/` folder is dropped while slices are shown (`:311-314`). `view-model.md:5` allows partial aggregates but gives the reader no flag to see that one happened.
- **Process gone.** An agent is live only while its Herdr pane reports an agent (`:237-246`). `last_seen` is never aged. `~/.local/state/cthulhu/vivos/orquestador.json` has `last_seen 2026-12-02T20:06-05:00`, about 23 h before the run, and still shows as `AGENTS 1 LIVE`, because pane `w47:p9` is alive.
- **Refresh failure.**
  - `panel.Snapshot` returns an error only for an invalid root (`:58-71`). Every other failure becomes a successful partial snapshot, so the TUI's `refresh error:` (`view.go:219-221`) almost never fires.
  - When it does fire, it is drawn only in the full masthead (`h >= 24`). This is Opus finding 1 (`~/cthulhu-evidence/cthulhu/01/review-c50c59c.md`, FR10 FAIL).
  - There is no timeout around `panel.Snapshot` in `fetchSnapshotCmd` (`cmd/cthulhu/main.go:109-116`), so a hung read holds `inFlight` forever (Opus R3).
- **Staleness.** Neither the frame nor the view model carries a snapshot timestamp or an age. The TUI shows no "as of", so a frozen refresh is indistinguishable from a quiet project.

**Status.** PARTIAL.

**Risk.** A stale or half-read screen looks identical to a fresh one.

**Minimal corrective action.**
- **Ticket 01, fix brief 3** (in progress): put the refresh error on a line present at every height.
- **Post-V1:** add an "as of HH:MM:SS" stamp to the FEED or key-bar line, mark a collection `partial` when one of its `+` sources failed, and add a context deadline to the loader.

### U07 · Headless activity without Herdr

**Current implementation.** `liveAgents` requires both an `orq vida` record and a Herdr pane with an agent (`snapshot.go:222-246`, `view-model.md:28`). Nothing reads processes, `codex exec` logs or `.cthulhu/*.log`.

**Evidence.** At audit time `ps` shows a headless builder:

```
2144618  04:06  timeout 5400 codex exec -C …/cthulhu-c-experience -m gpt-6.2-sol … Read .cthulhu/fix-brief-3.md …
```

At the same moment `cthulhu --once` reports `AGENTS 1 LIVE · live: orquestador`, and the builder is absent.

**Status.** FAILED.

**Risk.** The memory rule "headless sessions, no Herdr" (Cthulhu is a quality factory) means the screen is blind to the builder, which is the one agent that matters during a delivery.

**Minimal corrective action.** **Post-V1**, or an FR added to ticket 03: a workstream is `building` while a `.cthulhu/*.log` in its worktree has been written within N seconds, with the log path as its source. This is read-only and needs no new process registry. Ticket 03 FR5's `building` currently derives only from "ticket approved and no receipt".

### U08 · Malicious control sequences from files and logs

**Current implementation.**
- The TUI's only sanitiser is `sanitizeSingleLine` (`internal/missioncontrol/styles.go:155-161`). It replaces only `\r`, `\n` and `\t`. ESC (0x1b), BEL (0x07) and C1 controls pass through.
- The `harness-v2` text panel `panel.Texto` (`internal/panel/html.go:30`) prints titles raw.
- The HTML export uses `html/template` (`html.go:7`), so that path is escaped. `--json` is escaped by `encoding/json` (`\u001b`).

**Evidence.** I ran this test.
- Fixture `$S/u08`:
  - `.orq/PROYECTO.md` title `Evil\x1b]0;pwned\x07Proj` and purpose `purpose \x1b[2J\x1b[H CLEARED`.
  - `tickets/01-evil.md` title `Ticket \x1b]0;pwned\x07 title \x1b[2J`.
  - Slice `07.json` with `titulo` `slice \x1b]0;pwned\x07 t` and `rama` `feat/x\x1b[2Jy`.
- Git itself refuses ESC in a branch name: `git branch $'feat/\x1b[2J'` gives `fatal: … is not a valid branch name`. A branch name therefore reaches the screen only through `.orq` JSON.

```
$ cthulhu --once --root $S/u08 --width 80 --height 24 > u08-once.out ; od -c u08-once.out | grep 033
0000040       E   v   i   l 033   ]   0   ;   p   w   n   e   d  \a   P
0000260     033   [   2   J 033   [   H       C   L   E   A   R   E   D
0001600 033   ]   0   ;   p   w   n   e   d  \a       t
0001620   f   e   a   t   /   x 033   [   2   J   y
0004120   0   7       s   l   i   c   e     033   ]   0   ;   p   w   n
$ grep -a -c $'\x1b\\[2J' u08-once.out        → 2
$ orq2 panel   (harness-v2 text board)        → "S-07  slice ^[]0;pwned^G t"  (1 line with raw ESC)
```

On a pipe the profile is Ascii, so every ESC byte in that output was injected by the data. The result includes the OSC 0 window-title write and the `ESC[2J` clear-screen.
- Lines 1, 9 and 22 of the frame also lose their width invariant: 90 bytes visible to a naive counter, against 80 columns. Exam A2 and A4 pass only because the A0 fixture holds no hostile text.
- The Opus review scored Security 3/3 with "read-only, no shell input" and did not test this. The Grok adversarial pass ("try to break it with hostile inputs", `$C/grok-run.log`) timed out after 1800 s with no findings.

**Status.** FAILED.

**Risk.** Any text a builder or agent can write (a ticket title, a slice title, a `PROYECTO.md` line) can retitle the Owner's terminal, clear it, or with OSC 52 on permissive terminals write the clipboard. It can also hide rows to make a red state look green.

**Minimal corrective action.** **Ticket 01, fix brief 3**, because it is the TUI's FR3 ("texto plano… sin secuencias de escape"), which the exam proves only on benign data. Strip or replace every rune that is `unicode.IsControl` or in U+0080–U+009F in `sanitizeSingleLine`, which every cell already passes through (`padCell`, `styles.go:126`). Apply the same rule in `panel.Texto`. Add an exam line on a hostile fixture: `frame 80 | grep -c "$(printf '\033')"` must give 0 with the `$S/u08` inputs.

### U09 · Cost of each refresh

**Current implementation.** Every 5 s, `panel.Snapshot` re-reads every source (`cmd/cthulhu/main.go:21`). The caps are 1 MiB per file, 1,024 directory entries, a 256 KiB JSONL tail, and 1 s each for the Git and Herdr calls (`leer.go:21-26`, `snapshot.go:230,268`).

**Evidence.** I measured.

| Measure | Command | Result |
|---|---|---|
| `panel.Snapshot`, this audit worktree (5 worktrees, Herdr live) | `AUDIT_ROOT=<audit> go test ./internal/panel -bench AuditSnapshot -benchmem -benchtime 50x` (scratch copy `$S/bench`) | **26.1 ms/op**, 3.30 MB/op, 15,343 allocs/op |
| `panel.Snapshot`, orchestrator worktree | same | 23.4 ms/op, 3.29 MB/op |
| `cthulhu --once` 80×24, audit worktree | `/usr/bin/time -v …` ×6 | wall 0.03–0.04 s, **max RSS 12,408 KB** |
| Fixture: 200 tickets, 30 linked worktrees, 10 open slices, 3,000-line journal (`$S/big`) | `git worktree list \| wc -l` → 31; `ls tickets \| wc -l` → 200 | |
| `panel.Snapshot` on the fixture | bench ×30 | **13.5 ms/op**, 2.62 MB/op, 25,390 allocs/op |
| `cthulhu --once` on the fixture | `/usr/bin/time -v` | wall 0.02 s, **max RSS 11,528 KB** |
| `orq2 panel --json` on the fixture | `/usr/bin/time` | 0.04 s, 13,344 KB; JSON has 210 backlog items and 30 workstreams |

- The real repos are slower than the bigger fixture because `herdr pane list` runs only when vida records exist. It does on the host, and not in the fixture's own state.
- Worst case by construction: 1,024 ticket files of 1 MiB each, read sequentially on every refresh, is about 1 GiB of I/O every 5 s. A folder of 1,025 entries turns the whole backlog into `null` (`leer.go:172-174`) instead of truncating it.

**Status.** VERIFIED.

**Risk.** Low at today's scale: about 25 ms and 12 MB per refresh, roughly 0.5 % of a core at 5 s. The cap edge, where the backlog becomes null above 1,024 entries, is a cliff, not a degradation.

**Minimal corrective action.** None for V1. **Post-V1:** stat-based caching (`mtime`/size) of ticket files, and a note in `view-model.md` that >1,024 entries yields `null`.

### U10 · Journeys tested in a real 80-column terminal

**Current implementation.**
- The candidate's tests drive `Model.Update` and `View` in memory (`missioncontrol/acceptance_test.go`, `cmd/cthulhu/*_test.go`). No test opens a pty: `grep -rn 'pty\|TIOCSWINSZ' cmd/cthulhu internal/missioncontrol` finds nothing.
- Goldens `testdata/view-80x24.golden` and `view-100x30.golden` are produced by the code under test (Opus N5).

**Evidence.**

1. **Receipt.** `receipt-c50c59c.md` "80-column terminal capture" ran only `COLUMNS=80 go run ./cmd/cthulhu --root .. --once` in an 80×30 pty. That is one frame, with no keys pressed.
2. **Opus review.** A Python pty at 80×24 ran Enter, Esc and q, with exit 0. The first frame took 5.03 s when the pty did not answer `ESC]11;?` (R2).
3. **This audit, `script -q`.** I ran:
   ```
   (sleep 1.5; printf j; sleep .5; printf '\r'; sleep .7; printf '\x1b'; sleep .7; printf q) |
     timeout 15 script -q -e -c "stty cols 80 rows 24; TERM=xterm-256color $S/bin/cthulhu --root <audit>" $S/u10-pty.raw
   ```
   **Result: rc=124 (timeout).** The capture holds the first frame only: alt-screen `ESC[?1049h` was entered and never left. The keys from a piped stdin did not reach Bubble Tea, and `q` never quit. This journey **failed under `script -q`**.
4. **This audit, Python pty** (`$S/scripts/drive.py`). It sets `TIOCSWINSZ` 24×80 and answers `ESC[6n` and `ESC]11;?`. Keys: `j j Tab Enter Esc r q`.
   - Exit 0, with `1049h` then `1049l`.
   - After `Enter` the screen shows `· VERIFICATION EVIDENCE DOSSIER` / `Evidence [?] unknown (.orq/recibos.jsonl + .orq/slices/*.json#recibo)`.
   - Capture: `$S/u10-pty80.raw`.
5. **Width.** `cthulhu --once --width 80 --height 24` on the audit worktree gives 24 lines, every one exactly 80 cells (`$S/u10-once80.out`). With hostile data (U08), lines 1, 9 and 22 break the invariant.

Not covered anywhere:
- A human looking at the screen (Opus R4).
- The workstream dossier with real tasks.
- Heights below 24 with a refresh error (Opus finding 1).
- A Herdr pane.

**Status.** PARTIAL.

**Risk.** Interactive behaviour is proven only by an automated pty that answers terminal queries. A terminal that does not answer them gets a 5 s blank start.

**Minimal corrective action.** **Ticket 01, close step:** the "one screenshot taken by a person or an honest 'not run'" already required by `skills/cthulhu/ceremonies.md:82`. Commit `$S/scripts/drive.py`-style pty journeys as a test only post-V1.

---

## Verification

### V01 · Why `verify-cthulhu` v1 did not include every mandatory check of `make ci`

**Current implementation.**
- **v1** (`$C/.agents/skills/verify-cthulhu/SKILL.md:11`, added inside the candidate by commit `c50c59c`):
  ```
  cd harness && go build ./... && go vet ./... && go test ./internal/missioncontrol/ ./cmd/cthulhu/ ./internal/
  ```
- **`make ci`** (`Makefile:57-73`) runs: `lint` (staticcheck 2025.1.1 on `gate`, `slice`), a candidate build in a clone, `gofmt -l harness`, `go vet ./...`, `go test -race ./...` (all packages), `validacion/e2e-v05.sh`, and `validacion/aislamiento.sh`.

**Evidence.**
- v1 omits lint, gofmt, `-race`, every package except three, e2e and aislamiento.
- The rule that produced it is `skills/cthulhu/ceremonies.md:81`: "the first verify skill may be one command, e.g. `go test` of the touched packages". It was written per product with no reference to the repo's `ci` target, and the builder committed it on its own branch.

**Status.** FAILED.

**Risk.** A receipt PASS that CI contradicts. That is exactly what happened on c50c59c (V02).

**Minimal corrective action.**
- **Ticket 02** (deliver refuses without green checks, FR7).
- Edit `ceremonies.md:81` so that, when the repo has a CI entry point (`make ci`, a workflow), the first verify skill **is** that entry point. That is a docs change in the same PR as ticket 02, or a separate docs commit.

### V02 · Why c50c59c passed locally but failed on GitHub

**Evidence.**

```
$ cd $C && gofmt -l harness
harness/internal/missioncontrol/model.go          (struct literal alignment, model.go:484-488; `gofmt -d`)
$ gh run view 47226860827 --log-failed   (headSha c50c59c596c3…)
== gofmt
harness/internal/missioncontrol/model.go
gofmt: the files above need formatting
make: *** [Makefile:60: ci] Error 1
$ cd $C && make ci          ($S/v02-makeci-clone.txt)
candidate: … revision=c50c59c… modified=true
== gofmt
harness/internal/missioncontrol/model.go … rc=2
```

- `gofmt -l` exits 0 even when it lists files. Only the Makefile's `[ -n "$fmt" ]` makes it fail.
- v1 never ran it.
- **CI stopped at gofmt**, so `go vet`, `go test -race ./...`, e2e and aislamiento **never ran on GitHub for c50c59c**.
- With `model.go` gofmt-fixed, a scratch clone (`$S/ci-fmt`) ran the rest of `make ci` locally: **rc=0** (`$S/v02-makeci-gofmtfixed.txt`). The steps were gofmt clean, go vet, `go test -race`, e2e-v05 (S-01…S-30 and higiene) and aislamiento "14 pasan, 0 fallan, 0 pendientes". The candidate line reads `modified=true` because of the gofmt edit. So the only CI defect on c50c59c is the formatting, but that green result is local and on a modified tree, not on the SHA.

**Status.** FAILED.

**Risk.** The local PASS and the remote FAIL tested different checks on the same SHA. Every CI step after gofmt is unproven on this SHA remotely.

**Minimal corrective action.** **Ticket 01, fix brief 3:** run `gofmt -w` and re-run `make ci`. The process fix is V03.

### V03 · Keeping local verification and CI from diverging

**Current implementation.**
- **v2** of the skill is `make ci`, the same command as `.github/workflows/ci.yml` ("run: make ci"). But v2 is an **uncommitted** edit: `git status` in `../cthulhu-c-experience` shows ` M .agents/skills/verify-cthulhu/SKILL.md`. `harness-v2` has no verify skill at all (`git show harness-v2:.agents/skills/verify-cthulhu/SKILL.md` → `fatal: … does not exist`).
- Two more verifiers still diverge:
  - `scripts/verificar-entrega.sh`: build, vet, `go test -count=1 ./...` in a box, and 0 matches for `gofmt|staticcheck|-race`.
  - `make rapido`: gofmt, vet and test on the changed packages, without `-race`.
- `ceremonies.md:81` still recommends a one-command skill.

**Evidence.** The commands above. `ci.yml` installs bwrap and staticcheck, then runs `make ci`.

**Status.** PARTIAL.

**Risk.** The next product, or the next skill regeneration by `create-verification-skill`, can reintroduce a subset command. Nothing checks that the skill and CI are equal.

**Minimal corrective action.**
- **Ticket 02:** `orq2 deliver --merge` already requires green checks. Add to FR7 that the receipt's verify command must equal the CI entry point, refusing otherwise. Alternatively, a one-line test in `validacion/` that greps the skill for `make ci`.
- Commit v2 on `harness-v2`, not on a feature branch.
- Make `verificar-entrega.sh` call the `gofmt` and `-race` steps, or document it as a subset.

### V04 · Does the evidence prove the exact code was tested?

**Current implementation and evidence.**

- **Receipt** (`~/cthulhu-evidence/cthulhu/01/receipt-c50c59c.md`):
  - It is builder-written prose that names `c50c59c…` and pastes 3 `ok` lines.
  - It has no output hash, no tree hash and no `git status`.
  - The run was in the builder's worktree (`.cthulhu/builder-verify.txt`), whose cleanliness is not recorded.
  - Today that worktree has an uncommitted edit (V03), and a new builder run (fix 3) is writing into it.
- **Clean-clone exam:**
  - `exam.sh` and `contract.md` hashes match: `sha256sum` gives `d0f37c62…` and `1b8096bd…`, equal to `exam.sha256` and `contract.sha256`.
  - But `exam-c50c59c.txt` holds only the 9 values. It does not record the SHA tested, the exam hash, the command or a timestamp, so the SHA binding is only the filename.
  - The exam has no gofmt or `-race` step, and its A4 uses benign data (U08).
- **The "clean" clone is not clean.** The Grok reviewer wrote `grok-run.log` into `$C` (`ls -la $C/grok-run.log`, 18:51). `make ci` there builds the candidate as `revision=c50c59c… modified=true`.
- **`make ci` binding.** `Makefile:62-66` clones only to build the `orq` candidate with VCS stamping. `gofmt`, `go vet` and `go test -race` run in the **current working tree** (`cd harness`, `Makefile:67-69`), including untracked and modified files. Exact-SHA testing therefore holds only on GitHub (a fresh `actions/checkout`), or locally when `git status` is empty. `make ci` does not refuse a dirty tree.

**Status.** PARTIAL.

**Risk.** A local PASS can describe a working tree, not a commit. The only exact-SHA run, GitHub run 47226860827, stopped at gofmt.

**Minimal corrective action.** **Ticket 02.**
- FR7 should require the exam file to name the SHA in its content, not only its name. For example, `exam.sh` prints `sha=$(git -C "$1" rev-parse HEAD)` and `exam_sha256=` as its first lines.
- The receipt should include `git status --porcelain` (empty) and the `candidate: … modified=false` line from `make ci`.
- `make ci` should fail when `modified=true`, or print it as the first line.

### V05 · Who can modify the exam, the contract and the receipt?

**Evidence.**

```
$ stat -c '%U:%G %a %n' ~/cthulhu-evidence/exam/cthulhu-01/* ~/cthulhu-evidence/cthulhu/01/*
miguel:miguel 644 …/contract.md   contract.sha256   exam-c50c59c.txt   exam.sha256   red-on-parent-80ba140.txt
miguel:miguel 755 …/exam.sh
miguel:miguel 644 …/receipt-c50c59c.md   review-c50c59c.md   review-grok-c50c59c.md
$ id → uid=1000(miguel) …
```

- Everything is owned by the one Unix user that also runs the Orchestrator, Atena, the reviewers and the builder.
- Each hash file sits next to the file it protects, so whoever can edit `exam.sh` can rewrite `exam.sha256`.
- The builder `codex exec` runs as `miguel` with `sandbox: danger-full-access`:
  - `.cthulhu/codex-fix2.log:8` (the run that produced c50c59c) shows it.
  - `~/.codex/config.toml:8` sets `sandbox_mode = "danger-full-access"`.
- Only the agy box hides `~/cthulhu-evidence` (`ceremonies.md:66`). Codex and Claude builders run "outside the box… as the Owner's user" (`ceremonies.md:67`).
- The current fix-3 process passes `-s workspace-write` with `writable_roots` including `…/cthulhu-orchestrator/.git`. Its log header also reads `sandbox: danger-full-access` (`codex-fix3.log:8`), so the override's effect is not confirmed.

**Status.** FAILED.

**Risk.** The integrity of the exam, contract and receipt rests on agent good behaviour, not on permissions. A builder with full access can edit the exam and its hash together.

**Minimal corrective action.**
- **Ticket 02:** `deliver` should compare `exam.sha256` and `contract.sha256` against values recorded in the `harness-v2` commit that approved the ticket (git history is harder to rewrite unnoticed than a sibling file).
- **Post-V1:** a second Unix user or read-only bind for `~/cthulhu-evidence`, and a box profile for Codex (`ceremonies.md:67` "Known limit").

### V06 · Reviewer independence beyond another vendor

**Current implementation.**
- The rule is only "a reviewer of another vendor than the builder" (`ceremonies.md:92`).
- Builder: Codex (OpenAI). Reviewer: Claude Opus. The Orchestrator and Atena are also Claude.

**Evidence.**
- **Same user, same filesystem.** The review is also copied into the builder's workspace (`diff` of `.cthulhu/review-opus-c50c59c.md` with `~/cthulhu-evidence/cthulhu/01/review-c50c59c.md` gives identical files). The builder reads the review, which is intended for fix briefs.
- **Not read-only in practice.** The Grok reviewer wrote `grok-run.log` into the exam clone (V04).
- **Substance check (positive).** The Opus review is independent in substance:
  - It re-ran the hashed exam.
  - It ran probes at grids of sizes, `mutar` (90 mutants), `deadcode` and `gocyclo`.
  - It rejected with 4 blockers.
- **What it missed.** It did not run `make ci` or `gofmt` (its command list ends without either), and it missed U08.
- **The adversarial reviewer returned nothing.** `review-grok-c50c59c.md`: "timed out after 1800 s (exit 124) without writing findings".

**Status.** PARTIAL.

**Risk.** Independence is about who wrote the code, not about access or method. Two reviewers can share the same blind spot, here CI parity and hostile text, because neither checklist names it.

**Minimal corrective action.**
- **Ticket 02:** require the review file to name the SHA and include the `make ci` tail.
- **Post-V1:** run reviewers in a read-only copy (`chmod -R a-w` as already done for `tickets/` in `ceremonies.md:87`), and add a "hostile input" line to `criteria/frontend-ux.md` and `criteria/quality-testing.md`.

### V07 · Tests that induce regressions and verify they are detected

**Evidence.**
- **cf99d61 (red commit).** `git show cf99d61` plants six one-line regressions in the code:
  - `if false && p.inFlight` (`main.go`)
  - `msg.Seq == m.appliedSeq` (`model.go`)
  - `m.sheetScroll += 0`
  - `feedTail = m.lastErr.Error()`
  - `none`→`unknown` (evidence dossier)
  - `[✓] D·Doc&Demo` (strip)

  c50c59c restores them. In the clone today, `go test -count=1 ./internal/missioncontrol/ ./cmd/cthulhu/` gives `ok … ok`. This proves sensitivity for 6 tests. It is not red-first, because `fbedded` had already implemented the behaviour (Opus N3). The planted in-flight regression is on the `r` path (`main.go:76`), not the tick path (`main.go:72`), whose mutant survived (Opus finding 4a).
- **red-on-parent** (`exam/cthulhu-01/red-on-parent-80ba140.txt`) is red only because `cmd/cthulhu` and `internal/missioncontrol` do not exist yet ("directory not found", "No such file or directory"). It shows the exam is not trivially green. It does not show any single check detects a regression.
- **Mutation.** `harness/tools/mutar` exists as `make mutation`, "Not part of ci" (`Makefile:44-47`), and targets only `gate` and `slice`. The Opus run on the ticket's TUI targets gave **90 mutants · 43 killed · 47 lived**. The receipt carries no mutation report.

**Status.** PARTIAL.

**Risk.** Planted regressions prove the tests catch exactly the planted line. The 47 survivors show that cursor bounds, the tick in-flight path and selection restore are unguarded.

**Minimal corrective action.**
- **Ticket 01, fix brief 3:** kill the non-equivalent survivors (Opus finding 4) and paste the `mutar` last line into the receipt.
- **Post-V1:** a `make mutation` budget in CI for the TUI targets.

### V08 · Checks run outside the sandbox, and why

**Evidence.**

| Check | Where it ran | Why |
|---|---|---|
| Builder verify (receipt) | Codex in worktree `cthulhu-c-experience`, `sandbox: danger-full-access` (`codex-fix2.log:8`) | No box profile for Codex (`ceremonies.md:67`); `orq2 builder profile` supports only agy |
| Exam `exam-c50c59c.txt` | Not recorded. The file has no header. `ceremonies.md:89` prescribes `orq2 builder run --clone …` (bwrap). The Opus review re-ran it on the host ("I re-ran the hashed `exam.sh`") | The exam needs `go build`; the review needed host tools |
| Opus review probes, `mutar`, `deadcode`, `gocyclo` | Host, scratch copy | Reviewer has no box |
| Grok review | Host, inside the exam clone (wrote `grok-run.log`) | — |
| GitHub CI | `ubuntu-latest`, bwrap installed, `apparmor_restrict_unprivileged_userns=0` | — |
| This audit | Host, user `miguel`, scratch dirs | Measurements need `/proc`, Herdr and ptys |

**Status.** PARTIAL.

**Risk.** The only boxed path (agy) is not the builder in use. Whether the exam of record ran boxed cannot be shown from its output.

**Minimal corrective action.**
- **Ticket 02:** the exam file records `box=bwrap|host` and the command (with V04).
- **Post-V1:** a Codex box profile.

### V09 · Results omitted, skipped or not run

**Evidence.**
- **`t.Skip` sites in the suite** (`grep -rn 't\.Skip\|testing\.Short()' --include='*_test.go'`):
  - `internal/verificar_test.go:226,230`: tool not on PATH; `ORQ_SIN_BWRAP=1`.
  - `internal/slice/slice_test.go:773`: **unconditional** "blocked until B6 (worker inside the box)".
  - `internal/terminal/herdr/live_test.go:14`: "solo con herdr vivo".
  - `internal/cli/builder_test.go:46` and `internal/cli/corpus_cajas_test.go:17,75`: `ORQ_SIN_BWRAP=1`.
  - `internal/app/update_test.go:16,26`: no account home; no pinned Go.
  - `internal/sandbox/sandbox_test.go:225`: `ORQ_SIN_BWRAP=1`.
  - `internal/panel/leer_test.go:119`: `-short`.
- **Skips observed** in a full `go test -count=1 -v ./...` on the clone, with make-ci-style isolated env (`$S/v09-gotest-v.txt`): exit 0, 31 packages `ok`, and exactly **2 skips**:
  - `TestPrepararDeps` (`slice_test.go:773`, unconditional, "blocked until B6").
  - `TestLiveTabSplitClose` (`herdr/live_test.go:14`, "solo con herdr vivo").

  The bwrap-gated tests ran, because bwrap is present and `ORQ_SIN_BWRAP` is unset.
- **gates.md NOT RUN:**
  - R02 adaptive routing
  - R06 context selection
  - R11 recovery
  - R14 learning loop
- **gates.md not PASS:**
  - PARTIAL: R03, R04, R05, R10, R12, R13.
  - IN PROGRESS: R07.
  - Gate base is `dff74bf`, not the candidate.
- **Omitted for c50c59c:**
  - GitHub vet, `-race`, e2e and aislamiento (V02).
  - Grok findings (timeout).
  - The mutation report in the receipt.
  - A human screenshot (R4).
  - The receipt's referenced `builder-exam-before/after.txt` and `.cthulhu/red.txt` live only in the builder worktree, which is not evidence storage.

**Status.** PARTIAL.

**Risk.** An unconditional skip (`slice_test.go:773`) and env-gated skips read as `ok` at package level. None of the receipts lists skips.

**Minimal corrective action.**
- **Ticket 02:** the receipt or `deliver` greps `--- SKIP` from `go test -v` and lists them.
- **Post-V1:** turn the unconditional skip into a tracked backlog item.

### V10 · Does the clean install run the final binaries?

**Current implementation.**
- `scripts/install-cthulhu.sh:54-61` builds `$BIN/orq2` (`make install2`) and checks `"$BIN/orq2" version`. It then compares `command -v orq2` with `$BIN/orq2` and reports a `GAP` when they differ.
- The skills and ceremonies call bare `orq2` (e.g. `ceremonies.md:21,64,89`), so PATH order decides which binary every later step runs.

**Evidence.**
- `R01-clean-clone-default-path.txt`: the fresh binary is `…/r01-bin/orq2 revision=dff74bf… modified=false`, but `GAP orq2 on PATH is '/home/miguel/bin/orq2'`, exit 2. With the PATH prefix: exit 0, "Cthulhu V1 ready" (`R01-clean-clone.txt`).
- Today `which -a orq2` gives `/home/miguel/bin/orq2` only, and `~/bin/orq2 version` gives `2.0.0-pilot revision=dff74bff… modified=false`. That is the `harness-v2` approval commit, not `07403a0` or the candidate.
- The installer also relinks the global skill to whichever clone ran it (`gates.md:8`; `readlink ~/.claude-alt/skills/cthulhu` gives `…/cthulhu-orchestrator/skills/cthulhu`, restored by hand). That is ticket 05.
- **The installer does not build or install the Mission Control binary at all:** `grep -rn cmd/cthulhu Makefile scripts/` finds no match in either tree.

**Status.** PARTIAL.

**Risk.** The installer detects shadowing loudly, which is good. But a passing install with a stale `~/bin/orq2` ahead on PATH is possible whenever `BIN` is the default, and `cthulhu` (the TUI) is never installed by `make cthulhu`.

**Minimal corrective action.**
- **Ticket 05:** skill link.
- **Ticket 01, close step:** add a `cthulhu` build to `install2` or `make cthulhu`, or mark it as `go run`-only in `CTHULHU.md`.
- **Post-V1:** have the skills call `$CTHULHU_BIN/orq2` or check `orq2 version` against the clone's `git rev-parse HEAD`.

---

## Root causes (at most 6)

1. **Display layer trusts its inputs** (U08). There is no control-character sanitising between `.orq`/`tickets` text and the terminal, in both the TUI and the `harness-v2` text panel. The exam proves FR3 only on benign data. → **Ticket 01, fix brief 3.**
2. **Mission Control models the legacy process, not V1** (U01, U02, U04, U07). Tickets, receipts, exams, PRs, merges and headless builders are not read. The TUI does not render tickets at all. → **Ticket 03** for sources. A TUI section for tickets and the PR, review and integrated states → **post-V1** (ticket 03 excludes TUI changes and `gh`).
3. **Status and evidence are shown as recorded, never re-validated** (U03, U05, U06). There is no `--ready` recomputation, no tip-versus-receipt comparison, no SHA validation, no snapshot age and no partial flag. → **Ticket 03** (add `Listo()` and tip match as FRs). Age and partial flags → **post-V1**.
4. **Verification is defined per agent, not from the repo's CI entry point** (V01, V02, V03). Skill v1 was a subset, `verificar-entrega.sh` is a different subset, and v2 is uncommitted. → **Ticket 02** (deliver checks the receipt's command equals `make ci`) plus a `ceremonies.md:81` docs fix.
5. **Evidence is bound to a SHA by filename and prose, not by content** (V04, V08, V09). The exam output lacks SHA, hash, box and skips. `make ci` tests the working tree. The "clean" clone was written to by a reviewer. → **Ticket 02** (FR3 and FR7 extended).
6. **One Unix user with full access for every role** (V05, V06, V10). Builder, reviewers, orchestrator and evidence share `miguel`. Hashes sit beside the files they guard. Codex has no box, and PATH decides which `orq2` runs. → Hash anchoring in git → **ticket 02**; skill link → **ticket 05**; separate user or box → **post-V1**.
