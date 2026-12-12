# Architecture: Cthulhu

- **Status:** draft · 2026-12-03 · **Stack:** Go 1.25 harness (stdlib, plus Bubble Tea for the TUI branch), Markdown/JSON contracts, Git, bwrap, agent CLIs. Why: `docs/adr/0001-local-first-file-state.md`.
- **The need that drives it:** one founder on one WSL machine directs ≤ 6 concurrent agent sessions across products. The rule that is most expensive to break is "nothing integrates unless it is the exact candidate that was verified against the approved contract". The entry points are `/cthulhu` (a skill), `orq2` (CLI), and `cthulhu` (the TUI, branch `feat/02-mission-control-tui`).
- **Baseline:** `harness-v2` at `7e5f492`, CI green (GitHub Actions run 47198258355).
- **Read this first (2026-12-11):** this is a snapshot of 2026-12-03. Since then tickets 01–08 are integrated: the Mission Control TUI (01) and the deterministic `orq2 deliver` with merge on the exact SHA (02) are now **Current**, although the sections below still list them as Target. The state by capability, with evidence, is `docs/PRODUCT.md` §1.1.

Each section separates two things:
- **Current:** what the code does today, with evidence that was read.
- **Target:** what V1 intends. Target items are **not implemented** unless they are also listed under Current.

The biggest gap, stated once up front: **most code-enforced delivery guarantees live in the `orq slice` path, which `CTHULHU.md` §7 freezes. The V1 delivery chain (`skills/cthulhu/ceremonies.md`) is executed by agents following instructions, gated by a few deterministic commands.** See §8.

---

## 1. C1 · System context

### Current
```mermaid
flowchart LR
  Owner([Owner / founder]) -->|idea, «aprobado», three looks| Cthulhu
  Cthulhu[[Cthulhu<br/>skills + orq2 harness + Mission Control]]
  Cthulhu -->|prompts, briefs| Providers[(Model CLIs:<br/>claude · codex · agy · grok)]
  Cthulhu -->|branches, PRs, CI| GitHub[(GitHub + Actions)]
  Cthulhu -->|panes, liveness| Herdr[(Herdr terminal multiplexer)]
  Cthulhu -->|reads / writes code| Products[(Product repos)]
  Cthulhu -->|receipts, exams, research| Evidence[(~/cthulhu-evidence git repo)]
```
- Cthulhu owns the engineering process, but not the model runtimes. Providers are reached only through their CLIs (`harness/internal/agente`, `harness/internal/terminal/*`).
- Herdr is optional: Cthulhu is terminal-agnostic (`criteria/herdr-sessions.md`), and liveness registration needs a Herdr pane (`harness/internal/cli/vida.go`).

### Target
The same context. Two additions are not implemented:
- the Owner approves from an identity no agent can use (§7, P0);
- the provider quota is readable before each role is assigned. No command exists; `CTHULHU.md` §1 says so.

## 2. C2 · Containers

### Current
```mermaid
flowchart TB
  subgraph Intelligence["Intelligence layer (Markdown, run by agent sessions)"]
    Skill["/cthulhu skill<br/>skills/cthulhu/SKILL.md, ceremonies.md"]
    Criteria["Criteria pack<br/>criteria/*.md"]
    Templates["Templates<br/>templates/product, templates/delivery"]
  end
  subgraph Control["Control layer (Go binary orq2)"]
    CLI["orq2 CLI<br/>harness/cmd/orq · internal/cli"]
  end
  subgraph Views["Views"]
    TUI["cthulhu TUI (branch feat/02, not integrated)"]
    PanelJSON["orq2 panel --json / --html"]
  end
  subgraph Stores["File stores"]
    Tickets["tickets/NN.md"]
    Orq[".orq/ (slices, journal, config)"]
    Ev["~/cthulhu-evidence"]
    Git["git repos + worktrees"]
  end
  Skill --> CLI
  CLI --> Tickets & Orq & Git
  PanelJSON --> Orq & Git
  TUI --> PanelJSON
  Skill --> Ev
```
- **No server, broker or database.** State is files plus git (ADR 0001).
- Mission Control is a **projection** (§4.2), not another store.

### Target
- The TUI is integrated in `harness-v2` and installed by `make cthulhu`.
- The panel reads V1 artefacts (tickets, PRs, receipts) and not only `.orq/` slice state (§4.2, debt D1).

## 3. C3 · Components (Go control layer)

