# Product criteria

Read by Atena before the premise message, and by the Reviewer for the Product dimension.

## When it applies
- Every slice or project.
- A fix only when fix criterion 4 is uncertain (the Owner does not yet know what "right" looks like).
- Not for an answer, or a clear fix: the ticket's Given/When/Then is the whole product decision.

## Decisions to make
| # | Decision | Options | Criterion | Default and threshold | Not when |
|---|---|---|---|---|---|
| 1 | Real problem | the request as stated · the problem behind it | Write "Today <who> cannot <do what>, which costs <time, money, errors>". It holds when a scout fact or an Owner quote supports each of the three parts | The problem behind the request | The request already names who, what and cost with evidence: keep it verbatim |
| 2 | User | one primary user · several | The primary user is the one whose journey the acceptance criterion walks. Others are listed with what they must not lose | One primary user per slice | Two users share one journey step by step: treat them as one |
| 3 | Premise | accept · reframe · reject | Write the one sentence the request assumes. Test it against the scouts' facts: it survives when no fact contradicts it and removing it would change the solution | Reframe when one fact contradicts it | No fact is available to test it: ask the Owner one question, do not guess |
| 4 | Alternatives | 2–3 options | Each differs in what the user does, not in technology. Always include "do nothing / do it by hand" and "reuse what exists" (a product, a module, an adopted reference pattern) | 3 options; recommend the cheapest that moves the metric | A fix: no alternatives |
| 5 | Discards | reject with reason · defer with trigger | A rejected option names the fact that killed it. A deferred one names the event that reopens it | Every non-chosen option is recorded | — |
| 6 | Scope cut | one vertical slice · more | Cut until removing anything else makes the success metric unmeasurable. Each cut item goes to Out of scope or `docs/BACKLOG.md` | One journey, one user, end to end, ≤ 1 deliverable | The cut leaves a step the user must do by hand without being told: keep that step |
| 7 | Success metric | one number | Baseline today, target, date, and the command or query that measures it. It moves only if the user's problem shrinks | One metric plus one counter-metric (what must not get worse) | No baseline can be measured: the first slice delivers the measurement, and the ticket says so |
| 8 | Value sentence | measurable · vague | `Value:` names who gains what with a number ("sees X in one command instead of five") | Measurable | — |
| 9 | Loaded words | resolve in context · take literally | "demo", "MVP", "prototype", "production", "done", "verified", "refactor", "migration" each name a delivery mode. Resolve the word against this product's current state and write the mode in the ticket (e.g. "demo = the real journey on staging data, all acceptance criteria hold"). A vague word never authorizes fake or hardcoded results, mocks in a production path, removed validation, weaker security or changed acceptance | Ask one question when two readings lead to different builds; otherwise take the reading that keeps every approved constraint | The ticket already defines the word |

**Asked to the Owner** (one per message, product words): decisions 1 and 2 when evidence is missing, the choice in 4, the priority in 6, the target in 7. Never asked: how any option is built.

## References to gather
| Where | Extract |
|---|---|
| `docs/PRODUCT.md` §1, §2, §4, §6 | the stated problem, value, earlier discards (never re-propose one without new evidence), principles |
| `tickets/*.md` Trade-offs and Out of scope | options already weighed, promises already made |
| `docs/deliveries/NN/references.md` | adopted patterns: each becomes a candidate option in decision 4 |
| The code and data today (`path:line`, a read-only query) | the baseline for decision 7; what "do nothing" already covers |
| 3–6 real products of the same category | how they frame the problem, what they leave out, the metric they advertise |
| The Owner's own words in this session | the quote that supports decision 1 |

## Skills to load
| Skill (`~/.agents/skills/…`) | For |
|---|---|
| `principle-attack-the-premise` | decision 3 |
| `grill-with-docs` (calls `grilling`, `domain-modeling`) | the interview, under the cadence of `skills/cthulhu/tickets.md` §6.4 |
| `principle-experience-first` | decision 6: fewer features, finished |
| `principle-subtract-before-you-add` | decision 4: is the answer a removal |
| `research` | a reference question that needs primary sources |
| `to-questionnaire` | a decision only someone other than the Owner can answer |

## Blocking conditions
| Id | Condition | Principle |
|---|---|---|
| PR1 | The ticket's `Value:` has no number, or no user | explain the number |
| PR2 | Trade-offs holds fewer than two options, or an option without the reason it won or lost | exhaust the design space |
| PR3 | The premise sentence is absent from the ticket of a slice or project, or contradicts a cited fact | attack the premise |
| PR4 | The delivery adds behaviour that is in neither the functional requirements nor the acceptance criterion | subtract before you add |
| PR5 | The success metric cannot be measured with what the delivery ships | prove it works |
| PR6 | An option listed in `docs/PRODUCT.md` §4 is delivered without a recorded new fact | single source of truth |
| PR7 | A loaded word (decision 9) was used to justify a fake, a mock in a production path, a weaker check or changed acceptance | preserve authorized constraints |

## Test or evidence that proves it
- `orq ticket check tickets/NN.md` exits 0: the sections exist and the acceptance criterion carries a concrete value.
- The read-back in business words, followed by the Owner's literal «aprobado»: the framing is the Owner's.
- The metric's measuring command is run before the build (baseline) and at close (result); both numbers go in `recap-slice.md`.
- The verify skill's journey is the acceptance criterion, walked as the primary user.
- Each discarded option appears in the ticket, and on a project in `docs/PRODUCT.md` §4, with its reason.
