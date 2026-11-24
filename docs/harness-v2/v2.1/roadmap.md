# orq2 / Cthulhu product roadmap (proposal, 2026-11-21)

Status: **PROPOSED, waiting for the Owner.** Project still paused; nothing here is started.
Written by the orchestrator (Fable, planning only) from the Owner's request of 2026-11-21 evening.
This file is the single entry point for "what next". It reorders, and does not replace, the sources:
`owner-decisions.md` (D1-D13), `owner-vision-gaps.md` (D14-D29), `rumbo.md` (D30-D41), `definicion-siguiente-version.md` (E1-E6), `lean-plan.md`,
`orq2-defects.md` (E01-E27). Where this file and a source disagree on order, this file wins once approved.

Marks: [M] measured today · [E] my estimate, not measured · [D] a decision the Owner must take.

## 0. Register: the single list of what, status and order

**This table is the only place where status and order are written** (agreed in a one-round debate between the
filter, Astra and Grok, 2026-11-21; `reviews-herdr/verdad-*.md`). Every other document is a source: it keeps the
reasoning and the evidence and carries a banner. PROPOSED until the Owner approves it; statuses below are proposals.

- **Status** (fixed list): `idea` (recorded, not decided) · `approved` (may be scheduled) · `deferred` (later, only
  with spare capacity) · `done` (links the proof) · `dropped`.
- **Order** is the row order inside each stage, top to bottom; "next" is the first `approved` row. Stages are those
  of section 5. The order of stages 2-3 and the budget wait for Owner decisions 1-3 (sections 7 and 8).
- **Ids:** D = Owner decision or idea · E01-E27 = measured defect (`orq2-defects.md`) · F1-F5 = fears (section 1 and
  `owner-decisions.md`) · `lean-N` = lean change (`lean-plan.md`). Retired as names, kept as aliases: deliverables
  E1-E6 (`definicion-siguiente-version.md`), ideas N1-N8 and Fable items (`backlog-next.md`), build steps "paso D1-D4"
  (closed, `d1-report.md` … `d4-report.md`). A D with parts carries status on the part (D32.2), not on the parent.
- **Writer:** the filter, when the Owner accepts, drops or reorders. The orchestrator's checkpoint in `plan.md` holds
  only phase, commit, versions and "next = first approved row". A new idea is one row here before any section elsewhere.
- D35 and D36 are opinions and evidence (`rumbo.md`), not work items.

