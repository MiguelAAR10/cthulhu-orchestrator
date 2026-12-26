<div align="center">

<img src="assets/cthulhu-the-dreamer.gif" alt="The Dreamer — a pixel-art octopus that wakes, thinks and smiles" width="400">

# CTHULHU

[Guía rápida de la versión 2.0 y recuperación](docs/USO-2.md) · [Límites conocidos](docs/LIMITES-2.md)

</div>

Cthulhu is a local software factory: the Owner states intent, Atena writes a card or a ticket, coding agents implement that contract on their own branch, and `orq2` checks approval, runs the checks and records the delivery.
It is not a model, not a hosted service, and not a sandbox for every builder CLI. A model's "done" is not treated as proof. The Owner keeps the final say.

`orq2 version` prints `2.0.0 revision=<40-char sha> modified=false`. Tag `v2.0.0` peels to `41545a2`; `main` is at `e411a3c`. This README describes the integration branch built on `main`: the encargo motor and missions, Brain 0.1, context renewal, the F01–F05 fixes and the audit fixes. Until it is merged, `main` does not have them.

By **[AI EDGE RUNNERS](https://ai-edgerunners-landing.vercel.app)** — *Understand. Design. Deliver. Evolve.*

## What it is not

- Not a coding agent. Claude Code, Codex, Gemini (`agy`) and Grok still write and review the code; this repo supplies the skill, the criteria and the `orq2` / `cthulhu` binaries.
- Not authenticated approval. An approval proves the contract was not changed afterwards, not who approved it (`docs/architecture/ARCHITECTURE.md` §4.1).
- Not isolation for every builder. See [Known limits](#known-limits).

## Quickstart

`harness/go.mod` keeps the `go 1.25` language line and asks for `toolchain go1.26.12`: with the default `GOTOOLCHAIN=auto`, an older Go downloads that toolchain. Go 1.25 no longer gets security fixes, and its last patch still has 18 standard-library vulnerabilities this code reaches (govulncheck). Build from `harness/`: from the repository root `go build ./...` fails (`directory prefix . does not contain main module`).

```bash
git clone https://github.com/MiguelAAR10/cthulhu-orchestrator && cd cthulhu-orchestrator
mkdir -p "$HOME/bin"
(cd harness && go build -trimpath -o "$HOME/bin/orq2" ./cmd/orq)
(cd harness && go build -trimpath -o "$HOME/bin/cthulhu" ./cmd/cthulhu)
export PATH="$HOME/bin:$PATH"
orq2 version                # 2.0.0 revision=<40-char sha> modified=false
cthulhu --version           # cthulhu 2.0.0 revision=<40-char sha> modified=false
orq2 revisar-instalacion    # what is missing to work, and the exact command; changes nothing
```

In a fresh Git repository (its main checkout, not a linked worktree), these commands exited 0 on this branch:

```bash
orq2 modelos
orq2 config ver
orq2 proyecto lista
orq2 hoy
orq2 encargo cola
orq2 encargo ver
orq2 mision ver
orq2 tablero
orq2 mapa
orq2 producto
orq2 brain crear demo
orq2 brain ver
orq2 workflow start 'Quiero permitir cambios de cita sin perder el turno anterior'
orq2 workflow next
```

`/cthulhu` is a skill inside the agent CLI, not a shell command (`skills/cthulhu/SKILL.md`). `orq2 --help` lists every command.

### Installer (`make cthulhu`)

`make cthulhu` builds `orq2` and `cthulhu` into `$(BIN)` (default `$HOME/bin`), links the `/cthulhu` skill and reports gaps (`scripts/install-cthulhu.sh`). It requires `go`, `git`, `gh`, at least one of `claude`, `codex` or `agy`, `bwrap` unless `CTHULHU_ARGS=--fix-only`, and ten skills under `$HOME/.agents/skills` that it does not fetch (listed in the script).

## How a delivery works

```mermaid
flowchart LR
  I[Your intent] --> A[Atena<br/>challenges the premise<br/>writes the card]
  A --> O{Owner<br/>yes to the exact card}
  O --> B[Builder: claude<br/>own branch and worktree<br/>file tools only]
  B --> E[Project checks and the card's command<br/>on a clean copy of the commit]
  E --> R[Review by another vendor<br/>codex or grok, read-only]
  R --> D[Delivered branch<br/>or a draft PR, with a yes]
  E -. fails .-> B
  R -. rejects .-> B
```

### Encargos and missions

- `orq2 encargo proponer ARCHIVO.json` turns a card into a proposal and `orq2 encargo aprobar ID` is the Owner's yes. The motor then builds, checks, reviews and delivers in the background. `orq2 encargo cola` shows who runs, who waits and why; `orq2 encargo ver ID` shows the card and its state.
- The card's `ruta` sets the effort: `arreglo` (builder and check, no reviewer), the default (builder, check and reviewer) or `mision`, where an AI orchestrator picks the steps with `orq2 mision lanzar` and Go keeps the limits and the per-mission caps `tope_usd` and `tope_min`.
- **Builder ≠ reviewer.** The builder is Claude. A card whose reviewer is also Claude is refused when it is proposed, reviewed or delivered, and the message gives the exact block to add to the configuration: `{"encargo":{"revisor_por_defecto":"codex"}}` or `{"encargo":{"revisor_por_defecto":"grok"}}`, or `"revisor":"codex"` / `"revisor":"grok"` in the card. `{"encargo":{"revisor_mismo_proveedor":true}}` accepts a same-vendor review knowingly, and the card then says so. Codex reviews with `codex exec --sandbox read-only` and a strict schema; Grok with `--sandbox read-only` and read-only tools.
- Every obligation of a card has a stable id. The reviewer reports, per id, what it checked (`observaciones`), and a delivery with rules that lack evidence says how many remain unchecked.

### Brain 0.1

`orq2 brain crear ID` creates and binds a project Brain. `orq2 brain subir ARCHIVO --tipo reunion|daily|idea|research|entrevista|senal` adds a source; `brain extraer`, `brain resumen` and `brain impacto` read it with a model; `brain adoptar` and `brain vincular` are the Owner's decisions, from their own terminal. The Brain proposes; it never approves.

### Studio

`orq2 studio [--puerto N]` serves live missions, read-only, on `127.0.0.1` only (default port 13150). `orq2 studio datos` prints the same data as JSON without opening a port. The v4 interface under `/estudio/` is built on a separate branch; on this branch `/estudio/` answers 404.

### Context renewal

The Claude sessions the motor starts are renewed before their window fills: by default at 50 % of 200 000 tokens (`contexto.porcentaje` and `contexto.tokens`, see `orq2 config ver`). An orchestrator that lost its motor is renewed too.

### F01–F05 motor fixes

A resumed step does not repeat a commit it already made; a reverted dependency no longer counts as integrated; measurement attributes each run to one accepted change and totals its minutes; the queue reads each proposal once per round; a skill counts as used only if its agent started; each obligation has a stable id linked to its checks.

## Status

Knowledge states are those in [`CONTEXT.md`](CONTEXT.md). **Verified** means a command exited 0 or a test passed on this branch. **Implemented** means the code exists and is tested with fake agents, but was not run live with real agents. **evidence-not-public** means it lives only on the Owner's machine.

| Item | State | Evidence |
|---|---|---|
| Commands in the Quickstart | Verified | exit 0 in a fresh repository |
| Encargo motor: build, check, review, deliver, resume | Implemented | `harness/internal/app/encargo*_test.go` with fake `claude`, `codex`, `grok` |
| Builder ≠ reviewer; Codex and Grok reviewers | Implemented | `TestEncargoRechazaRevisorDelMismoProveedor`, `TestEncargoRevisorDeOtroProveedor` |
| Brain 0.1 | Implemented | `orq2 brain crear` and `brain ver` exit 0; extraction needs a model |
| Studio (`orq2 studio`) | Implemented | 127.0.0.1 only; the v4 `/estudio/` is not on this branch |
| Deliveries and reviews cited in `docs/PRODUCT.md` | evidence-not-public | they cite `~/cthulhu-evidence/…`, not in this repository |
| Owner minutes and savings | Unknown | not measured automatically, so not claimed |

## Known limits

Read [`docs/LIMITES-2.md`](docs/LIMITES-2.md). Also, on this branch:

- **Partial isolation.** Only the `agy` builder has a bwrap profile (`harness/internal/sandbox/builder.go`). The encargo builder runs `claude --restricted` with file tools and no terminal, and reviewers run read-only. Without `--box`, `orq2 run` starts the command directly and the child inherits the caller's environment.
- **No cgroup cap without systemd.** Where there is no systemd user manager (a container, a CI runner), an agent runs in its own session and process group, without the `cthulhu.slice` memory and CPU cap, and the launch records `containment_note`. Where systemd exists but cannot create the scope, nothing is launched.
- **Local evidence.** Run journals, receipts and reviews live in the local state directory (`ORQ_STATE`); older delivery evidence lives in `~/cthulhu-evidence`. Neither is public, so outside the Owner's machine those claims are Unknown.
- An approval proves the contract was not changed, not who approved it.
- `docs/PRODUCT.md`, `docs/BACKLOG.md` and `docs/architecture/ARCHITECTURE.md` are V1 snapshots and predate encargos, Brain 0.1 and Studio.
- A clean machine needs ten external skills that the installer does not fetch.

## Learn more

| Read | For |
|---|---|
| [`docs/USO-2.md`](docs/USO-2.md) | Cthulhu 2.0 in five minutes, Studio, recovery (Spanish) |
| [`docs/LIMITES-2.md`](docs/LIMITES-2.md) | Known limits of 2.0 (Spanish) |
| [`docs/MAPA-PRODUCTO.md`](docs/MAPA-PRODUCTO.md) | Product map and optional Brain topics (Spanish) |
| [`CTHULHU.md`](CTHULHU.md) | Operating manual: roles, ceremonies, artefacts |
| [`CONTEXT.md`](CONTEXT.md) | Knowledge-state vocabulary |
| [`skills/cthulhu/`](skills/cthulhu/) | The `/cthulhu` skill: cards, tickets, ceremonies |
| [`docs/adr/`](docs/adr/) | Decisions |
| [`criteria/`](criteria/) | Engineering criteria reviews cite |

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

---

<div align="center">

<sub>The octopuses are original AI EDGE RUNNERS characters, drawn as pixel art. The Dreamer is our take on Cthulhu (H. P. Lovecraft, 1928).</sub>

</div>
