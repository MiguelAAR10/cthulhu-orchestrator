# Backend criteria

Read by the Planner at architecture, spec and plan, and by the Reviewer.

## When it applies
- The ticket or diff adds or changes a server, endpoint, job, store, cache, external call or module boundary.
- Not for a change confined to rendering.

## Decisions to make
| # | Decision | Options | Criterion | Default and threshold | Not when |
|---|---|---|---|---|---|
| 1 | Routing of a step | deterministic code · model call | Deterministic when the mapping can be written as a rule, table, schema or parser that passes every known case. A model only when the input is open language or the output needs judgement, a wrong answer is recoverable, and the output is validated before use | Deterministic | Never a model for arithmetic on money, permissions, state transitions, id lookup or anything with one right answer |
| 2 | Timeouts | explicit · library default | Every outbound call has one. Set it from the dependency's measured p99 × 2; with no measurement, 10 s for HTTP and the provider's documented bound for a model call. The caller's deadline bounds the sum | Explicit, deadline passed down | — |
| 3 | Retries | retry · fail fast | Retry only transient failures (timeout, connection reset, 429, 503) of an operation that is idempotent or keyed. `sleep = random(0, min(cap, base × 2^attempt))`: full jitter | base 200 ms, cap 20 s, 4 attempts, at one layer only | A validation or auth error (4xx): never. A request path with a deadline under 1 s: one retry at most. A non-keyed write: none |
| 4 | Idempotency key | key · none | Any write a client, job or retry may send twice gets a key made by the originator, stored with the result under a unique constraint. A repeat returns the stored result | Key on every external-facing write; kept ≥ 24 h | A write that is naturally idempotent (set to a value, upsert by natural key) |
| 5 | Uncertain write | read back · assume | A write that timed out is unknown, not failed. Read its state by key before any retry or report | Read back, then reconcile | — |
| 6 | Cache | cache · none | Cache only when the read is measured over its budget or costs money per call, reads outnumber writes ≥ 10:1, and the Owner accepted a staleness in product words | No cache | Balances, permissions, anything needing read-after-write; per-user data without the user in the key |
| 7 | Cache placement and expiry | in-process · shared store · HTTP/CDN | In-process for one instance and small data; shared store for several instances; HTTP/CDN for responses identical for everyone. TTL = the accepted staleness. Invalidate by key on write when the writer is inside the system, else TTL only. Spread TTLs ±10 % | In-process, TTL only | — |
| 8 | Persistence | one store of truth · several | Each fact has one owning store. Relational when rows relate or need transactions; files when one process owns the state and it fits in memory; a document or key-value store only when access is by key and no join is needed | Relational; the stack line of the ticket decides the engine | A CLI or single-user tool: files, written to a temp path then renamed |
| 9 | State and memory | derived · stored | Store only what cannot be recomputed from the store of truth. Process memory holds nothing a restart must not lose | Derived | Recomputing is measured over budget: store it, with the invalidation rule |
| 10 | Background work | job on a worker or queue · in the request | Out of the request when the work exceeds the journey's latency budget (default: 500 ms at p95; why: a person notices the wait; deviate when the product's measured budget, consistency need or UX says otherwise), calls an external system with retries, or the response does not need its result. The request returns an id and the job's state is readable | Job; at-least-once, idempotent handler, dead-letter after the retry limit | A single-user CLI, or work under the budget with no external call |
| 11 | Protocol | REST · events · MCP | REST for request–response by an external client. Events when ≥ 2 consumers exist or the producer must not wait. MCP when the consumer is a model | REST | Events for one consumer that needs the answer now: call it |
| 12 | Contract | versioned schema · implicit | Every boundary has a schema both sides test. A breaking change gets a new version and the old one a removal date | Schema plus a contract test | — |
| 13 | Module boundary | new module · extend one | A new module when it hides a decision behind a smaller interface (default: ≥ 2 callers or two real adapters; why: one caller usually means a shallow pass-through; deviate when one caller still justifies it: a security or trust boundary, or a complex decision whose interface is much smaller than its implementation, recorded in a decision row). Validation and error translation sit at the system boundary; inside, typed data is trusted | Extend the existing module | One caller, no second adapter and no boundary or hidden complexity: a function, not a module |

**Asked to the Owner:** only the staleness of decision 6 and what the user sees while a job runs (decision 10), in product words.

## References to gather
| Where | Extract |
|---|---|
| `docs/ARCHITECTURE.md` §1, §3; `docs/CONSTRAINTS.md` | the module map, allowed imports, patterns already chosen or rejected |
| Each external system's documentation | rate limits, idempotency support, error codes that are transient, timeouts |
| Measurements on the current code | p50, p95, p99 of the calls to be cached, retried or moved to a job; read:write ratio |
| The ticket's NFRs and `Risk:` line | budgets; a risk flag makes decisions 4 and 5 mandatory |
| The codebase (`path:line`) | an existing retry, client or job helper to reuse before adding one |

## Skills to load
| Skill (`~/.agents/skills/…`) | For |
|---|---|
| `principle-make-operations-idempotent` | decisions 3–5 and 10 |
| `principle-boundary-discipline` | decision 13: where validation lives |
| `codebase-design` | decision 13: depth, seams, adapters |
| `improve-codebase-architecture` | brownfield: the area's findings before the module map |
| `principle-separate-before-serializing-shared-state` | two writers on one file, key or row |
| `principle-model-the-domain` | decisions 8 and 9: states as a structure |
| `mcp-builder` | decision 11 when MCP is chosen |
| `supabase-postgres-best-practices` | decision 8 on Postgres: schema, indexes, pooling |
| `python-backend` | a FastAPI or SQLAlchemy stack only |
| `workflow` | decision 10 only when the stack already uses that durable-workflow library |

## Blocking conditions
| Id | Condition | Principle |
|---|---|---|
| BE1 | A model call decides something a rule can decide, or its output is used unvalidated | deterministic first |
| BE2 | An outbound call without a timeout | boundary discipline |
| BE3 | A retry on a non-idempotent, non-keyed write, or retries at two layers | make operations idempotent |
| BE4 | A timed-out write treated as failed without reading its state | make operations idempotent |
| BE5 | A cache with no measurement, no stated staleness or no expiry | explain the number |
| BE6 | Work over the decision 10 threshold runs inside a request | latency budget |
| BE7 | A boundary without a schema, or a breaking change without a version | contract first |
| BE8 | Validation repeated inside the system, or a transport or storage type exported through a module's interface | boundary discipline |

## Test or evidence that proves it
- Idempotency: a test sends the same keyed write twice and asserts one effect and the same response.
- Uncertain write: a test makes the dependency time out after it applied the write; the system reads back and does not duplicate.
- Retry: with a fake clock, a test asserts the attempt count, that delays stay under the cap and vary, and that a 4xx is not retried.
- Timeout: a test with a hung dependency returns within the deadline.
- Cache: a test asserts a stale read is at most the TTL old and that a write invalidates its key.
- Job: a test delivers the same job twice and kills the handler mid-run; the end state is the same.
- Contract: a contract test on each schema; a boundary guard that fails on a forbidden import (`CONSTRAINTS.md` §3).
