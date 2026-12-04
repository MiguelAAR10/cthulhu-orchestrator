# Cthulhu · Technical Accountability & Release Audit

Base audited: `harness-v2` @ `07403a0`. Mission Control candidate: `feat/02-mission-control-tui` @ `c50c59c`. Date: 2026-12-03.

Four read-only Opus auditors ran in parallel. Each answered every question with its evidence (path:line, test, commit, or a command and its real output) and a status. Nothing was edited to make an answer pass.

| Report | Questions | VERIFIED | PARTIAL | FAILED | NOT RUN |
|---|---|---|---|---|---|
| [01 · architecture and delivery](01-architecture-delivery.md) | A01–A08, D01–D15 | 4 | 12 | 7 | 0 |
| [02 · runtime and resources](02-runtime-resources.md) | R01–R11, M01–M06 | 2 | 8 | 7 | 0 |
| [03 · Mission Control and verification](03-mission-control-verification.md) | U01–U10, V01–V10 | 1 | 10 | 9 | 0 |
| [04 · context, skills and learning](04-context-skills-learning.md) | C01–C10, S01–S07, L01–L08 | 4 | 13 | 3 | 5 |
| **Total** | **85** | **11** | **43** | **26** | **5** |

## Headline facts (measured, not claimed)

- **Exam passed, product wrong.** The hashed exam scored 9/9 on `c50c59c`. The Opus review still found FR4, FR5 and FR10 broken outside the one geometry the exam checks, and 47 of 90 mutants LIVED. GitHub CI was red on `gofmt`, which the v1 verify skill did not run.
- **Terminal injection.** `cthulhu --once` passes `ESC]0;…BEL` and `ESC[2J` from `PROYECTO.md` and titles straight to the terminal (`od -c`). The TUI strips only `\r\n\t` (`styles.go:155`).
- **Admission race.** With capacity 1, two simultaneous `orq2 gate` calls both returned 0. The gate hook is not installed. `recursos.Calcular()` advises; it admits nothing.
- **Headless runs are unrecorded and unowned.** No record links a run to its ticket, attempt, provider or worktree. Children escape the process group. A real `nohup` child outlived its parent.
- **Trusted Local is wider than stated.** Today's Codex run logged `danger-full-access`, not `workspace-write`. Approvals can be forged by any same-user process: an auditor forged one in a scratch repo and `--ready` exited 0.
- **GitHub is not a gate.** `harness-v2` and `main` are unprotected, there are 0 rulesets, and no code reads CI or the review per SHA.
- **Cost is low where measured.** One `panel.Snapshot` refresh takes 26 ms on this repo and 13.5 ms on a fixture with 200 tickets and 30 worktrees. `--once` peaks at 12 MB RSS. The machine has 10 cores and 22.5 GB; the live agents use about 4.5 GB PSS, and CPU, not RAM, caps concurrency at about 3 builders.
- **Reasoning evals.** 0 of 10 had run before this audit. One code check (case 6, stale approval) was run 3 times and passed 3 times.

## Root causes and where each is fixed

| # | Root cause | Findings | Fix | Release blocker? |
|---|---|---|---|---|
| RC1 | **V1 delivery runs on instructions.** The guards that exist (exact SHA, idempotent close) sit in `slice`, which V1 does not call. | A06, A07, D01–D09, D15 | **Ticket 02, revised.** It reuses `slice.Repo` guards through `gitx.EsAncestro`. | Yes |
| RC2 | **GitHub is not used as a gate.** No branch protection, and no CI or review check bound to the head SHA. | D03–D06, D10 | **Ticket 02:** `--merge` refuses unless CI is green on `headRefOid == SHA`, a review accept exists for that SHA, and the base did not move. Branch protection on `harness-v2` needs the Owner's OK. | Yes |
| RC3 | **Evidence is bound by filename and prose, not content.** The exam prints bare values with no exit code, SHA or hash. Briefs and reviews live in git-excluded `.cthulhu/`. | V04, V08, C01, C02, C07, C08, D11 | **Ticket 02:** the exam writes `exam-<sha8>.json` (`exit_code`, `sha`, `base`, `exam_sha256`), the receipt names the brief sha256 and the run mode, and the shareable evidence of each delivery is committed under `docs/deliveries/NN/`. | Yes |
| RC4 | **Headless runs have no record, owner or real admission.** | R01–R07, R11, M01, M02, M06 | **New ticket 06:** `orq2 run` adds a lock per ticket and branch, admission under `flock`, start and end events in the existing `diario.jsonl`, liveness through `vida` by PID, and cancel-and-verify. No daemon and no second orchestrator. | Yes, for autonomy claims |
| RC5 | **Mission Control trusts and repeats its inputs.** It does not sanitize, shows legacy sources, and never re-validates: stale approvals show as approved, and receipts for old SHAs show green. | U01–U08 | **Ticket 01** (sanitize control characters, as a Spec finding under FR3) and **ticket 03** (V1 sources, recompute `--ready`, tip-vs-receipt match, snapshot age). | 01: yes · 03: yes |
| RC6 | **Local verification was narrower than CI, and acceptance narrower than the FRs.** | V01–V03, V07, C10 | **Done:** `verify-cthulhu` v2 is `make ci`. **Ticket rule:** an exam must include the CI entry point, and a reviewer reads geometry and mutation beyond the exam. | Fixed in process |
| RC7 | **One Unix user with full access for every role.** Hashes sit beside the files they guard. | V05, V06, V10, R08 | **ADR 0002, declared.** V1 ships in *Trusted Local Mode* and claims integrity, not authorship. Immediate hygiene: hashes are committed to git, and builder launches use the box or a real `workspace-write`. Isolation for Codex and Claude is post-V1. | No (declared limit) |

Post-V1, recorded and not built now:
- deploy and health states (D13, D14);
- PSS-based budgets (M03–M05);
- an eval runner for the remaining reasoning cases (RC1 in report 04);
- pruning the skill surface (251 installed, 10 overlap groups, `cthulhu` vs `orq-atena`);
- Architect and Factory modes (L05).

## What this audit changed in the plan

1. **Ticket 01 stays in its current repair round.** Codex is fixing gofmt and Opus's four blockers. Terminal-injection sanitizing (U08) will be checked by the reviewer under FR3 on the new SHA.
2. **Ticket 02 is not approvable as drafted.** Report 01 §2 lists the 13 wording changes. Atena revises it before the Owner reads it.
3. **Ticket 03** must stop assuming `PASS`/`FAIL` lines, and must re-validate approval and receipt SHAs.
4. **Ticket 06 is new:** `orq2 run`. It closes R01–R05 by reusing `diario`, `vida`, `app.CapacidadPara`, `sandbox` and `sysinfo`.
5. **Tickets 04 and 05 are unchanged,** apart from ticket 05 adding the verify-skill path to its protected list.
