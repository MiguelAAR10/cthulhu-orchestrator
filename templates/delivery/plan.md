<!--
Path: docs/deliveries/NN/plan.md. When: slice or project with 2 or more tasks, after the spec, before any
code (a fix has no plan). Plan review by a vendor independent of the builder (risks only) is optional for one front and required for multiple fronts before building.
An independent reviewer from another vendor always reviews the final HEAD.
Who fills it: the Planner. Criteria: `$CTHULHU/criteria/quality-testing.md` plus the domain files whose trigger fired. It is read as text, never loaded into orq: the Orchestrator starts one
builder per front using `orq2 run --role build` in a worktree. For boxed agy the Orchestrator uses
`orq2 run --role build --box` with the clone as worktree and the ticket, attempt, provider, log and command from `ceremonies.md` step 8. Builders execute the plan task by task
inside their clone or worktree and never change a decision silently: a new decision is added to
§Decisions and reported. Builders only commit; the Orchestrator, on the host, pushes, opens each PR, posts
the receipt and runs the exam. The "docs up to date" task applies Atena's doc diff in the deliverable's last
PR (as its own last commit or not); the Orchestrator never edits docs.
Keep it short: interfaces and steps, not full code.
-->
# Delivery <NN> · <title> · plan

> **For agents:** execute task by task; steps use checkboxes (`- [ ]`). Red test before code: paste its failing run into your findings before implementing. Never delete or disable a test without a note for the reviewer; build no behaviour the ticket does not name.
> Never `git stash`, `reset --hard`, `clean`, or switch branch. Commit after each task. Never push or open a PR: the Orchestrator does.
> Paths in this plan are inside your clone or worktree; the receipt goes to `.cthulhu/receipt.md`, which git ignores here.

**Goal:** <three to five bullets, from the spec>
**Architecture:** <modules touched and the pattern used, citing ARCHITECTURE §n>
**Source:** `docs/deliveries/<NN>/delivery-spec.md` · **Branch:** `feat/<NN>-<slug>` from `<base>@<sha>`

## Global restrictions
- **Permissions:** <action → roles>
- **Exact texts:** <key → user-facing text; tests assert these strings>
- **Design:** <tokens and kit only; no new dependency unless named here>
- **Focused tests:** only touched files and their callers, with each task's command. Never the full suite mid-plan.

## Decisions
Not in the spec: taken here, reported in the final message, and carried back by the "docs up to date" task.
1. **<topic>.** <decision and the reason in one or two lines>
2. **<topic>.** <...>

## File map
| File | Task | Change |
|---|---|---|
| `<path>` (new) | 1 | <what> |
| `<path>` | 2 | <what> |
| `docs/**`, `CONTEXT.md` | N-1 | docs up to date |

## Fronts
Tasks whose files are disjoint are separate fronts. One front = one branch = one PR = one builder, in
parallel; nothing merges commits across fronts. Tasks sharing a file are one front, in order. A front that
depends on another is a PR stacked on that front's branch; the stack is integrated in order. A deliverable
may span several PRs. The "docs up to date" task lands in the deliverable's last PR; its own last commit is optional.
| Front | Tasks | Branch | Stacked on | Builder and workspace |
|---|---|---|---|---|
| A | 1, 2 | `feat/<NN>-a-<slug>` | `<base>` | `<agent · worktree path>` |
| B | 3 | `feat/<NN>-b-<slug>` | front A | `<path>` |

### Task 1: <name>
**Files:** modify `<path>`; create `<path>`; test `<path>`
**Interfaces:**
- Produces: `<signature or type other tasks rely on>`
- Consumes: `<signature from an earlier task, or "nothing">`
- [ ] **Step 1: failing test.** <what it asserts, in CONTEXT words>
- [ ] **Step 2:** `<command>`. Must fail for the expected reason.
- [ ] **Step 3: implement.** <the minimal change>
- [ ] **Step 4:** `<command>`. Must pass.
- [ ] **Step 5: commit.** `<type(scope): message>`

### Task <N-1>: Docs up to date
**Files:** `docs/PRODUCT.md`, `docs/ARCHITECTURE.md`, `docs/CONSTRAINTS.md`, `CONTEXT.md`, `docs/adr/`, the delivery spec.
- [ ] Apply Atena's doc diff: every "Changes §X" of the spec, plus §Decisions above. The builder of the deliverable's last PR commits it in that PR (its own last commit is optional), so it is reviewed on its SHA.
- [ ] Write §10 "Decisions taken while planning" in the spec from §Decisions above.
- [ ] Commit `docs(<NN>): docs up to date with the plan`.

### Task <N>: Gate
Per PR, on its head SHA: red test → implementation → receipt → final review → integration. The blind exam
runs once per deliverable, on its last PR, between that receipt and that review. With more than one front, this plan
was reviewed (risks only) before any builder started; with a single front that review is optional.
- [ ] Builder, in its workspace: focused unit, integration and e2e commands of every task, plus typecheck and lint. Record exit codes.
- [ ] Builder, in its workspace: run `.agents/skills/verify-<product>/SKILL.md` on the final commit; receipt to `.cthulhu/receipt.md`, never committed.
- [ ] Orchestrator, on the host: fetch the branch (boxed builder) or take it from the worktree, push it, open the PR, put the receipt in its body, copy it to `<evidence>/<product>/<NN>/receipt-<short sha>.md`.
- [ ] Orchestrator, last PR only: re-check `exam.sha256` and run the exam boxed (`ceremonies.md` step 10).
- [ ] Independent review on the final HEAD with `review-rubric.md`; no blocking finding open.
