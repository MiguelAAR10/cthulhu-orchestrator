# Audit 01 · Architecture and delivery (release audit, branch `docs/09-release-audit`)

- **Date:** 2026-12-03. **Base:** `harness-v2` at `07403a0` (this worktree adds only `eadae85`, the draft tickets 02–05).
- **TUI code** (`cmd/cthulhu`, `internal/missioncontrol`) is **not on `harness-v2`**. It was audited at `origin/feat/02-mission-control-tui` = `c50c59c`, which is not merged (`git merge-base --is-ancestor origin/feat/02-mission-control-tui HEAD` → `notmerged`). The checked-out worktree of that branch (`../cthulhu-c-experience`) holds uncommitted repair work, and its tests are red there: `TestFocusKeepsSourcesForUnknownSelections`, `repair_test.go:269`. So the TUI tests were run on a `git archive` of `c50c59c`.
- **How to read Status.** For architecture questions, Status says whether the property asked about holds in code today. For delivery questions, it says whether ticket 02, as drafted, closes the question against the code. VERIFIED = holds, with evidence. PARTIAL = holds in part, with the missing part named. FAILED = does not hold, or the draft is wrong or silent. NOT RUN = could not be proven.
- **Commands that every answer relies on** (all run on this machine today):
  - `go test -count=1 ./...` in `harness/`: **all packages ok, exit 0** (`orq/internal` 380 s, `slice` 277 s, `cli` 146 s). No test files in `escriba`, `gitx`, `state`, `testgit`, `terminal/fake`.
  - At `c50c59c`: `go test ./cmd/cthulhu/ ./internal/missioncontrol/ ./internal/panel/` → `ok ok ok`.
  - A static call graph: `go run golang.org/x/tools/cmd/callgraph@latest -algo=static ./cmd/orq` (59 829 edges), and the same for `./cmd/cthulhu` at `c50c59c`. Reachability came from a BFS over these edges. The static algorithm does not resolve interface calls, so reachability is a **lower bound**.

---

## Architecture

### A01 · Real dependency graph of V1
- **ID:** A01
- **Current implementation:** One binary, `harness/cmd/orq`. It imports only `internal/cli`, and its identity as `orq` or `orq2` is decided at runtime (`internal/identidad`). The module has no external dependency on `harness-v2` (`go list -m all` → `orq`). The internal import graph (`go list -f '{{.ImportPath}}: {{join .Imports " "}}' ./...`, stdlib removed):
  ```
  cmd/orq → cli
  cli     → app canal config diario gate identidad instinto limits memoria orqdir panel perfil plan sandbox skilleval slice state sysinfo terminal ticket vida watch
  app     → agente aviso canal config diario escriba gate gitx identidad instinto limits memoria orqdir perfil plan recursos sandbox skilleval slice state sysinfo terminal terminal/herdr terminal/orca vida
  slice   → config diario gitx identidad limits orqdir sandbox sysinfo
  panel   → diario gitx plan slice terminal terminal/herdr ticket vida
  recursos→ config limits sysinfo      sandbox → limits state     gate → identidad limits orqdir state
  canal   → identidad orqdir           memoria → identidad orqdir  escriba → agente memoria
  perfil  → config                     plan → orqdir                instinto → identidad orqdir
  config  → identidad                  orqdir/limits/state → identidad   vida → terminal   watch → limits state sysinfo
  ticket, diario, gitx, identidad, agente, aviso, skilleval, sysinfo, terminal → (none internal)
  ```
  The packages each V1 command **reaches by calls** (call-graph BFS from the entry function):

  | Command | Entry | Internal packages reached |
  |---|---|---|
  | `orq2 ticket check [--ready]` | `cli.runTicket` | cli config identidad orqdir **ticket** |
  | `orq2 builder run/profile` | `cli.runBuilder` | cli identidad limits **sandbox** state |
  | `orq2 panel [--json/--html]` | `cli.runPanel` | cli diario gitx identidad orqdir **panel** slice terminal/herdr ticket |
  | `orq2 doctor --ram` | `cli.runDoctorRAM` | app cli identidad limits sysinfo |
  | `orq2 doctor` (no flag) | `cli.runDoctor` | app canal cli config diario gitx identidad limits memoria orqdir **slice** |
  | `cthulhu` (at `c50c59c`) | `cmd/cthulhu.main` | `go list -deps` → missioncontrol panel slice sandbox config state limits plan ticket vida diario gitx terminal terminal/herdr sysinfo orqdir identidad, plus Bubble Tea and Lipgloss |
