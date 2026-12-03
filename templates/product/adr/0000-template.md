<!--
When: after «aprobado», only when a decision is (1) hard to reverse, (2) surprising without context, and
(3) the result of a real trade-off. If any of the three is missing, skip the ADR. Copy to
docs/adr/NNNN-<slug>.md in the product repo with the next free number. Never edit an accepted ADR's
decision: supersede it with a new one and link both ways.
A ticket's `## ADR` section is only the decision note approved with that ticket; this file is the durable
record. Who fills it: Atena for product decisions, the Planner for architecture. Only the Owner accepts
it: when it records a decision already in an approved ticket, that ticket's `Approved revision` is the
acceptance (cite it in the status history); any other decision is one question to the Owner.
It may be a single paragraph when sections add nothing.
-->
# <Short title stating the decision>

- **Status:** <proposed|accepted|rejected|deprecated|superseded by NNNN-slug>
- **Date:** <YYYY-MM-DD> · **Proposed by:** <Atena|Planner> · **Accepted by:** Owner (<date, or ticket NN at its approved revision>)

## Context
<What forces a decision now: the need, the constraint, the evidence (paths, numbers). Two to five lines.>

## Decision
<What we do, in one or two sentences, in the active voice: "We store X as Y.">

## Alternatives considered
- **<Option A>:** <what it is> · rejected because <reason tied to a need, constraint or principle>
- **<Option B>:** <...> · rejected because <...>
- **<Chosen option>:** <what it costs us, honestly>

## Consequences
- **Easier:** <what this enables>
- **Harder:** <what this costs or forbids>
- **Guarded by:** <CONSTRAINTS R-number or test that keeps it true>
- **Revert:** <how we would undo it and what would trigger that>

## Status history
- <YYYY-MM-DD>: <proposed by ...>
- <YYYY-MM-DD>: <accepted|superseded> by <who or ADR>