### Current
Layers are enforced by `harness/internal/arch_test.go:16-24` (`TestLosImportsSoloBajan`): a package may import only its own layer or a lower one. The CLI may not talk to the multiplexer or to git directly (`arch_test.go:59-60`).

| Layer | Package | What it guarantees (evidence) | Used by the V1 chain? |
|---|---|---|---|
| 3 | `internal/cli` | Commands, English aliases (`alias.go`, `alias_test.go`) | yes |
| 2 | `internal/app` | Composition: dispatch, integration, worker counting | frozen paths mostly |
| 1 | `internal/ticket` | Contract completeness, revision hash, approval staleness (`ticket.go:214-228`, `:701-720`) | **yes** (`orq2 ticket check [--ready]`) |
| 1 | `internal/panel` | Read-only, bounded projection to the v1 view model (`snapshot.go:38`, `leer_test.go:77 TestLeerNoEscribe`) | yes (Mission Control) |
| 1 | `internal/recursos` | Capacity = min of limits, says who limits (`recursos.go:34-60`, `recursos_test.go:13`) | indirectly: `doctor --ram` only suggests (`cli/doctor_ram.go:14`) |
| 1 | `internal/vida` | Liveness of registered Herdr sessions (`vida_test.go:143-322`) | yes, Herdr only |
| 1 | `internal/slice` | Exam sealing, exact-SHA integration, idempotent close, stale receipts (`slice_test.go:236`, `:529`, `:153`, `:1292`) | **no, frozen** (`CTHULHU.md` §7) |
| 1 | `internal/plan` | Plan JSON loader | no, frozen |
| 1 | `internal/config` | User and project config; `owner` (`config.go:217-220`, default `config.go:320`) | yes |
| 1 | `internal/instinto`, `memoria` | Lessons and memory | partially (`orq learn add`) |
| 0 | `internal/sandbox` | bwrap box: forbidden paths, read-only tickets, builder-only agy profile (`builder.go:32-44`, `builder_test.go:31,80,184`) | yes, agy only |
| 0 | `internal/identidad` | orq vs orq2 binary identity and config dirs | yes |
| 0 | `internal/gitx`, `terminal/*`, `sysinfo` | Adapters: git, Herdr/Orca, /proc | yes |

### Target
- The packages that V1 needs and that are still frozen are reused before anything new is written. In particular, `slice`'s exact-SHA and stale-receipt logic should guard the V1 PR flow (§8, debt D2).

## 4. C4 · Code views of two critical guarantees

### 4.1 Ticket approval integrity

**Current**
```mermaid
sequenceDiagram
  participant A as Atena (agent)
  participant T as tickets/NN.md
  participant C as orq2 ticket check --ready
  participant O as Owner
  A->>T: write draft
  A->>C: check → prints Revision = sha256(ticket minus ## Status)
  O-->>A: «aprobado» (chat)
  A->>T: Status: approved · Approved by: <owner>, date · Approved revision: <sha>
  C->>T: recompute Revision; compare; check approver == config owner
  C-->>A: ready | "approval stale" | "approver not owner"
```
- `Revision` hashes the ticket without its `## Status` block (`ticket.go:214-228`). Any later edit changes it, so `validarEstado` reports the approval as stale (`ticket.go:701-720`). Tested by `ticket_test.go:136 TestRevision` and `cli/ticket_s0_test.go:81 TestTicketAprobacionVieja`.
- The approver name must equal the configured `owner` (`ticket.go:768`, `config.go:217`).
- **Honest limit:** this is **integrity, not authentication.** The hash is unkeyed, and the approval block is plain text that any process running as the Owner's user can write. An agent that edits the ticket can recompute the sha256 and write a valid-looking approval. The bwrap self-test forbids writing `/var/lib/cthulhu/aprobaciones` (`sandbox/autoprueba.go:186,268`), but **that store does not exist**. No code writes or reads it, and `/var/lib/cthulhu` is absent on this machine.

**Target (not implemented)**
- The Owner's approval is a signature or a record that no agent identity can produce. Two options are under consideration:
  - a commit signed with an Owner-only key that the agent processes cannot read;
  - an approval made on GitHub by an account the agents do not hold.
- On a single-user machine both need a real separation of credentials. Until it exists, `CTHULHU.md` must say "approval integrity, trusted local mode" (ADR 0002).

### 4.2 Mission Control projection (`panel.Snapshot`)

