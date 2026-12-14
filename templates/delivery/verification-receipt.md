<!--
When: every PR, with a plan or without one, on its head SHA, and again if any commit lands after it.
Who emits it: the builder (any CLI coding agent, boxed or in its worktree) runs the existing product
verification skill from its workspace (.agents/skills/verify-<product>/SKILL.md, committed in the product
repo) and fills this receipt at .cthulhu/receipt.md there. Before the build, the Orchestrator copies this
template to that path and puts .cthulhu/ in .git/info/exclude: the receipt is never committed, because a
commit would change the SHA it names. Fields marked "filled by the Orchestrator on the host" are left
blank by the builder, which cannot know them.
Where it ends up: the Orchestrator, on the host, puts it in the PR body and copies it to
<evidence>/<product>/<NN>/receipt-<short sha>.md outside the repo. The reviewer checks that the Commit
below equals the PR head; on any other SHA it is void.
The skill is created and maintained by Atena on the host (create-verification-skill,
maintain-verification-skill) and lands through the PR; the builder only runs it. The receipt records the
skill's output, or the observed results of direct acceptance journeys for a fix without a local skill.
Not this: $CTHULHU/scripts/verificar-entrega.sh is the harness's verifier for deliveries to the Cthulhu repo; it
builds harness/cmd/orq and writes its own recibo.md.
-->
# Verification receipt · delivery <NN>

- **Commit:** `<full 40-char SHA, the PR head>` on `<branch>` · `git status --porcelain` empty: <yes|no>
- **PR:** <number or URL: filled by the Orchestrator on the host>
- **Verified by:** <builder model> · **Date and time:** <YYYY-MM-DD HH:MM TZ>
- **Verification skill:** `.agents/skills/verify-<product>/SKILL.md` at `<sha>` · what ran: <features and actions> · result: <pass, fail or not run with reason>. Use `none` only for a fix without a local skill. In that case, exercise the ticket's acceptance journeys directly.
- **Verify command:** `<repository CI entry point, e.g. make ci>`
- **Mode:** <trusted-local | isolated>
- **Environment:** <OS, runtime versions, store version, ports, clean data dir or seed name>
- **Builder brief:** sha256 `<sha256 of the brief the builder was started with: filled by the Orchestrator on the host>`
- **Complexity and duplication** (limits from `CONSTRAINTS.md`): <each changed function within limits | FAIL: function, value, limit | no limit set>. A function over a limit fails this receipt.
- **UI front:** <one screenshot taken by a person, path in §3 | not run, and why | not a UI front>

For every receipt, list exact commands and exit codes in §1, acceptance journeys exercised in §2, and untested journeys with reasons in §4.

## 1. Commands run
| # | Command (exact) | Exit code | Duration | Output excerpt or log path |
|---|---|---|---|---|
| 1 | `<typecheck command>` | 0 | <s> | `<path>` |
| 2 | `<lint command>` | 0 | <s> | `<path>` |
| 3 | `<focused unit tests>` | 0 | <s> | <N passed, 0 failed> |
| 4 | `<integration tests with real store>` | 0 | <s> | <...> |
| 5 | `<e2e or verification skill drive>` | 0 | <s> | <...> |

A non-zero exit code is reported as is, with its cause. Never re-run until green without saying so.

## 2. Exercised for real
The real user path, not test-only endpoints or internal setters.
| Journey (from the spec when present, else the ticket's acceptance criterion) | Surface | What was done | Observed result | Side effect checked |
|---|---|---|---|---|
| <journey> | <browser 390 px / desktop / CLI / API / agent tool> | <actions> | <what the user sees> | <row written, file created, message sent> |

## 3. Evidence
The builder saves evidence in its workspace under `.cthulhu/evidence/` (excluded from git); the Orchestrator copies it out.
| Item | Workspace path (builder) | Evidence path (filled by the Orchestrator on the host) |
|---|---|---|
| Screenshots | `.cthulhu/evidence/screens/` | `<evidence>/<product>/<NN>/screens/` |
| Terminal transcripts | `.cthulhu/evidence/cli/` | `<evidence>/<product>/<NN>/cli/` |
| Logs and responses | `.cthulhu/evidence/logs/` | `<evidence>/<product>/<NN>/logs/` |

## 4. Not verified
- <what could not be exercised, and why> · risk: <low|medium|high>
- <steps done in a stand-in (container, local stack) that the real target has not covered>

## 5. Cleanup
- Stopped: <processes, containers, ports started by this run; killed by PID, never by name>
- Removed: <scratch data dirs> · Kept: the evidence paths in §3
- Check after cleanup: <command and result showing nothing left running>
