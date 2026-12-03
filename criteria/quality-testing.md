# Quality and testing criteria

Read by the Planner (seams, red tests), the Builder (through its brief), the Examiner and the Reviewer.

## When it applies
Every delivery. The depth scales with risk: the ticket's `Risk:` line, `docs/CONSTRAINTS.md` §1 and the spec's risk section rank what is tested first.

## Decisions to make
| # | Decision | Options | Criterion | Default and threshold | Not when |
|---|---|---|---|---|---|
| 1 | Level per rule | static/architecture · unit/domain · contract/integration · end to end · agent eval | Take the lowest level that can fail for this rule's real failure. Pure logic: unit. A rule about another system or the real store: contract or integration. A user journey: end to end | One unit test per rule and per refusal; end to end only for the acceptance journeys | A rule whose failure appears only when two modules meet: integration, not a mocked unit |
| 2 | Order | red first · after | The test is written and seen failing for the stated reason before the code | Red first, its failure output in the PR | A test path that needs broad new harness for a one-line fix: use the closest existing check and say so |
| 3 | Boundary guard | new guard · none | A test that fails on a forbidden import, with one sample per rule that must fail | New guard when the ticket names a forbidden import; always on a project | The ticket names no forbidden import: optional, existing guards stay green |
| 4 | Mutation run | run · skip | Run on the functions that decide money, permissions, identity, state transitions or data loss, and on any function a `Risk:` flag names | 0 `LIVED` on those functions, or each survivor explained as equivalent in the PR | Glue code, rendering, generated code. A non-Go product: apply by hand the "break the behavior" edit of decision 8 to each critical decision |
| 5 | Property test | property · examples | A property when the function has an invariant over an input domain: round trip, idempotence, ordering, conservation of a total, parser never panics | Examples; add a property for each such invariant | No invariant can be stated in one sentence |
| 6 | Hard-case list | hand-written list · generated | Before the build, write the cases the happy path hides: empty, one, max, duplicate, out of order, boundary value, unicode and long text, concurrent write, timeout after effect, replay, wrong identity | ≥ 8 cases per slice, each mapped to a rule; they become tests | A fix: the reproducing case plus its nearest two neighbours. Optional when `Risk: none` and acceptance is one command |
| 7 | Blind exam | once per deliverable · none | Written from the frozen contract alone, hashed before the build ends, run boxed on the last PR's head | Slice and project; a separate Examiner for a journey | A fix. Acceptance is one command with one expected value: no separate Examiner, the Orchestrator hashes that command and runs it boxed |
| 8 | What a test asserts | behaviour · implementation | Keep a test that fails when the behaviour is broken and passes when only internals change. Expected values come from the requirement, never from a run of the code | Behaviour through the public interface | An invariant (a key present in two tables, a type check) is behaviour: assert it directly |
| 9 | Test doubles | real · fake | The real thing for what the product owns (its store, its modules). A fake only for a system outside the product, and the payload it receives is asserted | Real store in integration tests | An external system with no sandbox: a fake pinned by a contract test |
| 10 | Review | rubric · free review | `templates/delivery/review-rubric.md`, by another vendor than the Builder by default (why: fewer shared blind spots; it does not guarantee independence, so the Spec list and the exam still decide; deviate only when no second vendor is available, and say so in the review), on the exact head SHA; two blocking lists kept apart, Spec (quotes the ticket) and Standards (cites R<n> or a criteria id), never one blended score | Both lists for a fix; both lists plus the Standards score for slice and project | — |
| 11 | Complexity and duplication | gate in the verify skill · review only | The product's `CONSTRAINTS.md` sets a complexity limit per function and a duplication limit; the verify skill measures each changed function and fails the receipt when one crosses a limit | The verify skill fails the receipt | `CONSTRAINTS.md` sets no limit: the reviewer judges it under Maintainability |

