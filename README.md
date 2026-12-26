<div align="center">

<img src="assets/cthulhu-the-dreamer.gif" alt="The Dreamer — a pixel-art octopus that wakes, thinks and smiles" width="400">

# CTHULHU

[Guía rápida de la versión 2.0 y recuperación](docs/USO-2.md) · [Límites conocidos](docs/LIMITES-2.md)

</div>

You iterate with coding agents on a branch. When an increment is ready to enter main, Cthulhu pins what "done" means for that increment in a small acceptance contract (the ticket), runs the checks on the exact commit, and merges only that reviewed SHA. The program, not the model, decides when the increment is done. A ticket is the disposable contract of one iteration: if it changes, the previous approval is stale and the Owner approves the new revision. Work on a branch does not need a ticket; `orq2 deliver` does (`--ticket` is required, and the file must sit under `tickets/` and be approved at its current revision).
It is not a model, not a hosted service, and not a sandbox for every builder CLI. A model's "done" is not treated as proof.
The Owner keeps the final say. On `e411a3c`, `orq2 version` prints `2.0.0 revision=e411a3c10d4a0bf53a5d837e11e1295fa367e68b modified=false`. Tag `v2.0.0` peels to commit `41545a2bc72949845b8f22cc62d22528774d33ad`; this checkout is 31 commits after that tag.