- **Evidence:** the commands above. `cli.Run` sets `slice.Version` unconditionally (`harness/internal/cli/cli.go:182`), so `slice` is linked into every command. `cmd/cthulhu` imports `orqdir` and `panel` (`go list -f … ./cmd/cthulhu` at `c50c59c`).
- **Status:** VERIFIED
- **Risk:** The read-only TUI links the frozen 5 272-LOC `slice` state machine and the `sandbox` package through `panel → slice` (it uses slice's types: `slice.Estado` ×11, `slice.Registro` ×7, `slice.Recibo` ×4 in `panel/*.go`). Any change to the frozen package recompiles and can break Mission Control.
- **Minimal corrective action:** None for V1. When ticket 03 adds V1 sources, the new readers in `panel` must not import `slice` (map to **03**).

### A02 · Active versus frozen packages
- **ID:** A02
- **Current implementation:**

  | Package | V1-reachable (A01) | Status | Why it is kept |
  |---|---|---|---|
  | ticket | yes | active | Contract and approval integrity (INV-02) |
  | sandbox, limits, state | yes (`builder`) | active | Exam box and agy builder box |
  | panel, gitx, terminal/herdr, diario | yes (`panel`, `cthulhu`) | active | Mission Control projection |
  | config, identidad, orqdir | yes | active | Owner name, orq/orq2 identity, root discovery |
  | sysinfo, app (doctor part) | yes (`doctor --ram`) | active | RAM advice |
  | vida | yes (`orq life`, `CTHULHU.md` §4) | active, Herdr only | Liveness |
  | instinto | yes (`orq learn add`, `ceremonies.md` step 13) | active | Lessons |
  | slice | linked everywhere; its logic is reached only by `orq slice`, plain `doctor` and `metricas` | de-facto frozen | Holds the only tested exact-SHA, idempotent-close and merge-revalidation code (A07, A08) |
  | canal, memoria | plain `doctor` only | legacy | — |
  | plan | types only (via panel) | frozen (`CTHULHU.md` §7 freezes `orq plan`) | Panel reads plan JSON |
  | recursos | not reached by any V1 command | frozen path | `Calcular` is called only by dispatch (ARCHITECTURE §5) |
  | agente, escriba, gate, perfil, skilleval, watch, terminal/orca, aviso | not reached from ticket/builder/panel/doctor/cthulhu | legacy orq 1.0 / frozen dispatch | `gate` and `watch` are orq hooks; `skilleval` backs `orq skill eval`; none is in the V1 chain |
- **Evidence:** reachability in A01. A grep of V1 docs and scripts (`skills/cthulhu`, `CTHULHU.md`, `scripts`, `Makefile`) for `orq2? <cmd>` counts: ticket 35, builder 11, config 8, models 7, sandbox 6 (only in `scripts/verificar-entrega.sh`), life 4, doctor 4, version 3, plan 2, dispatch 2, status 1, slice 1, metrics 1, learn 1. **`CTHULHU.md` §7 (lines 97–107) does not name `orq slice` or `internal/slice`.** It freezes G0–G7, `orq plan`, `orq2 dispatch`, worker zones, five branches, the skill catalog, D1–D41 and the legacy skills. So `ARCHITECTURE.md:85` ("no, frozen (`CTHULHU.md` §7)") cites a freeze that the manual does not state.
- **Status:** PARTIAL. The active set is proven. The "frozen" label on `slice` has no source in §7, and 8 packages are dead weight for V1 with no stated reason to keep them.
- **Risk:** Ticket 02 is justified by "touches the frozen package". The freeze is undocumented, so nobody can say which `slice` behaviour must stay byte-identical, other than the 4 cited tests.
- **Minimal corrective action:** In ticket 02's doc diff, add one line to `CTHULHU.md` §7 that freezes `orq slice` explicitly and names `internal/slice` as the guard library shared with `deliver`. Correct `ARCHITECTURE.md:85`. Map to **02**.

### A03 · What each module hides; deep versus shallow
- **ID:** A03
- **Current implementation:** Exported declarations were counted with `go doc -short` (package-level; methods excluded), against non-test LOC:

  | Package | Exported decls | Impl LOC | Decision hidden | Verdict |
  |---|---|---|---|---|
  | ticket | 21 | 1 809 | The ticket grammar, the revision hash with the `## Status` exclusion (`ticket.go:216`), and approval staleness and approver rules (`ticket.go:701-720`, `:768`) | **Deep.** `Check(texto, Opciones) Resultado` + `Listo()` carry almost all of it |
  | sandbox | 25 | 1 224 | The bwrap spec, forbidden paths and the agy profile (`builder.go:32-44`) | **Deep** |
  | panel | 35 | 1 528 | Bounded, `O_NOFOLLOW` reading and provenance (`leer.go:163,186`) | Deep behind `Snapshot(root)`; most of the 35 are view-model DTOs |
  | slice | 79 | 5 272 | Slice lifecycle, trusted receipts in `refs/orq/*`, merge-tree integration, re-exam on the merge commit, locks | **Deep but wide.** 79 exported names; the delivery guards are *private methods on `Repo`* (A07) |
  | app | 51 | 3 198 | Dispatch and session composition | Wide; mostly frozen paths |
  | cli | 3 | 5 873 | Flag parsing | Deep by construction (one `Run`) |
  | recursos | 3 | 85 | Capacity = min of limits | Small and deep, but unused by V1 |
  | gitx | 9 | 131 | Safe git flags (`core.hooksPath=/dev/null`, no fsmonitor, `protocol.ext.allow=never`), a 60 s deadline, and a "resultado desconocido" error on timeout (`gitx.go:15-35`) | **Shallow wrapper, but it hides a real security decision.** It has **no tests** |
  | state | 7 | 81 | HALT and watch file | Shallow; no tests |
  | identidad, orqdir | 9 / 7 | 139 / 139 | orq vs orq2 name and config dir; root and clone marker | Shallow, appropriate |
  | missioncontrol (`c50c59c`) | 18 | ~1 845 | Layout, colour rule, cursor | Deep behind `New(snapshot, w, h)` |
- **Evidence:** `for p in …; do go doc -short ./internal/$p | wc -l; cat non-test files | wc -l; done` (output transcribed above). `go test ./...` → `gitx [no test files]`, `state [no test files]`.
- **Status:** VERIFIED
- **Risk:** `gitx` is the boundary that ticket 02 relies on for timeouts and "unknown result", and it is untested. The `slice` guards ticket 02 wants are not behind any interface: they are private methods.
- **Minimal corrective action:** Ticket 02 adds a `gitx` test for the timeout → "unknown result" path, because NFR3/NFR4 depend on it. Map to **02**.

### A04 · Same-layer and other improper dependencies allowed by `TestLosImportsSoloBajan`
- **ID:** A04
- **Current implementation:** The test (`harness/internal/arch_test.go:27-70`) walks **only `harness/internal`** (`filepath.WalkDir(".")`, line 29). It checks only imports of `orq/internal/*`, by layer number (`nd > nivel`, line 57). It allows any same-layer import. Same-layer imports that exist today:
  - **Layer 1 → 1:** `panel → slice, ticket, plan, diario, vida`; `slice → config, diario`; `perfil → config`; `recursos → config`; `escriba → memoria`. At `c50c59c`, `missioncontrol → panel` is also layer 1 → 1 (`arch_test.go:21` there adds `"missioncontrol": 1`).
  - **Layer 0 → 0:** `sandbox → limits, state`; `orqdir, limits, state → identidad`; `terminal/herdr, terminal/orca → terminal`; `testgit → gitx`.

  The test does **not** catch these improper dependencies:
  1. `panel → slice`: a read-only projection depends on the write-capable state machine. Only a comment keeps it off `slice.Repo` (`panel/leer.go:30`: "slice.Repo (whose Load/Abiertos migrate and can write)").
  2. `cli` runs git through `os/exec`, bypassing the rule "la cli no habla con … git" (`arch_test.go:59-60`): `cli/cli.go:334` (`git rev-parse`) and `cli/v03.go:493` (`git branch --list slice/* --merged`, inside `runDoctor`).
  3. Domain packages (layer 1) spawn processes, although layer 0 is "todo lo que ejecuta un proceso" (`arch_test.go:22`): `perfil/perfil.go:108`, `perfil/web.go:28` (`git ls-files`), `skilleval/correr.go:93` (`claude plugin eval`).
  4. `harness/cmd/*` is outside the walk, so `cmd/cthulhu` has no layer at all.
  5. Phantom entries `"calidad"` and `"tui"` (`arch_test.go:21`) match no package.
- **Evidence:** the `go list` graph in A01. `go list -f '{{.ImportPath}} {{range .Imports}}…os/exec…' ./internal/...` → `os/exec` is imported by agente, app, aviso, **cli**, gitx, identidad, orqdir, **perfil**, sandbox, **skilleval**, **slice**, terminal/herdr, terminal/orca. `go test -run TestLosImportsSoloBajan -v ./internal/` → `--- PASS` on both `07403a0` and `c50c59c`.
- **Status:** PARTIAL. Import direction holds. "Only adapters touch processes", "cli never talks to git" and coverage of `cmd/` do not.
- **Risk:** Ticket 02's NFR6 ("cli imports no gitx") is satisfiable while the cli still runs `exec.Command("git", …)`. The layer guard would not notice a `deliver` that shells out from the cli.
- **Minimal corrective action:** Ticket 02 extends the test: a cli file other than `cli.go:334` and `v03.go` may not import `os/exec`. Ticket 01 (TUI integration) adds `cmd/` to the walk. Map to **02** and **01**.

### A05 · Can Mission Control modify the product?
- **ID:** A05
- **Current implementation:** No type or capability prevents writes. Reads are coded by hand (`O_RDONLY|O_NOFOLLOW`). The protections are a comment (`panel/leer.go:30`) and tests on the reading path.
- **Evidence:** Call-graph BFS from `orq/cmd/cthulhu.main` at `c50c59c` over the sinks:
  - **not reached:** `os.WriteFile`, `os.Create`, `os.Remove`, `os.RemoveAll`, `os.Rename`, `os.Mkdir`, `os.MkdirAll`, `os.Symlink`.
  - **reached:** `os.OpenFile`, only through `panel.abrirRegular`/`archivosAcotados` (read-only flags, `leer.go:163,186`) and `os.ReadFile` in `orqdir.marcaArriba`.
  - **reached:** `exec.Command`, through `orqdir.Root` (`git rev-parse --git-common-dir`, `orqdir.go:23`), and `exec.CommandContext`, through `gitx.Salida` ← `panel.checkedOutBranches` (`git worktree list --porcelain -z`, `snapshot.go:270`, with safe flags).
  - **not seen statically (interface call):** `herdr` pane listing, `snapshot.go:39` → `herdr.go:37`.
  - **But the binary links** `slice` and `sandbox`, which contain write and exec code (`grep -l os.WriteFile|os.Create|os.OpenFile|os.Rename|os.Remove|os.MkdirAll` → 8 files in `slice`, 1 in `sandbox`). Only the call graph keeps them unreached.
  - **Tests:** `TestLeerNoEscribe` (`panel/leer_test.go:77`) hashes the tree around `Leer`+`Construir`, which is the **old `Vista` path, not `Snapshot`**. `Snapshot` has only `TestSnapshotMissingSourceKeepsProvenance` (`snapshot_test.go:108`), which asserts that `.orq` is not created in an empty dir. Both PASS.
  - **`orq2 panel --html PATH`** writes to any path the caller gives (`cli/panel.go:29,65`: `os.WriteFile(*html, raw, 0o644)`).
- **Status:** PARTIAL. Today nothing in the TUI path writes or runs a mutating command (git and herdr reads only). No test hashes the tree around `Snapshot`, and no type stops a future edit from calling `slice.Repo`.
- **Risk:** Ticket 03 adds readers to `panel` (tickets, evidence). A reader that calls `slice.Repo.Load` (it migrates and writes, per the comment) would pass every current test.
- **Minimal corrective action:** Ticket 03 adds a `TestSnapshotNoEscribe` that hashes the fixture tree before and after `Snapshot`, plus an arch rule that `panel` and `missioncontrol` may not reference `slice.Repo` or import `os/exec` outside `gitx`/`herdr`. Map to **03**.

### A06 · INV-01…INV-08 in the current V1 flow
- **ID:** A06
- **Current implementation and evidence** (tests run with `-v`; all `--- PASS`):

  | INV | Protected in V1? | Function | Test |
  |---|---|---|---|
  | 01 scope ≤ contract | **No** (instruction) | none in V1; frozen `slice` zone code | `TestTrampaBloqueaSinPisarElAlcance` (`slice/recuperable_test.go:334`), frozen |
  | 02 scope change voids approval | **Yes, as integrity only** | `ticket.Revision` (`ticket.go:216`), `validarEstado` (`:701-720`) | `TestRevision` (`ticket_test.go:136`), `TestTicketAprobacionVieja` (`cli/ticket_s0_test.go:81`). **Forgeable:** in a scratch repo, copying ticket 02, reading `revision 782db386…` from `orq2 ticket check` and writing `approved / Approved by: Miguel / Approved revision: 782db386…` with a script gives `orq2 ticket check --ready` → `ticket ready … exit=0` |
  | 03 one writer per zone | **No** (instruction) | frozen `slice` | `TestZonaSigueConSuWorker` (`slice_test.go:685`) |
  | 04 builder does not control its evidence | **agy only** | `sandbox` builder spec (`builder.go:32-44`) | `TestBuilderSinRutasProhibidas` (`sandbox/builder_test.go:31`), `TestBuilderTicketsSoloLectura` (`:80`). Codex runs with `sandbox_mode = "danger-full-access"`, `approval_policy = "never"` (`~/.codex/config.toml:7-8`) |
  | 05 receipt never authorizes another commit | **No** (instruction) | frozen `cierre.go:115` | `TestIntegraElSHADelRecibo` (`slice_test.go:233`), `TestSinProgresoBloqueaYReintentarInvalidaRecibosViejos` (`:150`) |
  | 06 not declared integrated before checked | **No** | frozen `publicar` (`cierre.go:528`) | `TestAceptadoSoloConElCommitEnMain` (`recuperable_test.go:192`) |
  | 07 restart does not duplicate effects | **No** | frozen `candado` (`nucleo.go:65`), `integradoVigente` (`cierre.go:371`) | `TestDosCierresSimultaneosNoIntegranDosVeces` (`slice_test.go:526`) |
  | 08 unknown never shown as success | **Yes, for the `Snapshot`/TUI path in part** | `panel.Snapshot` `Sourced[T]` nulls; missioncontrol unknown rendering | `TestSnapshotMissingSourceKeepsProvenance` (`snapshot_test.go:108`), `TestNullFieldsRenderUnknownWithSource` (`missioncontrol_test.go:108`, `c50c59c`). `TestFaseDesconocida`/`TestSinDatoNuncaCero` (`modelo_test.go:121,134`) test the **old `Construir`/`Vista`** path, not `ViewV1` |
- **Status:** PARTIAL. 2 of 8 are code-protected (INV-02 as unauthenticated integrity, INV-08), and 1 holds for agy only. This matches `ARCHITECTURE.md:263`. The ARCHITECTURE line numbers for the frozen tests are 3 lines off (`:236`→`:233`, `:153`→`:150`, `:529`→`:526`, `:688`→`:685`, `:1292`→`:1289`).
- **Risk:** The headline V1 guarantees (exact SHA, integration, idempotency) are agent behaviour, not code.
- **Minimal corrective action:** Ticket 02 with the changes in the last section. Correct the line numbers in ARCHITECTURE §9 in 02's doc diff. Map to **02**.

### A07 · What `orq2 deliver` would reuse from `internal/slice`
- **ID:** A07
- **Current implementation:** The ticket says the guards are "bound to the frozen slice state". In fact they are **private methods on `slice.Repo`** (`slice.go:240`: `Root, OrqDir, Worktree, Caja, Checks…`), not on `slice.Estado`:
  - `cierre.go:115`: `in.Punta != rec.Head || in.Sucio != ""`. A one-line comparison. Its value comes from its inputs: `rec` from `reciboConfiable` (`contrato.go:166`, a receipt orq itself wrote into `refs/orq/*`), and `in` from `puntaDelSlice` (`clones.go:210`). **In V1 the receipt is a builder-written Markdown file**, so extracting the comparison carries none of that trust.
  - `esAncestro` (`caja.go:55-64`): 8 lines over `gitx.Codigo`.
  - `candado` (`nucleo.go:65`): flock on `<OrqDir>/<name>.lock`. It needs an `OrqDir`, which a V1 product may not have. `candadoTras` enforces lock order.
  - `Corto` (`contrato.go:204`): already exported.
  - **The guards the ticket does not mention:**
    - `fusionar` (`cierre.go:427-440`): `git merge-tree --write-tree` + `commit-tree`, with no working tree.
    - `integrar` (`cierre.go:444-520`): protected paths re-checked, the exam fingerprint and the exam **re-run on the merge commit**, `--sano`, the checks on the merge.
    - `publicar` (`cierre.go:528-575`): `ErrBaseAvanzo` → integrate again.

    These are what make the frozen path safe against a moved base (D05/D06).
  - Transitive dependencies of `slice`: config, diario, gitx, identidad, limits, orqdir, sandbox, sysinfo (A01). `app` already imports `slice`, so ticket 02 adds no new package edge.
- **Evidence:** the code read at the lines above. The callers of `Repo.Cerrar` outside tests: only `cli/proyecto.go:701` (`orq slice cerrar`).
- **Status:** VERIFIED (as analysis). The ticket's premise is inaccurate: the guards are `Repo` methods, and three of the four extractions are trivial.
- **Risk:** NFR5 ("0 copies … `orq slice cerrar` and `orq2 deliver` call the same functions") makes the builder edit `Cerrar`, a 240-line state machine, to share a one-line compare and an 8-line ancestry check. That is maximum regression risk on the frozen path for almost no shared logic. Meanwhile the one guarantee worth reusing, verifying the base+candidate combination, is dropped in favour of `gh pr merge`.
- **Minimal corrective action:**
  1. Export a state-free `gitx.EsAncestro(ctx, root, a, b)` from the adapter layer. Keep `slice` untouched apart from calling it.
  2. Do not extract `cierre.go:115`; deliver writes its own explicit "receipt SHA == branch tip == PR headRefOid" guard, because the inputs differ (file versus trusted ref).
  3. Lock under `git rev-parse --git-common-dir` (always present), not `.orq`.
  4. Make "candidate contains the current base tip" (D06) the reused idea from `integrar`.

  Map to **02**.

### A08 · What is lost if the Go code is deleted (native agents + skills only)
- **ID:** A08
- **Current implementation and evidence** (each test ran green today):

  | Guarantee the code enforces in V1 | Code | Test | What replaces it without Go |
  |---|---|---|---|
  | Ticket completeness (required sections, FR/NFR shape, ceremony) | `ticket.Check` (`ticket.go:295`) | `ticket_test.go`, `cli/ticket_s0*_test.go`, `ticket_canvas_*` | Agent judgement; drift on every ticket |
  | Approval goes stale on any edit | `Revision`, `validarEstado` | `TestRevision`, `TestTicketAprobacionVieja` | Nothing deterministic |
  | Approver name = configured owner | `validarAprobador` (`ticket.go:768`) | `cli/ticket_s0b_test.go`, etc. | Nothing (it is a name check, not identity) |
  | agy builder in bwrap: no credentials, no evidence, read-only tickets | `sandbox` builder spec | `TestBuilderSinRutasProhibidas`, `TestBuilderTicketsSoloLectura`, `TestBuilderRunEscribeSoloElClon` | Native CLI sandboxes, per vendor and per setting (Codex is `danger-full-access` here) |
  | Exam runs boxed, with no network, on a clean clone | `orq2 builder run -- bash` | the same, plus `TestAutopruebaBuilder` (`sandbox/builder_test.go:150`) | Unboxed exam |
  | Harness self-verification of its own deliveries | `scripts/verificar-entrega.sh` + `orq sandbox corpus` | `cli/corpus_cajas_test.go` | None |
  | Mission Control: bounded read, unknown ≠ zero, provenance | `panel.Snapshot` | `TestSnapshotMissingSourceKeepsProvenance`, `TestSnapshotIgnoresSymlinkedSources/Git` (`snapshot_test.go:126,145`) | Ad-hoc agent summaries, which may invent values |
  | Mutation testing of changed functions | `harness/tools/mutar` | `orq/tools/mutar ok` | None |
  | Worker role cannot run state-changing commands | `comoWorker`/`permitidoAWorker` (`cli.go:196-201,556-575`) | `cli/check_test.go`, `despacho_test.go` | n/a in V1: env-var and clone-marker based, and **does not fire for V1 worktree builders** |
  | RAM advice | `doctor --ram` (`doctor_ram.go:15`) | `TestDoctorRAMSugiere` | `free -m` |
  | Liveness registry (Herdr) | `vida` | `vida_test.go` | Herdr itself |
- **Status:** VERIFIED
- **Risk:** The incremental value is concentrated in **two places**: deterministic ticket gating, and the agy box. Everything delivery-related (SHA, merge, idempotency) would be lost *only on paper*, because V1 does not run it today.
- **Minimal corrective action:** none (informational). It argues that ticket 02 must add guards an agent cannot simulate (CI bound to the SHA, a verified combination, a lock), or it adds little over a skill. Map to **02**.

---

## Delivery (ticket 02 read critically against the code)

### D01 · Inputs and exact responsibility
- **ID:** D01
- **Current implementation:** The draft takes `--ticket T --branch B --base BASE --receipt FILE --evidence DIR [--from CLONE] [--zone RUTA]... [--merge]` (FR1). Its responsibility is fetch, receipt-SHA guard, scope guard, push, open or update the PR, copy the receipt, and optionally merge with `--match-head-commit` and confirm on the base (FR2–FR10).
- **Evidence:** `tickets/02-delivery-guards.md:10-21`. There is no `--repo`, no expected SHA, no attempt number and no review input.
- **Status:** PARTIAL. The responsibility is clear, but it mixes two operations with different risk: *publish* (reversible) and *integrate* (irreversible), behind one flag. The SHA comes from the receipt the builder wrote, not from an Orchestrator-side input.
- **Risk:** One command with `--merge` toggled by the Orchestrator is easy to run by reflex. The "authorized SHA" is whatever the builder's receipt says.
- **Minimal corrective action:** Require `--sha <40-hex>` as an Orchestrator input that must equal the receipt and the branch tip. Split the output states (D14). Map to **02**.

### D02 · Validation of repository, branch, authorized revision, attempt and SHA
- **ID:** D02
- **Current implementation:**
  - **Branch tip == receipt SHA:** yes (FR3).
  - **Ticket approved at the commit:** yes, via `ticket.Check` on the head commit's text (`:40`).
  - **Repository:** **not checked**. `origin` and `gh`'s default repo are trusted. The active `gh` account here is a second, work account, which on `MiguelAAR10/cthulhu-orchestrator` has `"push":false` (`gh api repos/MiguelAAR10/cthulhu-orchestrator --jq .permissions` → `admin:false … push:false`).
  - **Attempt:** no concept in V1. The ticket has no attempt; `slice` has `e.Attempt()` but it is not reused.
  - **Approved revision bound to the delivery:** the ticket at head must be approved, but nothing ties it to the revision that existed when the build *started*.
- **Evidence:** `tickets/02-delivery-guards.md:12,16,40`, the `gh auth status` and `gh api` outputs above.
- **Status:** PARTIAL
- **Risk:** Run in the wrong checkout, or under the wrong `gh` account, deliver fails late (after the push) or acts on the wrong repository. A builder who re-approves a modified ticket (A06 forgery) passes `ticket-not-ready`.
- **Minimal corrective action:**
  - Add `--repo OWNER/NAME`, checked against the `origin` URL and passed to every `gh` call.
  - A preflight `gh api repos/R --jq .permissions.push` must be `true`, else `refused gh-account`.
  - The approved revision at head must equal the approved revision on `BASE` (the inputs commit), else `refused ticket-changed-in-branch`. This also closes FR4's purpose.

  Map to **02**.

### D03 · CI checked and bound to the candidate SHA
- **ID:** D03
- **Current implementation:** The draft does **not** check CI (`:79` "The reviewer's accept and the CI result are still read by the Orchestrator"; `:82` Out of scope). GitHub does not enforce it either: `gh api repos/MiguelAAR10/cthulhu-orchestrator/branches/harness-v2 --jq .protected` → `false` (`main` too), and rulesets `length` → `0`. So `gh pr merge` merges a red PR. CI runs on `push` and `pull_request` (`.github/workflows/ci.yml:2-4`), and runs expose `head_sha` (e.g. run `47224751011`, `head_sha 07403a0…`, `success`).
- **Evidence:** the outputs above; `tickets/02-delivery-guards.md:79,82`.
- **Status:** FAILED. It is a gap: with `--merge`, the command performs the irreversible step while trusting a human or agent to have read CI.
- **Risk:** This contradicts `ceremonies.md` step 12 ("merges … with checks green"). That is precisely the "automates a sequence without controlling the failure conditions" pattern the mentor rejects.
- **Minimal corrective action:** Before the merge, read `gh pr view N --json headRefOid,statusCheckRollup,mergeStateStatus`. Refuse with:
  - `refused ci-other-sha` unless `headRefOid == SHA`;
  - `refused ci-not-green` unless every check is `SUCCESS` (pending counts as not green);
  - `refused not-mergeable` unless `mergeStateStatus == CLEAN`.

  Separately, enable branch protection with required checks on `harness-v2` (an Owner action, recorded in the ticket). Map to **02**.

### D04 · PR head changes after the review
- **ID:** D04
- **Current implementation:** `--match-head-commit SHA` (FR8) makes GitHub refuse the merge if the head moved. The flag exists in the installed gh: `gh help pr merge` → line 23 `--match-head-commit SHA   Commit SHA that the pull request head must match to allow merge` (gh 2.88.1). But the reviewer's accept is not an input, so nothing ties *the review* to the SHA. A new push followed by a rerun with a fresh receipt merges an unreviewed head.
- **Evidence:** `tickets/02-delivery-guards.md:17,37`, the `gh help` output above. Live behaviour of the flag: **NOT RUN** (the ticket says so at `:37`; `gh pr merge` is in the deny list, so it cannot be exercised here).
- **Status:** PARTIAL
- **Risk:** The mechanical race is covered. The process race (a new head, a new receipt, an old review) is not.
- **Minimal corrective action:** Require `DIR/review-<sha8>.md` containing `Commit: <SHA>` and `Verdict: accept`. Refuse `review-missing` or `review-other-sha`. Map to **02**.

### D05 · Base branch changes after the exam
- **ID:** D05
- **Current implementation:** Nothing. The exam ran on the PR head; `gh pr merge --merge` creates a merge commit with whatever base is current. With the branch unprotected (D03), GitHub does not require "up to date". The frozen path handles this case: `publicar` returns `ErrBaseAvanzo`, and `Cerrar` goes back to `Integrando` (`cierre.go:203-205`, `:553`, `:571`) to re-merge and re-exam.
- **Evidence:** `tickets/02-delivery-guards.md` has no base-freshness requirement. `grep -n base-moved\|up to date\|mergeStateStatus` → no match.
- **Status:** FAILED
- **Risk:** The integrated tree (base' + candidate) was never examined or reviewed. This violates `ARCHITECTURE.md:4`: "the exact candidate that was verified".
- **Minimal corrective action:** Record the base SHA in the exam evidence (`exam-<sha8>.txt` header: `base: <sha>`). At merge time, require `git merge-base --is-ancestor origin/BASE SHA`, i.e. the candidate already contains the current base tip. Else refuse `base-moved` (the builder merges base and the exam re-runs). Map to **02**.

### D06 · Never integrate an unverified base+candidate combination
- **ID:** D06
- **Current implementation:** Not addressed by the draft. A pull-request CI run checks out GitHub's `refs/pull/N/merge` at the time of the run, which is a combination. But it goes stale when the base moves, and it is not read. The frozen `integrar` builds the merge with `merge-tree` and re-runs the exam on that commit (`cierre.go:444-520`).
- **Evidence:** as in D05; `cierre.go:461-475` (`fusionar`, `HuellaEnCommit`, `examen(e, sha)` on the merge SHA).
- **Status:** FAILED
- **Risk:** The same as D05. This is the core invariant of the product, and ticket 02 calls it "exact SHA" while checking only the head SHA.
- **Minimal corrective action:** The D05 rule makes the combination exact. If the candidate contains the base tip, the `--merge` result has the candidate's tree, so the examined tree is the integrated tree. Add the acceptance check A13: base advanced after the exam → `refused base-moved`, 0 `pr merge` calls. Map to **02**.

### D07 · GitHub merges but the response times out
- **ID:** D07
- **Current implementation:** In the draft, NFR3 puts a 60 s deadline on every call, NFR4 forbids retrying, and FR9 fetches the base and checks ancestry before printing `integrated`. `gitx.Salida` already maps a deadline hit to "sin respuesta … (resultado desconocido)" (`gitx.go:25-27`). FR10 makes a rerun print `already integrated`. But no acceptance check simulates a timeout. The hard-case list names it (`:42`), but A0–A12 have no hanging fake `gh`. GitHub's base update may also lag the API response, so one fetch can be negative transiently.
- **Evidence:** `tickets/02-delivery-guards.md:18-19,26-27,42`; `gitx.go:15-35` (no tests: `gitx [no test files]`).
- **Status:** PARTIAL
- **Risk:** A timed-out merge followed by `refused not-integrated` (exit 1) reads as a failure. An operator may then "fix" it by hand and double-act.
- **Minimal corrective action:**
  - Add a distinct outcome `unknown merge-state: rerun` (exit 3) when `gh` timed out and the base does not contain the SHA yet.
  - Bounded read-only polling (e.g. 3 × 10 s) of `gh pr view N --json state,mergeCommit` before deciding.
  - An acceptance check A14 with a fake `gh` that merges and then sleeps past the deadline.

  Map to **02**.

### D08 · Rerun without a duplicate PR
- **ID:** D08
- **Current implementation:** In the draft, `gh pr list --head B --base BASE --state all` before `create` (`:37`), and the idempotency key is (branch, head SHA) (`:38`). A5 asserts 1 `pr create` after 2 runs. GitHub itself refuses a second *open* PR for the same head and base. Two cases are not specified:
  - `--state all` returns a **CLOSED or MERGED** PR from an earlier attempt on the same branch name, and FR5 then "updates its body" instead of refusing.
  - Several PRs match, and the draft says nothing about picking one.
- **Evidence:** `tickets/02-delivery-guards.md:14-15,37-38`.
- **Status:** PARTIAL
- **Risk:** A rerun edits a closed PR, reports success, and the merge then fails or acts on the wrong number.
- **Minimal corrective action:** Spec: 0 matching PRs → create; exactly 1 OPEN → edit; 1 MERGED whose merge contains SHA → `already integrated`; otherwise `refused pr-state`. Add a fake-`gh` case. Map to **02**.

### D09 · Two processes integrate at the same time
- **ID:** D09
- **Current implementation:** FR11 names a test, `TestDeliverConcurrentRunsMergeOnce`, but no mechanism. `:34` points to `candado`, which locks `<OrqDir>/integracion.lock` (`nucleo.go:65-75`), and V1 products need not have `.orq/`. Server-side, the second `gh pr merge --match-head-commit` on an already-merged PR fails, so a double *merge* is unlikely. A double *push or PR edit*, or interleaved receipt copies, are possible.
- **Evidence:** `tickets/02-delivery-guards.md:20,34`; `slice/nucleo.go:65-75`; the frozen analogue `TestDosCierresSimultaneosNoIntegranDosVeces` PASS.
- **Status:** PARTIAL
- **Risk:** A loser that sees the gh error may print `refused` while the other run succeeded. The operator cannot tell the two apart.
- **Minimal corrective action:** A flock at `$(git rev-parse --git-common-dir)/orq-deliver.lock`, held from the guards to the final base read. The loser blocks with a deadline and then re-reads state, giving `already integrated`. Map to **02**.

### D10 · Minimal permissions; what is explicitly forbidden
- **ID:** D10
- **Current implementation:** The `permissions` block of `~/.claude-alt/settings.json`:
  - `defaultMode: "bypassPermissions"`;
  - `deny` includes `Bash(gh pr create*)`, `Bash(gh pr merge*)`, `Bash(gh api*pulls*)`, `Bash(git push --force*)`, `Bash(git push -f*)`, `Bash(git push*--force*)`, `Bash(git push*main*)`, `Bash(git push*staging*)`, `Bash(git reset --hard*)`, `Bash(git merge*origin/main*)`;
  - `allow` includes `Bash(git:*)`, `Edit`, `Write`.

  These are **string patterns on the Bash command a Claude session types**. They do not apply to a child process: `orq2 deliver --merge` runs `gh pr merge` unmatched. They do not apply to Codex, whose builders run `danger-full-access`, `approval_policy = "never"`. And `bash -c 'gh pr merge …'` does not start with the pattern. During this audit `gh pr merge --help` was itself denied, which shows the filter is a prefix match on text. The draft's NFR7 says only "uses the Orchestrator's existing git and gh sessions", while the active session lacks push (D02).
- **Evidence:** the `python3 -I` read of the permissions block (deny list above); `~/.codex/config.toml:7-8`; the denial message `Permission to use Bash with command … gh pr merge --help … has been denied`.
- **Status:** FAILED. The draft defines no minimal permission set, and the deny list it would rely on does not cover it.
- **Risk:** `orq2 deliver --merge` becomes the **sanctioned bypass** of the very deny rules that today force a human-visible merge. Any session that can run `orq2`, a builder included, can merge.
- **Minimal corrective action:**
  - Ticket 02 states the permission model: the gh token needs `repo` push on R; deliver never uses `--admin` or `--auto`, never force-pushes, never pushes BASE.
  - Builder sessions get `Bash(orq2 deliver*)` and `Bash(*gh *)` in their deny list, and their brief says so.
  - `--merge` refuses when run from a builder worktree (`git rev-parse --show-toplevel` ≠ the Orchestrator checkout recorded in config).
  - State plainly that this is trusted-local, not a security boundary.

  Map to **02** (statement and checks) and **post-V1** (separate credentials).

### D11 · Can a builder fabricate a receipt or modify the authorization?
- **ID:** D11
- **Current implementation:**
  - **Trusted local mode (Claude and Codex worktree builders, same Unix user): yes, all of it.**
    - The receipt is a file the builder fills (`ceremonies.md` step 9).
    - The exam evidence lives in `~/cthulhu-evidence` (`drwxr-xr-x miguel`), writable by the same user. Deliver's FR7 test is only "file exists, non-empty, no line starting `FAIL `". **The real exam output for ticket 01 (`~/cthulhu-evidence/exam/cthulhu-01/exam-c50c59c.txt`) has `grep -c '^FAIL '` = 0 and `grep -c '^PASS'` = 0: it prints bare values.** So FR7 cannot distinguish a failing exam of that format from a passing one, and a builder can write `PASS x` itself.
    - The approval can be forged: demonstrated in A06 (`ticket ready … exit=0`).
  - **agy box:** the box hides `~/cthulhu-evidence` and mounts tickets read-only (`TestBuilderSinRutasProhibidas`, `TestBuilderTicketsSoloLectura` PASS), so it cannot forge the exam or the approval from inside. It still writes its own receipt, by design.
- **Evidence:** the commands and outputs cited above; `tickets/02-delivery-guards.md:16,151`.
- **Status:** FAILED. In trusted local mode, all three deliver inputs (receipt, exam, approval) are builder-forgeable. The draft acknowledges only the receipt (`:151`).
- **Risk:** Deliver turns forgeable files into an irreversible merge, with an appearance of rigour.
- **Minimal corrective action:**
  - The exam verdict must come from the run, not the text. `orq2 builder run` (or deliver itself) writes `exam-<sha8>.json` with `exit_code`, `sha`, `base`, `exam_sha256` (checked against `exam.sha256`) and `orq2_version`, and deliver requires `exit_code == 0` and a matching hash.
  - Rename FR7's rule to match the format the exams really produce.
  - State "trusted local: integrity, not authentication" in the ADR consequences.

  Map to **02** and **post-V1** (signed approvals).

### D12 · What path validation protects; what still needs judgement
- **ID:** D12
- **Current implementation:** FR4 refuses changes under `tickets/` and, with `--zone`, outside the zones. That protects contract immutability *within the branch* and the declared file footprint (INV-01 by path). It does not protect:
  - behaviour beyond the contract inside allowed paths;
  - deleted tests;
  - weakened assertions;
  - CI config (`.github/`), `Makefile` or exam-affecting files (there is no protected-path list, unlike `slice.protegidasTocadas`, `cierre.go:455`);
  - the receipt's claims.
- **Evidence:** `tickets/02-delivery-guards.md:13,73`; `slice/cierre.go:455-460`.
- **Status:** PARTIAL
- **Risk:** A builder can edit `.github/workflows/ci.yml` or the `Makefile` `ci` target to green CI, and path validation without `--zone` lets it through.
- **Minimal corrective action:** Add a default protected set: `tickets/`, `.github/`, `Makefile`, `.agents/skills/verify-*`, `criteria/`. Changes there refuse with `refused protected-path` unless the ticket's builder zone names them. State that Spec review remains the judgement for behaviour. Map to **02**.

### D13 · Staging versus production authorization
- **ID:** D13
- **Current implementation:** **Not defined.**
  - `grep -rn -i "staging\|deploy"` over `CTHULHU.md`, `skills/cthulhu/*.md`, `tickets/*.md`, `ARCHITECTURE.md` and `docs/adr/*.md` finds only `ARCHITECTURE.md:145` ("Deployment (WSL)", meaning the harness's own machine) and generic rows in `criteria/production.md:19,33`.
  - The only staging control is the deny pattern `Bash(git push*staging*)`.
- **Evidence:** the grep output above.
- **Status:** FAILED (not defined)
- **Risk:** The first product with a deploy step will improvise it. "Merged" will be read as "released".
- **Minimal corrective action:** Out of ticket 02. Ticket 02's ADR states "deliver never deploys; integration ≠ release". Map to **post-V1**.

### D14 · Distinguishing verified, merged, deployed, operationally healthy
- **ID:** D14
- **Current implementation:** In the draft, deliver prints `integrated <SHA>` after confirming base ancestry (FR9). There is no distinct `verified` state (guards passed, no merge) and no `merged` state (gh acknowledged, before confirmation). `deployed` and `healthy` do not exist anywhere. Mission Control has no PR or CI source either (ARCHITECTURE debt D1; ticket 03 puts `gh` out of scope, `tickets/03…:77`).
- **Evidence:** `tickets/02-delivery-guards.md:18-19`; `ARCHITECTURE.md:205-231` (target state machine stops at `Integrated → Closed`).
- **Status:** FAILED
- **Risk:** The recap headline metric ("aprobado → merge") is read as delivery to users.
- **Minimal corrective action:** Deliver prints exactly one terminal line from a closed set: `published <sha>` | `ready <sha>` (all merge guards pass, `--merge` absent) | `integrated <sha>` | `unknown merge-state` | `refused <guard>`. Document that `deployed` and `healthy` are out of V1. Map to **02** (states) and **post-V1** (deploy and health).

### D15 · Avoiding the Orchestrator chasing every PR by hand
- **ID:** D15
- **Current implementation:** The draft removes the typing of push, PR and merge. It leaves the waiting by hand: CI and review are "read by the Orchestrator" (`:79`), and no command reports which PRs wait on what. Ticket 03 shows tickets, receipts and exams, but not PR or CI state (`tickets/03…:77`). The first delivery of 02 itself is by hand (`:52`).
- **Evidence:** the ticket lines cited above.
- **Status:** PARTIAL
- **Risk:** Throughput stays bounded by the Orchestrator polling GitHub conversationally, which is the bottleneck ARCHITECTURE §6 names.
- **Minimal corrective action:** With D03/D04 inside deliver, the Orchestrator's loop becomes "rerun `orq2 deliver --merge` until it prints a terminal state". Each refusal names the missing condition (`ci-not-green`, `review-missing`), so the command is the checklist. Optionally add `orq2 deliver --status` (read-only, every open PR × guard). Map to **02**, and **03** for display.

---

## 1. Root causes

1. **The V1 delivery chain runs on instructions; the guards live in an un-reused path.** `slice` holds the exact-SHA, merge-revalidation and idempotent-close code, while V1 merges by agent instruction. Ticket 02 reuses the trivial pieces and drops the strong one (examining the integrated combination). Covers A06, A07, D05, D06 → **02**.
2. **No identity separation in trusted local mode.** Builders, the Orchestrator and the Owner are one Unix user. Codex runs `danger-full-access`, and the deny list is a Claude-only text prefix filter. So approvals, receipts and exam files are forgeable, and a binary bypasses the deny rules. Covers A06 (INV-02, INV-04), D10, D11 → **02** (state it, bind evidence to runs) and **post-V1** (separate credentials, signed approvals).
3. **GitHub is not used as a gate.** Branches are unprotected, rulesets are 0, and no code reads CI or review per SHA. Covers D03, D04, D15 → **02**.
4. **Evidence formats are not machine-checkable.** Exam output is free-form values with no exit code, SHA, base or hash. Ticket 02 FR7 and ticket 03 FR2 both assume `PASS`/`FAIL` lines that the real exam does not print. Covers D11, A05 (unknown versus pass) → **02** and **03**.
5. **Architecture guards check less than the documents claim.** `TestLosImportsSoloBajan` ignores `cmd/`, `os/exec` in cli and domain packages, and same-layer coupling (`panel → slice`). The "no-write" test covers the old panel path, not `Snapshot`. ARCHITECTURE cites a §7 freeze that does not exist, and its line numbers are 3 off. Covers A02, A04, A05, A06 → **01** (cmd/ in the arch test), **02** (doc diff, cli exec rule) and **03** (Snapshot no-write test).
6. **The lifecycle stops at "merged".** No staging or production authorization, no deployed or healthy states, no PR/CI projection. Covers D13, D14 → **post-V1** (deploy and health) and **03** (PR visibility, later).

## 2. Ticket 02 changes required before approval

The mentor's bar: *"No aprobar deliver si únicamente automatiza una secuencia de comandos sin controlar las condiciones de fallo."* As drafted, `--merge` runs push → PR → merge while CI, review, base freshness and the exam result are either uncontrolled or controlled through forgeable text. Wording changes:

1. **Value line:** replace "INV-05, INV-06 e INV-07 completas" with "INV-05 and INV-07 for the head SHA. INV-06 only together with items 3–5 below". Delete "un comando … integra solo el commit exacto que se verificó" unless item 4 is adopted.
2. **New FR, inputs:** `--repo OWNER/NAME` and `--sha <40-hex>` are required. The guards (the second fires before any external effect, per NFR2):
   - `refused repo` if `origin` ≠ R;
   - `refused sha` if the receipt or the branch tip ≠ `--sha`;
   - `refused gh-account` if `gh api repos/R --jq .permissions.push` ≠ `true`.
3. **Move "CI" and "reviewer accept" out of Out of scope into FR7.** `--merge` also requires:
   - `gh pr view N --json headRefOid,statusCheckRollup,mergeStateStatus` with `headRefOid == SHA` (else `refused ci-other-sha`), every check `SUCCESS` (`refused ci-not-green`; pending counts as not green), and `mergeStateStatus == CLEAN` (`refused not-mergeable`);
   - `DIR/review-<sha8>.md` with `Commit: <SHA>` and `Verdict: accept` (`refused review-missing`/`review-other-sha`).
4. **New FR, base freshness:** `--merge` refuses with `refused base-moved` unless `git merge-base --is-ancestor origin/BASE SHA`. This makes the integrated tree the examined tree. New acceptance check: the base advances after the exam → refusal and 0 `pr merge` calls.
5. **Rewrite FR7's exam rule.** The verdict comes from a machine record written by the run (`exam-<sha8>.json`: `exit_code`, `sha`, `base`, `exam_sha256` checked against `exam.sha256`), not from scanning text for `FAIL `. Today's real exam output (`exam-c50c59c.txt`) has no PASS/FAIL lines, so FR7 as written would pass a failing exam.
6. **FR5/FR6, PR states:** 0 PRs → create; 1 OPEN → edit; 1 MERGED containing SHA → `already integrated`; anything else → `refused pr-state`.
7. **FR9/NFR4, timeout outcome:** a `gh` timeout leads to bounded read-only polling, then `unknown merge-state` (exit 3), never `refused`. Add an acceptance check with a fake `gh` that merges and then hangs.
8. **FR11, mechanism:** a flock at `$(git rev-parse --git-common-dir)/orq-deliver.lock`, held from the first guard to the final base read, with a deadline.
9. **FR4, protected paths:** default `tickets/`, `.github/`, `Makefile`, `.agents/skills/verify-*`, `criteria/`, unless the ticket's zone names them.
10. **Implementation criteria, reuse:**
    - Replace "extract `cierre.go:115`, `:147`, `:535` into `slice`" with "add `gitx.EsAncestro`; `slice` calls it; `Cerrar` is not restructured".
    - Drop NFR5's "same functions" for the receipt compare, because its inputs differ (a trusted ref versus a builder file).
    - Correct "methods on `slice.Estado`" to "methods on `slice.Repo`".
    - Add a test for `gitx` timeout → "unknown".
11. **Output contract (D14):** exactly one terminal line from `published | ready | integrated | unknown merge-state | refused <guard>`. The word `deployed` never appears.
12. **ADR consequences, honest limits:**
    - "trusted local: deliver checks integrity, not authorship";
    - "a binary-spawned `gh` is not covered by the Claude deny list; builder sessions deny `orq2 deliver*`";
    - "staging and production are undefined; integration ≠ release".
13. **Doc diff:** `CTHULHU.md` §7 freezes `orq slice` explicitly. The ARCHITECTURE §9 test line numbers are corrected (−3). An arch-test rule: no `os/exec` in new `cli/deliver*.go`.