**Current**
```mermaid
flowchart LR
  S["Snapshot(root)<br/>snapshot.go:38"] --> P[readProduct :146]
  S --> M[readModels :179]
  S --> R[readResources :197<br/>/proc/meminfo, vida records, herdr panes 1s]
  S --> B[buildBacklog :300]
  S --> W[buildWorkstreams :372<br/>+ checkedOutBranches :264]
  S --> D[buildDecisions :427]
  S --> E[buildEvidence :452]
  S --> V[(ViewV1 JSON, schemaVersion 1)]
```
- **Read-only and bounded.** Files are opened with `O_NOFOLLOW` and size caps. Nothing is written (`leer_test.go:77`). Symlinked sources and a symlinked `.git` are ignored (`snapshot_test.go:126,145`).
- **Unknown stays unknown.** A missing source keeps its provenance (`snapshot_test.go:108`), and absent data never becomes zero (`modelo_test.go:134`).
- **Debt D1:** it projects the *historical* harness state: `.orq/slices`, `slice.Recibo` and `plan.Plan` (`snapshot.go:300-452`). The V1 chain produces `tickets/NN.md`, branches, PRs and `.cthulhu/receipt.md`, and none of those is read except git branches. On this repo the TUI therefore shows mostly `unknown`. `priorities` and `ideas` have no source (`docs/mission-control/view-model.md`).

**Target (not implemented)**
- The snapshot reads `tickets/*.md` (status, ceremony, revision) and `gh pr list` with check status and the receipt SHA from the PR body, under a timeout. Every field keeps its `source`.

## 5. Deployment (WSL)

### Current
```mermaid
flowchart TB
  subgraph Win["Windows host"]
    subgraph WSL["WSL2 Linux · ~22 GB RAM"]
      Herdr --> Panes["agent CLI sessions<br/>claude · codex · agy · grok"]
      ORQ["~/bin/orq2 (make install2)"]
      Repo["cthulhu-orchestrator + worktrees<br/>(../cthulhu-*)"]
      Ev["~/cthulhu-evidence"]
      Box["bwrap box (agy builder only)"]
    end
  end
  Panes -->|HTTPS| Prov[(Provider APIs)]
  Repo -->|ssh push| GH[(GitHub)]
```
- Install: `make cthulhu` → `scripts/install-cthulhu.sh`, which checks the tools and external skills and links `/cthulhu`.
- Resource check: `orq2 doctor --ram`, which only gives read-only suggestions (`cli/doctor_ram.go:14`). **It does not admit or refuse anything.**

### Target
- Before each launch, an admission step compares the measured free RAM with a per-process budget and queues work that does not fit. `recursos.Calcular`/`Cabe` already compute this (`recursos.go:34-60`), but only the frozen dispatch path calls them.

## 6. Dynamic view · delivery sequence (V1 chain)

### Current (instruction-driven; deterministic gates marked ⚙)
```mermaid
sequenceDiagram
  participant O as Owner
  participant At as Atena
  participant Or as Orchestrator
  participant B as Builder
  participant X as Examiner
  participant R as Reviewer
  participant GH as GitHub CI
  O->>At: idea
  At->>At: premise, 2–3 options, references
  At->>O: ticket read-back
  O->>At: «aprobado»
  At->>Or: ticket ⚙ orq2 ticket check --ready
  Or->>B: brief + worktree/clone (⚙ builder run if agy)
  par build
    B->>B: red test → green → .cthulhu/receipt.md
  and exam
    X->>Or: exam.sh from frozen contract (Or hashes it)
  end
  Or->>GH: push branch, open PR, receipt in body
  GH-->>Or: CI result
  Or->>Or: exam run in box on PR head SHA
  Or->>R: Spec / Standards review on head SHA
  R-->>Or: findings → B repairs (≤ 2 rounds) | accept
  Or->>GH: merge exact SHA
  At->>O: recap + metrics
```
- Only three steps are code-enforced: ⚙ `ticket check`, ⚙ `builder run` (bwrap, agy) and CI.
- These steps are agent instructions with no code guard: hashing the exam, matching the receipt SHA to the PR head, "merge exactly the reviewed SHA", and the repair-round limit.

### Target
- A deterministic `orq2 deliver` (stream D) does the host steps: push, PR, receipt and merge-if-SHA-matches. That removes the Orchestrator as a conversational bottleneck and turns INV-05/06 into code.

## 7. Delivery state machine

