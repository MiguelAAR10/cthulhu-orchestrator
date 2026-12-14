# Ticket 14 · Consistent instructions for builders and reviewers (14A)

## Owner summary
Title: Make every fix say what to test
What changes: Builders get the approved version, one question channel and checks for each area.
For whom: Miguel can see which checks ran and which user actions remain untested.
How to try it: Compare fixes with and without an existing verification procedure.
What stays out: AIRI changes, live trials, exam timing and delivery controls.
What you decide: Approve the instructions and their tests for 14A only.
Reply: aprobado 14A
How it works:
1. The builder receives the complete assignment.
2. The builder runs the product checks and records the results.
3. The reviewer sees any gaps.
How we build it:
1. Show each contradiction with a failing test.
2. Correct the instructions.
3. Run the full suite and report the result.
Details: Small · Estimated 3–4 hours · Sonnet builds · Grok reviews

## Type and value
Class: change
Type: fix
Language: en
Value: Miguel gets one consistent verification rule across products. Both AIRI briefs treated a fix as an exemption. The target is zero such exemptions in Cthulhu's instructions.

## Findings
Baseline at `988d717`. The priority is `docs/BACKLOG.md:64-69`, also on `docs/tickets-09-10-skills`. The external audit flags the question path and exam order in `~/cthulhu-evidence/skills-audit/2026-12-12/report.md:54`.

| ID | Evidence and resolution |
|---|---|
| F1 | `~/airiflow-evidence/2026-12-12/ticket-01/brief.md:63` and `~/airiflow-evidence/2026-12-12/ticket-02/brief.md:61` say “none for a fix”. The actual choice in `templates/delivery/brief.md:72` and `skills/cthulhu/ceremonies.md:69` is CI **or** the skill. Follow `skills/cthulhu/ceremonies.md:85-87` and clarify the fallback in `skills/cthulhu/SKILL.md:131`. AIRI 01 received two accepts without testing reload or the greeting (`docs/BACKLOG.md:66`). The audit places AIRI's skill outside the checkout (`report.md:128`), so the fallback matters. |
| F2 | `templates/delivery/brief.md:41` sends questions to `.cthulhu/questions.md` and omits the handoff. `skills/cthulhu/ceremonies.md:70`, `harness/internal/app/run_records.go:223,247-288` and `harness/internal/app/run_process.go:207-211` agree on the singular file and protocol. Follow the runner. |
| F3 | `templates/delivery/brief.md:35` asks for eight characters. `skills/cthulhu/ceremonies.md:69` requires the full approved revision. `harness/internal/ticket/ticket.go:214-227,696-716` identifies it as the ticket's SHA-256. Keep the start commit separate. |
| F4 | Gap in `templates/delivery/brief.md:52-60` and `skills/cthulhu/ceremonies.md:69`. The criteria table omits the product's mandatory area skills and their purpose. See the audit at `~/cthulhu-evidence/skills-audit/2026-12-12/report.md:17,115-118`. |
| F5 | `templates/delivery/brief.md:95-99` allows a short initial fix brief while referring to a previous brief. Lines 10 and 22-23, `CTHULHU.md:75` and `skills/cthulhu/ceremonies.md:69,79` require a complete first brief and reserve the short form for repairs. |
| F6 | `templates/delivery/brief.md:73` omits the verification command and mode from the builder's list. `templates/delivery/verification-receipt.md:24-26` and `harness/internal/app/deliver_authority.go:122-136` require both fields. Keep them alongside explicit evidence of skill execution. |
| F7 | `templates/delivery/brief.md:67` and `templates/delivery/plan.md:6-7` give a direct boxed launch. The brief at line 64 omits the worktree restriction on delivery commands. Use the supervised builder instructions in `skills/cthulhu/ceremonies.md:68,71-72`. Keep the separate exam command untouched. |
| F8 | `templates/delivery/plan.md:2-4` and `templates/delivery/review-rubric.md:2` imply unconditional plan review. `templates/delivery/plan.md:71-72` and `skills/cthulhu/ceremonies.md:60-65` make it optional for one front and required for multiple fronts. Restate the existing rule. |
| F9 | `templates/delivery/review-rubric.md:11,34` drops the `BF` identifier listed by `skills/cthulhu/ceremonies.md:97` and `criteria/README.md:40`. Include it for applicable brownfield findings. |

