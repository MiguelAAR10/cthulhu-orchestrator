# Product: Cthulhu

- **Status:** draft · last changed 2026-12-03 by the mentor's product-value review (sections 23–33), turned into the product doc
- **Sibling docs:** `CONTEXT.md` (repo root, not yet written); `docs/ARCHITECTURE.md`, `docs/CONSTRAINTS.md` (not yet written), `docs/BACKLOG.md`, `docs/adr/`; one folder per delivery in `docs/deliveries/NN/`
- **Operating manual:** `CTHULHU.md`. This file says *what and why*; the manual says *how*.

**Mission: the engineering organization you own.** Cthulhu gives a founder or a team the capabilities of an intelligent software development organization. It does not stop at generating code, running agents or closing tickets. It turns human intent into software that is valuable, maintainable, evolvable and independently verified.

Status words used below:
- **demonstrated:** evidence exists, and its path is given;
- **partial:** artefacts or a partial implementation exist, but the full loop has not run;
- **hypothesis:** this is the product direction, with no evidence yet.

## 1. Problem and users
Models make writing code cheap. They do not make *developing software* cheap. Developing software means:
- understanding problems and making decisions;
- managing complexity and designing experiences;
- preserving the architecture and verifying behaviour;
- evolving a product for years.

A solo founder with agents gets a lot of code and still has no organization behind it. Products drift, branches go unintegrated, quality claims rest on "the model said it is done", and the knowledge is lost when the session or the provider changes.

| Symptom | Evidence |
|---|---|
| Agent work that is "done" but wrong or unverified | S2 notetaker: Codex rejected 5 versions with real defects and accepted the 6th (`CTHULHU.md` §4) |
| Many experiments, no integrated factory | Owner directive of 2026-12-03 ("ten open projects and no finished factory"); `~/cthulhu-evidence/radiografia/2026-12-03/RADIOGRAFIA.md` |
| CI red for weeks while work kept landing | GitHub Actions failed on every push from `f9ba5ed` to `7a6af11`; first green run was 47198258355 on `7e5f492` |
| Lights-off factories fail without human steering | Practitioner research: `~/cthulhu-evidence/research/2026-12-03-x/findings.md` (Horthy, "Why Software Factories Fail") |

| User | What they do with the product | How often |
|---|---|---|
| Founder / Owner | Gives intent, decides value and risk, approves contracts, accepts deliveries | daily |
| Engineering team or CTO (later) | Governs several repositories and aligns agents with developers | daily (hypothesis) |

### The 7 things Cthulhu lets the user do (§24)
| # | Capability | Status | Evidence |
|---|---|---|---|
| 01 | **Build from zero:** idea → researched alternatives → architecture → incremental deliveries | partial | Notetaker S2 (`~/cthulhu-evidence/s2/`); product and delivery templates in `templates/` |
| 02 | **Understand any codebase:** reconstruct the architecture, modules and debt | partial | ProjectAudit (radiografía) of Cthulhu itself (`~/cthulhu-evidence/radiografia/2026-12-03/`); notetaker architecture scout (`~/cthulhu-evidence/s2/arquitectura-notetaker-actual.md`) |
| 03 | **Evolve complex products** without losing coherence | hypothesis | — |
| 04 | **Multiply execution** across agents, providers and models | partial | 2026-12-03: three streams in parallel. Codex built the Mission Control data, Gemini the TUI, Opus the package, each on its own worktree. Merges `62c7f69`, `7a6af11`, `7e5f492` |
| 05 | **Ship with confidence:** tests, reviews, PR and integration on evidence | partial | Cross-vendor rejections that found real defects (Grok: `~/cthulhu-evidence/review/01-mission-control-data/review.md`); CI green `7e5f492`. The PR-on-SHA loop has never run |
| 06 | **Preserve engineering knowledge** across models and sessions | partial | `criteria/`, `CTHULHU.md`, `~/cthulhu-evidence/` in git, ADRs. Switching provider without loss has not been tested |
| 07 | **Become a better engineer:** explanations, diagrams, decisions, evidence | partial | Reports to the mentor (`~/cthulhu-evidence/auditoria/2026-12-03/informe-maestro-v1.html`); every review finding names its principle (`templates/delivery/review-rubric.md`) |