### Current
No single state machine exists for the V1 chain. State is spread over three places:
- the ticket's `Status` (`draft` | `approved`, `ticket.go:701`);
- git (branch exists, merged);
- the PR state on GitHub.

The frozen `slice` package does have phases (`IMPLEMENTANDO`, `VERIFICADO`… used by `panel/modelo.go:311`).

### Target (not implemented)
```mermaid
stateDiagram-v2
  [*] --> Draft
  Draft --> Approved: Owner approves revision
  Approved --> Draft: contract edited (revision changes)
  Approved --> Building: plan + resources admitted
  Building --> Verifying: candidate SHA + receipt
  Verifying --> Repairing: defect found
  Repairing --> Verifying: new SHA (re-verify)
  Repairing --> Blocked: 2 failed rounds on one premise
  Verifying --> Accepted: gates pass on SHA
  Accepted --> Integrated: merge of that SHA verified on base
  Integrated --> Closed: recap + metrics recorded
  Building --> Blocked: environment / budget
  Blocked --> Building: safe resume
```
- Derive the states from the existing stores (ticket, git, PR, receipt) rather than adding a new state file. This is ADR 0001's rule: views are projections.

## 8. Trust boundaries

| Guarantee | Mechanism (evidence) | Holds in Trusted Local mode | Holds in Isolated (agy box) mode | Honest limit |
|---|---|---|---|---|
| Contract not edited after approval | sha256 revision, stale check (`ticket.go:214,701`; `TestTicketAprobacionVieja`) | yes, as integrity | yes | Unkeyed hash: detects edits, does not stop a re-approval forged by a same-user process |
| Only the Owner approves | approver name == config `owner` (`ticket.go:768`, `config.go:217`) | **no**, a name is not an identity | no | Authentication is not implemented. `/var/lib/cthulhu/aprobaciones` is guarded by the box self-test but does not exist |
| Builder cannot read credentials or evidence | bwrap forbidden paths (`sandbox/builder.go:32-44`, `TestBuilderSinRutasProhibidas`) | **no** (worktree builders run as the Owner) | yes | Only agy has a box profile (`builder.go:14-16`). Claude and Codex builders are unboxed |
| Builder cannot edit the contract | tickets mounted read-only (`TestBuilderTicketsSoloLectura`) | **no** | yes | In a worktree the builder can edit `tickets/`. Only the `ticket check` re-run catches it |
| A worktree separates changes | git worktree, one branch per front | yes, for **changes only** | n/a | A worktree is not a security sandbox |
| The exam is blind | separate evidence folder plus brief; Orchestrator records the sha256 | partly | partly | The examiner's blindness rests on its brief and cwd, not on an access boundary (`CTHULHU.md` §4) |
| The exam was not altered | sha256 recorded before the build, re-checked before the run | by instruction | by instruction | Code-enforced only in the frozen `slice` path (`TestExamenModificadoMientrasCorreBloquea`, `slice_test.go:1292`) |
| The receipt matches the integrated commit | receipt names the PR head SHA; reviewer compares it | by instruction | by instruction | Code-enforced only in `slice` (`TestIntegraElSHADelRecibo`, `slice_test.go:236`) |
| Mission Control cannot change state | read-only `O_NOFOLLOW` reader (`TestLeerNoEscribe`) | yes | yes | — |

## 9. Domain invariants: what enforces each

The counts come from reading the tests named. "Frozen" means the test exists but guards the `orq slice` path, which V1 does not run.