## Mutation testing with `harness/tools/mutar`
- What it is: a Go-only report. It flips one operator at a time (`==`, `!=`, `<`, `<=`, `>`, `>=`, `&&`, `||`, a leading `!`, `true`, `false`) inside named functions and runs that package's tests through `go test -overlay`. No source file is changed.
- The harness itself: `make mutation` from `$CTHULHU` (targets in the Makefile's `MUTAR`; not part of `ci`).
- A Go product: build it once, `cd $CTHULHU/harness && go build -o <tmp>/mutar ./tools/mutar`, then from the product's module root `<tmp>/mutar -t 10m -j 4 path/file.go:Func …` (paths relative to that root).
- Reading it: `LIVED` = the tests missed the mutant, write the test that kills it; `INVALID` = it did not build; `TIMEOUT` counts as killed. The last line gives the totals.
- Exit codes: 0 even with survivors (read the report, not the code); 1 when the time budget left mutants not run; 2 when the tests fail without mutants or a target is not found.
- Check free RAM first (`orq2 doctor --ram`): `-j` runs that many `go test` processes at once.

## References to gather
| Where | Extract |
|---|---|
| The ticket: acceptance criterion, FRs, NFRs, `Risk:` | the rules and refusals to cover; what is highest risk |
| `docs/CONSTRAINTS.md` §1, §3; spec risk section | verifiable rules, each with its failing sample; guard format |
| The existing tests (`path:line`) | the seam and helpers already used for this code path |
| Past review findings and `recap-slice.md` lessons | hard cases that already escaped once |
| The product's `.agents/skills/verify-<product>/SKILL.md` | the journeys already driven end to end |

## Skills to load
| Skill (`~/.agents/skills/…`) | For |
|---|---|
| `principle-test-behavior-not-implementation` | decision 8, and the Reviewer's two imagined edits |
| `to-spec` (step 2 only) | choosing the highest seam and the fewest seams |
| `tdd` | decision 2 on a fix with a cheap test path |
| `create-verification-skill`, `maintain-verification-skill` | the product's verify skill, by Atena on the host |
| `principle-prove-it-works` | the receipt: the real artefact, not a proxy |
| `interrogate` | adversarial review where every finding is proven by a run |
| `blast-radius` | what a small diff breaks elsewhere |
| `statechart` | a flow with states: invariants checked by a model before the code |
| `correct` | a mistake class seen twice: make it impossible by structure |

## Blocking conditions
| Id | Condition | Principle |
|---|---|---|
| QT1 | A test asserts the wrong behaviour, or was weakened, skipped, disabled or deleted without a note the reviewer accepted | test behavior, not implementation |
| QT2 | An expected value was produced by the code under test, or the test asserts data it built itself | test behavior, not implementation |
| QT3 | A rule or refusal of the contract has no test at any level | prove it works |
| QT4 | No failing red run pasted in the builder's findings before the implementation commit | sequence verifiable units |
| QT5 | A guard got an exception list instead of a rule change | encode lessons in structure |
| QT6 | A `LIVED` mutant on a critical function with neither a killing test nor an equivalence note | prove it works |
| QT7 | The receipt is missing or names another SHA than the PR head | prove it works |
| QT8 | The exam or contract hash does not match, or a check that ran outside the box is reported as passed inside | blind exam |
| QT9 | A fake stands in for something the product owns | test behavior, not implementation |
| QT10 | A changed function crosses the complexity or duplication limit of `CONSTRAINTS.md` and the receipt still passes | subtract before you add |

## Test or evidence that proves it
- The red test's failing output, then its passing output, on named commits.
- The verification receipt naming the PR head SHA; the exam output `exam-<short sha>.txt` with PASS and FAIL lines.
- The mutation report's last line for the critical functions, in the PR body.
- The hard-case list, in the spec when present (otherwise the ticket contract), each case linked to its test name.
- The rubric filled in on that SHA, every finding with `path:line` and a principle.
