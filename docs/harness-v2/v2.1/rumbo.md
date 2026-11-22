# orq2 direction after the pause (synthesis, 2026-11-21)

> **Status and order live only in `docs/harness-v2/v2.1/roadmap.md` (section 0, Register).** Source for the restart direction and D30-D41 (references, opinions and evidence). New evidence may be appended.

Sources: one-pass reviews by Fable and Astra (`~/cthulhu-evidence/2026-11-21/rumbo/fable.md`, `astra.md`) of the
Owner's vision D14–D29 (`owner-vision-gaps.md`). Status: paused for token budget; this is the restart map.

## Core value (both agree)
Each request gets only the ceremony its size and risk deserve; the Owner chooses how far he participates; every
result comes with proof; what one request teaches (environment, index, rules) makes the next one cheaper.

## Agreed architecture
- **Build the new layer as Claude Code skills, not Go.** Conversation, router and product stages are text and
  criteria; the Go harness keeps what text cannot guarantee: sealed exam, zones, receipts, journal.
- **Experience (D14, D15, D16, D27, D29):** a `/cthulhu` entry with the ASCII octopus; a script reports configured
  and active models, machine capacity (`internal/sysinfo`), and quota when the status line provides it (Claude Code's
  status line receives model and, when available, usage and reset; otherwise "unknown" and ask the Owner). The Owner
  sets importance, time, finish level, autonomy and frontend criteria, per project and per request.
- **Router first.** Reuse the existing route guide (`harness/internal/cli/orqskills/orq-ruta/SKILL.md`: fix needs
  five conditions; uncertain → one question → slice). Add routes: question (0 new sessions), explore/decide only,
  design change, new product, and **small-but-risky** (payments, data, irreversible) which gets a separate reviewer
  regardless of file count. Routes only go up, never down by themselves; going up shows the cost first.
- **Product stages only on the product route:** one page each — product sheet, two options with trade-offs,
  reference repos (`gh search repos`, skills.sh: author, stars, maintenance, licence, tests, reusable pattern),
  inventory of existing art (which version the Owner approved), module boundaries and data ownership, flows or
  wireframes only when there are new steps or a visual choice, the minimum validated skills per stack. The Owner can
  stop at any stage with a decision; that counts as success.
- **Living context (D13, D23, D24):** one row per capability/component (entry files, test that proves it, service it
  calls, approved design link, last story, revision checked) plus a per-folder environment profile with one line per
  test class (unit, integration, e2e, multi-service: command, prerequisites, success signal). Preflight runs it on
  the base revision; at close the changed files mark their rows for review. Graphify on demand for large work only.
  Not built: vector DB, separate graph DB, per-file model-written tags, full regeneration per turn.
- **Learning loop (D26):** reuse `orq2 aprender` (lessons with confidence) and `skill eval`. A miss caught by the
  reviewer, exam or Owner becomes a candidate lesson with evidence; it becomes a rule only with Owner approval;
  prefer turning it into an automatic check; cap rules per role; prune rules that prevent nothing.
- **Metrics (D28):** add to the journal: proposed and effective route, reason, model, duration, who decided, who
  relayed. Close shows phase times, attempts by cause, interventions, and cost when measured.

## Where they differ, and the call
| Topic | Fable | Astra | Call |
|---|---|---|---|
| Short fix | 1 worker, no Atena/card/red test | agreed example + red test + receipt, Haiku | **Astra:** keep example + red test (it is the proof), drop card/plan/debate/demo |
| Agents for small routes | subagents inside the session | separate sessions for independence | **subagents for question/fix; separate reviewer only on risky routes** |
| First step | build `/cthulhu` skill | rehearse the router on paper with 4 requests | **Astra's order:** paper rehearsal → welcome skill → one real index row → product rehearsal, then harness work |
| Lean plan items 2 (re-seal) and 5 (session lease) | postpone | keep before unattended runs | **postpone until the Owner wants unattended runs** (both compatible) |
| Token estimates | 0.2–2 M per step | 1–45 thousand per step | Astra's are too low for any agent session; Fable's are closer. Measure on step 1 and recalibrate |

