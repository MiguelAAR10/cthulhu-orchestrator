# Backlog: Cthulhu

- **Status:** 2026-12-03 · **Next slice:** S1 (ticket `tickets/01-mission-control-tui.md`, awaiting the Owner's «aprobado»)

## 1. Sequence
```
S1 ──► S3
S2 (parallel with S1, other repo)
S1 ──► S4 ──► S5
S6, S7, S8: after the 3 proof slices
```

| Slice | What the user gets (value) | Depends on | Parallel with | Files it owns | Cthulhu capability it proves | Status |
|---|---|---|---|---|---|---|
| **S1 · Mission Control TUI acceptance** | One `cthulhu` command shows decisions, streams, evidence, RAM and models at 80 columns, with unknowns shown as unknown | nothing | S2 | `harness/cmd/cthulhu/`, `harness/internal/missioncontrol/` | D4 Verifiable Autonomy: first run of red-on-parent, verify skill, hashed exam, PR on the SHA, cross-vendor review | ticket written, awaiting «aprobado» |
| **S2 · Landing copy truth** | The public Cthulhu page stops claiming v1.0.0, 86 tests and `orq slice`, and shows the honest capability statuses | nothing | S1 | landing repo `data/devtools.ts`, `data/lab.ts` | D3 Product judgement and delivery on a second repo | todo |
| **S3 · Metrics from recaps** | `orq metrics` prints the recap rows of S1 and S2 and refuses a blank one | S1, S2 | — | `harness/internal/cli/metricas.go` | D5 Compounding: the cost curve becomes auditable | todo |
| **S4 · Mission Control on the current SDLC** | The panel reads tickets, `docs/deliveries/` and PRs, not only the historical `.orq/slices` | S1 | S2 | `harness/internal/panel/` | Truth before visualization (mentor P1) | todo |
| **S5 · Animated cast and semantic zoom** | The Dreamer and an Edge Octo per live agent, animated from real state; drill down overview → stream → task | S4 | — | `harness/internal/missioncontrol/` | Founder experience and capability 07 | todo |
| **S6 · `orq2 deliver`** | Push, PR and receipt run as one deterministic command, with no conversation | S1 | S4 | `harness/internal/cli/deliver*.go` | Removes the Orchestrator bottleneck (mentor P1) | todo |
| **S7 · Critical-reasoning evals** | A fixture repo with a stale doc, a contradicting ADR, the "demo" ambiguity and an injected instruction; Atena must flag each case | S3 | — | `evals/critical-reasoning/` | D7 Contextual Critical Reasoning | todo |
| **S8 · Recovery Mode on a real brownfield repo** | Discover → Reconstruct → Reconcile → Stabilize on one real Owner repo, with no rewrite | S7 | — | that repo's `docs/` | D6 Brownfield Intelligence | todo |

Parallel rule: two slices run at the same time only if their "Files it owns" do not overlap.

## 2. Slice detail

### S1 · Mission Control TUI acceptance
- **In:** the acceptance commands in `tickets/01-mission-control-tui.md`; the fixes from Codex review round 1.
- **Out:** new data fields, write actions, web, mascots.
- **Value / acceptance:** given the v1 golden fixture, when `COLUMNS=80 cthulhu --once` runs, then the 80-column frame renders with `unknown (source)` for nulls and only the four AER tokens.
- **Proves for Cthulhu:** the first slice counted toward V1, with cycle time measured from the «aprobado» commit to the merge.

### S2 · Landing copy truth
- **In:** a copy update that reuses `ToolPage`; the statuses from `docs/PRODUCT.md` §1–§2.
- **Out:** new layout and the design lab (the ticket names the pattern to reuse).
- **Value / acceptance:** the strings `v1.0.0`, `86 tests` and `orq slice` are gone, and each capability shows its PRODUCT.md status. The exam checks the strings.
- **Proves for Cthulhu:** delivery in a second repo with its own `AGENTS.md` process.

### S3 · Metrics from recaps
- **In:** read `docs/deliveries/NN/recap-slice.md` metric rows.
- **Out:** a new recorder.
- **Value / acceptance:** `orq metrics` prints the cycle time and total attention for S1 and S2, and exits non-zero on a blank row.
- **Proves for Cthulhu:** the North Star is computed from evidence, not from memory.

## 3. What this order costs
The Owner does not get the animated cast (S5) or one-command delivery (S6) until the gate itself is proven by S1–S3. That is the point. The mentor's main risk is the distance between the documentation and its execution. Visual work and automation built on an unproven loop would hide that gap rather than close it.

## 4. Not in the backlog
See PRODUCT §3 (out of v1) and §7 (idea parking lot).

## 5. Field needs from AIRI (2026-12-12, Owner)
Raised in the first real brownfield use (AIRI). Each becomes a ticket only when it is next; order below.

| # | What the Owner gets | Why (evidence) | Status |
|---|---|---|---|
| 09 | Every ticket as a page he understands, from one template, with name and history | AIRI ticket pages were hand-made, lost in temp folders, unreadable | ticket `tickets/09-ticket-page-template.md`, draft |
| 10 | One board with every ticket by step, % and models | No overview; he asks agents where things are | ticket `tickets/10-ticket-board.md`, draft |
| R1 | Retire orq v1: `templates/claude-settings.json` installs `orq gate`/`contexto`/`relevo` of the legacy binary; switch to `orq2 gate` only, rename `orq` → `orq2` in docs, then remove `~/bin/orq` once no settings file calls it | 166 settings files still call `~/bin/orq`; `orq2 gate` gave the same verdicts on 6 dangerous commands (12/12) | fix, to write |
| R2 | Retire the legacy role skills `skills/orq-atena`, `orq-orchestrator`, `orq-planner`, `orq-ruta`: the external audit (`~/cthulhu-evidence/skills-audit/2026-12-12/report.md`, gpt-6.3-astra) rates them REMOVE (broken YAML, frozen workflow) and `orq-ruta` MERGE into `cthulhu`. They are wired into Go: `scripts/install-cthulhu.sh:161`, `harness/internal/cli/guias_orq2.go`, `tarjeta_guia.go`, `orq2_test.go:304`, `skill_cthulhu_test.go:60`, so removal is a builder ticket, not a file delete | Owner «OK ambos» 12/12; builders of AIRI 01/02 made 0 Skill calls | fix, to write |
| 11 | Discovery Studio by stages: business (personas, flows, checkboxes the Owner marks) → references → architecture (pattern, trade-offs, scale, deploy, contradictions) → decision; rendered from a Markdown discovery file, not hand-written per ticket | v3 Decision Studio was approved but its content was hand-written; the AIRI session jumped from code greps to a ticket with no personas | after AIRI ticket 01 discovery is done by hand once |
| 12 | Scout kit: prompt templates for cheap fast models (internal code scout, external reference scout on public repos and products, verifier scout that rechecks claims with file:line or a link) | AIRI session used 2 Haiku scouts, no reference scout, no verification; frontier agents drift on one bad term | after 11 |
| 13 | Brownfield preflight and identity: `/cthulhu` on first contact maps the repo's AGENTS.md, CLAUDE.md, hooks, skills and rules against Cthulhu and proposes adapt/replace/retire; every answer starts with the session identity | AIRI AGENTS.md kept M0 gates, two queues, a stale CONTEXT.md and v1 hooks | after R1 |
| 14 | Essential skill repair: fix the `cthulhu` skill contradictions (brief template says "none for a fix" while `ceremonies.md:87` says a fix runs the existing verify skill; `templates/delivery/brief.md:41` `questions.md` vs `harness/internal/app/run_records.go:223` `question.md`), then land R2 with its Go wiring and tests. Not the other 30 skills | External audit 12/12 and codex-guia review 13/12; AIRI 01/02 builders were told to skip the verify skill | fix, first |
| 15 | Universal verification: each project declares its verify command and its required GitHub check in `.orq/config.json`, reusing the existing `checks` block (`harness/internal/config/config.go:105-125`, `harness/internal/app/check.go:21-32`); remove the hard-coded `make ci` (`harness/internal/app/deliver_authority.go:123`, `app/update.go:220`) and check name `ci` (`harness/internal/app/deliver_github.go:119-123`). The builder can never weaken the declared checks | Today a project tested with `npm test`, `pytest` or `go test`, or a check not named `ci`, is refused: Cthulhu only fits AIRI | slice, after 14 |
| 16 | Evidence per acceptance criterion: the receipt has one row per criterion with test, result and evidence tied to the commit; `orq2 deliver` holds when a row is missing (presence only, the reviewer judges validity) | AIRI 01 got two accepts while the browser reload and the «Soy Sofía» greeting were never exercised | slice, after 15 |
| 17 | Run metrics: `orq2 run list` shows duration, attempts, concurrency and idle gaps from the existing diary (read-only); then record peak RAM (`memory.peak`) and wait time per run (`harness/internal/app/run_process.go:177-199` stores only start and end) | 12/12 AIRI runs: 73 min agent time, 36 min unexplained gap; no RAM history | fix, after 16 |
| 18 | Model per job, by cost: the strongest models (Fable, Codex Astra) only plan, analyse and review; builders get the cheapest model that fits the size (Sonnet for a small fix, Opus for a slice). `orq2 modelos` lists `gpt-6.2-*` while the installed Codex is `gpt-6.3-astra`, and `orq2 ticket check` warns on `claude/sonnet` for build | 13/12: Codex Astra was launched as the 14A builder; the catalog already said Codex Astra is for one key decision only; the Owner called it a flamethrower to light a match | fix, with 14A |

Order agreed 13/12 (Brain + codex-guia): 14 → 15 → 16 → 17, before 09/10. Row 14 is split into 14A (contradictions, building now), 14B (live regression scenarios), 14C (retire legacy skills), 14D (split the skill, only if 14B shows a gain). 09 now uses the Studio style of AIRI ticket 02 (Owner, 13/12) (they improve how Cthulhu looks, not how it works). Frozen: adaptive parallelism, task DAG, multi-machine (no infra without evidence).

Rule kept: Cthulhu changes only when a real product shows the need; AIRI ticket 01 is the pilot for 11–13, done by hand first, then codified.