## Functional requirements
- FR1: Every delivery, including a fix, names and runs the product's existing `.agents/skills/verify-<product>/SKILL.md` on the final commit. The receipt identifies the skill, what ran and its result. CI is part of verification when available. Without a local skill, record the exact commands, exit codes and journeys from the acceptance criterion. Identify untested journeys and why they were missed.
- FR2: A blocked builder writes or updates `.cthulhu/question.md` during the run with one `Kind: technical` or `Kind: contract`, an exact ticket line as a Markdown block quote and the question, then exits `75`.
- FR3: The brief copies the complete `Approved revision` verbatim, all 64 hexadecimal characters.
- FR4: Engineering criteria includes a line listing each area skill required by the product's `AGENTS.md` and what it protects. State when none applies. No quota or count.
- FR5: Apply F5–F9 as wording corrections only. Keep all six sections for a fresh builder. A repair inherits the same verification rule and refreshes the receipt for the new commit.

## Non-functional requirements
- NFR1 (regression): At least one independently failing Go test per corrected contradiction, reading real files. Zero live agents, external evidence folders or network calls required by the new tests.
- NFR2 (compatibility): Zero production Go changes, new dependencies, new commands or changes to delivery decisions. Preserve existing checks and the six-section brief.

## Implementation criteria
- Premise: A builder following the template can skip verification even though the ceremony requires it. The two AIRI briefs show the ambiguity reached builders. Static tests can catch conflicting instructions. Actual agent compliance needs separate evidence.
- The writer follows `skills/cthulhu/SKILL.md:117` and `skills/cthulhu/ceremonies.md:69-70`. No production Go brief generator was found. Go reads and hashes the supplied brief at `harness/internal/app/deliver_authority.go:126-131`. Ticket 07 rejected a generator (`tickets/07-learning-architect-journeys.md:82-84`).
- Builder zone: `skills/cthulhu/SKILL.md`, `skills/cthulhu/ceremonies.md`, `templates/delivery/brief.md`, `templates/delivery/verification-receipt.md`, `templates/delivery/plan.md`, `templates/delivery/review-rubric.md`, `harness/internal/cli/skill_cthulhu_test.go`. Nothing else in the implementation commits.
- Extend `leerFuente` usage in `harness/internal/cli/skill_cthulhu_test.go:10-22,73-79`. Check the relevant sections against the governing rule and the Go source where applicable. Reject contradictory alternatives even if the right words appear elsewhere. Keep line numbers out of assertions.
- Record failing commands and output first. Commit the red tests as `test(14): …` before the corrections. Never weaken, skip or delete a failing check. Use `.agents/skills/verify-cthulhu/SKILL.md:8-16` on the final commit.
- After testing that commit, create `docs/deliveries/14/receipt.md` as the separate 14A report. Include the SHA, every command and exit code, one evidence row per acceptance check marked `CUMPLE`, `NO CUMPLE` or `FALTA`, and anything unverified. Keep the existing product receipt path unchanged.

## Flow
1. The brief writer reads the approved ticket and product requirements, checks for local verification and fills the six sections.
2. The builder raises a blocking question through the existing runner or completes the work and records what was exercised on the final commit.
3. The Brain handles publication and requests independent review. The reviewer compares the brief, ticket and receipt.

## Trade-offs
| Option | For | Against | Decision |
|---|---|---|---|
| Align the existing instructions and test the real files | Catches each known mismatch in the existing suite | Cannot observe what an agent actually did | chosen |
| Keep correcting individual briefs by hand | No repository change | The same exemption reached two builders | rejected |
| Generate briefs or add a delivery check | Could enforce more at runtime | Adds machinery and changes the delivery contract | rejected for 14A |

