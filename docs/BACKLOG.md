# Cthulhu backlog

## Current priorities · 2026-12-14

**Proposed now · 09 Studio preview + 14B trial, both before 15.** The Owner reports that repeated long text in place of Studio creates a risk of approving misunderstood scope. Move the decision summary forward from the December 13 sequence. Splitting 09 requires the Owner to review the revised scope. Both 09 and 10 remain unchanged drafts. Only 14A was approved under ticket 14.

**Delivered · 14A.** [#24](https://github.com/MiguelAAR10/cthulhu-orchestrator/pull/24) and [#25](https://github.com/MiguelAAR10/cthulhu-orchestrator/pull/25) merged into `main` through `60c1b50` on December 14. Ticket `tickets/14-skill-contradictions.md` covered nine corrections and ten static checks. All 11 acceptance criteria passed, along with independent review and the sealed exam. Live behavior remains to be observed.

### Ongoing initiatives

**Product decisions · Atena as PM.** At discovery and whenever evidence changes, challenge the proposed solution against the user's business flow. Identify the smallest useful change, its expected outcome and a countermetric. For 09, compare the share of approvals reopened over misunderstood scope and watch time to decision. After release, review both against the baseline with the Owner, then keep, iterate or drop the change and reorder the backlog. Use existing reviews without adding a gate.

**Studio · Proposed first part of 09.** The [skill instruction](../skills/cthulhu/SKILL.md#L107) writes to `/tmp` and skips fixes. [Canvas](../harness/internal/ticket/canvas.go#L107) rejects fixes. For the 14B decision, try an AIRI 02-style preview from the checked ticket. Open the same durable page for each revision, including fixes. In the Owner's language, show who benefits, what changes, what stays out, how to try it and the exact decision. Check that the page and short readback agree after an edit. Keep technical detail expandable.

**09 FR12 · Decision deferred.** The draft would hold the request for merge approval when no required skill was loaded. Separate what the project requires, what the runner observed loading and what the evidence demonstrates. Show unknown when loading is unobservable. Report zero only with complete observations, and identify when no skill applies. A load alone cannot prove use. Review the proposed hold with the Owner separately from the preview.

### Delivery and measurement

Run 09 preview work and 14B preparation in parallel when files are disjoint. Use their findings to revisit 15. The same ownership rule applies to 18 and other independent work.

**Before 14B · Check the installation.** The installed skill linked to a checkout on the documentation branch and still had the earlier content after merge. The installed files for this local profile at `4a03897` matched `main` at `60c1b50` byte for byte. Repeat the comparison before the trial and record the revision used. Track a stable installation independent of branch switches as a follow-up.

1. **14B · Observe the 14A instructions.** In isolated fixtures, give a builder a fix with a local verify skill and one without. Include a blocked task and a deliberately untested journey. Record what the builder actually runs on the final commit, the fallback commands and exits, the `.cthulhu/question.md` handoff with exit 75 and whether review flags the gap. Compare expected and observed behavior, record failures and stop after the trial.
2. **15 · Verify across projects after the 09 preview and 14B.** Use policy tracked on the trusted remote base or a sealed snapshot. Git ignores `.orq/` (`harness/internal/app/proyecto.go:131–145`), so the builder’s local config cannot authorize delivery. Reuse `checks` and preserve every required local guard and GitHub check. Show a project with a different command and multiple named checks passing on the candidate SHA. Hold delivery for missing, stale or failing checks and prove a builder change cannot relax policy. Retain `make ci` and `ci` as defaults for existing projects. Cthulhu's own `orq2 update` keeps its separate `make ci` gate.
3. **16 · Account for each criterion after 15.** Match stable IDs from the approved ticket to one receipt row each, with test, result, evidence and exact candidate SHA. Test a complete receipt and hold delivery for missing, duplicate, unknown, incomplete, failed or stale rows. For multiple fronts, require all criteria on the integrated SHA. Bind review to the receipt digest so a changed PR body cannot substitute new evidence on retry. A human reviewer checks that the evidence actually demonstrates the claimed behavior, including reload and the greeting in AIRI 01.
4. **17a · Explain elapsed time after 16.** Read the existing diary without changing it. Add duration, concurrency and gaps alongside the existing attempt number in `orq2 run list`. Test overlapping and disjoint intervals. Sum agent time separately and use the union of active intervals to find uncovered time. Treat missing events as unknown. Keep process exit and cleanup verdict separate. Run `be1f90bf1761` had exit 0 and `fallo` with `zsh` and `sleep` holders. Recheck `5e9fd6a2a86b` was `ok`.
5. **17b · Capture missing measurements after 17a.** Record peak RAM from `memory.peak` and wait time from observed wait boundaries. Test measured values and unavailable data. Show unknown for old or unsupported runs. An unexplained gap alone cannot establish wait time.
6. **Later · Complete 09 before 10.** Revisit the remaining 09 scope after 17. Verify that one template preserves ticket names and history before building the full board.

**18 · Parallel proposal.** Originally paired with 14A. Reconcile the model catalog and ticket warnings when ownership permits. Test that a small fix can use Sonnet without a build warning, a slice can use Opus and recommendations reserve expensive models for planning, analysis and review.

**14C = R2.** After 14B, schedule the legacy skill migration with its installer, Go references and tests together. Confirm the installed guidance still works. **14D** stays conditional on 14B showing a measurable benefit from splitting the skill. Neither is a prerequisite for 15.

### AIRI field needs and evidence

The Owner raised these needs on December 12 during the first brownfield use. Keep the original IDs. Write a ticket when the need comes next. AIRI 01 is the manual pilot for 11–13. Codify only what real product work demonstrates. Adaptive parallelism, a task DAG and multi-machine execution stay frozen pending evidence.

| # | What the Owner gets | Why (evidence) | Status |
|---|---|---|---|
| 09 | Every ticket as a page he understands, from one template, with name and history | AIRI ticket pages were hand-made, lost in temp folders, unreadable | ticket `tickets/09-ticket-page-template.md`, draft |
| 10 | One board with every ticket by step, % and models | Without an overview the Owner asks agents where things are | ticket `tickets/10-ticket-board.md`, draft |
| R1 | Retire orq v1. `templates/claude-settings.json` installs `orq gate`/`contexto`/`relevo` of the legacy binary. Switch to `orq2 gate` only, rename `orq` → `orq2` in docs, then remove `bin/orq` once no settings file calls it | 166 settings files called `bin/orq`. `orq2 gate` gave the same verdicts on 6 dangerous commands (12/12) | proposed fix |
| R2 | Retire the legacy role skills `skills/orq-atena`, `orq-orchestrator`, `orq-planner`, `orq-ruta`. The external audit (`cthulhu-evidence/skills-audit/2026-12-12/report.md`, gpt-6.3-astra) rates them REMOVE (broken YAML, frozen workflow) and `orq-ruta` MERGE into `cthulhu`. They are wired into Go at `scripts/install-cthulhu.sh:161`, `harness/internal/cli/guias_orq2.go`, `tarjeta_guia.go`, `orq2_test.go:304`, `skill_cthulhu_test.go:60`, so removal needs a builder ticket | Owner «OK ambos» 12/12. Builders of AIRI 01/02 made 0 Skill calls | 14C, proposed |
| 11 | Discovery Studio from business (personas, flows, checkboxes the Owner marks) → references → architecture (pattern, trade-offs, scale, deploy, contradictions) → decision, rendered from a Markdown discovery file | v3 Decision Studio was approved but its content was hand-written. The AIRI session jumped from code greps to a ticket with no personas | after AIRI ticket 01 discovery is done by hand once |
| 12 | Scout kit with prompt templates for cheap fast models (internal code scout, external reference scout on public repos and products, verifier scout that rechecks claims with file:line or a link) | AIRI session used 2 Haiku scouts, no reference scout, no verification. Frontier agents drift on one bad term | after 11 |
| 13 | Brownfield preflight and identity. `/cthulhu` on first contact maps the repo's AGENTS.md, CLAUDE.md, hooks, skills and rules against Cthulhu and proposes adapt/replace/retire. Every answer starts with the session identity | AIRI AGENTS.md kept M0 gates, two queues, a stale CONTEXT.md and v1 hooks | after R1 |
| 14 | 14A corrected the template after AIRI briefs said “none for a fix”. The template now follows `ceremonies.md:87`. It aligned `templates/delivery/brief.md:41` (`questions.md`) with `harness/internal/app/run_records.go:223` (`question.md`). R2 and the other 30 skills stayed outside 14A | External audit 12/12 and codex-guia review 13/12. AIRI 01/02 builders were told to skip the verify skill | 14A merged, 14B–D above |
| 15 | Universal verification. Declare the verify command and all required GitHub checks using the `.orq/config.json` checks format (`harness/internal/config/config.go:105-125`, `harness/internal/app/check.go:21-32`). Generalize delivery’s `make ci` (`harness/internal/app/deliver_authority.go:123`, separate self-update at `app/update.go:220`) and check name `ci` (`harness/internal/app/deliver_github.go:119-123`). The builder can never weaken the declared checks | At discovery a project tested with `npm test`, `pytest` or `go test`, or a check not named `ci`, was refused, limiting delivery to AIRI’s conventions | proposed after 09 preview and 14B |
| 16 | Evidence per acceptance criterion. The receipt has one row per criterion with test, result and evidence tied to the commit. `orq2 deliver` holds when a row is missing (structural checks, reviewer judges validity) | AIRI 01 got two accepts while the browser reload and the «Soy Sofía» greeting were never exercised | proposed after 15 |
| 17 | Run metrics. `orq2 run list` shows duration, attempts, concurrency and idle gaps from the existing diary (read-only). Then record peak RAM (`memory.peak`) and wait time per run (`harness/internal/app/run_process.go:177-199` stores only start and end) | 12/12 AIRI runs showed 73 min agent time, 36 min unexplained gap, no RAM history | 17a → 17b after 16 |
| 18 | Model per job, by cost. The strongest models (Fable, Codex Astra) only plan, analyse and review. Builders get the cheapest model that fits the size (Sonnet for a small fix, Opus for a slice). `orq2 modelos` lists `gpt-6.2-*` while the installed Codex is `gpt-6.3-astra`, and `orq2 ticket check` warns on `claude/sonnet` for build | On 13/12 Codex Astra was launched as the 14A builder. The catalog already said Codex Astra is for one key decision only. The Owner called it a flamethrower to light a match | proposed in parallel |

## Archive · Original sequence of December 3

These S1–S8 dependencies and statuses describe the original plan. Use the current priorities above for scheduling.
```
S1 ──► S3
S2 (parallel with S1, other repo)
S1 ──► S4 ──► S5
S6, S7, S8 follow the 3 proof slices
```

| Slice | What the user gets (value) | Depends on | Parallel with | Files it owns | Cthulhu capability it proves | Status |
|---|---|---|---|---|---|---|
| **S1 · Mission Control TUI acceptance** | One `cthulhu` command shows decisions, streams, evidence, RAM and models at 80 columns, with unknowns shown as unknown | nothing | S2 | `harness/cmd/cthulhu/`, `harness/internal/missioncontrol/` | D4 Verifiable Autonomy through the first run of red-on-parent, verify skill, hashed exam, PR on the SHA, cross-vendor review | ticket written, awaiting «aprobado» |
| **S2 · Landing copy truth** | The public Cthulhu page stops claiming v1.0.0, 86 tests and `orq slice`, and shows the honest capability statuses | nothing | S1 | landing repo `data/devtools.ts`, `data/lab.ts` | D3 Product judgement and delivery on a second repo | todo |
| **S3 · Metrics from recaps** | `orq metrics` prints the recap rows of S1 and S2 and refuses a blank one | S1, S2 | — | `harness/internal/cli/metricas.go` | D5 Compounding with an auditable cost curve | todo |
| **S4 · Mission Control on the current SDLC** | The panel reads tickets, `docs/deliveries/` and PRs, not only the historical `.orq/slices` | S1 | S2 | `harness/internal/panel/` | Truth before visualization (mentor P1) | todo |
| **S5 · Animated cast and semantic zoom** | The Dreamer and an Edge Octo per live agent, animated from real state. Drill down overview → stream → task | S4 | — | `harness/internal/missioncontrol/` | Founder experience and capability 07 | todo |
| **S6 · `orq2 deliver`** | Push, PR and receipt run as one deterministic command, with no conversation | S1 | S4 | `harness/internal/cli/deliver*.go` | Removes the Orchestrator bottleneck (mentor P1) | todo |
| **S7 · Critical-reasoning evals** | A fixture repo with a stale doc, a contradicting ADR, the "demo" ambiguity and an injected instruction. Atena must flag each case | S3 | — | `evals/critical-reasoning/` | D7 Contextual Critical Reasoning | todo |
| **S8 · Recovery Mode on a real brownfield repo** | Discover → Reconstruct → Reconcile → Stabilize on one real Owner repo, with no rewrite | S7 | — | that repo's `docs/` | D6 Brownfield Intelligence | todo |

Two slices run at the same time only if their "Files it owns" do not overlap.

### Original slice detail

#### S1 · Mission Control TUI acceptance
- **In scope** · the acceptance commands in `tickets/01-mission-control-tui.md`. Include the fixes from Codex review round 1.
- **Out of scope** · new data fields, write actions, web, mascots.
- **Value / acceptance** · given the v1 golden fixture, when `COLUMNS=80 cthulhu --once` runs, then the 80-column frame renders with `unknown (source)` for nulls and only the four AER tokens.
- **Proves for Cthulhu** · the first slice counted toward V1, with cycle time measured from the «aprobado» commit to the merge.

#### S2 · Landing copy truth
- **In scope** · a copy update that reuses `ToolPage`. Use the statuses from `docs/PRODUCT.md` §1–§2.
- **Out of scope** · new layout and the design lab (the ticket names the pattern to reuse).
- **Value / acceptance** · the strings `v1.0.0`, `86 tests` and `orq slice` are gone, and each capability shows its PRODUCT.md status. The exam checks the strings.
- **Proves for Cthulhu** · delivery in a second repo with its own `AGENTS.md` process.

#### S3 · Metrics from recaps
- **In scope** · read `docs/deliveries/NN/recap-slice.md` metric rows.
- **Out of scope** · a new recorder.
- **Value / acceptance** · `orq metrics` prints the cycle time and total attention for S1 and S2, and exits non-zero on a blank row.
- **Proves for Cthulhu** · the North Star is computed from evidence, not from memory.

### Original trade-offs
The Owner does not get the animated cast (S5) or one-command delivery (S6) until the gate itself is proven by S1–S3. That is the point. The mentor's main risk is the distance between the documentation and its execution. Visual work and automation built on an unproven loop would hide that gap rather than close it.

### Scope references
See PRODUCT §3 (out of v1) and §7 (idea parking lot).
