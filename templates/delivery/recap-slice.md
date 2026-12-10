<!--
Path: docs/deliveries/NN/recap-slice.md. When: a slice or project closes, after the gate passes and before
the Owner's demo or acceptance. A fix writes no recap file: one line in the PR (what the user notices, and
the SHA) plus its lesson.
Who fills it: an agent that reads the diff (`git diff <base>..<sha>`), the ticket and the receipt, plus the
spec and the plan decisions when they exist, and writes in the Owner's language (Spanish for this Owner).
The Owner reads it.
Rules: plain language, no code, no file paths in the body (they go in "Sources"). Every claim comes from
the diff or the receipt; if it is not there, do not say it. One page at most.
-->
# Recap · <slice name> · `<short sha>`

## 1. What changed
<Three to five sentences, as the user would notice it. Example line:
"Ahora el agente toma su tarea y deja la evidencia solo; ya no tienes que actualizar el tablero a mano.">

## 2. Value delivered
- **For <user>:** <what they can do now that they could not before>
- **Measured by:** <the success test from the ticket or PRODUCT §2, and its current result if known>

## 3. Patterns used and why
One line each, in words the Owner can repeat.
- **<pattern>:** <why it was needed here>. Example: "service layer: lets web and agents share the rule".
- **<pattern>:** <why>. Example: "state machine: a task can only move forward, so the board cannot lie".
- **<pattern>:** <why>. Example: "idempotency key: if a webhook arrives twice, nothing is counted twice".

## 4. How we know it works
- <N> tests, focused on this slice, all green on `<short sha>`; the receipt drove <journeys> for real.
- Independent review: <verdict and score>; blocking findings: <none | fixed>.

## 5. Risks left
- <risk in plain words> · <what would make it show up> · <who watches it>

## 6. Decisions waiting on the Owner
Each with options and a recommendation, so the Owner answers in one line.
1. **<question>**
   - A: <option> · B: <option>
   - Recommendation: <A or B, and why in one line>
   - Blocks: <next slice or nothing>

## 7. What comes next
<The next slice in docs/BACKLOG.md and what the Owner will see from it; without a backlog, the next ticket or "nothing planned".>

## Sources
Diff `<base>..<sha>` · ticket `tickets/<NN>.md` · receipt `<PR comment or evidence path>` · exam `<evidence path>` · review `<path>` · spec and plan `<paths, when they exist>`

## Metrics for this slice (fill in at close; they feed the V1 pass marks in CTHULHU.md §6; the reviewer blocks on an empty row)
| Metric | Value | Source |
|---|---|---|
| **Headline:** hours from the «aprobado» commit to the merge commit (must not rise across the 3 V1 slices) | | `git log -1 --format=%cI <aprobado sha>` and `<merge sha>` · PR #<N> or head `<sha>` when there is no PR |
| Acceptance command failing on the parent of the first builder commit (else the slice does not count) | yes / no, with the output path | `git rev-parse <first builder commit>^` and the run |
| Owner minutes, learning and decisions (reading the ticket back, answers, the three looks; ≤ 10) | | Owner's one-line minutes |
| Owner minutes, operational supervision (watching, unblocking, relaunching, fixing the environment; target 0) | | Owner's one-line minutes |
| Owner's three looks: plan, receipt, riskiest hunk (`path:line`) | read / not read, each | Owner's one-line minutes |
| What the Owner did not read | <files, hunks or checks left unread; "nothing" only if true> | Owner's one-line minutes |
| Owner interventions | | Orchestrator log |
| Blockers in the first review | | review file |
| Repair rounds (builder) | | branch history |
| Orchestrator product commits (must be 0) | | `git log --author` on the branch |
| Verification receipt from the product's verify skill | yes / no | receipt path |
