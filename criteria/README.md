# Criteria pack · how Cthulhu decides

Engineering judgement written as decidable criteria. A role reads the file its trigger names, makes each listed decision, and records it. "Use X" without a criterion is a habit: the Reviewer drops it.

## Index
| Domain | Trigger (ticket or diff) | File | Read at (delivery chain step) |
|---|---|---|---|
| Product | every slice or project; a fix whose "right" is unclear | `product.md` | 1 References, 2 Premise; 11 Review (Product dimension) |
| Frontend and UX | the ticket names a screen, page, form or component; the diff touches UI files | `frontend-ux.md` | 1 References, 2 Premise (design lab), 6 Spec, 11 Review |
| Backend | a server, API, job, store, cache or external call is added or changed | `backend.md` | 4 Architecture, 6 Spec, 7 Plan, 11 Review |
| AI agents | the product calls a model, exposes tools to one, or keeps agent memory | `ai-agents.md` | 2 Premise (is a model needed), 4 Architecture, 6 Spec, 11 Review |
| Quality and testing | every delivery | `quality-testing.md` | 6 Spec (seams), 7 Plan (red tests), 8 Build, 10 Exam, 11 Review |
| Production | the delivery will serve real users, or the ticket carries an NFR or a `Risk:` flag | `production.md` | 4 Architecture, 7 Plan, 11 Review, 12 Integration |
| Brownfield recovery | the repo was inherited, or its code, docs, tests or branches disagree | `brownfield-recovery.md` | 1 References (Discover, Reconstruct), 3 Living docs (Reconcile), 7 Plan (Stabilize, Align), 11 Review |
| Herdr sessions | the session runs with `HERDR_ENV=1` and starts another agent | `herdr-sessions.md` | 8 Build (before each launch), 13 Close |

Steps are those of `skills/cthulhu/ceremonies.md` § Delivery chain. A file whose trigger does not fire is not read.

## Who decides, and where it is written
| Decision kind | Decided by | Recorded in |
|---|---|---|
| Value, priority, spend, taste between finished options | Owner | ticket (Type and value, Out of scope, Trade-offs) |
| Product framing, options, scope cut, metric | Atena | ticket; `docs/PRODUCT.md` §4 for discards |
| Every technical decision in this pack | Planner (Atena for NFR targets) | ticket Trade-offs or ADR before «aprobado»; `docs/ARCHITECTURE.md` §3 or the spec after it |
| Whether the decision holds in the code | Reviewer | `review-rubric.md` §4 Findings |

## The decision record
Each decision is one row, in the artefact above:

`<decision> · <option chosen> · <criterion, with the measured value or threshold> · <reference: path:line or URL> · <test or evidence that proves it>`

- A row without a criterion or without a proving test is incomplete: the plan review sends it back.
- Numbers are justified defaults, not laws: each says why it exists and when to deviate. A default applies when its threshold is met and no reference contradicts it. Deviating is allowed: the row states the measured fact that justifies it.
- Every "Not when" in these files is a real exit: when it holds, take the other option and say so in the row.

## The Owner is asked only what the Owner can judge
Ask in product words, one question per message: who gains what, what comes first, how much to spend, which finished variation feels right, how stale or slow is acceptable ("may this list be a minute old?"). Technical decisions are made with these criteria, and the Owner reads their consequence in the ticket read-back. A technical decision that changes cost, risk or a promise to users becomes one product-worded question.

## Blocking conditions
Each file lists conditions with an id (`PR`, `FE`, `BE`, `AI`, `QT`, `OP`, `HS`, `BF` + number) and the principle behind it. They extend `templates/delivery/review-rubric.md` §1 for the change types they trigger on: the Reviewer cites the id and the principle in §4. A condition the delivery cannot meet is waived only by a decision row approved with the ticket.

## Skills
Every skill cited lives in `~/.agents/skills/<name>/SKILL.md`: read it by path and follow it, never copy it. Where a skill conflicts with `skills/cthulhu/`, the Cthulhu skill wins; where a skill would ask the Owner a technical question, answer it from the ticket and the scouts' facts.
