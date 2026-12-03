<!--
Path: docs/CONSTRAINTS.md. When: after the project ticket's «aprobado», with ARCHITECTURE; grows with each delivery. This is the review rubric's source:
a review finding cites a rule number from here, not an opinion.
Who fills it: the Planner writes rules; the builder turns each into a test or lint; the reviewer cites them.
Rules: numbered, never reused (a retired number stays retired). A rule without a check does not count.
Guards follow the "rules as tests" pattern: a list of forbidden patterns, ONE sample per rule that must
fail (so a loosened regex is noticed), and a walk over the files. No exception lists: to bend a guard,
change the rule with its reason in the PR.
-->
# Verifiable constraints: <product>

- **Status:** <YYYY-MM-DD> · **Retired:** <R-numbers or none>

## 1. Verification strategy, by risk
| Risk, highest first | Test type | How much |
|---|---|---|
| <the product lies about a state> | unit on pure core, one per rule row | <many> |
| <external system translated wrong or twice> | contract with recorded responses + integration on a real store | <one per fact type> |
| <architecture erodes> | guard tests (§3) | every commit |
| <main user journey breaks> | end to end | <one or two> |

## 2. Rules
| # | Rule | Why (principle or risk) | Checked by | Sample that must fail | Since |
|---|---|---|---|---|---|
| R1 | `core/` imports only from `core/` | rules testable without I/O (ARCHITECTURE §1) | guard test: imports | `import { db } from "../adapters/db"` in `core/x.ts` | S1 |
| R2 | Only the store adapter knows the store | swap or fake the store (ARCHITECTURE §1) | guard test: imports | `import { sql } from "<driver>"` in `app/` | S1 |
| R3 | Every write goes through a service that checks permission and writes an audit row | one rule for every entry point (P<n>) | table test over services | a service that saves without an audit row | S1 |
| R4 | No hard-coded <branch names / prefixes / secrets> | data, not code | guard test: literal scan | `"main"` in `core/rules.ts` | S1 |
| R5 | UI only uses design tokens | identity survives features (DESIGN) | guard test: style | `className="bg-red-500"` | <slice> |
| R6 | <rule> | <why> | <test / lint / review> | <concrete sample> | <slice> |

## 3. Guard tests
| Guard | Rejects | Rules | File |
|---|---|---|---|
| imports | a forbidden import direction | R1, R2 | `tests/guard-imports.test.<ext>` |
| literals | a hard-coded value that must be data | R4 | `tests/guard-literals.test.<ext>` |
| style | a color or class outside the tokens | R5 | `tests/guard-style.test.<ext>` |

Each guard file has two checks: "rule X catches its sample" (self-test) and "no file breaks rule X".

## 4. Checked by review only
Rules no tool can check yet. The reviewer names the rule number in the finding.
- R<n>: <rule> · why no automatic check yet: <reason>
