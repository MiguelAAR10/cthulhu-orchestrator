# Connect Cthulhu's gears through recorded facts (events), with no new infrastructure

- **Status:** accepted by the Owner on 2026-12-03 («si ya vamos con todo»)
- **Date:** 2026-12-03 · **Proposed by:** Architect (Orchestrator stream) · **Accepted by:** Owner, 2026-12-03
- **Builds on:** ADR 0001 (state in local files and git), ADR 0002 (execution modes). It changes neither.

## Context
The Owner asked to "use the principles of event-driven design". The mentor's note describes Cthulhu as 7 gears, each turning an input into an output:

| Gear | Receives → produces |
|---|---|
| Product | intent → value problem (a ticket) |
| Architecture | problem + constraints → coherent solution (ADR, spec, plan) |
| Knowledge | context → applicable criteria, patterns, skills (the brief) |
| Runtime | authorized work → controlled runs |
| Quality | candidate → evidence |
| Delivery | verified changes → integrated software |
| Learning | results and errors → better criteria |

The flow is Intent → Understand → Design → Contract → Plan → Build → Verify → Integrate → Learn. The note also says: AI gives judgement and Go gives guarantees; no new infrastructure, no new engine; stop building the factory and start proving it.

What the code has today:
- An append-only journal, `.orq/diario.jsonl`: one JSON line per event, written under `flock` and fsynced (`harness/internal/diario/diario.go:51-84`). A torn line is skipped on read (`:87-106`). Each line has `ts`, `op`, `tipo`, `paso`, `slice`, `intento`, `actor`, `resultado` and a free `datos` map (`:22-37`).
- A contract hash: `ticket.Revision`, the sha256 of the ticket without its `## Status` block (`harness/internal/ticket/ticket.go:214-228`).
- A read-only projection: `panel.Snapshot` (`harness/internal/panel/snapshot.go`), which reads the last 200 journal events within 256 KiB (`panel/leer.go:21-23`).
- No single state machine for the V1 chain; state is spread over the ticket, git and GitHub (`docs/architecture/ARCHITECTURE.md` §7).

Approved tickets 02, 03, 04 and 06 add the missing records. This ADR adds no record of its own. It names the rule that ties them together.

## Decision
A gear never calls or chats with another gear. When it finishes something, it leaves an immutable fact in the past tense. Every other gear, and every view (Mission Control, `orq2 metrics`, recaps), is a projection rebuilt from those facts.

**The envelope is a reading rule, not a new schema.** Every fact must answer five questions with what is already on disk:

| Field | Journal line | Evidence file | Git or GitHub fact |
|---|---|---|---|
| id | `op` + `tipo`/`paso` | file name: kind + first 8 of the SHA, full SHA inside | commit SHA; PR number + head SHA + check name |
| time | `ts` (UTC, ms) | not relied on | commit date |
| subject | `slice` (ticket), `intento`, `datos` | ticket folder, SHA, base, ticket revision | ticket path, SHA |
| producer | `actor` | the Go command that wrote it | commit author, GitHub |
| payload | `resultado`, `datos` | the file body | the diff, the check result |

The event names below are logical names for documents and reviews. On disk the form stays as each ticket defines it. Nothing is renamed and no `name` field is added.

**Who writes what.** AI agents read and write artefacts: a ticket draft, a brief, code, a receipt, a review. Go writes and validates the facts: it computes the hashes, appends the journal lines, and refuses an artefact that does not match its subject. An agent's sentence in a chat or a log is never a fact.

## Event catalog

