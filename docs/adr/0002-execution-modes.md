# Name two execution modes, Trusted Local and Isolated, and never advertise isolation we do not run

- **Status:** proposed
- **Date:** 2026-12-03 · **Proposed by:** Planner (Orchestrator, architecture baseline) · **Accepted by:** pending (Owner)

## Context
Builders run in two very different ways today (`docs/architecture/ARCHITECTURE.md` §8):
- **agy builders** run inside bwrap through `orq2 builder run --clone --tickets-ro`. Credentials, `~/cthulhu-evidence` and other tools' config are forbidden paths (`harness/internal/sandbox/builder.go:32-44`), and tickets are read-only (`TestBuilderTicketsSoloLectura`).
- **Claude and Codex builders** run in a git worktree as the Owner's user. Only agy has a box profile (`builder.go:14-16`; `skills/cthulhu/ceremonies.md:66`).

Ticket approval is an unkeyed sha256 plus a name compared with the config `owner` (`ticket/ticket.go:214,701,768`). The approval store that the box self-test protects, `/var/lib/cthulhu/aprobaciones`, is never written or read and does not exist. The mentor's P0 findings are three: a hash plus a name is not authentication, a worktree is not a sandbox, and an exam folder is not an access boundary.

## Decision
Cthulhu documents and reports two modes, and every receipt and recap names the mode its builder ran in.

- **Trusted Local** (any CLI in a worktree). The guarantees are:
  - change separation (branch and worktree);
  - contract integrity (stale revision is detected);
  - independent verification by process (another vendor reviews, and the exam is hashed by the Orchestrator).

  There is **no** confidentiality of credentials or evidence from the builder, and **no** proof of who approved.
- **Isolated** (the agy box today). On top of Trusted Local, the builder cannot read forbidden paths, cannot edit tickets and has no network beyond its allow-list.

  Approval authenticity is still not provided in this mode.

Nothing may say "sandboxed", "isolated" or "authenticated approval" unless it names the mode and that mode actually provides it.

## Alternatives considered
- **Box every CLI now:** rejected for V1. It needs a profile per CLI, with auth files and state dirs, which is new infrastructure without evidence (`expert-go-s2-no-infra`). It stays the target and is ordered by risk: Codex is first because it builds most.
- **Drop the box and treat every builder as trusted:** rejected. The agy box is proven (`sandbox/autoprueba.go`, `TestBuilderSinRutasProhibidas`) and costs nothing to keep.
- **Chosen, name the modes:** the cost is that worktree builders stay trusted code. A malicious or confused builder can read secrets and forge an approval. The mitigations are re-running `orq2 ticket check --ready` at host steps, a cross-vendor review of the branch, and the Owner's three looks.

## Consequences
- **Easier:** honest marketing and release notes. The R-gates can mark isolation PASS only for the agy path.
- **Harder:** every receipt template and the Mission Control view must show the mode, and those are follow-up edits outside this ADR.
- **Reopen triggers:**
  1. a second CLI gets a box profile, which extends Isolated;
  2. an Owner-only signing credential or a GitHub approval by an account no agent holds exists, which adds "authenticated approval";
  3. Cthulhu is run by anyone but its Owner, at which point Trusted Local is no longer acceptable as the default.