These are outcomes, not seven subsystems to build.

## 2. Value and success test
**Value, in six dimensions (§25):**

| Dimension | Promise | Status |
|---|---|---|
| A · Product Intelligence: build the right thing | It is not obedient by default. It challenges a poor request, researches alternatives and explains consequences; the Owner keeps the final say | partial. 1 case: Atena challenged the AER board premise (`~/cthulhu-evidence/aer-equipo/discovery/ALTERNATIVAS.md`) |
| B · Engineering Intelligence: build it right | It chooses patterns from explicit criteria and says why it rejects the others | partial. `criteria/*.md` written; selection quality not measured |
| C · Execution Intelligence: multiply capacity | A role-based organization replaces the founder's manual supervision | partial. See capability 04 |
| D · Trust Intelligence: autonomy without blind trust | Contracts, tests, permissions, independent review and reproducible evidence, never "the model said done" | partial. Sandbox and blind exam proven in S2; isolation proven only for `agy` (`CTHULHU.md` §4) |
| E · Evolution Intelligence: keep value for years | Each feature preserves or improves the conditions for the next one | hypothesis |
| F · Institutional Intelligence: knowledge outside the model | Knowledge is engineering capital that survives a provider change | hypothesis |

**North Star:** accepted deliveries per hour of human attention, where an accepted delivery is valuable, independently verified and integrated, and quality and maintainability hold.

| Supporting metric | How it is measured | Limit |
|---|---|---|
| **Owner review clock** | The three looks (plan, receipt, riskiest hunk), ≤10 min per slice (`CTHULHU.md` §6) | Measures review only |
| **Total human attention** | Every Owner minute: discovery, coordination, status questions and unblocking. Recorded **separately** from the review clock | Not recorded automatically yet; the recap row is filled by hand |
| Cycle time | Hours from the «aprobado» commit to the merge commit, from git | Comparable only between slices of similar size and risk |
| Cost per accepted delivery | Provider usage per delivery | No quota or usage integration exists; report it as unknown |
| First-pass acceptance | Blockers in the first review | — |
| Escaped defects, rework, recurring-error reduction | Recap rows, `orq learn` | Needs several deliveries |
| Evolution cost | Change cost over time in a product | Needs months |

**Success test:** 3 slices in a row meet the bar in `CTHULHU.md` §6. Until then the result is called a *Release Candidate*, not V1.

**Stop rule:** if 3 comparable slices show no drop in total human attention against the Owner's own method, stop adding capabilities and fix the loop. Do not claim productivity without comparable evidence.

## 3. Out of v1
- Hundreds of concurrent PRs, as in Lauren Tan's scale: review capacity is the bottleneck, so more builders only queue work. Pull it in when the review and integration throughput is measured.
- Strong isolation for Claude and Codex builders: the bwrap box is proven only for `agy`. Pull it in when an unattended or sensitive task needs it.
- Cryptographic Owner authentication: the ticket hash proves the content was not changed, not who approved it. Pull it in before any unattended protected action.
- A web Mission Control: the TUI comes first, and HTML is only an export.
- Automatic provider quota and cost reading: no integration exists.

## 4. Discarded options, in order, with the reason
1. A message bus, Redis or a distributed broker for the orchestrator (2026-12-03, decided by the Owner after evaluation against `criteria/backend.md`): one machine with ≤6 agents has no measured messaging bottleneck. The append-only journal, RAM admission and one-writer-per-zone already give the guarantees. The real bottleneck is the Orchestrator's manual host steps.
2. Rewriting the harness or building a new orchestration generation (2026-12-03, Release Consolidation Directive): the Go harness's guarantees are proven; G0–G7, `dispatch` and the `v2/*` branches are frozen (`CTHULHU.md` §7).
3. A localhost web dashboard first (2026-12-03, Owner decision): 300–600 MB of resident RAM against about 15 MB for a Go TUI next to Herdr.
4. Installing more skills, for example the 40+ generic ECC skills (2026-12-03): the mentor's audit said to reuse what exists first. Only `search-first` was considered.
5. Fixed models per role (2026-12-03, Owner correction): the model is the client's choice; `orq models` only suggests one.