| Event | Producer gear | Recorded where | Status | Projection that consumes it |
|---|---|---|---|---|
| `ticket.drafted` | Product | `tickets/NN.md` with `Status: draft`, in git | EXISTS | Mission Control decision `approveTicket` (03 FR1) |
| `ticket.approved` | Product (Owner) | the commit that sets `Status: approved` + `Approved revision` (`ticket.go:701-720`) | EXISTS | `orq2 run` admission (06 FR5), `orq2 deliver` (02 FR5), metrics start time (04 FR5), panel (03 FR2) |
| `adr.proposed` / `adr.accepted` | Architecture | `docs/adr/NNNN-*.md` `Status` line, in git | EXISTS | read by people and agents; no Go consumer |
| `plan.committed` | Architecture | `docs/deliveries/NN/delivery-spec.md` and `plan.md`, committed before any builder branch (`skills/cthulhu/ceremonies.md:57-62`) | EXISTS, by instruction | builders; no Go consumer |
| `brief.issued` | Knowledge | the brief file; its sha256 is named in the receipt | COVERED BY TICKET 02 (FR4) | `orq2 deliver` guard `brief-sha` |
| `exam.sealed` | Quality | `docs/deliveries/NN/exam.sha256`, committed on the base with the inputs | COVERED BY TICKET 02 (FR8) | `orq2 deliver` guard `exam-hash` |
| `run.started` | Runtime | journal: ticket, attempt, role, provider, branch, worktree, PID, process start time, log, mode | COVERED BY TICKET 06 (FR6) | `orq2 run list` (06 FR9), panel fronts and live agents (03 FR6, FR10) |
| `run.finished` | Runtime | journal: exit code or signal, result `ok`/`fallo`/`question`, observed mode | COVERED BY TICKET 06 (FR6, FR12) | same; build time per attempt later (04, out of scope there) |
| `run.unknown` | Runtime | **not an event.** It is the projection of a start with no end (06 FR6). Reconciliation appends an end with result `desconocido` (06 FR11) | COVERED BY TICKET 06 | panel front state `null` (03 FR7) |
| `question.asked` / `question.answered` | Runtime | journal end event with result `question`; `orq2 run answer` line with who and the file hash | COVERED BY TICKET 06 (FR13, FR14) | panel decision `answerQuestion` (03 FR9) |
| `receipt.written` | Quality | `<evidence>/<product>/<NN>/receipt-<sha8>.md`, also the PR body | COVERED BY TICKET 02 (FR6) | panel evidence rows (03 FR3, FR4) |
| `exam.recorded` | Quality | `exam-<sha8>.json` with `sha`, `base`, `exit_code`, `exam_sha256` | COVERED BY TICKET 02 (FR15) | `orq2 deliver` (02 FR8), panel verdict (03 FR5) |
| `review.verdict` | Quality | `review-<sha8>.md` with `Commit`, `Base`, `Ticket revision`, `Verdict` | COVERED BY TICKET 02 (FR11) | `orq2 deliver` |
| `ci.concluded` | Quality | GitHub check `ci` on that SHA | EXISTS (GitHub) | `orq2 deliver` (02 FR11). **GAP 3:** no view shows it |
| `delivery.published` | Delivery | the open PR for that branch and base, on GitHub | COVERED BY TICKET 02 (FR6) | `orq2 deliver` on re-run |
| `delivery.integrated` | Delivery | `integrated-<sha8>.txt` + the merge commit on the base | COVERED BY TICKET 02 (FR12) | panel front state (03 FR7), metrics end time (04 FR5) |
| `delivery.unknown` / `delivery.refused` | Delivery | stdout and exit code only | **GAP 2** | none can read it |
| `recap.written` | Learning | `docs/deliveries/NN/recap-slice.md`, in git | EXISTS; COVERED BY TICKET 04 for reading | `orq2 metrics` |
| `lesson.recorded` | Learning | the recap's lesson line; `orq learn add` keeps a scored copy (`harness/internal/instinto/instinto.go`) | EXISTS | session start injects the most trusted lessons |
| `criteria.changed` | Learning | a commit under `criteria/` | **GAP 4**: nothing links the commit to the lesson that caused it | none |

### Gaps (follow-up notes; no approved ticket is re-opened)
Editing an approved ticket voids its approval. These go to the Owner as notes, or into a later ticket.
1. **GAP 1 · `run.finished` does not name the head SHA.** Ticket 06 lists the exit code and result. An attempt is tied to its SHA only through the branch tip and the receipt, so after attempt K+1 the SHA of attempt K is not in the journal. Cheap fix when 06 is built or next touched: put the worktree's head in the end event's `datos`. It needs no contract change if the builder treats it as extra payload; the Owner decides.
2. **GAP 2 · `orq2 deliver` leaves no record of `unknown merge-state` or `refused <guard>`.** This is safe: re-running reconciles from git (02 FR13). But metrics cannot count refused rounds from facts. Follow-up: one journal line per `deliver` result.
3. **GAP 3 · no view shows `ci.concluded`.** Ticket 03 makes 0 network calls (NFR4), so Mission Control cannot show CI per SHA. Follow-up note for the Owner on 03: accept it as is, or let a later ticket read CI under a deadline.
4. **GAP 4 · a lesson is not linked to the criteria change it caused.** Follow-up: the commit that edits `criteria/` cites the recap path in its message. Ticket 07 is still a draft, so Atena can take this note without voiding anything.