## Restart order (cheapest first; stop after any step)
1. Paper rehearsal of the router on 4 requests (a question, a label fix, a payment change, a new product). Haiku.
2. `/cthulhu` welcome skill: octopus, models/quota/capacity report, 5 choices saved to config. Sonnet.
3. One real index row + its environment/test profile; a fresh agent finds file, design and command alone. Haiku.
4. Product rehearsal on one pending Real State decision: two patterns from reference repos, the approved art,
   one validated skill; the Owner decides before anything is built. Sonnet + Haiku.
5. Lean plan 1, 3 (trimmed), 4, 6: honest attempts, preflight, approve chains dispatch, worker runs all checks. Sonnet.
6. One real fix end to end with metrics; compare with S-02.

## Reference: Google Cloud "Choose a design pattern for your agentic AI system" (read 2026-11-21)
Mapping to orq2, and what we take:
| Pattern | In orq2 today | Take |
|---|---|---|
| Single agent (start here) | question and fix routes | confirms: small requests stay single-agent, no team |
| Coordinator / hierarchical decomposition | Atena → Orchestrator → Planner → workers | keep only on feature and product routes (cost and latency grow with each level) |
| Parallel | workers by independent zone | keep; the gather step is the merge + sealed exam |
| Review and critique | independent reviewer, sealed exam | keep; cap revision loops |
| Loop / iterative refinement | repair attempts (max 3) | every loop needs an explicit exit (count, time, quality); add to the router a cap per route |
| Swarm (all-to-all debate) | the Astra/Fable debate rounds | avoid by default: most costly, risk of not converging; one-pass reviews instead |
| Human in the loop | card approval, close | becomes the autonomy setting (D16): which checkpoints pause |
Router criteria to add (from the guide's requirement questions): task open-ended or fixed steps; latency vs
thoroughness; inference budget; human involvement for high-stakes or subjective decisions. Context engineering terms
for D23/D24: isolate context per agent, persist across steps, compress. Security note for D1: per-agent identity and
least privilege. Not adopted: ADK and Google Cloud services (orq2 runs on Claude Code).

## Expert agents as tools (Owner question, 2026-11-21) — D30
Yes, with a rule: **skill = knowledge loaded into the agent that builds** (cheap, shares context: "how to build
with Angular/TypeScript/Supabase"); **agent-as-tool = a separate expert with its own short context, called for an
independent judgment or for research that would bloat the caller's context.**
- Start with at most 4, each a Claude Code subagent file with model, tools and a checklist:
  security/auth (any route, middleware, token, RLS), data/migrations (schema, constraints, races), frontend
  taste/accessibility (screens, mobile, consistency with approved art), reference-repo scout (search, compare, Haiku).
- Called by the router from signals (files or zones touched, route, risk), never on every request.
- Each returns a short verdict with evidence; only a High blocks. Its checklist grows from misses (D26).
- Kept only if it catches something real within N stories; otherwise removed (avoid agent sprawl and token cost).
Evidence it pays: in S-02 the missing session check on `/api/properties` was found by chance by the Orchestrator;
a security expert triggered by "new API route" makes that routine.

## Reference: "software factory that doesn't produce AI slop" (Antigravity talk, read 2026-11-21) — D31
Confirms: factory lines as markdown subagents invoked by the main agent from an ambiguous request (= router + D30);
isolated context windows in parallel to avoid compaction; the human as floor manager who can stop, steer or
message a worker; a `/learn` step that refines workers after each run (= D26); a final report of how each
subagent and skill performed (= proof page + `orq2 skill eval`).
New for orq2:
- **Project policy file** read by every agent: support targets (browser/runtime versions), quality bar, finish level
  (= D27 made concrete, one short file).
- **Read-only tools for reviewers and auditors** by definition, not by instruction (fixes E16).
- **Maintenance line ("trailing edge")**: remove dead code, polyfills and deprecated APIs, report dependency and
  code freshness from git history (feeds the index revision dates of D24). Less code = less for agents to read and
  review. Run on demand; scheduled runs only when tokens allow (recurring cost).
Not adopted: Antigravity/Gemini tooling.

## Reference: Zach Lloyd (Warp), two talks on self-improving software factories (read 2026-11-21) — D32
Definition worth keeping: **a code-defined, closed-loop system for continuously measuring and improving coding
agents.** Confirms: spec-driven work plus user-level verification evidence to cut review burden (= card + sealed
exam + screenshots); models and harnesses as swappable choices (orq2 already sets agent and model per role);
self-improvement proposed by agents as a change to the factory definition (= D26, with Owner approval).
New for orq2, in order of value for a solo Owner with a tight token budget:
1. **Factory as code:** one versioned folder that defines the factory — roles and their model, routes, skills per
   stack, expert agents (D30), policies (D31), checks. Today it is spread over `.orq/config.json`, global skills and
   the Go defaults. Gains: rollback, compare two configurations, agents propose a diff to it.
2. **Record every run** (conversation pointer, artifacts, screenshots, receipts, route, model, duration) somewhere
   durable, not in git-excluded `.orq/`. It is the raw material for scorers and benchmarks (closes the proof gap).
3. **Scorers (online evals):** after each story a cheap judge (Haiku) scores the run on named failure modes —
   redundant tests, out-of-scope files, unverified claims, environment loops. Turns the hand-made ledger
   (`orq2-defects.md`) into automatic detection; patterns that repeat feed D26.
4. **Benchmarks on our own stories:** S-01 and S-02 become replayable tasks to compare models/configurations on
   cost vs quality (e.g. are Sonnet workers enough for medium tasks?). Valuable but spends tokens: only when spare.
5. **Metrics:** cycle time, human interactions per story, cost per story and share spent on verification.
Not adopted now: cloud sandboxes, team-wide live view, Slack/Linear intake, AI-sovereignty infra — the speaker
himself says this is overkill below ~10 engineers.

## Reference: Lauren Tan (Poteto) with Matt Pocock, live, 2026-10-02 (read 2026-11-21) — D33
Confirms: trust is climbed with verification plus environment, not granted; "context, not control"; the engineer's
new job is the kitchen (skills, tools, constraints); domain expertise and precise words are the bottleneck (a
compressed word like "tautological tests" carries intent; grilling draws those words out).
New or sharper for orq2:
1. **A verification skill per project, with hands and eyes:** the agent runs the app and uses it like a user
   (clicks, traces, screenshots), and the deterministic parts live in a small script/CLI inside the skill so every
   agent reuses it instead of "rebuilding the world each time" — exactly the S-02 environment loops (D23).
2. **Every repeated agent mistake becomes a constraint in the environment** (lint rule, type, directory
   convention, registry) so it is impossible, not remembered. Conventional structure ("one feature, one directory")
   doubles as the index of D24.
3. **Mine past transcripts for interventions:** each time the Owner (or the filter) had to correct an agent is a
   candidate skill or lint rule. Cheap first step for D26: one Haiku pass over today's sessions.
4. **Autonomy by door type:** two-way doors (revertible, verifiable) can merge on autopilot and be reviewed by
   sampling after landing; one-way doors (data loss, payments, irreversible) keep a human gate. This is how D16's
   autonomy level should be decided, per change, not only per project.
5. **A buffer before fixing:** scanners append findings to a queue; a coordinator (or the Owner) looks for patterns
   before spawning fixes, so the root cause is fixed once (same idea as D32 scorers + ledger).
6. **Skills shrink to workflow:** with current models, drop implementation detail from skills; keep steps.
Not now: outer-loop triggers from Slack/X/email and 24/7 self-merging — need earned trust and spare tokens.

## Reference: AI LABS video on Google's agent-distraction write-up (2026-11-17, read 2026-11-21) — D34
Second-hand source (sponsored channel, the skill itself is paywalled); figures are Google's as relayed [U until the
original post is read]: ~1 in 7 sessions met a stale code note; >4 of 5 agent follow-ups were unasked ("side
quests"); 41% chased already-fixed bugs, 57% fixed open bugs nobody asked for; side-quest sessions took +70% actions,
+77% tokens, >2× time. A stale CLAUDE.md beat the code ~9 of 10 times until a "code is the source of truth" rule.
This is the Owner's fear F2 (unasked work) and F4 (wrong text becomes truth), measured.
For orq2:
1. **Policy rules (E2 policy file + E3 worker contract):** code is the source of truth, report plan/code mismatch;
   leave alone anything not asked (orq2 zones already enforce files, the rule covers intent); a new request is
   checked against existing plans and conflicts are asked before building (D10); fresh session per task (orq2
   already does this for workers).
2. **Status on every plan item** (not started / in progress / done / dropped), so a dropped feature is not rebuilt.
   orq2 slices have states; the Owner docs (D-table, lean items) need the same tag.
3. **A `sweep` skill (cheap, report-only):** finds stale notes, plans, docs and memories; checks each against the
   current code and git history; an independent checker gets only the claims, not the suspicion (same as D2,
   read-only reviewers); disagreements with no proof are listed as conflicts for the Owner; approved items move to
   `archivo/`, and a hook blocks agents from reading the archive. Fits E6 (constraints over rules) and is the
   maintenance line of D31.
4. **Dogfood first:** our own v2.1 folder already has overlapping documents (decisions, gaps, rumbo, lean plan,
   definition) and the memory index has a conflict (Codex rule vs Astra sessions run with Owner permission). One
   sweep over `docs/harness-v2/` and the memory before resuming is the cheapest test.

## Third independent opinion: Grok 4.7 via Grok Build (Owner's SuperGrok subscription) — D35
Full report: `opinion-grok.md` (read-only pass, ~6 min). Four code claims spot-checked by the filter and confirmed:
`MaxFallos = 3` (slice.go:64) counts failed verifications, while `IntentosPorCausa` (metricas.go) is a separate
counter; the exam box runs `sin red` (caja.go:210, sandbox `Net` off by default); instinto lessons already print at
session start (proyecto.go `Lecciones`); `aprobar` only prints "launch the worker by hand" (tarjeta.go:111).
Changes it proposes to the definition (for the Owner to decide, none applied):
1. **E1 must run inside the exam box and reuse the check profile the exam already reads** (`config.Check`, per-folder,
   with an e2e check), not a second list inside a skill: otherwise green screenshots next to a red receipt (E06 again).
2. **E3 needs a classifier first:** a test that starts and fails for lack of network still burns a repair (only exit
   127 is exempt today). Chaining `aprobar` to dispatch is a separate change.
3. **E6:** `instinto` is already wired (text lessons); the missing step is turning a lesson into a check. One expert
   (security, only when the diff touches an API route); the taste expert waits for the proof page with art.
4. **E2 trim:** keep "only goes up", zero-session questions and the one-way door; leave the octopus and the 5
   questions out of this version; "small but risky" already routes to the full path.
5. **E5 drop** from this version (D17–D21 have no measured minutes in S-02).
6. **Closing criterion gap:** the stop line can be met with a reversible fix while E23–E25 (severity A) still break
   the feature path.
7. **Risk:** the "hands" agent inherits today's single Linux identity (employer `gh`/`gcloud`) — D1 is coupled to E1.
Its 2 M-token cut: only the check profile run in the box + environment failures outside the repair counter, proven
with the S-02 dashboard check offline and two screenshots of the same commit as the receipt.
Role for Grok: read-only reviewer and second reader of the sweep (D2, D34), before the build budget is spent, not
inside each story (the launcher is Claude-only; a second subscription's cost is unmeasured).

## D36 Herdr as the base, subscriptions as capacity, and what the community says (4 independent read-only reports)
Sources (Spanish, in `reviews-herdr/`): `grok-x-community.md` (X + web, anchored to F1–F5), `grok-herdr.md` (feature
audit), `grok-herdr-x.md` (practitioners, subscriptions, ToS), `astra-herdr.md` (adversarial architecture). Filter
spot-checks against code and `herdr agent prompt --help`: CONFIRMED `Avisar` has no `--wait` (herdr.go:156-159) and
marks delivered on exit 0; `Estado` treats any successful `agent get` as alive (herdr.go:162-173); `--wait` needs
`working` or `blocked` within 5 s or returns `agent_prompt_stalled`. NOT verified: that a blocked trust dialog makes
`Arrancar` close the pane (E05) — the code shows the ambiguous-error path leaves the pane open.
Agreement across the four reports:
1. **Herdr already provides most of the "supervisor".** Confirmed delivery (`agent prompt --wait`), agent state
   (`agent_status`), existence (`agent get`), workspace-scoped inventory (`pane list --workspace`), toast
   (`notification show`), root pane returned by `tab create`. The cheap fix is the adapter: wait for acknowledgement,
   read state before sending, scope listings, drop the second `pane list`, cap names at 32 chars, vary split
   direction (~2–4 h, ~0.2–0.4 M tokens [U, Astra]). A long-running Go supervisor is only justified for unattended runs.
2. **Keep outside Herdr:** message id, attempt, ack, permissions, exam and receipt (Herdr is young: v0.9.5, one declared
   maintainer in Aug 2026; the `orca` adapter is the exit). Pin the validated version.
3. **Do not build a second multiplexer or a TUI that duplicates Herdr's panes** (Claude Squad, workmux and similar add
   nothing Herdr + git lacks). The Cthulhu identity can live in the `/cthulhu` skill and status line first.
4. **Subscriptions are capacity, not a pool to proxy.** One login per vendor, official binary, the Owner's own account
   (permitted); no proxying others' requests, no stored tokens (prohibited); a second personal seat is not addressed
   by the terms read. Quota is READ, never computed: `/usage` (Claude), `/status` (Codex), Settings → Usage (Grok);
   absent or stale = "unknown". Changing model does not save the Claude weekly cap. Max 2 writers, one copy each.
5. **Roles:** Claude builds; Codex/Astra for high-risk plan review and as a different-failure fallback; Grok as
   read-only second reader (receives the claim without the previous conclusion). Experts are short calls with a
   checklist, not idle panes (idle sub-agents re-pay context).
6. **Conventions:** one workspace per repo, one tab per slice, the dispatcher closes panes in the same turn as close;
   Grok `idle` does not prove background work stopped; Herdr does not measure RAM (ours does).
Community evidence relevant to F1–F5 (full table in `grok-x-community.md`; links not yet re-checked by the filter):
stale instructions beat code ~90% of the time and one precedence sentence flips it (Xu & Wu 2026-10-22); a "do not
cheat" prompt left reward hacking at 80% (METR), Claude cheats mostly by editing tests (ImpossibleBench) → the sealed
exam stands, and the worker clone should not carry the exam's git objects; unasked side quests cost +77% tokens
(Google); parallel writers are not adopted in production, a writer plus a clean-context read-only reviewer is
(Cognition, Cursor); multi-agent costs ~15× a chat (Anthropic); Claude Code now ships read-only Explore/Plan sub-agents,
turn caps and worktree isolation, so E6 is a product sub-agent, not Go.
Conflict to resolve: the orchestrator's `roadmap.md` (0294767) puts a long-running Go supervisor (stage 2) and a Go
terminal screen with a new dependency (stage 3) ahead of this evidence; see the debate round in `reviews-herdr/`.

## D37 Everything configurable, chosen at session start (Owner, 2026-11-21 night)
Owner: flat subscriptions (Claude 200 USD, Codex 200 USD, Grok Premium) are the capacity; "the idea is that everything
is configurable": at the start of a session one chooses, in an interface with good UX, maybe another terminal window.
What exists [V]: `orq2 config ver` with agent/model/effort per role and per worker difficulty, in user and project
layers; per-role `entorno` (`CLAUDE_CONFIG_DIR`, `CODEX_HOME`, paths only); `terminal = herdr | orca`. What blocks it
[V]: `ValidarKind` hard-codes "Codex is never used in any role" (config.go:193-197, Owner rule of 2026-11-18) and does
not know Grok. Older ideas this absorbs: N2 (models per role with visible criteria), N3 (several accounts), N4
(allow/block provider per role, cap per account), N5 (quota preflight), N7 (terminal choice), D15 (onboarding questions).
Filter's proposal (not reviewed by the experts):
1. **One config file stays the truth; the interface is only an editor of it.** Add an allow-list of providers per role
   (claude, codex, grok) replacing the hard-coded ban; the default keeps today's behaviour until the Owner changes it.
2. **Three saved profiles** chosen in one keystroke at session start: e.g. "ahorro" (cheapest model that passed each
   role), "equilibrado", "máxima calidad"; each records which subscription each role uses. The choice is one journal line.
3. **Quota is read, shown and never guessed:** per account, the window readings with their time; absent = "unknown".
4. **Interface in two steps:** first the `/cthulhu` entry asks the choice in the conversation (no Go, no download);
   then a Go configuration screen opened in its own Herdr tab (roles x provider/model, quota bars, profiles), which is
   the first Go screen that does not duplicate Herdr's panes. Library choice stays Owner decision 3 of section 7.
5. Writers stay limited: a provider being allowed for a role does not raise the cap of two writers.

## D38-D41 Validation against two architecture-fundamentals guides (Owner, 2026-11-21 night)
The Owner shared two study guides (FR/NFR, ADR, SLI/SLO and error budget, evals and gate, "the network lies", delivery
guarantees, retries with backoff and jitter, idempotency, deduplication, save-before-acknowledge, inbox/outbox/DLQ,
reconciliation, state machine with UNKNOWN, failure tests). The filter checked each concept against orq2 in two lanes:
**the factory** (orq2 itself: orchestrator and agents talking over Herdr is a distributed system with an unreliable
link) and **the products it builds** (Real State; S-02 is a booking calendar, the same domain as the guides' example).
Already right in the factory [V]: three outcomes for a send (alive / absent / unknown) and an unknown send is never
resent automatically (sesiones.go:174-183, orca.go:13-14); the message channel deduplicates by key under an exclusive
lock in the same step as the append (canal.go:33,70-125); journal, channel, slices and memory are append-only files
(O_APPEND); the attempt number works as a fencing token; one writer per slice; BLOQUEADO with its cause is the dead
letter. Gaps: D38 (no ADRs; decisions live in backlog rows and were edited), D39 (NFRs not written with how they are
measured), lean-5 (delivery today is at most once: exit 0 counts as delivered; and the rule "only one layer retries"
must be explicit once `--wait`, the watcher and `reintentar` coexist), D40 (no eval gate for skill, prompt or model
changes), D41 (the factory does not yet require failure design for one-way-door product features).
Not adopted: SLA and error-budget burn alerts (one owner, no contract); the closest analogue is the quota window and
the stop line.

## D37 addendum: no fixed rules, everything set at start from what each client has (Owner, 2026-11-21 night)
Principle: the factory adapts to each client's capacity; every limit is a **default** in one config file, the session
start (`/cthulhu`) proposes values from what it detects, the client confirms or edits, and each change is one journal
line. Fixed in code today [V `harness/internal`]: attempts per defect `MaxFallos = 3` and `MaxIntentos = 3`
(slice.go:64,67); slices per story `MaxSlicesDefecto = 4` (slice.go:271); team size `MaxEquipo = 4` (slice.go:550);
files per card `MaxArchivos = 25` (slice.go:609); exam timeout 600 s (reporte.go:137); max exam tests 200; max
screenshots 20; Herdr call/start timeouts 15 s / 120 s (herdr.go:20-21); question timeout 3 min (agente.go:64);
learning thresholds (instinto.go:22-30); the Codex ban (config.go:193-197). Already configurable [V]: RAM per agent,
RAM reserve, load cap (config.go:41-45), model and effort per role and per worker difficulty, max workers, state age.
Client profile fields (proposal): subscriptions and plan per vendor; quota reading per window with its time; machine
(RAM, cores, disk); terminal (herdr | orca); project importance; autonomy level (per door type); budget per stage as a
share of the quota window; verification depth (screenshot sizes, failure tests on/off by door type); experts enabled.
Derived from it: provider and model per role, number of parallel writers (from RAM and quota), retry and attempt caps,
stop-line thresholds, which checks run. Recommendation: the client may make any rule stricter or looser, but turning
off the sealed exam or the stop at one-way doors requires an explicit recorded decision, because they are the proof
the factory sells.
