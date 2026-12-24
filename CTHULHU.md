# Cthulhu V1: operating manual

Cthulhu is a software factory. It turns an idea into integrated, verified software through product judgement, architecture judgement, a builder confined to its own branch and independent verification. The `orq`/`orq2` harness in this repo is a subordinate piece of it: it provides the rails, and agents cannot cross them.

**Install:** `make cthulhu`. It checks the tools first (go, git, gh and at least one builder CLI, `claude`, `codex` or `agy`, are required; `bwrap` too, since the blind exam of every slice and project runs in its box; `make cthulhu CTHULHU_ARGS=--fix-only` accepts a machine without it: only fixes can be run without bwrap), then the external skills, templates and criteria, builds `orq2` into the Makefile's `BIN` (default `~/bin`), links the `/cthulhu` skill and checks RAM. It also builds `cthulhu` into `BIN` and reports a gap when the binaries on PATH and the skill come from different checkouts or revisions, or have local changes. Use `CTHULHU_ARGS=--relink` to switch an existing skill link to this checkout and `CTHULHU_ARGS=--retire-legacy` to move verified legacy links aside within the Cthulhu profile. It also prints the configured **approver**.
**Binary:** run every command as `orq2`, which `make cthulhu` installs; `orq …` in these docs means `orq2 …`. The `orq` binary is the legacy 1.0 harness: it reads `~/.config/orq/` instead of `~/.config/orq2/` (so another approver) and has no `builder`, `dispatch`, `update` or `doctor --ram`.
**Approver:** `orq2 ticket check --ready` accepts only the Owner named by `owner` in the orq2 config: `~/.config/orq2/config.json`, overridden per product by `<product>/.orq/config.json` (for example `{"owner": "<name>"}`). There is no set command: edit the file. `orq2 config ver` in the product repo shows the effective `owner` and where it came from; `(defecto)` means no file names one and orq2's built-in default applies.
**Start:** in a product repo, type `/cthulhu` followed by your idea, change, complaint or question. Run there, the skill still reads every `templates/`, `criteria/` and `scripts/` path below from this repo, which it names `$CTHULHU` (`skills/cthulhu/tickets.md`).

## 1. Roles: identities, with interchangeable models
**Model: chosen by the client.** `orq models` suggests one per role from cost, quota and task; any CLI agent fits. Spend the expensive judgement model only on judgement roles, and give the Reviewer another vendor than the Builder (`criteria/ai-agents.md` decision 3). No provider quota or balance command is integrated in `orq` yet; when one is, the Orchestrator may check it before choosing. The Examiner's and the Reviewer's models are frozen for a deliverable: chosen when it starts, unchanged until it closes, so quota pressure never downgrades them mid-flight.

| Role | Does | Never does |
|---|---|---|
| **Owner** | Decides value and accepts | — |
| **Atena** | Product intelligence (the `/cthulhu` skill): finds the real problem, challenges the premise, offers 2–3 alternatives, writes the ticket, drafts `docs/PRODUCT.md` and `CONTEXT.md`, proposes every doc diff | Write code |
| **Orchestrator** | Runs the chain after «aprobado» and every host step: prepares each builder's clone, fetches and pushes its branch, opens the PR, posts the receipt and copies it to evidence, runs the exam, integrates, watches resources | Write product code or docs, or add clauses to a contract |
| **Planner** | Writes the architecture, the delivery spec and `plan.md` with its file map and fronts; proposes architecture ADRs | Write product code or change the approved ticket |
| **Scouts** | Research references, map the code, check facts | Write, except the reference scout's one file, `docs/deliveries/NN/references.md` |
| **Builder** | Any CLI coding agent. Owns one front's commits, on its own branch in its clone or worktree only: red test, implementation, its own findings, the doc diff in the deliverable's last PR, a run of the product's verify skill whose receipt it leaves at `.cthulhu/receipt.md` (excluded from git) | Push, open a PR, touch evidence, or work outside its branch |
| **Examiner** | Writes a blind exam from the frozen contract while the build runs; the Orchestrator hashes it and runs it boxed on the PR head after the receipt. An adversarial attacker may probe the same head | Look at the code or the builder's tests |
| **Reviewer** | Checks the change against the product's CONSTRAINTS, the rubric and the blocking conditions of `criteria/` | Give generic "be critical" feedback |

