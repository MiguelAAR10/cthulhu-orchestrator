# Keep Cthulhu's state in local files and git, with no broker or database

- **Status:** proposed
- **Date:** 2026-12-03 · **Proposed by:** Planner (Orchestrator, architecture baseline) · **Accepted by:** pending (Owner)

## Context
One founder runs Cthulhu on one WSL machine with ≤ 6 concurrent agent sessions (`docs/architecture/ARCHITECTURE.md` §5). Everything Cthulhu knows already lives in files that git versions:
- contracts in `tickets/NN.md`;
- harness state in `.orq/` and an append-only journal, `.orq/diario.jsonl`;
- evidence in `~/cthulhu-evidence`;
- code in repos and worktrees.

The mentor's review asks whether a message bus, Redis or a database is needed. No measurement shows contention, lost writes or a queue that cannot be read. The frozen `orq plan`/`dispatch` path, which had real queueing, went unused (`CTHULHU.md` §7).

## Decision
State stays in local files and git. Every view, including Mission Control (`panel.Snapshot`), is a read-only projection of those files and never a second store.

## Alternatives considered
- **Message bus or queue (NATS, Redis streams):** rejected. There is one producer per action and one machine, so a bus would add a daemon to run and recover with no consumer that needs it. `criteria/backend.md:22` wants events only when there are ≥ 2 consumers or the producer must not wait.
- **Embedded or server DB (SQLite, Postgres):** rejected for now. It would duplicate git's history and diff, and agents could no longer review state as text. SQLite stays the first candidate if a reopen trigger fires.
- **Workflow engine (Temporal and similar):** rejected. Its durable execution is what the frozen `slice` package already gives for the cases that matter: idempotent close and convergence after a crash (`slice/recuperable_test.go:124`).
- **Chosen, files plus git:** it costs us the following.
  - Concurrent writers must use atomic renames and single-writer-per-file discipline.
  - Queries across products are linear scans; the panel caps them at 256 KiB per log.
  - There is no push notification: views poll.

## Consequences
- **Easier:** backup, audit and review are `git log`/`git diff`. Agents read the state as text. No service has to be kept alive or recovered.
- **Harder:** cross-machine or multi-user operation is out of scope. Any concurrent writer needs a lock or an atomic rename.
- **Reopen triggers (measured, not felt):**
  1. more than one machine or human operator writes the same state;
  2. `orq2 panel --json` p95 exceeds 1 s at real data size;
  3. a lost or interleaved write is reproduced in a test;
  4. more than 2 consumers need to react to the same event without polling.
