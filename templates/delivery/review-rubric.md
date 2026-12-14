<!--
When: slice or project. Plan review (risks only) is optional for one front and required for multiple fronts before building. Always review final HEAD (§1a, §1b and the §2 score).
A fix ceremony: only at the final-HEAD gate, §1a and §1b blocking lists only (no score, no plan gate).
The "fix" column of §2 is for a slice whose Type is fix.
Who fills it: the independent reviewer (another vendor than the builder), read-only,
anchored to an exact commit SHA. The Orchestrator reads the verdict; the builder fixes its own findings.
Inputs: the ticket, and when present the spec, PRODUCT, CONSTRAINTS and ARCHITECTURE; the blocking conditions of
$CTHULHU/criteria/quality-testing.md, production.md and every criteria file whose trigger fired. A fix in a
brownfield repo with none of them is judged against the ticket contract and §1a, §1b alone.
Rule: every finding names the principle or rule it breaks (a ticket clause; when present, P<n> from
PRODUCT, R<n> from CONSTRAINTS, ARCHITECTURE §n, a criteria id PR/FE/BE/AI/QT/OP/HS/BF<n>; or a named engineering principle). A finding without a principle is an opinion: drop it.
-->
# Review · delivery <NN> · `<sha>`

- **Reviewer:** <model/vendor> · **Change type:** <feature|agent|frontend|refactor|fix> · **Date:** <YYYY-MM-DD>

## 1. Blocking conditions: two lists, written apart (no score offsets them)
Spec and Standards are judged separately and never merged into one score: a pass on one never hides a fail on the other. Any "yes" in either list means REJECT.

### 1a. Spec: built the right thing (each finding quotes the ticket line, or the spec line when present)
- [ ] A ticket criterion, or a spec rule, invariant or exact text when a spec is present, is not implemented, or is implemented differently without a plan decision
- [ ] Behaviour the ticket did not name was added (slice, project and fix alike)
- [ ] (agent) a tool can do what only the Owner may do; (frontend) the main journey fails on mobile width
- [ ] A `PR` blocking condition of `criteria/product.md` holds, with no waiver approved with the ticket

### 1b. Standards: built right (each finding cites R<n> from CONSTRAINTS or a criteria id)
- [ ] A test asserts the wrong behavior, or a test was weakened, skipped, disabled or deleted without a note the reviewer accepted
- [ ] The builder's findings hold no failing red run pasted before the implementation commit
- [ ] A CONSTRAINTS rule (when present) is broken, or a guard got an exception instead of a rule change
- [ ] Data loss, a migration that cannot be rolled back, or an irreversible action without confirmation
- [ ] Secret in code or logs, missing permission check on a write, or untrusted input reaching a shell, query or prompt
- [ ] (slice, project, at close) a metric row of `recap-slice.md` is empty
- [ ] The verification receipt is missing, or the SHA it names is not the PR head (a fix on a product with no verification skill: the receipt lists exact commands, exit codes, acceptance journeys exercised and any untested journeys with reasons)
- [ ] A blocking condition of another criteria file whose trigger fired holds, with no waiver approved with the ticket: cite its id (`FE`, `BE`, `AI`, `QT`, `OP`, `HS`, `BF` + number) and its principle

## 2. Weighted dimensions (score 0-3 each; total = Σ weight × score / 3)
Slice and project only. Use the column of the change type; each column adds up to 100.

| Dimension | What earns a 3 | default / feature | agent | frontend | refactor | fix | Score | Principle behind any loss |
|---|---|---|---|---|---|---|---|---|
| Correctness | every spec rule and refusal behaves as written, edge cases covered | 25 | 25 | 25 | 25 | 35 | | |
| Architecture | modules keep one responsibility; imports follow ARCHITECTURE §1 | 15 | 15 | 10 | 30 | 10 | | |
| Maintainability | CONTEXT names, no duplication of a rule, small functions, no dead code | 10 | 10 | 10 | 10 | 5 | | |
| Security | least privilege, validated input, audit on writes | 10 | 20 | 5 | 10 | 10 | | |
| Product | delivers the ticket's value; P-principles visible in behavior | 10 | 10 | 10 | 0 | 5 | | |
| Design / UX | states (empty, error, loading), copy, tokens, accessibility | 10 | 0 | 25 | 0 | 5 | | |
| Testing | right pyramid level per rule; red-first; guards keep their samples | 15 | 15 | 15 | 20 | 25 | | |
| Operability | runs from a clean checkout; logs, errors and cleanup are useful | 5 | 5 | 0 | 5 | 5 | | |
| **Sum** | | **100** | **100** | **100** | **100** | **100** | | |

The §2 total grades quality inside the Standards axis; it never offsets a §1a or §1b finding.

**Verdict:** Spec <PASS | REJECT (§1a list)> · Standards <PASS | FIX (list) | REJECT (§1b list)>, reported apart; ACCEPT only when both pass and the §2 total is ≥ 80 (slice, project)

Commit: <candidate SHA>

Base: <origin/BASE tip at review>

Ticket revision: <approved ticket SHA256 from origin/BASE>

Verdict: <accept|reject>

## 3. Extra checks by change type
| Type | Extra checks |
|---|---|
| agent | tool permissions, prompt injection path, eval or golden cases, cost per run, traces |
| frontend | real browser at 390 px and desktop, keyboard, contrast, tokens guard |
| refactor | no contract test changed; behavior identical; diff is structure only |
| fix | red test reproduces the bug before the fix |

## 4. Findings
| # | Axis (Spec/Standards) | Severity (block/fix/note) | Where (path:line) | What | Ticket quote (Spec) or rule/criteria id (Standards) | Suggested fix |
|---|---|---|---|---|---|---|
| 1 | <Spec or Standards> | <severity> | `<path:line>` | <what is wrong> | <"quoted ticket line", or P<n>, R<n>, ARCH §n, a criteria id such as QT3> | <fix> |

## 5. Risks left after this change
- <risk> · <who should decide or watch it>
