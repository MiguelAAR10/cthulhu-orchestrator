# Product: Cthulhu

- **Status:** draft · last changed 2026-12-10 to separate what is implemented, what is verified and what is still a hypothesis (mentor request); base `harness-v2` at `20ae170`
- **Sibling docs:** `CONTEXT.md` (repo root); `docs/architecture/ARCHITECTURE.md`, `docs/BACKLOG.md`, `docs/adr/`; `docs/CONSTRAINTS.md` is not written; delivery recaps in `docs/deliveries/NN/` (01–08)
- **Operating manual:** `CTHULHU.md`. This file says *what and why*; the manual says *how*.

**Mission: the engineering organization you own.** Cthulhu gives a founder or a team the capabilities of an intelligent software development organization. It does not stop at generating code, running agents or closing tickets. It turns human intent into software that is valuable, maintainable, evolvable and independently verified. That is the target; section 1 says how much of it exists.

Status words used below:
- **implemented:** the code or document is in the repo on `harness-v2`, and its path is given;
- **verified:** evidence exists (a release gate, a test run, a delivery), and it is named. Release gates R01–R15 are in `~/cthulhu-evidence/release/gates.md`; PASS needs evidence on a named SHA;
- **in closing:** built on a branch, not integrated on `harness-v2` (none today);
- **hypothesis / not built:** product direction, no code on the base.

## 1. Problem and users
Models make writing code cheap. They do not make *developing software* cheap. Developing software means:
- understanding problems and making decisions;
- managing complexity and designing experiences;
- preserving the architecture and verifying behaviour;
- evolving a product for years.

A solo founder with agents gets a lot of code and still has no organization behind it. Products drift, branches go unintegrated, quality claims rest on "the model said it is done", and the knowledge is lost when the session or the provider changes.

| Symptom | Evidence |
|---|---|
| Agent work that is "done" but wrong or unverified | S2 notetaker: Codex rejected 5 versions with real defects and accepted the 6th (`CTHULHU.md` §4). Ticket 01: a 9/9 exam passed while 5 real defects remained; the reviewer rejected 3 rounds (`docs/deliveries/01/recap-slice.md`) |
| Many experiments, no integrated factory | Owner directive of 2026-12-03 ("ten open projects and no finished factory"); `~/cthulhu-evidence/radiografia/2026-12-03/RADIOGRAFIA.md`. Since then tickets 01–08 are integrated (section 1.1) |
| CI red for weeks while work kept landing | GitHub Actions failed on every push from `f9ba5ed` to `7a6af11`; later about 1 run in 2 failed on a race in `gitx`. Ticket 08 fixed it: 7 of 7 runs green without a rerun after `dd1a9cd` (gate R15) |
| Lights-off factories fail without human steering | Practitioner research: `~/cthulhu-evidence/research/2026-12-03-x/findings.md` (Horthy, "Why Software Factories Fail") |

| User | What they do with the product | How often |
|---|---|---|
| Founder / Owner | Gives intent, decides value and risk, approves contracts, accepts deliveries | daily |
| Engineering team or CTO (later) | Governs several repositories and aligns agents with developers | daily (hypothesis) |

### 1.1 What exists today, by state
**Implemented and integrated, with what verifies it** (`harness-v2` at `20ae170`)