| Id | Item (one line) | Status | Stage | Aliases | Source |
|---|---|---|---|---|---|
| D34 | Sweep of stale documents and memories, report only; the Owner approves what is archived | done (2026-11-24: `~/cthulhu-evidence/2026-11-24/sweep/`, 13 plans to `archivo/`) | 0 | — | rumbo.md D34 |
| D38 | ADRs for decisions that are expensive to revert, for the factory and for each product (context, decision, alternatives, consequences, review condition; never edited, superseded) | idea | 0 | — | rumbo.md D38 |
| D13 | Agents get full capability and one shared environment profile; the exam stays isolated | approved | 1 | D23, fable-1, lean-3, entregable E1 | owner-decisions.md |
| D33.1 | Project verification skill with a script, run with the exam's check profile inside the box, 2 screenshots | approved | 1 | entregable E1 | rumbo.md D33, opinion-grok.md |
| D39 | NFRs with metric, threshold and how measured: the factory's stop line and each product feature card | idea | 1 | D32.5 | rumbo.md D39 |
| lean-5 | Confirmed delivery (acknowledged by id) and session lease; adapter fixed on Herdr's native states | approved | 2 | E01, E02, D36.1 | lean-plan.md, rumbo.md D36 |
| D22 | Tell the human when something waits on him (in-terminal notice first; outside the terminal later) | approved | 2 | — | owner-vision-gaps.md |
| D7 | Fences against loops: attempts count only code defects; every loop has an exit | approved | 2 | lean-1, E07, entregable E3 | owner-decisions.md |
| lean-2 | One-step re-seal of the exam and zone | approved | 2 | E23-E25 | lean-plan.md |
| lean-4 | Approving a card dispatches the work | approved | 2 | E10 | lean-plan.md |
| lean-6 | Worker contract: run the full suite before delivering | approved | 2 | E13-E15 | lean-plan.md |
| D6 | Router: ceremony by size and risk; it only goes up; a question opens zero sessions | approved | 3 | D28, entregable E2 | owner-decisions.md |
| D10 | Re-ask when one word changes the scope; a new line in policy, skill or memory counts as a change | approved | 3 | — | owner-decisions.md, rumbo.md D36 |
| D16 | Autonomy chosen by door type: two-way doors may proceed, one-way doors stop at the Owner | approved | 3 | D33.4 | owner-vision-gaps.md |
| D27 | The user sets level and criteria in one short project policy file ("code is the source of truth") | approved | 3 | D31.1, D34.1 | owner-vision-gaps.md |
| D14 | Cthulhu identity: octopus and a clear "waiting on you" (skill and status line first; Go screen pending decision 2) | approved | 3 | D29, N1, N6 | owner-vision-gaps.md |
| D37 | No fixed rules: a client profile set at session start (subscriptions, quota, machine, importance, autonomy, budget) drives every limit; today's hard-coded values become defaults | idea | 3 | D15, N2, N3, N4, N5, N7 | rumbo.md D37 |
| D40 | Eval gate: a change of skill, prompt or model must pass a fixed case set before it is used | idea | 3 | D32.4 | rumbo.md D40 |
| D32.2 | Durable record of every run | approved | 4 | entregable E4 | rumbo.md D32 |
| D32.5 | Metrics per story: cycle time, human interventions, cost as share of quota window | approved | 4 | — | rumbo.md D32 |
| lean-7 | Proof page per story in git, built with no human step | approved | 4 | E27, entregable E4 | lean-plan.md |
| D3 | Reference first: reference repositories and capability map before building | approved | 5 | D8, D12, D19, entregable E5 | owner-decisions.md |
| D17 | One-page product sheet before features (the full product stages later) | approved | 5 | entregable E5 | owner-vision-gaps.md |
| D18 | Use the existing approved art and design | approved | 5 | entregable E5 | owner-vision-gaps.md |
| D30 | Expert agents as tools, read-only; security first, only when the diff touches an API route | approved | 5 | D2, D31.2, entregable E6 | rumbo.md D30 |
| D4 | Standard engineering criteria on the card of the feature route | approved | 5 | — | owner-decisions.md |
| D26 | Skills that learn: a repeated miss becomes an automatic check | approved | 5 | D33.2, D33.3, entregable E6 | owner-vision-gaps.md |
| D41 | Reliability pack for one-way-door product features: state machine with UNKNOWN, idempotency key, failure tests in the red test | idea | 5 | D30 data expert | rumbo.md D41 |
| D1 | Project identity and credential isolation (coupled to stage 1: agents inherit today's single identity) | deferred | — | — | owner-decisions.md |
| D5 | Validated skills per stack, shown as a choice | deferred | — | D20, N8 | owner-decisions.md |
| D9 | Minimal living documents | deferred | — | — | owner-decisions.md |
| D11 | Mutation testing on demand for risky routes | deferred | — | — | owner-decisions.md |
| D21 | Wireframes and flow maps for product work | deferred | — | — | owner-vision-gaps.md |
| D24 | Code as a database: index and metadata per component | deferred | — | — | owner-vision-gaps.md |
| D25 | Architecture an expert would write (book-based reviewer checklists) | deferred | — | — | owner-vision-gaps.md |
| D31.3 | Maintenance line for trailing-edge work | deferred | — | — | rumbo.md D31 |
| D32.1 | Factory as code: one versioned folder | deferred | — | — | rumbo.md D32 |
| D32.3 | Automatic scorers after each story | deferred | — | — | rumbo.md D32 |
| D32.4 | Benchmarks on our own stories | deferred | — | — | rumbo.md D32 |
| D33.5 | Queue of findings before fixing | deferred | — | — | rumbo.md D33 |
| lean-8 | Friction package | deferred | — | — | lean-plan.md |
| fable-2 | Verify `path:line` and the quoted line in scout facts | deferred | — | F2 in backlog-next.md | backlog-next.md |
| fable-3 | Re-check scout facts when a cited file changes | deferred | — | F3 in backlog-next.md | backlog-next.md |

## 0b. Register detail: value, proof and how each item is built

Same ids as section 0. **Value** = what we get and what it enables. **Proof** = how we know it was achieved (the test
or demonstration that closes the row). **Build** = type, model and size; sizes marked [E] are estimates, not measures,
and are recalibrated after the first real session. Rows of stages 0-4 are inside the 3 M cap proposed by Astra
(sections 5 and 8); stages 3 (router, policy, octopus) and 5 are costed after the stop line.

**How every item is developed (the same road each time):** request → route by size and risk (D6) → understanding card
the Owner approves (lean-4 dispatches on approval) → planner writes the red acceptance test → one worker per zone
(Haiku, Sonnet or Opus by difficulty; Opus for the exam re-seal) → sealed exam in the box with receipts → independent
read-only review where the risk requires (Astra for high-risk plans, Grok as second reader, security sub-agent) →
close with the story page (lean-7). Fable plans and never builds; the filter writes this register. Each stage ends in
its proof; the stop line (section 2) decides whether the next stage is funded.

| Id | Value (what it achieves and enables) | Proof (how we know) | Build (how, model, size) |
|---|---|---|---|
| D34 | Agents stop obeying stale notes (a stale file beats the code ~90% of the time; unasked work costs +77% tokens). Everything else then rests on true documents. | Each finding checked against code and git history by an independent checker that receives only the claim; the Owner approves what is archived; nothing is deleted. | Report-only skill · Haiku · 1 session · 0.1-0.2 M [E] |
| D13 | No agent wastes time finding how to start the environment; attempts lost to the environment end (S-02's lost attempt). Closes E06-E09. | A freshly opened agent, with no help, runs every test class (unit, integration, e2e) with one command. | Check profile in the config the exam already reads + skill · Sonnet · ~1 day · inside 0.6 M [E] |
| D33.1 | Any agent uses the product like a user (start, click, capture) with one command; the mechanical part lives in a script, not reinvented each time. Trust by evidence. | Two screenshots (1280 and 360) of the same commit as the receipt, and the exam runs the same profile inside the box: never green screenshots beside a red receipt. | Skill + small script · Sonnet · ~1 day · 0.6 M shared with D13 [E] |
| lean-5 | (Only ONE layer retries: the journal-driven dispatcher; the adapter and the watcher never resend; a timeout is unknown, never failed.) No notice is lost or called 'delivered' without being so (S-02: 41 min of an unsent notice, 79 min of unseen waiting). Closes E01 and E02. | Pasted text with no turn stays pending; a late ack, a restart or a failed save do not duplicate work; with two similar workspaces only the right attempt wakes. | Go: `agent prompt --wait`, read `agent_status` before sending, workspace-scoped lists, ack by id · Sonnet · 2-4 h · 0.4 M [E, Astra] |
| D22 | You stop watching panes: a pending question reaches you and you find it without searching. Work runs while you do something else. | With a question pending while you look at another window, you get the notice, find the request and answer without searching panes. Target: notice in <5 s (not yet measured). | Thin Go watcher over `agent wait` + `notification show` and one journal line · inside the 0.4 M |
| D7 | An environment or paperwork failure spends no repair (S-02: 3 attempts, 2 with no code defect). Prevents loops and false blocks (F1). Closes E07, E13, E14. | Missing tool or a test failing for lack of network: the counter does not move; `type: ignore` in the exam is rejected at seal; a broken old test is rejected at gather. | Go: classify the failure (today only exit 127 is exempt) and validate the exam · Sonnet · inside ~1 M [E] |
| lean-2 | Fixing an exam or a zone no longer takes 3 commands that can each refuse; a blocked slice can close at a verified commit. Closes E23-E25 (severity A). | A BLOCKED slice re-seals exam and zone and opens a new attempt in one command; an unapproved exam stays blocked. | Go · Sonnet (Opus for the re-seal, which is high risk) · inside ~1 M [E] |
| lean-4 | Approving is your only action; the first worker starts by itself (today it only prints 'launch it by hand'). Target: story to first worker in <=15 min (today ~25). Closes E10. | After `approve`, no other command: the worker starts; the time is measured. | Go · Sonnet · inside ~1 M [E] |
| lean-6 | A worker does not deliver with old tests broken. Closes E13-E15. | A delivery with an existing test failing is rejected. | Contract in the brief + a check in Go · Haiku runs the checks · inside ~1 M [E] |
| D6 | A question does not wake the team and a short fix does not go through everything; the risky does. This is the core of the value (F5). Absorbs D28. | 4 requests (question, label, payment change, new product) give 4 different, explained routes; a question opens 0 sessions; a short fix <=10 min with 0 interventions. | Skill extending `orq-ruta` (exists) · Sonnet · ~1 day · ~0.5 M [E, earlier definition] |
| D10 | One word does not flip the direction without you knowing (F3). It won one of the blind tests on test day. | With an ambiguous request, the system asks before opening work; a new line in policy, skill or memory counts as a change of direction. | Rule in the router and the policy; no new code · inside D6 |
| D16 | The reversible proceeds alone and you review by sampling; the irreversible (data, payments, access) always waits for you. You set how much you take part without losing control (F4). | A one-line change touching data, money or access stops even if small; a reversible fix arrives ready without you looking; both record who decided. | Rule in the router + a record of who decided · Sonnet · inside D6 |
| D27 | Four lines that prevent measured failures: if the document and the code disagree follow the code and report; touch nothing unasked; check requests against plans; one session per task. The level and criteria are yours. | With an old document contradicting the code, the agent follows the code and reports the clash; touching the policy is re-asked. | A short file per project + reading in the skill · no Go · very cheap |
| D14 | You stop seeing 'letters and boxes with nothing happening': you see who works, who waits and what needs you. Absorbs D29, N1 and N6. | The same test as D22 (a pending question while you look at another window). First in skill and status line; the Go screen only if that test fails. | `/cthulhu` skill with the ASCII octopus + status line · Sonnet · Go screen after the stop line, to be measured |
| D37 | You use what you pay for: Claude, Codex and Grok as capacity, with profiles (saving, balanced, max quality). Today orq2 rejects Codex in code. | You change a role's provider from the interface; the journal records the choice; quota shows with its reading time or 'unknown'; the default keeps today's behaviour. | Allow-list of providers per role in the Go config (replaces the ban) · choice in `/cthulhu` first, Go screen in its own tab later · not estimated · not yet expert-reviewed |
| D32.2 | The raw material to improve and compare: which route, model, how long, who decided, in a place that lasts (today `.orq/` is outside Git and cost reads 'n/a'). | When a story closes the record exists and opens from a fresh clone. | Go + template · Sonnet · inside ~1 M [E] |
| D32.5 | From feelings to numbers: cycle time, human interventions, lost attempts and cost as a share of the quota window. This is how we know whether to continue. | The four stop-line numbers appear on each story's page and are compared with S-02 (~25 min to first worker, 3 attempts, ~10 interventions). | Go over data that already exists (receipts, journal) · Sonnet · inside ~1 M |
| lean-7 | One page per closed story: what was asked, what was done, that it works, how it looks, second opinion and cost, built with no human step. Proof for you without reading code. | Closing a story produces the page with 6 sections and 2 screenshots, openable from a fresh clone; the screenshots are of the same commit as the receipt. | Go + template · Sonnet (template with Haiku) · ~1 day · inside ~1 M [E] |
| D3 | Do not reinvent the wheel: before building, a short table of repos (stars, author, pattern) and what already exists. Absorbs D8, D12 and D19. | With a real pending Real State decision you choose or drop with the four pieces in view (sheet, 2 options with what each loses, repos, approved art). | Skill chaining the catalogue's (`grilling`, `to-spec`, `codebase-design`) + a Haiku reference scout · Sonnet · ~1 day · ~0.8 M [E] |
| D17 | The factory starts from the product and not from a loose story: user, problem, success, exclusions. Stopping here with a decision is already a good result. | A one-page sheet approved by you before work opens; the full product stages stay for later (F5). | Skill · Sonnet · part of D3 |
| D18 | New work respects what exists (the S-02 mockup ignored the final 3D model). Design consistency is an acceptance criterion. | The new screen uses the approved art, confirmed by you with screenshots. | Art inventory + scout · Haiku/Sonnet · part of D3 |
| D30 | Catches faults that slipped through by chance (S-02: `/api/properties` with no session check). Called only when the change touches an API route. | On the S-02 diff it flags the route without a session; the reviewer cannot write (read-only permission). | Read-only Claude Code sub-agent (ships with the product, not rewritten in Go) · Sonnet · ~0.6 M with D26 |
| D4 | Engineering quality (modular, isolated, maintainable) is written as acceptable criteria on the card, not as a vague idea. | A feature card carries the criteria; a short fix does not. | Card template/skill · no Go |
| D26 | A repeated failure no longer depends on someone remembering it: it becomes an automatic constraint. The factory improves itself, with your approval. | A proposed lesson (max 5 per batch) becomes a check that fails on the old case; kept only if it prevents the error. First harvest: one Haiku pass over the 20th-21st sessions. | `orq2 aprender` (exists) + Haiku mining · Sonnet · ~0.6 M with D30 |
| D38 | A decision explains itself months later: nobody 'improves' it and breaks a guarantee. The debates of 2026-11-21 already hold alternatives and consequences. For products, the one-page sheet with 2 options (D17) becomes the product's first ADR. | `docs/adr/` with one ADR per decision expensive to revert, each with context, decision, at least 2 alternatives, negative consequences and a review condition; a changed decision is a new ADR that supersedes, never an edit. | Documents only · Sonnet or Haiku · ~0.1 M [E] |
| D39 | Turns 'fast and reliable' into numbers that choose the design. | The four stop-line numbers written as NFRs with metric, threshold, how measured (median and worst case, not average); every feature card carries its NFRs with a test. | Template + one table · no Go · very cheap |
| D40 | Switching model or editing a skill cannot silently degrade quality (needed once D37 allows switching providers). | The fixed case set (the 4 router requests, the test-day stories, the S-02 checks) runs before a new profile or skill is used; a drop blocks it. | Reuse the existing cases + a runner · Sonnet · ~0.3 M [E] |
| D41 | Products are built to survive failures: S-02's open debts (non-atomic hours save, race on simultaneous confirmations) are exactly these cases. | For a one-way-door feature the red test includes the failure cases (duplicate input, lost response, process killed mid-way, two requests at once) and all end in one correct effect. | Card checklist + red-test template · reliability reviewer (read-only) · Sonnet · ~0.4 M [E] |
Deferred rows (no proof is defined until they are activated):

| Id | Value | When it is activated |
|---|---|---|
| D1 | That a fully free agent does not inherit your employer account (`gh`, `gcloud`). The risk grows with the free environment. | Before unattended runs; per-folder profile, needs your OK to touch git config. |
| D5 | Only the right, validated skills per stack. | After measuring that the 11 in the catalogue prevent something. |
| D9 | Short context for agents without ceremony. | Only the one-page sheet for now; a living C4 at every close would be ceremony. |
| D11 | Verification pushed to the limit. | On request only; it already gave 19/19 once. |
| D21 | Clarity in products with several flows. | When a measured case with new steps exists. |
| D24 | Quickly find which files implement what. | Seed: one row per touched component; the full index when it is proven to be used. |
| D25 | Modular, isolated, maintainable services. | Needs the product route working and a real case. |
| D31.3 | Background work without blocking the main line. | After recorded runs exist. |
| D32.1 | Roll back and compare configurations. | With 5+ recorded runs. |
| D32.3 | The manual defect ledger becomes automatic. | With 5+ recorded runs. |
| D32.4 | Compare models by cost and quality. | Only with spare tokens. |
| D33.5 | Fix the root cause once. | When scanners exist to feed the queue. |
| lean-8 | Polish minor frictions. | After the stop line. |
| fable-2 | Scout facts become checkable (F4). | First candidate after the stop line. |
| fable-3 | Facts that do not go stale unannounced. | After fable-2. |

## 1. The Owner's intent, as I read it (correct me here first)

1. **A factory that does it well, not one that just does it.** Functional quality, polished look, and backend,
   data and architecture built on expert engineering principles. Generating a component is not the product.
2. **Dialogue and chosen participation.** The human is not reduced to one story; he says how far he goes.
3. **Ceremony in proportion.** A question or a short fix must not wake the whole team.
4. **Proof with every result,** and nothing claimed without it.
5. **It learns.** What one request teaches makes the next one cheaper.
6. **New today:** use **Go** for speed, automation and **instant detection**, so work flows without someone
   watching panes; a **terminal experience with art** (the Cthulhu identity); design grounded in the best
   engineering books; and an honest answer to "is it worth taking this to another level?".
7. Standing rule: this is the Owner's tool, not his core work. It advances only with spare tokens.

## 2. Is it worth continuing? Yes, with a stop line

| For [M] | Against [M] |
|---|---|
| Blind test day: orq2 won where it matters (asks before assuming; refuses stale evidence), 2 wins vs 1, 3 ties | S-02 took 2 h 48 min from story to close; only ~27 min of that was building (3 workers, launch to verified) |
| S-02 shipped a real feature in 3 zones with 0 High in independent review | 79 min lost because nobody saw a question waiting; 3 attempts, 2 of them paperwork, 0 for a real code defect in the last two |
| The kernel is solid: 37.9k lines of Go, standard library only, sealed exam, zones, receipts, journal | It needed an operator and a filter full time: about 10 kinds of intervention by hand |

Reading: the gates are worth their cost; the time goes to **waiting that nobody detects** and to **paperwork**.
Both are deterministic problems, which is exactly what Go is for. That is why the Owner's push for Go and instant
detection is right, and it changes one earlier call (section 5).

Risk to say out loud: Claude Code itself keeps gaining subagents, workflows and routing. Anything generic we build
there may become free. So we build only what is ours: the proof kernel, the supervisor, routing by risk, and the
per-project context. Judgment stays in skills, which are cheap to rewrite.

**Stop line [D]:** after stage 3, run one real fix and one real feature on Real State. Continue only if:
fix ≤ 10 min with 0 interventions by hand; feature story → first worker ≤ 15 min; 0 attempts lost without a code
defect; every wait is detected in under 5 s. If not, freeze orq2 at the kernel and work with plain Claude Code plus
the sealed exam. Offering it to other people is decided only after 5 recorded stories.

## 3. Architecture: four layers, each with one job

| Layer | Built with | Job | State |
|---|---|---|---|
| **Kernel** | Go, standard library only | What text cannot guarantee: journal, slice states, sealed exam, zones, receipts | exists (795560f) |
| **Supervisor** | Go, one long-running process | Instant detection and deterministic reactions; replaces hand-made watchers and manual relays | **new** |
| **Surface** | Go terminal interface, separate binary | The Cthulhu screen: who is working, who waits on whom, what needs the Owner | **new** (`v2/panel` view model reusable, never reviewed) |
| **Judgment** | Claude Code skills and subagent files | Router, onboarding, product stages, expert reviewers, per-project verification | partly exists |

Today every `orq2` command is one-shot and state lives in JSON files; nothing runs between commands, so detection
depends on an agent or a person looking. The supervisor is the missing piece.

**Supervisor, concretely.** It follows three sources (the journal, Herdr pane states, git refs of the slice clones)
and turns them into events. Rules it applies with no model call: prompt typed but not sent → send and confirm
(E01); trust dialog → accept for clones orq2 created (E05); session silent past its lease → mark dead, fail loudly
on send, resume once (E02, E20); card approved → wake the Orchestrator and dispatch (E10); question waiting for the
Owner → highlight and notify (D22); memory below the limit → hold launches. Everything it does is one journal line.

## 4. What the books give us (principles applied, not decoration)

| Source | Principle | Where it lands in orq2 |
|---|---|---|
| *Designing Data-Intensive Applications*, stream processing and derived data | One append-only log is the truth; everything else is a view rebuilt from it | The journal is the only source; session registry, status, proof page and metrics become derived views. Removes by design the stale registry and the diverging card (E02, E03, E22) |
| same, "trouble with distributed systems" | You cannot tell dead from slow: use timeouts, leases and fencing tokens | Session lease; the attempt number is the fencing token (this already won M5: "receipt is not of this attempt") |
| same, transactions | Group steps that must succeed together | approve + open + dispatch as one operation (E10); re-seal + zone + new attempt as one (E23-E25) |
| same, idempotence and delivery | At-least-once delivery plus acknowledgement plus idempotent operations | A prompt is delivered only when acknowledged (E01); operation ids already exist in the journal |
| same, encoding and evolution | Version the event schema | Old journals must replay after every upgrade; needed for benchmarks on S-01 and S-02 later |
| same, reliability and load | Name the load parameters, measure percentiles | Sessions ≤ 5, memory floor, stage time as median and worst case per route |
| *System Design Interview* (both volumes) | Requirements and numbers before boxes | Every stage below has a measurable test |
| same | Heartbeats, task queue with retries and dead letters, rate limiter, notification system, metrics and alerting | Lease per session; dispatch queue where BLOQUEADO carries its cause; token budget per route; "needs you" notices; factory metrics |
| *Release It!* | Timeouts, circuit breakers, bulkheads, fail fast | Every loop has an explicit exit; an environment failure never spends a code attempt (E07); one stuck worker does not stop the others |
| *A Philosophy of Software Design* | Deep modules; define errors out of existence | Fewer, deeper commands: one retry that re-seals, instead of three that can each refuse |
| *Accelerate* | Lead time, failure rate, time to recover, throughput | The four numbers on the close page of each story |

The same sources become the checklists of the read-only expert reviewers for the **products** the factory builds
(stage 5). Evidence that it matters: the two debts open in the agenda feature are both transaction problems (the
hours save is not atomic; two simultaneous confirmations can race).

## 5. Roadmap: six stages, stop after any one

Order rule: eyes first, then nerves, then face, then proof, then judgment. Each stage is usable alone.

| # | Stage | The Owner gets | Built with · model | Closes | Test | Tokens [E] | Status |
|---|---|---|---|---|---|---|---|
| 0 | **Clean the house** | A short list of stale documents and memories to archive, which he approves | report-only skill · Haiku | D34 | every claim checked against code and git; nothing archived without OK | 0.1-0.2 M | not started |
| 1 | **Eyes:** project verification skill with a script | Any new agent starts Real State and tests it like a user with one command, with 2 screenshots | skill + small script · Sonnet | D13, D23, D33.1; E06, E08, E09, E27 | a fresh agent, unaided, runs every test class and delivers screenshots at 1280 and 360 | 0.6 M | not started |
| 2 | **Nerves:** supervisor + honest attempts | Nothing waits unseen; no attempt is spent on environment or paperwork; approving starts the work | **Go** · Sonnet, Opus for re-seal | E01-E03, E05, E07, E10, E13-E15, E20, E23-E25; lean 1-6 | kill a pane → dead in < 5 s and resumed once; unsent prompt sent; missing tool → counter unchanged; S-02 attempt 2 replayed in one command | 3 M | not started |
| 3 | **Face:** Cthulhu terminal + `/cthulhu` entry and router | The octopus, a live screen that highlights "waiting on you", 5 choices (models, quota, importance, finish, autonomy), and per request one line: route, why, cost | **Go** terminal interface + skill · Sonnet | D6, D10, D14-D16, D22 (in terminal), D27-D29, D31 | 4 requests (question, label fix, payment change, new product) take 4 different explained routes; a question opens 0 sessions | 2 M | not started |
| — | **Stop line** (section 2) | A one-page comparison against S-02 | 1 real fix + 1 real feature | — | the four numbers of section 2 | 0.5-1 M | — |
| 4 | **Proof:** story page in git + run record | One page per closed story, built with no human step: asked, built, works, looks, second opinion, cost | Go + template · Sonnet, Haiku | proof gaps, D32.2, D32.5 | page with 6 sections and 2 screenshots opens from a fresh clone | 1 M | not started |
| 5 | **Judgment:** product route + expert reviewers + learning | Before building: one-page product sheet, 2 options with what each loses, reference repositories, the approved art. After: short verdicts from read-only experts (security, visual taste, then data and architecture), and up to 5 proposed lessons per story, preferably as automatic checks | skills and subagent files · Sonnet, Haiku | D2-D4, D8, D12, D17-D19, D25, D26, D30, D33 | on the S-02 diff the security expert flags the route without session and the data expert flags the non-atomic save; one real Real State decision is taken from the sheet | 1.5 M | not started |

Total [E]: about 9-10 M tokens. Stage 1 gives the first real measure; the budget is recalibrated there.

**Later, only with spare tokens:** code index as a derived view updated at each commit (D24), wireframes and flow
maps (D21), wider skill catalogue (D5, D20), notices outside the terminal (D22), unattended runs and automatic
merge of reversible changes, factory as one versioned folder, automatic scorers and benchmarks on our own stories
(D32), credential isolation (D1), living architecture documents (D9), mutation on demand (D11).

## 6. What changes against the earlier documents, and why

| Earlier call | Now | Reason |
|---|---|---|
| `rumbo.md`: build the new layer as skills, not Go | Skills for judgment, **Go for everything deterministic**, including the supervisor and the terminal | The Owner asks for speed and instant detection; the largest measured losses were detection and paperwork, not judgment |
| `rumbo.md` and `definicion`: postpone session lease and one-step re-seal (lean 2 and 5) | **Pulled into stage 2** | Without a lease there is no instant detection; the 79 min wait and the third attempt came from exactly these |
| `definicion`: `/cthulhu` skill only, "zero Go" for the interface | Skill for the conversation **plus** a Go terminal screen | "Letters and boxes, nothing is happening" (D14) is a live-view problem; a skill cannot show a live screen |
| `definicion` budget ≈ 5-6 M, cap 7 M | ≈ 9-10 M [E] | Supervisor and terminal are added |
| Unchanged | E1 first; router only goes up; one-way doors always stop at the Owner; no routine plan debate; no vector or graph database | Still right |

## 7. Decisions for the Owner [D]

1. Is section 1 your intent? Anything missing or wrong changes the rest.
2. Approve the order of section 5 and the changes of section 6.
3. Terminal library: the kernel stays standard-library only. For the screen, either (a) Bubble Tea and Lip Gloss
   in a **separate binary**, which looks best and is the Go standard for this, but needs one approved download; or
   (b) plain ANSI by hand, no download, more work and a plainer result. I recommend (a).
4. Budget cap and the stop line of section 2.
5. Go for stage 0 (Haiku, report only).

## 8. Independent review (added by the filter, 2026-11-21 night)

The roadmap stays the base. Two reviewers attacked it in one read-only round (Astra on Codex, Grok 4.7 on Grok
Build; reports in `reviews-herdr/astra-debate.md` and `grok-debate.md`, evidence in `rumbo.md` D35-D36). Nothing below
is applied; these are the options for the decisions of section 7.

**Approved by both, unchanged:** the intent (section 1), the kernel, the stop line with its four numbers, stage 0
(sweep, report only), stage 1 (eyes; run the same check profile the exam uses, inside the box), router that only
goes up, one-way doors stop at the Owner.

| Decision | Roadmap (orchestrator) | Astra | Grok | Filter's recommendation |
|---|---|---|---|---|
| **Instant detection (stage 2)** | Long-running Go supervisor with a rule set: resend, accept trust dialogs, mark dead, dispatch, notify, hold on memory | Fix the adapter; an observer that lives only while an assignment runs; "delivered" = the receiver acknowledges id + attempt. Persistent supervisor only if unattended runs are wanted AND a trial shows unseen waits. A permanent process watching the wrong workspace would have lost the same 79 min | Adapter with `agent prompt --wait`; a small Go process with no model, one workspace: `agent wait` until blocked/done → `notification show` + one journal line. No rule engine; never auto-accept dialogs or auto-resume (unasked work, F2) | **Go, but thin first:** Grok's watcher on Herdr's native states plus Astra's acknowledgement by id. It is still Go and instant (the Owner's intent), costs ~0.4 M instead of ~3 M, and grows into the supervisor only when the stop-line trial shows a wait it missed |
| **Terminal with art (stage 3)** | Go screen in a separate binary, Bubble Tea download, ~2 M | Art at the skill entry, Herdr panes, status line "waiting on you"; test with one pending question while the Owner looks elsewhere; measure what was missing before budgeting a screen | Defer; a new terminal repeats Herdr's panes; route + reason + cost fit one line | **Art now in the cheap form** (octopus at `/cthulhu` entry and status line); the live Go screen is the first candidate AFTER the stop line, built against the measured gap. The Owner may overrule: the identity is his call |
| **Order and budget** | 6 stages, 9-10 M, stop line after stage 3 (~6 M spent) | Tranches up to 3 M, 1 M reserved for the final proof: verify 0.6 → delivery/wait/route 0.4 → attempts/paperwork 1 → stop line 1 | Keep the 5-6 M cap until stage 1 is measured; sweep → eyes → adapter → one-shot kernel commands → stop line → security sub-agent | **Stop line before any screen, cap 3 M in tranches** (Astra's numbers, Grok's order; they match). Decide the rest with measured numbers |
| **Meaning of "delivered"** | Prompt acknowledged (not specified how) | Receiver records id + attempt | Herdr saw activity; concedes `--wait` can match the previous turn when the agent was busy | **Astra:** `--wait` for an idle agent, acknowledgement by id when it was working |

Books (section 4): both reviewers leave them as design principles and reviewer checklists, not a stage; they already
shape the recommendation (acknowledged, idempotent delivery; leases; the journal as the single log).
Worth continuing: all three say yes, with the stop line; if a threshold fails, freeze at the kernel plus sealed exam.

Not done: no code was run or changed for this review; external links in the community report were not re-checked.
