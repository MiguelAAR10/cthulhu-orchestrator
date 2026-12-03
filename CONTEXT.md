# Cthulhu

The vocabulary of Cthulhu, the software factory: the words every role, ticket, brief and review uses. A glossary only (see `~/.agents/skills/domain-modeling`).

## Language

### Knowledge states
Every fact an agent acts on has one state. A fact keeps the state its newest evidence gives it; an older memory, plan or summary never raises it.

**Proposed**:
An idea or option not yet approved. It is a question, not an instruction.

**Approved**:
A decision the Owner accepted: a ticket with its «aprobado» revision, or an accepted ADR.
_Avoid_: agreed, decided (without a record).

**Implemented**:
Exists in code on some branch. Says nothing about correctness or integration.

**Verified**:
Has evidence of working on a named SHA: a test that failed on the parent and passes, or a receipt.
_Avoid_: done, works (without a SHA).

**Integrated**:
Part of the authorized branch (main or the release line) at a named commit.

**Superseded**:
Replaced by a newer approved decision. Kept for history; never acted on.

**Disputed**:
Sources disagree about it (code, docs, tests, Owner). Recorded as a conflict row (`criteria/brownfield-recovery.md`) until its authority settles it.

**Unknown**:
No sufficient evidence either way. Shown as `unknown (source)`, never as success.

### Delivery
**Ticket**:
The versioned contract of one deliverable, `tickets/NN.md`; its approval pins a revision.

**Receipt**:
The verification result for one exact SHA, produced by the product's verify skill.
_Avoid_: report, proof (alone).

**Front**:
One branch, one PR, one builder; a deliverable may span stacked fronts.