| Capability | Path | Verified by | Limit |
|---|---|---|---|
| Mission Control TUI, read-only (ticket 01) | `harness/cmd/cthulhu`, `harness/internal/missioncontrol`, `docs/mission-control/tui.md` | PR #3, exam 9/9 and reviewer accept at round 4 (`docs/deliveries/01/recap-slice.md`) | Gate R12 PARTIAL: TUI not re-inspected on 2026-12-10 |
| Delivery guards and merge on the exact reviewed SHA (ticket 02) | `harness/internal/cli/deliver.go`, `harness/internal/app/deliver_github.go` (`gh pr merge --match-head-commit`) | R07 PASS: tickets 03, 04 and 08 were merged by `orq2 deliver --merge` itself; 08: candidate `d9577b8`, merge `dd1a9cd` (`~/cthulhu-evidence/cthulhu/08/receipt-d9577b86.md`) | Ticket 02 itself landed as PR #6, not through `deliver` |
| Panel sources: tickets, runs, evidence (ticket 03) | `harness/internal/panel/*_sources.go`, `orq2 panel --json` | Merged by `deliver` (`~/cthulhu-evidence/cthulhu/03/receipt-final.md`); R12: `panel --json` answers with sourced values | R12 PARTIAL |
| Metrics from recaps, `orq2 metrics` (ticket 04) | `harness/internal/cli/metricas_recaps.go`, `harness/internal/app/recaps.go` | Merged by `deliver` (`~/cthulhu-evidence/cthulhu/04/receipt-final.md`) | Prints hours, size, risk, first-review blockers and repair rounds for deliveries 01–06 and 08; the Owner-minutes rows say `pending · Owner`. Needs network and a GitHub login that can read the repo; without them each recap is refused as "not the merge commit" |
| Installer, `make cthulhu` (ticket 05) | `scripts/install-cthulhu.sh`, `validacion/instalador-enlace.sh` | R01 PARTIAL: exit 0 in the main checkout; on another checkout exit 2 with one truthful GAP | Not run on a machine with no previous install |
| Headless supervised runs, `orq2 run` (ticket 06) | `harness/internal/cli/run.go`, `CTHULHU.md` §4 "Headless runs" | R11 PARTIAL (one live cancel and resume); R10 PARTIAL (admission tests pass, no live RAM refusal) | Covers only runs started through it; no crash or reboot case |
| CI fix: `gitx` waits for the Git maintenance it starts (ticket 08) | `harness/internal/gitx`, `validacion/fixtures-no-race.sh` | R15 PASS: `ci` green first try on `697951d`, `dd1a9cd`, `734598e`; 7 of 7 after the fix | — |
| Contract integrity: editing an approved ticket voids the approval | `harness/internal/ticket/ticket.go`, `orq2 ticket check --ready` | R05 PARTIAL: seen live on 4 landed amendments on 2026-12-10 (ticket 08 once, PR #12; ticket 07 three times, PRs #13–#15) | The approver is not authenticated |
| Cross-vendor review | `templates/delivery/review-rubric.md`, `CTHULHU.md` §5 | R08 PASS: rejections by Codex and Grok on file (`~/cthulhu-evidence/cthulhu/NN/review-*.md`); Grok accepted 08 on `af4d337` (`~/cthulhu-evidence/cthulhu/08/review-d9577b86.md`) and rejected 07 three times (once on `79223e9`, twice on `ada08dc`) before accepting `074fa52` (`~/cthulhu-evidence/cthulhu/07/review-074fa52c.md`) | Static review only in the last case |
| Criteria pack: seven engineering areas plus Herdr sessions | `criteria/` (9 files with the README) | Written; reviews cite their ids. Quality of the selection is not measured | — |
| Entry skill `/cthulhu`: classify, one question per message, ticket, delivery chain | `skills/cthulhu/SKILL.md`, `skills/cthulhu/tickets.md`, `skills/cthulhu/ceremonies.md` | Used for tickets 01–08; the Learning, Architect and Factory journeys are integrated with 07 (below); R02 PARTIAL, R06 not run | Briefs for 07 and 08 were hand-written |
| Execution modes named (Trusted Local, Isolated) | `docs/adr/0002-execution-modes.md` | ADR is `proposed`, not accepted | agy-only box: `harness/internal/sandbox/builder.go` |

**Ticket 07, integrated 2026-12-10:** PR #18, merge `20ae170` (same tree as candidate `074fa52`), by `orq2 deliver --merge` after `ci` went green; installed with `make cthulhu`, exit 0. Ticket `tickets/07-learning-architect-journeys.md`, revision `728fe7ed…`; recap `docs/deliveries/07/recap-slice.md`.

| Capability | What is and is not shown |
|---|---|
| Learning, Architect and Factory journeys in `skills/cthulhu/tickets.md` | On the base. Exam of record on `79223e9` matched 41/41, 34/34 and 34/34 with 8 judged verdicts pass; the scoped rerun on `074fa52` matched 25/25, 6/6 and 6/6 (`~/cthulhu-evidence/cthulhu/07/exam-074fa52c-outside-box.txt`). The 7 non-Learning verdicts were not re-run on `074fa52`; they are those of `79223e9`. R02 PARTIAL: not run as a gate with 4 requests |
| Learning quality criterion L1 | Passed once, by a margin of one statement. The Owner changed L1 on 2026-12-10 from zero tolerance (7 of 7 judged runs failed on a whole-module question) to a measurement: no material inexact statement and at least 90% exact. `ada08dc` was rejected twice at 17/19 (89.5%). `074fa52` passed on one judged answer: the reviewer counted 21/23 exact (91.3%), none material; the judge counted 22/23. Judge and reviewer are the same vendor; a blind Codex count on the previous head gave 18/20 with one material inexactitude. Accuracy of broad explanations is known insufficient and is not claimed |
| Value challenge against `docs/PRODUCT.md` and `docs/BACKLOG.md` (FR8–FR11) | Cases G7–G11 matched once on `074fa52`; their judged verdicts are those of `79223e9`. R03 PARTIAL |
| Builder brief template | FR12 delivered: six filled sections from `templates/delivery/brief.md` (`CTHULHU.md` carries the line). Whether builders build better with it is not shown |
| `Lesson:` line in commits that change `criteria/` | Delivered by 07 as a rule in `skills/cthulhu/ceremonies.md`; no hook enforces it and no lesson has gone through it yet. R14 PARTIAL |

**Pending hypothesis / not built:**
- Brain connection (a separate knowledge repo read by the value check and the Architect journey): backlog only.
- Configuration studio; multi-project panel; browser verification: backlog only.
- AER mascots interface on localhost: not built. Mission Control is a Go TUI.
- Decision Studio: a local HTML prototype exists outside the repo; it is the next experience improvement after the GO/NO-GO.
- Time and token savings, cost per delivery, total human attention: unmeasured (section 2).

### The 7 things Cthulhu lets the user do (§24)
| # | Capability | Status | Evidence |
|---|---|---|---|
| 01 | **Build from zero:** idea → researched alternatives → architecture → incremental deliveries | partial | Notetaker S2 (`~/cthulhu-evidence/s2/`); templates in `templates/`; architecture doc R04 PARTIAL |
| 02 | **Understand any codebase:** reconstruct the architecture, modules and debt | partial | ProjectAudit (radiografía) of Cthulhu itself (`~/cthulhu-evidence/radiografia/2026-12-03/`); Learning journey integrated with 07; accuracy on a whole module is known insufficient |
| 03 | **Evolve complex products** without losing coherence | hypothesis | — |
| 04 | **Multiply execution** across agents, providers and models | partial | Three streams in parallel on 2026-12-03 (merges `62c7f69`, `7a6af11`, `7e5f492`); R09 PASS on an earlier SHA (`4b5f03b`), not re-run |
| 05 | **Ship with confidence:** tests, reviews, PR and integration on evidence | verified for the delivery loop | R07 PASS, R08 PASS, R15 PASS (section 1.1). Not shown: authenticated approval, isolation of builders |
| 06 | **Preserve engineering knowledge** across models and sessions | partial | `criteria/`, `CTHULHU.md`, `~/cthulhu-evidence/` in git, ADRs. R13 PARTIAL (no delivery has updated living docs); switching provider without loss has not been tested |
| 07 | **Become a better engineer:** explanations, diagrams, decisions, evidence | partial | Reports to the mentor (`~/cthulhu-evidence/auditoria/2026-12-03/informe-maestro-v1.html`); findings name their principle (`templates/delivery/review-rubric.md`). Journeys integrated (07) |

These are outcomes, not seven subsystems to build.

## 2. Value and success test
**Value, in six dimensions (§25):**

| Dimension | Promise | Status |
|---|---|---|
| A · Product Intelligence: build the right thing | It is not obedient by default. It challenges a poor request, researches alternatives and explains consequences; the Owner keeps the final say | partial. 1 case: Atena challenged the AER board premise (`~/cthulhu-evidence/aer-equipo/discovery/ALTERNATIVAS.md`); the value challenge is integrated (07) and matched once; R03 PARTIAL |
| B · Engineering Intelligence: build it right | It chooses patterns from explicit criteria and says why it rejects the others | partial. `criteria/*.md` written; selection quality not measured |
| C · Execution Intelligence: multiply capacity | A role-based organization replaces the founder's manual supervision | partial. `orq2 run` and `orq2 deliver` take over host steps (section 1.1); no time saving is measured |
| D · Trust Intelligence: autonomy without blind trust | Contracts, tests, permissions, independent review and reproducible evidence, never "the model said done" | partial. Merge on the exact SHA and cross-vendor review verified (R07, R08); box proven only for `agy`; approver not authenticated |
| E · Evolution Intelligence: keep value for years | Each feature preserves or improves the conditions for the next one | hypothesis |
| F · Institutional Intelligence: knowledge outside the model | Knowledge is engineering capital that survives a provider change | hypothesis (Brain connection not built) |

**North Star:** accepted deliveries per hour of human attention, where an accepted delivery is valuable, independently verified and integrated, and quality and maintainability hold.

| Supporting metric | How it is measured | Limit |
|---|---|---|
| **Owner review clock** | The three looks (plan, receipt, riskiest hunk), ≤10 min per slice (`CTHULHU.md` §6) | Measures review only |
| **Total human attention** | Every Owner minute: discovery, coordination, status questions and unblocking. Recorded **separately** from the review clock | Not recorded automatically; the recap row is filled by hand |
| Cycle time | `orq2 metrics`: hours from the «aprobado» commit to the merge commit, from git | Implemented, with numbers for deliveries 01–06 and 08. Comparable only between slices of similar size and risk |
| Cost per accepted delivery | Provider usage per delivery | No quota or usage integration exists; report it as unknown |
| First-pass acceptance | Blockers in the first review | — |
| Escaped defects, rework, recurring-error reduction | Recap rows, `orq learn` | Needs several deliveries |
| Evolution cost | Change cost over time in a product | Needs months |

**Success test:** 3 slices in a row meet the bar in `CTHULHU.md` §6. Until then the result is called a *Release Candidate*, not V1.

**Stop rule:** if 3 comparable slices show no drop in total human attention against the Owner's own method, stop adding capabilities and fix the loop. Do not claim productivity without comparable evidence.

## 3. Out of v1
- Hundreds of concurrent PRs, as in Lauren Tan's scale: review capacity is the bottleneck, so more builders only queue work. Pull it in when the review and integration throughput is measured.
- Strong isolation for Claude and Codex builders: the bwrap box is proven only for `agy`. Builders run trusted-local. Pull it in when an unattended or sensitive task needs it.
- Cryptographic Owner authentication: the ticket hash proves the content was not changed, not who approved it. Pull it in before any unattended protected action.
- A web Mission Control or a localhost mascots screen: the Go TUI is what exists, and HTML is only an export.
- A daemon or runtime service: none exists (`docs/adr/0001-local-first-file-state.md`, `docs/adr/0003-gears-as-events.md`).
- Automatic provider quota and cost reading: no integration exists.

## 4. Discarded options, in order, with the reason
1. A message bus, Redis or a distributed broker for the orchestrator (2026-12-03, decided by the Owner after evaluation against `criteria/backend.md`): one machine with ≤6 agents has no measured messaging bottleneck. The append-only journal, RAM admission and one-writer-per-zone already give the guarantees. The manual host steps that were the bottleneck are now taken by `orq2 deliver`.
2. Rewriting the harness or building a new orchestration generation (2026-12-03, Release Consolidation Directive): the Go harness's guarantees are proven; G0–G7, `dispatch` and the `v2/*` branches are frozen (`CTHULHU.md` §7).
3. A localhost web dashboard first (2026-12-03, Owner decision): 300–600 MB of resident RAM against about 15 MB for a Go TUI next to Herdr.
4. Installing more skills, for example the 40+ generic ECC skills (2026-12-03): the mentor's audit said to reuse what exists first. Only `search-first` was considered.
5. Cheaper models for building, or fixed models per role (2026-12-03, Owner correction): the Owner chooses the model per role by quality, total cost and difficulty; `orq models` only suggests one.

## 5. Evidence on hand
- Release gates R01–R15, updated after 07 was integrated at `20ae170`: PASS 4 (R07, R08, R09 on an earlier SHA, R15), PARTIAL 10, NOT RUN 1, blocked 0 (`~/cthulhu-evidence/release/gates.md`; the CI run ids are listed there).
- Delivery receipts and reviews for tickets 01–08: `~/cthulhu-evidence/cthulhu/NN/`.
- S2 notetaker: `~/cthulhu-evidence/s2/` (blind exam 28/29 in the box + 1 external). Audit and X-ray of 2026-12-03: `~/cthulhu-evidence/auditoria/2026-12-03/`, `~/cthulhu-evidence/radiografia/2026-12-03/`. Research: `~/cthulhu-evidence/research/2026-12-03-x/findings.md`. Design lab: `~/cthulhu-evidence/design/2026-12-03-mission-control/`.
- **Missing:** time and token savings; cost data; a total-attention log (the Owner-minutes rows of the recaps are pending); the three slices in a row of the success test; a comparison against a well-configured native agent; accuracy of broad Learning explanations.

## 6. Principles
1. **Truth before visualization:** state is derived from real sources; an unknown is shown as unknown, never as success.
2. **Deterministic before the model:** code answers what a rule can answer, and a model is used only for judgement.
3. **The expensive model is spent only on the most valuable decisions.**
4. **Provider improvements strengthen Cthulhu:** roles, knowledge, criteria and evidence belong to Cthulhu, and models are interchangeable.
5. **Optimize accepted deliveries,** never lines, tokens, agent activity or raw PR count.
6. **Every feature preserves the ability to make the next change.**
7. **No new infrastructure without a measured limitation.**

### Positioning: target, not proven superiority (§26)
| Category | Main goal |
|---|---|
| AI coding assistant | Help write code |
| Coding agent | Solve programming tasks |
| Agent orchestrator | Coordinate executions |
| AI app builder | Generate apps quickly |
| Software factory | Automate the build and delivery cycle |
| **Cthulhu (target)** | Automate product engineering with architectural judgement, persistent knowledge and verifiable evolution |

Almost none of Cthulhu's individual capabilities is new. The bet is in how they are integrated.

### Differentiators to demonstrate (5 + 2)
| # | Differentiator | How to demonstrate it | Status |
|---|---|---|---|
| D1 | Adaptive Engineering Intelligence | An agent app and an ERP receive different strategies | hypothesis (R02 PARTIAL: journeys integrated, routing not run as a gate) |
| D2 | Institutional Memory | Switch provider without rebuilding the project's knowledge | hypothesis |
| D3 | Product and Design Judgement | Improve an initial proposal before building it | partial (AER board premise challenged; value challenge integrated with 07, R03 PARTIAL) |
| D4 | Verifiable Autonomy | Integrated PRs with minimal human attention and independent evidence | partial (cross-vendor rejections; merge on exact SHA by `orq2 deliver`; human attention not measured) |
| D5 | Compounding Engineering Knowledge | Fewer recurring defects and lower evolution cost in comparable work | hypothesis |
| D6 | Brownfield Intelligence | Recover a chaotic project: reconstruct, reconcile and stabilize without a rewrite | partial (ProjectAudit of Cthulhu itself) |
| D7 | Contextual Critical Reasoning | Detect contradictions and never let an ambiguous word ("demo") weaken authorized constraints | hypothesis |

### Moat assessment: hypothesis, not a demonstrated commercial moat (§30)
Difficulty to replicate, 1–5: interface and dashboard 1; agent orchestration 2; skills and workflows 2; validated criteria pack 3; longitudinal evaluations 4; institutional intelligence 5.

### Not claimed
- That Cthulhu beats a well-configured native agent on quality, cost, autonomy or cycle time.
- Any time or token saving: none is measured.
- That it can manage hundreds of concurrent PRs.
- Any productivity or economic return, such as the mentor's "9×" or "$25,200/yr". Those are illustrative simulations.
- That builders other than `agy` are isolated: a worktree is not a sandbox.
- That a ticket approval authenticates the Owner: it proves integrity, not identity.
- That the exam's independence is an access boundary: it rests on the brief and a separate folder.
- That Learning explanations of a whole module are accurate enough: known insufficient (ticket 07, L1).
- A new technology category. "Adaptive Autonomous Engineering" is our product framing and a hypothesis to validate.

## 7. Idea parking lot
- 2026-12-03 · Mission Control with the animated cast (the Dreamer for the orchestrator, Edge Octos per agent) and semantic zoom · not built; slice 01 is integrated, so this can be promoted when the Owner decides.
- 2026-12-03 · Recovery Mode (Discover → Reconstruct → Reconcile → Stabilize → Align → Evolve) on a real brownfield repo · promote when an Owner project needs it.
- 2026-12-03 · Critical-reasoning evals: stale memory, a doc that contradicts an ADR, the "demo" ambiguity, instructions inside a retrieved file · promote after the 3 proof slices.
- 2026-12-03 · Knowledge units from Parnas, Ousterhout, Evans, Kleppmann and Ford, added to `criteria/` as principle → criterion → decision → constraint → test · promote when a review cites a missing principle.

## 8. Open decisions for the Owner
- **Ticket 07:** integrated (PR #18, `20ae170`). Open decision: whether to open a Learning-accuracy ticket with a redesigned measurement (judge and reviewer of the same vendor counted differently; stage-1 note in `~/cthulhu-evidence/cthulhu/09-learning-accuracy/etapa-1-negocio.md`, not approved).
- **Owner authentication for protected actions:** (a) document trusted local mode only; (b) require a GitHub PR approval from the Owner's account; (c) a signed commit with a key that agents cannot reach. Recommendation: (a) for V1, (b) before any unattended run · blocks nothing in V1.
