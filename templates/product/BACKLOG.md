<!--
Path: docs/BACKLOG.md. When: after the project ticket's «aprobado», once ARCHITECTURE exists (the
file ownership comes from its module map); re-ordered when the Owner changes priority or a slice closes. Each slice becomes one ticket ($CTHULHU/templates/ticket.md), then one delivery spec and, at 2 or more tasks, a plan.
Who fills it: Atena proposes order and value; the Planner adds dependencies and file ownership;
the Owner decides the order.
Rules: vertical slices only (each one gives the user something visible end to end). No hours.
-->
# Backlog: <product>

- **Status:** <YYYY-MM-DD> · **Next slice:** <S#>

## 1. Sequence
```
S1 ──► S2 ──┬──► S3 ──┐
            └──► S4 ──┴──► S5
```

| Slice | What the user gets (value) | Depends on | Parallel with | Files it owns | Cthulhu capability it proves | Status |
|---|---|---|---|---|---|---|
| **S1 · <name>** | <visible result, one line> | nothing | — | `core/`, `services/<x>` | <e.g. product from zero + architecture guard> | <todo|in progress|accepted> |
| **S2 · <name>** | <value> | S1 | — | <paths> | <e.g. domain change through "Changes §X" spec> | <status> |
| **S3 · <name>** | <value> | S2 | S4 | `adapters/<external>/` | <e.g. external integration with contract tests> | <status> |
| **S4 · <name>** | <value> | S2 | S3 | `app/<entry>/` | <e.g. parallel builders on disjoint files> | <status> |
| **S5 · <name>** | <value> | S3, S4 | — | <paths> | <e.g. visual design with design gate> | <status> |

Parallel rule: two slices run at the same time only if their "Files it owns" do not overlap.
Shared files (schema, composition root) belong to one slice; the other waits or gets its own task.

## 2. Slice detail

### S1 · <name>
- **In:** <numbered list of what enters>
- **Out:** <what explicitly waits>
- **Value / acceptance:** <Given real data, when an action, then what the Owner sees>
- **Constraints it must satisfy:** <R-numbers from CONSTRAINTS>
- **Proves for Cthulhu:** <which organ or capability gets its first real evidence>

### S2 · <name>
- **In:** <...>
- **Out:** <...>
- **Value / acceptance:** <...>
- **Constraints:** <...>
- **Proves for Cthulhu:** <...>

## 3. What this order costs
<One paragraph: what the user does not get until late, and why the order is still right.>

## 4. Not in the backlog
See PRODUCT §3 (out of v1) and §7 (idea parking lot).
