# Production criteria

Read by the Planner (architecture, plan), the Reviewer (Operability and Security) and the Orchestrator at integration.

## When it applies
- The delivery will serve real users or real data.
- The ticket carries an NFR (latency, load, availability) or a `Risk:` flag.
- Not for a throwaway prototype or a pilot the Owner marked as disposable: keep decisions 6 and 9 only.

## Decisions to make
| # | Decision | Options | Criterion | Default and threshold | Not when |
|---|---|---|---|---|---|
| 1 | Scalability path | design for today × 10 · for more | Write today's load (users, requests per second, rows) from evidence, the 10× figure, the part that breaks first at 10×, and the metric and value that trigger the next step | One process, stateless, scaled up before out; the trigger written in `ARCHITECTURE.md` | Building for 100× without a measured trigger is rejected. Stateless is waived for a single-user tool |
| 2 | Latency budget | p50 and p95 per journey · none | Each acceptance journey gets a p50 and a p95, measured at the realistic data size, split across its hops so the sum fits | Default for an interactive request: p50 ≤ 100 ms, p95 ≤ 300 ms at the ticket's row count. Why: under ~300 ms feels immediate to a person. Deviate when the journey is not interactive, or the product measures a different acceptable wait; record the measured budget. Job: a completion time | A model call in the path: budget time to first token and total separately |
| 3 | Logs | structured · free text | One event per request and per job, with a request id passed across every hop, the outcome and the duration. No secret or personal data | Structured, one id end to end | — |
| 4 | Metrics | rate, errors, duration · none | Per endpoint and per job: request rate, error rate, duration histogram. Plus the saturation of the resource named in decision 1 | Those three; one alert on error rate and one on the p95 budget | A CLI: exit codes and a duration line are the metrics |
| 5 | Traces | distributed · none | Trace when a request crosses ≥ 2 processes or calls a model | None for one process; logs with the id suffice | — |
| 6 | Optimisation | measure, then change · change | Change for speed only with a number that misses a budget, a profile naming the limiter, and a before/after on the same load with run count and spread | No optimisation | A known quadratic or N+1 access on a growing collection is fixed on sight, with a test at n = max |
| 7 | Deploy and rollback | reversible · one-way | Rollback is one command or a redeploy of the previous artefact, tried once before the first real release. A schema change goes expand → migrate → contract, across separate deliveries | Reversible; the rollback command in the PR | An irreversible step (data deletion, an external send): an ADR and the Owner's confirmation |
| 8 | Feature flag | flag · plain release | A flag when the change cannot be undone by a revert alone, is exposed gradually, or ships ahead of its launch. Each flag has an owner and a removal delivery | Plain release | A fix or a change a revert fully undoes: no flag. A flag older than two deliveries past launch is removed |
| 9 | Security basics | at every boundary · ad hoc | Secrets only in the environment or a secret store; every write checks permission; every input from outside is validated before a shell, query or prompt; dependencies pinned; least privilege for each credential | All five | — |
| 10 | Maintainability | simpler after · larger after | The delivery leaves names from `CONTEXT.md`, one place per rule, no dead code, and no layer with a single caller | Remove before adding | A second caller is in the approved backlog: the seam may stay, cited |

**Asked to the Owner:** how slow or how unavailable is acceptable, in product words, and spend on infrastructure. Never asked: hosting topology, tooling.

## References to gather
| Where | Extract |
|---|---|
| The ticket's NFRs; `docs/PRODUCT.md` | the promised numbers and who they are promised to |
| Current measurements: logs, metrics, a load run | today's load, p50, p95, error rate: the baseline of decisions 1, 2 and 6 |
| `docs/ARCHITECTURE.md` §3, `docs/adr/` | earlier scale, deploy and store decisions and their triggers |
| The hosting platform's documentation | limits (time, memory, concurrency), rollback mechanism, regions |
| The deploy configuration in the repo (`path:line`) | how a release and a rollback run today |
| Dependency manifests and lockfiles | unpinned or abandoned dependencies |

## Skills to load
| Skill (`~/.agents/skills/…`) | For |
|---|---|
| `principle-explain-the-number`, `benchmark-checklist` | decision 6: every performance number, before it is reported |
| `optimize`, `performance` | decision 6 on a web interface: loading, rendering, bundle |
| `core-web-vitals` | the frontend share of decision 2 |
| `diagnosing-bugs` | a regression in speed: build the red loop first |
| `harden` | interface resilience: extreme input, failures, overflow. It does not cover server security |
| `best-practices` | decision 9 on the web: transport, headers, input handling |
| `principle-boundary-discipline` | decision 9: validation at the boundary |
| `principle-make-operations-idempotent` | decision 7: a deploy or migration that may run twice |
| `principle-subtract-before-you-add`, `principle-minimize-reader-load` | decision 10 |
| `blast-radius` | what a release breaks outside its diff |
| `docker`, `nextjs-deployment` | only when the ticket's stack line names them |

## Blocking conditions
| Id | Condition | Principle |
|---|---|---|
| OP1 | An NFR with a number has no measurement on the PR head | explain the number |
| OP2 | A performance claim without run count, spread and named limiter | explain the number |
| OP3 | An optimisation with no failing budget behind it | subtract before you add |
| OP4 | A migration that cannot be rolled back, or expand and contract in one delivery | make operations idempotent |
| OP5 | No rollback command, or one never tried | prove it works |
| OP6 | A secret in code, logs or the repo; a write without a permission check; outside input reaching a shell, query or prompt | boundary discipline |
| OP7 | A request or job that leaves no log line with id, outcome and duration | prove it works |
| OP8 | A flag without owner and removal delivery | subtract before you add |
| OP9 | Capacity built past 10× with no trigger metric | explain the number |

## Test or evidence that proves it
- A load or timing run at the ticket's data size: p50 and p95 with run count and spread, in the receipt.
- A before/after on the same machine and load for any optimisation, with the profile that named the limiter.
- The rollback run once on a non-production target; its output in the PR.
- A migration test: apply, roll back, apply again; the schema and data match.
- A test that a write without permission is refused, and that a log line never contains a planted secret value.
- A clean-checkout run: the product starts from the documented command with nothing preinstalled.