## Rules
1. **One source of truth per fact.** Git and GitHub for code, merges, PRs and CI. The journal for runs, questions and answers. Files with a sha256 for the contract (ticket revision), the brief and the exam. A copy never wins over its source: the instinct store, the PR body and the panel are copies.
2. **Idempotency.** The key is the event id plus its subject. Writing the same fact twice leaves one fact: one start and at most one end per run (06 NFR4); one PR, one merge, one receipt and one integrated record per SHA (02 NFR1). A consumer that sees a key twice ignores the second.
3. **Stale evidence.** Evidence is bound to its SHA, its base and its ticket revision. A newer SHA on the branch, a moved base or an edited ticket makes it stale. Stale evidence is shown as stale, never as a pass and never as the old verdict (02 FR9, FR11; 03 FR4, FR8, FR17).
4. **Ordering.** Order is per subject, not global. For the journal it is line order within the same ticket and attempt; the `flock` makes that order total on one machine. For code it is git ancestry. `ts` is information for people and is never used to decide which fact wins. No global clock is assumed.
5. **Unknown is a state.** A missing fact is `unknown`, never success and never zero (INV-08). An uncertain result is resolved by reading the source of truth, never by repeating the effect (02 FR13, 06 FR11).
6. **Projections write nothing.** Reading is idempotent, and replaying the same facts gives the same state (03 FR14, 04 NFR3). A projection that reads only a tail of the journal must say so in its `source`.

## What we do not build
No broker, no queue, no daemon, no event-store service and no pub/sub bus. Polling the files and rebuilding the projections is enough for one machine and one Owner. Ticket 06 already forbids daemons and new stores (NFR5).

This changes only when measured, and ADR 0001's reopen triggers still rule. In practice: several machines write the same state, or more than about 10 builders run at once (today's budget is 3 builders and 2 readers, 06 FR3), or more than 2 consumers must react to one event without polling.

## Options considered
| Option | What it gives | What it costs |
|---|---|---|
| **A · Status quo:** files scattered, no event discipline | Nothing to do | Each new view re-scans ad-hoc files and guesses state from branch names. The audit found this: five of eight invariants rest on instructions (`ARCHITECTURE.md` §9) |
| **B · Facts in the existing journal and evidence files, plus projections (recommended)** | One rule for every record that tickets 02–06 already add. Replay and audit with `git log` and `cat`. 0 new modules, 0 services | See below |
| **C · A real event bus** (NATS, Redis streams, an event-store service) | Push delivery, consumer offsets, many machines | A daemon to run and recover, a second store beside git, and no consumer today that needs it. It breaks ADR 0001 and the mentor's "no new infrastructure" |

**What we give up with B:**
- No push: views poll, so a change shows on the next read, not at once.
- No single log: facts live in three places (journal, evidence files, git and GitHub). A projection must join them by subject, and the join is code that has to be tested.
- No schema registry: the envelope is a convention checked in review, not by a type. A badly formed fact is caught by its consumer, not at write time.
- Linear scans and a bounded tail: the panel sees the last 200 journal events. A run older than that window needs a wider read, which a later ticket would add.
- Trusted-local limits stay: a process with the Owner's user can append a false line (ADR 0002; 06 FR11).

## Consequences
- **Easier:** tickets 03 and 04 have one rule for where to read. A new view is a new projection, not a new store. The V1 state machine of `ARCHITECTURE.md` §7 is derived from facts, as that section already asks.
- **Harder:** every new record must say its id, subject and source of truth before it is merged. Reviewers must check it.
- **Not changed:** no code, no approved ticket, no ticket 08 as a close condition.

## How builders use this
Add this line to the "Engineering criteria" section of the builder brief (`templates/delivery/brief.md`):

> **Events (ADR 0003):** where a fact is already recorded (journal run events, `exam-<sha8>.json`, `receipt-<sha8>.md`, `review-<sha8>.md`, `integrated-<sha8>.txt`, the ticket revision, git ancestry), read that record and key on ticket + attempt + SHA. Do not re-scan ad-hoc files, parse log text or infer state from a branch name. Write nothing from a projection. If the fact you need has no record, stop and report it as a gap; do not invent a store.