One routing, as an example only (the founder's, for best models without burning Claude quota):

| | Atena | Orchestrator, Planner | Builder | Scouts | Examiner, adversarial attacker | Reviewer |
|---|---|---|---|---|---|---|
| example | Fable | Opus | Codex; Gemini (`agy`) boxed when isolation matters; Opus only when the task needs Claude-level judgement | Codex, Gemini or Haiku | Grok | Codex |

Commands are in English; each Spanish name still works as an alias (`life` = `vida`, `dispatch` = `despachar`, `metrics` = `metricas`, `learn` = `aprender`, `models` = `modelos`, `builder profile` = `builder perfil`, `ticket check --capabilities` = `--capacidades`; `orq2` with no arguments lists them).

## 2. The cycle, scaled to the request (T·C·A·D·D, iterative)
| Ceremony | Translation | Context | Analysis | Development | Documentation |
|---|---|---|---|---|---|
| **answer** | answer directly | — | — | — | — |
| **fix** | one line of value | read the code | the ticket is the contract | red test → one builder → the existing verify skill's receipt → review on blocking conditions → integration | one recap line, one lesson |
| **slice** | premise + 2–3 options, after the references | references scout (if UX/product) + code map | approved ticket → module map, spec "Changes §X", plan with fronts | plan review (when a plan has 2 or more fronts) → one builder and one PR per front (red test → implementation → receipt) ∥ exam written → exam run → rubric review → integration, stacked PRs in order | recap from diff, doc diff landed, metrics |
| **project** | discovery: problem, users, options, discards; `docs/PRODUCT.md` and `CONTEXT.md` drafted | references + repo map | approved ticket → `ARCHITECTURE.md`, `CONSTRAINTS.md`, ADRs → `BACKLOG.md` of vertical slices | same as slice, per slice; disjoint fronts run in parallel | same, plus backlog re-prioritised |

Translation, Context and the ticket happen before the Owner's «aprobado»; everything after it waits for `orq ticket check --ready`. Order: references → premise → interview (or one read-back when the Owner wrote the ticket) → ticket → «aprobado» → architecture → backlog → spec → plan → plan review → build (plan and plan review only at 2 or more tasks). The steps and their owners live in `skills/cthulhu/ceremonies.md` § Delivery chain; `tickets.md` §9 scales them per ceremony. This manual is only the map.

## 3. Artefacts (the sources of truth; the canvas only renders the ticket)
| What | Where |
|---|---|
| Why the product exists, its value, and what was discarded | `docs/PRODUCT.md` ← `templates/product/PRODUCT.md` |
| Domain language | `CONTEXT.md` (repo root, where `domain-modeling` reads it) |
| Modules, contracts, allowed imports, patterns chosen and rejected | `docs/ARCHITECTURE.md` |
| Verifiable rules, each with a sample that must fail | `docs/CONSTRAINTS.md` |
| Why a decision was made | `docs/adr/NNNN-*.md` ← `templates/product/adr/0000-template.md`, accepted by the Owner (the ticket's `## ADR` is only its decision note) |
| What comes next, its dependencies and parallel fronts | `docs/BACKLOG.md` |
| One deliverable's contract | `tickets/NN.md` in the layout of `skills/cthulhu/ceremonies.md` § Ticket layout (= `templates/ticket.md`); `orq ticket check` must pass |
| One delivery's references, spec, plan and recap | `docs/deliveries/NN/` ← `templates/delivery/` |
| What the delivery changes in the living docs | `delivery-spec.md` (slice, project) |
| How agents build it | `plan.md` (a file map; each disjoint front is one branch, one PR, one builder; dependent fronts are stacked PRs) |
| How it is judged | `review-rubric.md` (blocking conditions; each finding names its principle; a fix takes the blocking conditions only) |
| Proof it works | the product's `.agents/skills/verify-<product>/SKILL.md`, created and maintained by Atena on the host, committed through the PR, run by the builder in its workspace. Its receipt (`templates/delivery/verification-receipt.md`) names the PR head SHA; the builder leaves it at `.cthulhu/receipt.md`, and the Orchestrator puts it in the PR body and copies it to the evidence folder. Never committed |
| Blind exam | `<evidence>/exam/<product>-<NN>/`: `contract.md`, `exam.sh`, `cases.md` and their `.sha256`, outside every repo |
| What changed and why it matters | `recap-slice.md` (slice, project); one line in the PR for a fix |
| How each engineering decision is made, and the blocking conditions the review cites (`PR`, `FE`, `BE`, `AI`, `QT`, `OP`, `HS` ids) | `criteria/<domain>.md` in this repo, indexed in `criteria/README.md`; each step loads the files its trigger names (`ceremonies.md` § Delivery chain) |

Every product path is relative to the product repo. A brownfield doc that already exists elsewhere keeps its path (`ceremonies.md` § Delivery chain).

## 4. Guarantees (keep: these are the proven part)
- **Contract integrity.** The ticket is versioned. The approval pins its revision, and editing it afterwards voids the approval (`orq ticket check --ready`).
- **Builder sandbox (agy only).** `orq2 builder run --clone DIR --tickets-ro DIR -- agy …` gives an agy builder bwrap with a read-only ticket and no credential except a builder-only agy profile. Prerequisite once per machine: sign in to agy, then `orq2 builder profile agy`. Proven in S2 with agy only. **Known limit: box profiles for other CLIs are not built yet** (`orq2 builder profile` supports only agy), so Claude, Codex or any other builder works in its own git worktree, outside the box, on its own branch; there the boundary is its brief alone. The exam box (`-- bash`) needs no profile and works whatever the builder.
- **Blind exam.** Once per deliverable. The Examiner writes `exam.sh` from the frozen contract (optional when acceptance is one command with one expected value: the Orchestrator writes that command as `exam.sh`; the Examiner is kept for journeys); the Orchestrator records its sha256 before the build finishes, re-checks it, and runs it with `orq2 builder run` on a clean clone of the last PR's head, with a read-only copy of `tickets/` from that SHA. A check that needs files outside the box is reported apart (S2: "28/29 in the box + 1 external"). Blindness rests on the brief and the folder, not on a box.
- **Harness verifier.** `scripts/verificar-entrega.sh` verifies deliveries to this repo only: it takes a plain clone, builds `harness/cmd/orq` in a clean box, runs the corpus with the trusted `orq` and writes its own `recibo.md`. A product's receipt comes from its own verify skill.
- **Cross-vendor review.** On notetaker S2, Codex rejected 5 versions with real defects and accepted the 6th.
- **Headless runs.** From the Orchestrator checkout, use `orq2 run --ticket NN --attempt K --role ROLE --provider CLI --worktree DIR --log RUTA -- CMD ARGS...`. Add `--box` to reuse the builder box. `orq2 run list` reads the run journal and `orq2 run cancel OP` checks that the worktree is free after cleanup. Admission and branch locks cover only runs started through `orq2 run`. Launches outside it are neither counted nor stopped. The gate hook is not installed. After a supervisor SIGKILL, a writer stays blocked while the previous run has surviving processes in its worktree.
- **Liveness.** `orq2 life` lists supervised PIDs and registered Herdr sessions. `orq life register NAME --panel ID --purpose "…" --for-owner "…"` registers a session in a Herdr pane.

## 5. Delivery rules
- Trust boundary: the builder, boxed or in a worktree, works only on its own branch; every host step (push, PR, receipt, evidence, exam) is the Orchestrator's, as a delivery operation, not product code.
- One front = one branch `feat|fix|refactor|test|chore/<NN>-<slug>` = one PR = one builder, with conventional commits. A deliverable may span stacked PRs, integrated in order. Atena's doc diff lands in its last PR, as its own last commit or not.
- Every builder starts with the six-section brief in `templates/delivery/brief.md`. Use the short form at the end for a repair round, with the goal (finding and verbatim contract), an effort cap and the verify command.
- Red evidence: the builder pastes the failing red run into its findings before implementing. A test is deleted or disabled only with a note the reviewer must accept.
- The review keeps two blocking lists apart, never one blended score: **Spec** (built the right thing; each finding quotes the ticket; behaviour the ticket did not name blocks, on slices as on fixes) and **Standards** (built right; each finding cites a constraint or a criteria id).
- A second failed receipt on one front: the Orchestrator starts a fresh builder from the ticket, the red test and a failure summary, never from the old thread.
- A lesson recorded twice becomes a check (linter, type, test or guard), or its lesson line says why not.
- Gate order, on one SHA: red test → implementation → receipt → (blind exam) → final review → integration. When a plan exists (2 or more tasks), its review comes before any build; with a single front it is optional. Integration happens only on that exact head, with checks green, dependencies met and approval recorded.
- Tests are chosen by risk: static and architecture rules → unit/domain → contract/integration → e2e only for user journeys → agent evals (golden set, tool-call checks, held-out cases) for agent products.
- Resources: run `orq2 doctor --ram` before browsers or parallel builders. If there is no room, queue the work. Ask the Owner only about priority, spend or infrastructure.

## 6. How Cthulhu is judged (V1 close)
**Headline metric:** `orq2 metrics` takes the hours from the «aprobado» commit to the merge commit from Git. Read this duration alongside change size, risk, value, Owner minutes and repair rounds when judging whether the next slice cost more to deliver. A slice counts only if its acceptance command was shown failing on the parent of the first builder commit.

It passes when 3 slices in a row meet all of these:
- **≤ 1 blocker** in the first review;
- **0 product commits** by the Orchestrator;
- the verification receipt comes from the product's own verify skill on the reviewed SHA (never from `scripts/verificar-entrega.sh`, which is the harness's);
- the existing boundary guards are green, with a new one when the ticket names a forbidden import (always in a project);
- the docs are cited and up to date;
- **≤ 10 Owner minutes for learning and decisions** and **≤ 2 interventions** per slice. Include the ticket read-back, answers, decisions and the three looks at the plan, the receipt and the riskiest hunk. Record operational supervision minutes separately, with a target of zero. The recap records what the Owner left unread. When the Owner wrote the ticket, one read-back replaces the interview, and `orq2 ticket check --ready` stays the gate;
- the recap's metric rows are filled (the reviewer blocks on an empty one).

Record the headline hours, the red-on-parent check, the three looks and the repair rounds at every close (`recap-slice.md`).

## 7. Frozen until a real product needs them
- G0–G7 hardening;
- `orq slice` (including `harness/internal/slice`), `orq plan`, `orq2 dispatch` and worker zones: the proven path is `plan.md` read as text plus one builder per front (a worktree, or `orq2 builder run` for agy), started by the Orchestrator;
- branches `v2/g5-memoria`, `v2/panel`, `v2/tui`, `v2/memoria`, `v2/locks`;
- the `harness/internal/perfil/catalogo.json` skill catalog;
- the D1–D41 roadmap;
- the legacy "Resumidor v2" skills (`orq-report`, `orq-restaurar`, `orq-vigia`, `orq-cerrar-slice`).

`docs/manual/` and `docs/harness-v2/` are historical; this manual wins.

Evidence for this freeze: `~/cthulhu-evidence/radiografia/2026-12-03/RADIOGRAFIA.md` and `~/cthulhu-evidence/auditoria/2026-12-03/`.

## 8. External methods reused in place (never copied)
- **Matt Pocock:** `grill-with-docs`, `domain-modeling`, `to-spec`, `to-tickets`, `improve-codebase-architecture`.
- **Lauren Tan (pstack):** `create-verification-skill`, `maintain-verification-skill`, `principle-attack-the-premise`. Installed from `backnotprop/pstack`; confirm provenance against `cursor/plugins/pstack` before adding autopilot or babysit.
- **Renzo's ventia-equipo method**, structure only: the living PRODUCT, delivery specs that say what they change, a plan with a file map, rules as tests.
- **Dex Horthy:** forward pressure (precise context per task) plus back pressure (blind exam, verifier).

**Practitioner sources** for the rules in §1, §5 and §6 (two-list review, Owner's three looks, red evidence, lessons into checks, fresh builder, short fix brief, receipt brief hash and screenshot, complexity gate, frozen exam and review models): Matt Pocock, Dex Horthy, Kent Beck, Simon Willison, Addy Osmani, the No AI Slop manifesto, the Codex docs, Geoffrey Huntley, Boris Cherny, Armin Ronacher, Uncle Bob. Each claim, its link and its date: `~/cthulhu-evidence/research/2026-12-03-x/findings.md`.
