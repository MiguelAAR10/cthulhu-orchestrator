# orq2 / Cthulhu product roadmap (proposal, 2026-11-21)

Status: **PROPOSED, waiting for the Owner.** Project still paused; nothing here is started.
Written by the orchestrator (Fable, planning only) from the Owner's request of 2026-11-21 evening.
This file is the single entry point for "what next". It reorders, and does not replace, the sources:
`owner-decisions.md` (D1-D13), `owner-vision-gaps.md` (D14-D29), `rumbo.md` (D30-D37), `definicion-siguiente-version.md` (E1-E6), `lean-plan.md`,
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
| D34 | Sweep of stale documents and memories, report only; the Owner approves what is archived | approved | 0 | — | rumbo.md D34 |
| D13 | Agents get full capability and one shared environment profile; the exam stays isolated | approved | 1 | D23, fable-1, lean-3, entregable E1 | owner-decisions.md |
| D33.1 | Project verification skill with a script, run with the exam's check profile inside the box, 2 screenshots | approved | 1 | entregable E1 | rumbo.md D33, opinion-grok.md |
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
| D37 | Everything configurable: providers, models and accounts per role, chosen at session start in an interface; the Codex ban becomes a default, not hard code | idea | 3 | D15, N2, N3, N4, N5, N7 | rumbo.md D37 |
| D32.2 | Durable record of every run | approved | 4 | entregable E4 | rumbo.md D32 |
| D32.5 | Metrics per story: cycle time, human interventions, cost as share of quota window | approved | 4 | — | rumbo.md D32 |
| lean-7 | Proof page per story in git, built with no human step | approved | 4 | E27, entregable E4 | lean-plan.md |
| D3 | Reference first: reference repositories and capability map before building | approved | 5 | D8, D12, D19, entregable E5 | owner-decisions.md |
| D17 | One-page product sheet before features (the full product stages later) | approved | 5 | entregable E5 | owner-vision-gaps.md |
| D18 | Use the existing approved art and design | approved | 5 | entregable E5 | owner-vision-gaps.md |
| D30 | Expert agents as tools, read-only; security first, only when the diff touches an API route | approved | 5 | D2, D31.2, entregable E6 | rumbo.md D30 |
| D4 | Standard engineering criteria on the card of the feature route | approved | 5 | — | owner-decisions.md |
| D26 | Skills that learn: a repeated miss becomes an automatic check | approved | 5 | D33.2, D33.3, entregable E6 | owner-vision-gaps.md |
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
