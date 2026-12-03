<!--
Path: docs/deliveries/NN/delivery-spec.md. When: slice or project only, after the ticket's «aprobado» and
before the plan. A fix has no spec: its approved ticket is the contract. It is a diff against the living
docs, so the first line always names the sections it changes.
Who fills it: the Planner, from the ticket, PRODUCT, CONTEXT, ARCHITECTURE and CONSTRAINTS. The Owner
does not approve it again: it adds no product decision. A decision it needs goes back to the ticket,
whose approval is void until a new «aprobado»; a mock-up is approved inside the ticket, never here.
§10 is filled after planning, by the plan's "docs up to date" task, and only when there is a plan.
Use CONTEXT words only.
-->
# Delivery <NN> · <title>

Requested by <Owner> on <YYYY-MM-DD>. Changes §<X>, §<Y> of `PRODUCT.md` and §<Z> of `ARCHITECTURE.md`
(and R<n> of `CONSTRAINTS.md`, if any). Mock-up approved with the ticket: <path or "none">. Ticket: `tickets/<NN>.md`.

## 1. Why
- <what the user cannot do today, with evidence>
- <why the obvious workaround is wrong>

## 2. Model
<The idea in a few numbered steps or states, e.g. "1. Archive (reversible, any member) 2. Purge
(irreversible, Owner only, only after archive)". Name what is impossible by design.>

## 3. Data and invariants
| Entity / table | Change |
|---|---|
| <entity> | <new fields, types, references and what happens on delete> |

Invariants (where each is enforced: store constraint, service, or both):
- <invariant> · enforced by <store CHECK | service | both>
- **Main risk:** <e.g. "every query of active items must exclude X"; the plan inventories them>

## 4. Domain rules
- **Who:** <roles allowed; roles refused>
- **When not:** <each refusal with its exact user-facing message>
- **What happens:** <effects, in one transaction; audit row with source>
- **Warnings that do not block:** <exact text>

## 5. Screens or interfaces
- <screen, CLI command, API or agent tool>: <what changes; states: empty, error, loading, mobile>

## 6. Permissions
| Action | <role A> | <role B> | <role C> |
|---|---|---|---|
| <action> | ✓ | <scope> | — |

## 7. Out of scope
- <what this delivery does not do, so nobody builds it>

## 8. Tests, by pyramid level
- **Unit (pure rules):** <one per rule row and per refusal>
- **Integration (real store):** <constraints, transactions, the inventory from §3 risk>
- **Contract (external / agent tools):** <recorded responses, same answer from every entry point>
- **End to end:** <the user journeys, including mobile if it applies>

## 9. Constraints touched
- R<n>: <kept | changed: new wording> · new rule R<m>: <rule, check, sample that must fail>

## 10. Decisions taken while planning
Filled by the plan's "docs up to date" task: one line per decision, numbered as in the plan.
1. <decision> (plan decision 1)