## Out of scope
No AIRI edits or retests, other skills, new infrastructure, gate, approval, delivery or merge logic, or work on tickets 09, 10, 15, 16 or 17. No 14B live scenarios (`harness/internal/skilleval/skilleval.go:51-54` needs the absent `skills/cthulhu/evals/`), 14C legacy skill retirement or Go wiring (`docs/BACKLOG.md:60`), or 14D skill split.

## Open questions
- **Owner decision outside 14A.** When should the blind exam be sealed, and which pull requests must pass it? `skills/cthulhu/ceremonies.md:66` seals it before branches, line 84 writes it at build start, and lines 78 and 90 run it once on the last PR. `harness/internal/app/deliver_checks.go:10-18,30-55` checks each non-fix delivery and blocks integration without a valid record. Leave both timing and enforcement untouched.
- **Recorded only.** The generic CI entry point in `templates/delivery/verification-receipt.md:25` conflicts with the literal `make ci` required by `harness/internal/app/deliver_authority.go:123-125` (ticket 15). The receipt hash check there at lines 126-131 cannot establish journey coverage (ticket 16). Also, `skills/cthulhu/ceremonies.md:69` and `templates/delivery/brief.md:63` assume a Builder zone that the ticket layout at `skills/cthulhu/ceremonies.md:145-156` omits and `harness/internal/app/deliver_authority.go:159-162,202-226` requires. Ticket format and enforcement remain unchanged.

## Acceptance criterion
Given the real Cthulhu files, when `cd harness && go test -count=1 ./internal/cli -run '^TestSkillCthulhu'` runs, then each new check fails for its named mismatch before correction and all pass after correction.

| Check | Observable result |
|---|---|
| A1 · F1 | An existing skill is named, required even on a fix and recorded as run. A CI-only alternative fails the test. |
| A2 · F1 | With no skill, instructions that ask for commands alone fail the test. They must also require the acceptance journeys and identify any left untested, such as reload and “Soy Sofía” in AIRI 01. |
| A3 · F2 | Only the singular question path matches the runner. Both kinds, the quote and exit 75 are specified. |
| A4 · F3 | The full approved revision is required. An eight-character prefix fails. |
| A5 · F4 | The brief asks for area skills and the protection each provides. A count alone fails. |
| A6 · F5 | A first fix gets the full brief. Only a repair can refer back to it and repeat verification on the new commit. |
| A7 · F6 | The evidence instructions name both receipt fields, `Verify command` and `Mode`. |
| A8 · F7 | Brief and plan describe the supervised boxed builder. The brief states the worktree delivery restriction. |
| A9 · F8 | Plan and review instructions agree on optional single-front and required multi-front plan review. |
| A10 · F9 | Both rubric lists include the `BF` criteria identifier. |
| A11 | From the repository root, `make ci` on the final commit exits `0`. Record the actual exit even on failure. |

## Ceremony
slice: A small correction across several files and rules exceeds the three-file fix limit in `skills/cthulhu/SKILL.md:69-76`. One builder, one branch, no new module.
Risk: none

## Greenfield or brownfield
brownfield: The existing skill, delivery templates, Go readers and tests cited above already implement this workflow. The reported need matches `docs/PRODUCT.md:22-26,61,92` and `docs/BACKLOG.md:64-69`.

## Models per role
- plan: none · Codex Astra wrote this ticket; one front with a defined scope
- build: claude/sonnet · size S, text and Go tests; the Owner asked for the cheapest model that can do it (13/12)
- scout: none · the sources were inspected directly
- review: grok/grok-build · another vendor, read-only, against this ticket

## Status
approved
Approved by: Miguel, 2026-12-14
Approved revision: eb81acbb5c40d9e3c3d8f00ceed53ff3ec575a2a2c7003bf4eb377930d9e2818