| ID | Invariant | Enforced by | Evidence |
|---|---|---|---|
| INV-01 | A delivery cannot exceed the authorized contract | **INSTRUCTION ONLY** | Spec review list (`templates/delivery/review-rubric.md`). No code compares the diff to the ticket scope. The frozen `slice` zone tests (`TestTrampaBloqueaSinPisarElAlcance`) are not in V1 |
| INV-02 | Changing scope voids the approval | **CODE** | `ticket_test.go:136 TestRevision`, `cli/ticket_s0_test.go:81 TestTicketAprobacionVieja` |
| INV-03 | Two builders never write the same conflicting zone at once | **INSTRUCTION ONLY** in V1 (frozen CODE) | V1: "one writer per zone" in `ceremonies.md`. Frozen: `slice_test.go:685 TestZonaSigueConSuWorker` |
| INV-04 | The builder does not control its own acceptance evidence | **PERMISSION** (agy box) / **INSTRUCTION** (other CLIs) | `TestBuilderSinRutasProhibidas` keeps `~/cthulhu-evidence` out of the box. A worktree builder is unconstrained |
| INV-05 | A receipt never authorizes a different commit | **INSTRUCTION ONLY** in V1 (frozen CODE) | Frozen: `slice_test.go:233 TestIntegraElSHADelRecibo`, `:150 TestSinProgresoBloqueaYReintentarInvalidaRecibosViejos` |
| INV-06 | Not declared integrated before integration is checked | **INSTRUCTION ONLY** in V1 (frozen CODE) | Frozen: `recuperable_test.go:192 TestAceptadoSoloConElCommitEnMain` |
| INV-07 | A restart does not duplicate external effects | **INSTRUCTION ONLY** in V1 (frozen CODE) | Frozen: `slice_test.go:526 TestDosCierresSimultaneosNoIntegranDosVeces`, `sellos_test.go:68`, `recuperable_test.go:124`. V1 PR/push steps have no idempotency key |
| INV-08 | Unknown is never shown as success | **CODE** | `panel/snapshot_test.go:108`, `panel/modelo_test.go:121 TestFaseDesconocida`, `:134 TestSinDatoNuncaCero` |

**Totals for the V1 chain: CODE 2 (INV-02, INV-08) · PERMISSION 1, agy box only (INV-04) · INSTRUCTION ONLY 5 (INV-01, 03, 05, 06, 07).** Four of those five already have tested code in the frozen `slice` package, so the cheapest way to harden V1 is to reuse it, not to write new guards.

## 10. Patterns chosen and rejected

| Pattern | Chosen or rejected | Reason |
|---|---|---|
| Layered modular monolith, imports only go down | chosen | Enforced by `arch_test.go`. One binary and one developer, with the boundaries tested |
| File + git state, views as projections | chosen | ADR 0001 |
| Append-only journal (`.orq/diario.jsonl`) | chosen | Gives an audit trail without a store service. Read by the panel, tail-bounded at 256 KiB (`panel/leer.go:21`) |
| Resource admission by measured RAM | chosen (frozen path) | `recursos.Calcular`. In V1 it is advisory only (§5) |
| Message bus, Redis, external DB, microservices | rejected | ADR 0001: no measured bottleneck. Reopen triggers listed there |
| Distributed workflow engine | rejected | `orq plan`/`dispatch` were frozen for lack of use (`CTHULHU.md` §7). Revisit only with measured queueing |

## 11. Criteria thresholds are justified defaults, not laws

The six thresholds the mentor flagged, with the recommended wording. Not edited here; `criteria/` belongs to another stream.

| Threshold | Where | Recommended wording |
|---|---|---|
| New module needs ≥ 2 callers or two adapters | `criteria/backend.md:24` | "…or one caller when the module is a security, trust or complexity boundary (it hides a decision that changes independently)" |
| Background job beyond 500 ms p95 | `criteria/backend.md:21` | "Default 500 ms; derive the real cut from the journey's latency budget (`production.md` #2) and consistency needs" |
| ≤ 15 tools per agent | `criteria/ai-agents.md:16` | "Starting default 15; raise or lower it from tool-call accuracy measured on the golden set" |
| Golden set ≥ 20 cases | `criteria/ai-agents.md:20` | "Cover every behaviour class and risk first; 20 is a floor for small agents, not a target" |
| Interactive p95 ≤ 300 ms | `criteria/production.md:14` (and the 300 ms skeleton in `frontend-ux.md:21`) | "Default for user-facing request/response endpoints; set per journey in the ticket's NFRs" |
| Reviewer of another vendor | `criteria/quality-testing.md:20`, `criteria/ai-agents.md:15` | "Reduces some shared blind spots; it is not proof of independence or correctness. The evidence still decides" |

## 12. Top risks (ordered)

1. **The documentation runs ahead of the code.** Five of eight invariants rely on agents following instructions. Mitigation: wire the frozen `slice` guards for exact SHA, stale receipt and idempotent close into a deterministic `orq2 deliver`.
2. **Approval authentication.** A same-user agent can forge an approval that `--ready` accepts. Mitigation: ADR 0002 trusted-local labelling now; a separate Owner credential later.
3. **Mission Control shows the old process.** It reads `.orq/` slice state while V1 lives in tickets and PRs, so the founder sees `unknown` for real work. Mitigation: read `tickets/` and PRs (debt D1).
