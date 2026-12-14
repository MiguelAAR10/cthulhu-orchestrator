# Delivery 14A · Consistent instructions for builders and reviewers

Refines the builder brief and verification instructions described in `docs/PRODUCT.md` §§1.1–2 and `docs/architecture/ARCHITECTURE.md` §6. Miguel approved `tickets/14-skill-contradictions.md` on 2026-12-14 at revision `eb81acbb5c40d9e3c3d8f00ceed53ff3ec575a2a2c7003bf4eb377930d9e2818`.

## 1. Why

Two AIRI briefs treated a fix as exempt from product verification. The ticket records that AIRI 01 received two accepts without exercising reload or the greeting. The brief must give builders one verification rule and give reviewers a receipt that identifies gaps.

## 2. Model

One task on one front aligns the two Cthulhu skill files and four delivery templates covered by the ticket, with Go regression tests that read the actual files. Start a fresh run from the inputs base. Run and record the failing tests with the original instructions, commit the tests alone, then apply the instruction changes and run the same tests again. Run the product verification skill on the final commit.

## 3. Data and invariants

- The brief records the full 64-character approved revision and the start commit separately.
- The receipt identifies the final SHA, verification skill, what ran, the result, `Verify command` and `Mode`. If the product has no skill, record the exact commands, exit codes, acceptance journeys and reasons for any untested journeys.
- `exam.sha256` proposes the SHA-256 of the external `exam.sh` for this fresh run. The ticket approval covers the ticket revision. Record the timing of this run from its own evidence.

## 4. Domain rules

- Every delivery, including a fix, runs the existing product verification skill on the final commit. CI is part of verification when available.
- A blocked builder files `.cthulhu/question.md` with `Kind: technical` or `Kind: contract`, quotes the exact ticket line as a Markdown block quote, writes the question and exits `75`.
- A first brief has all six sections and identifies each applicable area skill from the product's `AGENTS.md` and what it protects. State when none applies. A repair can refer to that brief and repeats verification for its new commit.
- Plan risk review is optional for one front and required for multiple fronts. Applicable brownfield findings cite `BF`.

## 5. Screens or interfaces

The brief and plan describe the supervised boxed builder. The brief gives the existing worktree restriction on delivery commands. The verification receipt template and reviewer rubric expose the evidence fields and criteria used in review.

## 6. Permissions

The builder uses the existing supervised run and worktree boundary. The Brain handles publication and requests independent review. The reviewer checks the approved ticket, brief and receipt.

## 7. Out of scope

AIRI changes or retests, live agent trials, exam timing and enforcement, production Go, new dependencies or commands, and changes to approval, delivery or merge controls.

## 8. Tests, by pyramid level

- **Regression, A1–A10.** Run `cd harness && go test -count=1 ./internal/cli -run '^TestSkillCthulhu'` with the tests and original instructions. Record the command, exit code and the named failure for each acceptance check. Commit the red tests as `test(14): …`. Apply the document changes, preserve the tests and run the same command to verify green.
- **End to end, A11.** Run `make ci` from the repository root on the final commit as specified by `.agents/skills/verify-cthulhu/SKILL.md`. Record the actual exit code and the exact SHA. In `docs/deliveries/14/receipt.md`, record commands and exit codes, mark each acceptance check `CUMPLE`, `NO CUMPLE` or `FALTA`, and identify what remains unverified.

## 9. Constraints touched

Keep the six-section brief, the supervised builder boundary, the existing delivery checks and the product receipt at `.cthulhu/receipt.md`. The implementation is limited to the seven files in the ticket's builder zone.
