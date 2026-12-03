<!--
Path: docs/ARCHITECTURE.md. When: after the project ticket's «aprobado», before the backlog and the
first plan; then every delivery spec that moves a boundary says "Changes §X of docs/ARCHITECTURE.md" and
Atena's doc diff edits this file as the last commit of the deliverable's last PR, written by its builder.
Who fills it: the Planner proposes, an independent reviewer of another vendor challenges, Atena checks it
against PRODUCT principles. Rule: a boundary without a guard test in CONSTRAINTS does not count.
-->
# Architecture: <product>

- **Status:** <draft|accepted> · <YYYY-MM-DD> · **Stack:** <language, framework, store> (why: `docs/adr/NNNN`)
- **The need that drives it:** <users, write volume, the most expensive rule to break, entry points>

## 1. Module map
One responsibility per module. If you need "and" to describe it, split it.

| Module | Responsibility (one) | Public contract (what others may call) | May import | Must not import |
|---|---|---|---|---|
| `core/` | <domain types and pure rules> | <types, pure functions> | `core/` only | store, network, clock, UI |
| `services/` | <use cases: permission → rule → save → audit> | <one function per use case; ports it needs> | `core/` | adapters, UI |
| `adapters/<store>/` | <schema and repositories> | <implements service ports> | `core/`, ports | UI, other adapters |
| `adapters/<external>/` | <translate external facts to domain> | <implements a port> | `core/`, ports | services' internals |
| `app/` (UI, CLI, MCP) | <validate input, call a service> | <routes, commands, tools> | `services/`, core types | adapters, store |

Wiring: one composition file connects adapters to services. Nobody else imports from `adapters/`.

## 2. Data ownership
| Data | Owned (written) by | Read by | Rule |
|---|---|---|---|
| <entity> | <one module> | <modules> | <e.g. "derived values are computed in core, never stored by hand"> |

## 3. Patterns chosen and rejected
| Pattern | Chosen or rejected | Reason (name the need or the principle) |
|---|---|---|
| <pattern> | chosen | <need it answers, e.g. "web and agents must share one rule (P3)"> |
| <pattern> | rejected | <why not now, and what would bring it back> |

### Pattern by need (pick only what a need pulls in)
| Pattern | Use it when | Skip it when |
|---|---|---|
| Domain model | rules are many and change; they must be tested without I/O | it is CRUD with no rules |
| Ports and adapters | an external system or store may change, or must be faked in tests | one store, no externals, short life |
| Service layer | two entry points (UI, CLI, MCP, agents) must apply the same rule | one entry point and trivial writes |
| Repository | domain code must not know the query language | queries are the product (reports) |
| Unit of work | one use case writes several rows that must commit together | single-row writes |
| State machine | an entity has states and only some transitions are legal | status is a free label |
| Queue | work is slow, retried, or must survive a crash | the caller can wait and retry |
| Domain events | other modules react to a fact without the writer knowing them | one consumer, same transaction |
| Idempotency key | the same request can arrive twice (webhooks, retries, agents) | writes are naturally idempotent |

## 4. Quality attributes
- <attribute>: <measurable target> · checked by <test or measurement>

## 5. Decisions recorded
- `docs/adr/NNNN-<slug>.md`: <one line>
