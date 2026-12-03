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