## 5. Evidence on hand
- S2 notetaker delivery: `~/cthulhu-evidence/s2/` (blind exam 28/29 in the box + 1 external; 5 rejected versions).
- The 2026-12-03 audit and X-ray: `~/cthulhu-evidence/auditoria/2026-12-03/`, `~/cthulhu-evidence/radiografia/2026-12-03/`.
- Practitioner research (28 dated sources): `~/cthulhu-evidence/research/2026-12-03-x/findings.md`.
- Mission Control design lab: `~/cthulhu-evidence/design/2026-12-03-mission-control/`.
- CI green: GitHub Actions run 47198258355 on `7e5f492`.
- **Missing:** no accepted slice through the full ticket gate; no total-attention log; no cost data; no comparison against a well-configured native agent.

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
| D1 | Adaptive Engineering Intelligence | An agent app and an ERP receive different strategies | hypothesis |
| D2 | Institutional Memory | Switch provider without rebuilding the project's knowledge | hypothesis |
| D3 | Product and Design Judgement | Improve an initial proposal before building it | partial (AER board premise challenged) |
| D4 | Verifiable Autonomy | Integrated PRs with minimal human attention and independent evidence | partial (cross-vendor rejections; PR loop not run) |
| D5 | Compounding Engineering Knowledge | Fewer recurring defects and lower evolution cost in comparable work | hypothesis |
| D6 | Brownfield Intelligence | Recover a chaotic project: reconstruct, reconcile and stabilize without a rewrite | partial (ProjectAudit of Cthulhu itself) |
| D7 | Contextual Critical Reasoning | Detect contradictions and never let an ambiguous word ("demo") weaken authorized constraints | hypothesis |

### Moat assessment: hypothesis, not a demonstrated commercial moat (§30)
| Asset | Difficulty to replicate (1–5) |
|---|---|
| Interface and dashboard | 1 |
| Agent orchestration | 2 |
| Skills and workflows | 2 |
| Validated criteria pack | 3 |
| Longitudinal evaluations | 4 |
| Institutional intelligence | 5 |

### Not claimed
- That Cthulhu beats a well-configured native agent on quality, cost, autonomy or cycle time.
- That it can manage hundreds of concurrent PRs.
- Any productivity or economic return, such as the mentor's "9×" or "$25,200/yr". Those are illustrative simulations.
- That builders other than `agy` are isolated: a worktree is not a sandbox.
- That a ticket approval authenticates the Owner: it proves integrity, not identity.
- That the exam's independence is an access boundary: it rests on the brief and a separate folder.
- A new technology category. "Adaptive Autonomous Engineering" is our product framing and a hypothesis to validate.

## 7. Idea parking lot
- 2026-12-03 · Mission Control with the animated cast (the Dreamer for the orchestrator, Edge Octos per agent) and semantic zoom · promote after slice 01 is accepted.
- 2026-12-03 · `orq2 deliver`: deterministic host steps (push, PR, receipt) to remove the Orchestrator bottleneck · promote when the waits are measured in slice 01.
- 2026-12-03 · Recovery Mode (Discover → Reconstruct → Reconcile → Stabilize → Align → Evolve) on a real brownfield repo · promote when an Owner project needs it.
- 2026-12-03 · Critical-reasoning evals: stale memory, a doc that contradicts an ADR, the "demo" ambiguity, instructions inside a retrieved file · promote after the 3 proof slices.
- 2026-12-03 · Knowledge units from Parnas, Ousterhout, Evans, Kleppmann and Ford, added to `criteria/` as principle → criterion → decision → constraint → test · promote when a review cites a missing principle.

## 8. Open decisions for the Owner
- **The first proof slice:** approve ticket 01 (Mission Control TUI through the full gate). Recommended by Atena and Astra · blocks the 3-slice count.
- **Owner authentication for protected actions:** (a) document trusted local mode only; (b) require a GitHub PR approval from the Owner's account; (c) a signed commit with a key that agents cannot reach. Recommendation: (a) for V1, (b) before any unattended run · blocks nothing in V1.
