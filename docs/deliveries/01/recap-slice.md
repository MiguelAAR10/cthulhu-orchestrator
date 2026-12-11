# Delivery 01 · Mission Control TUI: recap

- **Value delivered:** in one terminal screen, the Owner sees the products, agents, branches, decisions and evidence. A refresh takes 26 ms, the screen uses 12 MB, and every value names its source or says `unknown`. Data from a project can no longer alter the terminal (escape, control and format characters are replaced at one entry point).
- **Integrated:** PR #3, merge commit `2cdaee32a468ce0cdd7a1c974e2b03f97d7f9163`, merged 2026-12-04T02:41Z with `--match-head-commit bb58e22db4d3f3c2b5a6517a578e8e47af355f2f`. The `cthulhu` and `orq2` binaries were installed at that revision.
- **Cycle time:** about 3 h 47 min, from the Owner's first «aprobado» (`dff74bf`, 2026-12-03 17:54 -05) to the merge (21:41 -05). The builder changed once, Gemini → Codex, because of a quota stop.

## Gate chain
| Step | Evidence |
|---|---|
| Contract approved | revision `cc62e936…` (re-approved after the builder change) |
| Red on parent | `exam/cthulhu-01/red-on-parent-80ba140.txt` |
| Sealed exam on head | 9/9 (`exam-bb58e22.txt`, sha256 in `exam.sha256`) |
| `make ci` | builder receipt, exit 0 |
| GitHub CI | runs 47247811517 and the PR checks: success |
| Independent review | Opus, round 4: **accept**, 0 blockers (`review-bb58e22.md`) |
| Merge on exact SHA | PR #3 |

## Repair rounds
| Round | Head | Reviewer verdict | Cause |
|---|---|---|---|
| 1 | `c50c59c` | reject | FR4, FR5 and FR10 broken outside the exam's geometry; mutants lived; CI red on gofmt (the verify skill v1 was narrower than CI) |
| 2 | `04d3ab8` | reject | terminal escape injection from project data (FR3) |
| 3 | `7b0cc4c` | reject | a soft hyphen made a line 81 columns wide (pre-existing, missed in round 2) |
| 4 | `bb58e22` | **accept** | one sanitizer at model entry closed the whole Unicode category |

## Lessons (each into a rule or a check)
1. **A green exam is not a correct delivery.** The exam passed 9/9 while 5 real defects remained. The cross-vendor reviewer and mutation testing caught them. Rule: the review reads beyond the exam (`criteria/quality-testing.md`).
2. **Local verification must equal CI.** `verify-cthulhu` v2 is `make ci` (fixed during this delivery).
3. **Fix categories, not instances.** Two rounds were spent on single characters before one entry-point sanitizer closed the class.
4. **Review convergence by severity.** A re-review blocks on: an unfixed blocker; a regression; changed code; or a severe contract, security or data defect, even a pre-existing one. Minor findings go to follow-ups.
5. **Decision authority.** Builders decide technical details inside the contract and record them. Only material contract changes stop work for the Owner.

## Follow-ups (non-blocking)
- The `padCell` backstop hides gaps in the entry-point tests (FR3/FR11).
- A field with trailing whitespace shows `?` (FR3).
- Two sanitized fields are never displayed.
- Most panels show `unknown` until tickets 06 (run records) and 03 (V1 sources) land. This is truthful, and expected.

## Skills that actually shaped the output
`tdd` and `principle-test-behavior-not-implementation` (loaded by the builder) and `verify-cthulhu` v2. The pinned catalog skills left no trace in this brownfield slice (audit S01).

## Metrics for this slice (fill in at close; they feed the V1 pass marks in CTHULHU.md §6; the reviewer blocks on an empty row)
| Metric | Value | Source |
|---|---|---|
| **Headline:** hours from the «aprobado» commit to the merge commit (must not rise across the 3 V1 slices) | 3.8 | `git log -1 --format=%cI dff74bf` (2026-12-03T17:54:02-05:00) and `2cdaee3` (2026-12-03T21:41:02-05:00) · PR #3. First approval; re-approved at 07403a0 on 2026-12-03T18:10:00-05:00 after the builder change |
| Acceptance command failing on the parent of the first builder commit (else the slice does not count) | not verifiable · `~/cthulhu-evidence/exam/cthulhu-01/red-on-parent-80ba140.txt` names parent 80ba140 but git gives 07403a0 for the parent of the first builder commit 5e2bd66, and the file shows missing-directory errors, not an exam run | `git rev-parse 5e2bd66^` = 07403a0 |
| Owner minutes, learning and decisions (reading the ticket back, answers, the three looks; ≤ 10) | pending · Owner | Owner's one-line minutes; no record of Owner minutes in `~/cthulhu-evidence/cthulhu/` (searched canal, atena, sesiones, BACKLOG.md) |
| Owner minutes, operational supervision (watching, unblocking, relaunching, fixing the environment; target 0) | pending · Owner | Owner's one-line minutes; not recorded in `~/cthulhu-evidence/cthulhu/` |
| Owner's three looks: plan, receipt, riskiest hunk (`path:line`) | pending · Owner | Owner's one-line minutes |
| What the Owner did not read | pending · Owner | Owner's one-line minutes |
| Owner interventions | not recorded | no Orchestrator log in `~/cthulhu-evidence/cthulhu/` (looked in canal, atena, sesiones, BACKLOG.md) |
| Blockers in the first review | 4 (spec 3 · standards 1) | `~/cthulhu-evidence/cthulhu/01/review-c50c59c.md` |
| Repair rounds (builder) | 3 | recap table «Repair rounds»: heads c50c59c, 04d3ab8, 7b0cc4c rejected; bb58e22 accepted |
| Orchestrator product commits (must be 0) | not recorded | `git log --format=%an 2cdaee3^1..2cdaee3^2` returns the same author (Miguel) for every commit on the branch, so Orchestrator and builder cannot be told apart by author; the Orchestrator-made commits on the branch are merges of the base |
| Verification receipt from the product's verify skill | yes · `~/cthulhu-evidence/cthulhu/01/receipt-c50c59c.md` | receipt path |