By **[AI EDGE RUNNERS](https://ai-edgerunners-landing.vercel.app)** — *Understand. Design. Deliver. Evolve.*

## What it is not

- Not a coding agent. Claude Code, Codex, Gemini (`agy`) and Grok still write the code; this repo supplies the skill, the criteria and the `orq2` / `cthulhu` binaries.
- Not authenticated approval. `orq2 ticket check --ready` detects a ticket edited after approval. It does not prove who approved it (`docs/architecture/ARCHITECTURE.md` §4.1).
- Not isolation for every builder. Only `agy` has a bwrap profile (`harness/internal/sandbox/builder.go`). Other CLIs run trusted-local in a worktree.

## Quickstart

Verified on `e411a3c` with Go 1.25.5, git 2.43.0, gh 2.105.0. The Go module is `harness/go.mod` (`go 1.25`). From the repository root, `go build ./...` and `go test ./...` exit 1 (`directory prefix . does not contain main module`).

`~/bin` is not on `PATH` by default. After the build, `command -v orq2` fails until `PATH` includes `$HOME/bin`.

```bash
git clone https://github.com/MiguelAAR10/cthulhu-orchestrator && cd cthulhu-orchestrator
mkdir -p "$HOME/bin"
(cd harness && go build -trimpath -o "$HOME/bin/orq2" ./cmd/orq)
(cd harness && go build -trimpath -o "$HOME/bin/cthulhu" ./cmd/cthulhu)
export PATH="$HOME/bin:$PATH"
orq2 version          # 2.0.0 revision=<40-char sha> modified=false
cthulhu --version     # cthulhu 2.0.0 revision=<40-char sha> modified=false
```

On this repository, after that `PATH` export, these commands exited 0 on `e411a3c`:

```bash
orq2 ticket check --ready tickets/01-mission-control-tui.md
orq2 run list
orq2 metrics
cthulhu --once
orq2 workflow start 'Quiero permitir cambios de cita sin perder el turno anterior'
orq2 workflow next
orq2 producto
umask 077 && orq2 workflow studio > /tmp/entrega.html
```

`/cthulhu` is a skill inside the agent CLI, not a shell command. The 2.0 Owner flow (intake, optional Brain, ticket, Studio, recovery) is in [`docs/USO-2.md`](docs/USO-2.md). Brain bind needs a directory with `notes/` and a `README.md` whose `id` and `type: project` match the project id (`harness/internal/cli/contexto_brain.go`).

### Installer (`make cthulhu`)

`make cthulhu` builds `orq2` and `cthulhu` into `$(BIN)` (default `$HOME/bin`), links the `/cthulhu` skill, and reports gaps (`scripts/install-cthulhu.sh`). It requires `go`, `git`, `gh`, at least one of `claude`, `codex` or `agy`, `bwrap` unless `CTHULHU_ARGS=--fix-only`, and these skills under `$HOME/.agents/skills`: `grill-with-docs`, `grilling`, `domain-modeling`, `to-spec`, `to-tickets`, `improve-codebase-architecture`, `create-verification-skill`, `maintain-verification-skill`, `principle-attack-the-premise`, `tdd`. The installer does not fetch those skills.

On a machine with Go 1.25.5 and no `claude`, `codex` or `agy`, `make cthulhu` exited 2: `GAP  no builder CLI: install at least one of claude, codex or agy`. A successful `make cthulhu` on `e411a3c` is Unknown.

## How a delivery works

```mermaid
flowchart LR
  I[Iterate with agents<br/>on a branch] --> Rdy{Increment ready<br/>for main?}
  Rdy -->|no| I
  Rdy -->|yes| T[Pin done for this increment<br/>ticket under tickets/]
  T --> O{Owner approves<br/>this revision}
  O --> B[Build on the branch]
  B --> E[Checks on the exact commit]
  E --> D[orq2 deliver --merge<br/>that reviewed SHA]
  E -. fails .-> I
  T -. contract changes .-> O
```

A ticket is written when the increment is ready to deliver, not as an up-front spec for the whole product. If the ticket text changes, `orq2 ticket check --ready` reports the approval as stale until the Owner approves the new revision (`harness/internal/ticket/ticket.go`). The size of the ceremony follows the request: a question gets an answer, a fix gets one builder and one review, a slice gets a plan, an exam and a full review. Exam clone paths, the recorded `bash .exam.sh` command, and the local-receipt limits are in [`skills/cthulhu/ceremonies.md`](skills/cthulhu/ceremonies.md) step 10. `orq2 deliver` requires `--ticket` (`harness/internal/cli/deliver.go`); `--merge` calls `gh pr merge --match-head-commit` (`harness/internal/app/deliver_github.go`). A live merge was not run on this SHA.

## Three ways to work

Type `/cthulhu` in a product repo, followed by what you want. The skill routes to Learning, Architect or Factory (`skills/cthulhu/SKILL.md`).

| Mode | You ask | You get |
|---|---|---|
| **Learning** | "How does this module decide X?" | An explanation tied to the code, with file paths |
| **Architect** | "Should we vendor or document these skills?" | Options, trade-offs and a proposed ADR, no code changes |
| **Factory** | "Build this" | Delivery of an approved increment, after `orq2 ticket check --ready` |

Live `/cthulhu` sessions were not run on this SHA.

## Status on `e411a3c`

Knowledge states are those in [`CONTEXT.md`](CONTEXT.md). A command that exited 0 here is **Verified** on this SHA. Code that exists but was not exercised live is **Implemented**. Evidence that lives only under `~/cthulhu-evidence` is **evidence-not-public**.

| Item | State | Evidence on this SHA |
|---|---|---|
| `orq2` / `cthulhu` print 2.0.0 and this revision | Verified | `orq2 version`, `cthulhu --version` |
| Tag `v2.0.0` | Integrated as a tag | `git rev-parse v2.0.0^{commit}` → `41545a2bc72949845b8f22cc62d22528774d33ad`. No GitHub Release for `v2.0.0`. The only GitHub Release is the `v1.0.0-field` prerelease |
| `orq2 ticket check --ready` on tickets 01 and 14 | Verified | exit 0, status approved |
| `orq2 run list`, `orq2 metrics`, `cthulhu --once` | Verified | exit 0. `metrics` printed 8 recaps; Owner-minute rows say `pending · Owner` |
| `orq2 workflow start`, `workflow next`, `producto`, `workflow studio` | Verified | exit 0. Studio wrote HTML titled `Cthulhu Studio · … · Entrega` |
| Brain | Implemented, partial | `orq2 workflow brain DIR ID` and `workflow brain off` exited 0 on a fixture. Binding is opt-in; Brain cannot approve (`docs/LIMITES-2.md`) |
| Mission Control TUI | Verified as a read-only frame | `cthulhu --once` exited 0. Several fields printed `unknown (source)` |
| Delivery guards and exact-SHA merge | Implemented | `deliver_github.go` uses `--match-head-commit`. Live `orq2 deliver --merge` not run here |
| Cross-vendor review; CI 7 of 7 after ticket 08; contract-hash voids | evidence-not-public | [`docs/PRODUCT.md`](docs/PRODUCT.md) §1.1 cites `~/cthulhu-evidence/…`, which is not in this repository |
| Decision Studio (interactive decisions) | Disputed | `docs/PRODUCT.md` still says a prototype outside the repo. This tree has `orq2 workflow studio` HTML export, which is a delivery view, not that prototype |
| `make cthulhu` | Unknown | exit 2 on this machine (no builder CLI) |
| `/cthulhu` journeys | Unknown | skill text is in `skills/cthulhu/SKILL.md`; no live session here |
| Owner minutes measured automatically | Unknown | `orq2 metrics` printed `pending · Owner` |
| OS sandbox for every builder | Implemented for `agy` only | `harness/internal/sandbox/builder.go` |

Usable in the field: 🟡 next: first deliveries on [AIRIFLOW](https://airiflow.com)

`docs/PRODUCT.md` still records V1 gates as 4 pass, 10 partial, 1 not run, citing `~/cthulhu-evidence/release/gates.md` (evidence-not-public). That count was not re-measured on `e411a3c`.

GitHub Actions check `ci` on `e411a3c` completed with conclusion `success`. Local `cd harness && go build ./...` exited 0. Local `cd harness && go test ./...` exited 1, `make test` exited 2, and `make ci` exited 2: `orq/internal/cli` and `orq/internal/slice` hit the default 10 minute timeout.

## Known limits

Read [`docs/LIMITES-2.md`](docs/LIMITES-2.md). Additional limits checked on `e411a3c`, or still stated in the tree:

- A clean machine needs 10 external skills that the installer does not fetch.
- `~/bin` must be on `PATH` after install or the source build above.
- An approval proves the contract was not changed, not who approved it.
- Only the `agy` builder has a box profile.
- `docs/PRODUCT.md` and `docs/architecture/ARCHITECTURE.md` are V1 snapshots (PRODUCT.md last changed 2026-12-10; architecture notes 2026-12-11). They still say Brain is not built and Decision Studio is a prototype outside the repo.
- `docs/BACKLOG.md` still lists slices 01–08 as awaiting approval or todo.
- No time, cost or productivity saving is measured, so none is claimed.
- `orq2 metrics` looks up red-on-parent files under `~/cthulhu-evidence`; that directory was absent on this machine.

## Learn more

| Read | For |
|---|---|
| [`docs/USO-2.md`](docs/USO-2.md) | Cthulhu 2.0 in five minutes, Studio, recovery (Spanish) |
| [`docs/LIMITES-2.md`](docs/LIMITES-2.md) | Known limits of 2.0 (Spanish) |
| [`docs/MAPA-PRODUCTO.md`](docs/MAPA-PRODUCTO.md) | Product map and optional Brain topics (Spanish) |
| [`CTHULHU.md`](CTHULHU.md) | Operating manual: roles, ceremonies, artefacts |
| [`CONTEXT.md`](CONTEXT.md) | Knowledge-state vocabulary |
| [`docs/PRODUCT.md`](docs/PRODUCT.md) | V1 mission, value, evidence and what is not claimed |
| [`docs/architecture/ARCHITECTURE.md`](docs/architecture/ARCHITECTURE.md) · [`docs/adr/`](docs/adr/) | Architecture snapshot and decisions |
| [`docs/deliveries/`](docs/deliveries/) | Recaps 01–08; delivery 14 has a spec and `exam.sha256`, no recap |
| [`criteria/`](criteria/) | Engineering criteria reviews cite |
| [`docs/HISTORY.md`](docs/HISTORY.md) | `orq` 1.0 and earlier `orq2` notes |
| [Manual](docs/manual/index.html) | Offline Spanish manual |

## Layout

```text
harness/      orq2 and the cthulhu TUI, in Go
skills/       the /cthulhu entry skill and its ceremonies
criteria/     engineering criteria by domain, with blocking conditions
templates/    ticket, product and delivery templates
tickets/      contracts 01–08 and 14
scripts/      installer and verification scripts
validacion/   end-to-end and adversarial checks
docs/         product, architecture, ADRs, deliveries, 2.0 usage and limits
```

Authorized batch drive (`orq2 workflow next`, `orq2 workflow drive`) is described in [`docs/USO-2.md`](docs/USO-2.md) and [`docs/LIMITES-2.md`](docs/LIMITES-2.md). Keep batch files outside the repository. Do not paste untrusted JSON from a model or from the tree.

---

<div align="center">

<sub>The octopuses are original AI EDGE RUNNERS characters, drawn as pixel art. The Dreamer is our take on Cthulhu (H. P. Lovecraft, 1928).</sub>

</div>
