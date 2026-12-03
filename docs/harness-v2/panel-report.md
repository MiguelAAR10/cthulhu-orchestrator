# orq2 panel — build report

Branch `v2/panel`. Plan: `docs/harness-v2/panel-plan.md` (Fable). Builder: Opus. Level 1 built; Level 2
(`--servir`) **not built**, per the Owner's direction update (see §5).

## 1. What was built

`orq2 panel [--html RUTA] [--json]` reads `.orq/` read-only and shows one card per slice, one column per phase.

| File | Role |
|---|---|
| `harness/internal/panel/modelo.go` | `Vista`, `Dato`, `Fuentes`; pure `Construir(f, now)` (no I/O, clock or env) |
| `harness/internal/panel/leer.go` | `Leer(orqDir)`: the only disk reader. Decodes files directly (never `slice.Repo`, whose `Load`/`Abiertos` migrate and can write). Tails the `.jsonl` logs, caps files, turns broken files into avisos |
| `harness/internal/panel/html.go` + `panel.html.tmpl` | `HTML(v)` (html/template, auto-escaped only) and `Texto(w, v)` |
| `harness/internal/cli/panel.go` | flags; finds the root with `orqdir.Root()` (read-only; `orqdir.Dir()` would `mkdir .orq`) |
| `harness/internal/arch_test.go` | `"panel": 1` |

Text, HTML and JSON all render the same `Vista`, so there is one data path.

Commits: `7671f25` fixture · `74fbd37` model + reader · `0c38232` arch · `bda846b` html · `bdeb820` command.
These differ from the brief in two ways. Steps 1–3 (types, Construir, reader) landed as one commit because the
golden test needs all three. The arch map entry landed one commit after the package, so `74fbd37` alone fails
`TestLosImportsSoloBajan`.

## 2. `orq2 panel --json`: the stable contract (esquema 1)

This is the interface for agents (Claude, Codex in herdr) and for the future TUI. Rules:

- `esquema` is an integer, currently `1`. A breaking change (renaming or removing a field, or changing a type
  or meaning) bumps it. Adding a field does not. Consumers should ignore fields they don't know and refuse a
  higher `esquema` than they support.
- JSON goes to stdout as is. It does **not** pass through the `orq → orq2` text rewriter, so story text stays
  exactly as written. Avisos (broken files) are inside the JSON, never mixed into stdout. Exit is 0, or 1 when
  there is no git repo or no `.orq/`.
- Every value that can be unknown is a `Dato`: `{"valor": string, "sabe": bool}`. When `sabe` is `false`, print
  `sin dato` and ignore `valor`. The view has no bare number that could show `0` for "unknown". `columna.mas`
  is an exact count of hidden cards, not a measurement.
- All times are RFC 3339 strings.

```
Vista {
  esquema: 1
  generado: string (RFC 3339, the caller's local zone)
  binario: "orq2"
  proyectos: [Proyecto]              // one today; a list from day one for a multi-project board
}
Proyecto { slug, pausado: bool, pausa_motivo?: string, avisos: [string], columnas: [Columna] }
Columna {
  id: historia|aprobacion|construccion|bloqueado|decision|cerrando|cerrado|sin_dato   // fixed order
  titulo, pista, tono: todo|you|doing|later|done|never
  tarjetas: [Tarjeta]
  mas: int                           // only cerrado: cards beyond the last 30
}                                    // sin_dato is omitted when empty; every other column is always present
Tarjeta {
  id: "S-NN", nn, titulo, columna, orden: "#NN" (opening order), tipo: slice|fix|historia, ascendido: bool
  resultado?: aceptado|rechazado (cerrado), fase?: raw phase, motivo?: string
  dificultad: Dato  (max over plan tasks)   tiempo: Dato ("lleva 2h05m" | "tomó 1h10m")
  estimado: Dato (always sin dato today)    datos: Dato ("N ejecutados · M fallidos" | "sin conteo · test" | "sin recibo")
  historia: { id ("" = sin historia), titulo: Dato, pausada: bool }
  que: [string], por_que: Dato, fuera: [string], preguntas: [string]
  pasos: [{ nombre, estado: ok|now|no, nota? }]   // 8 fixed steps; nota "sin dato" = unknown, not "not done"
  tareas: [{ id, zona, dificultad: Dato, estado, worker: Dato, que? }]
  evidencia: { test: Dato, sha_rojo: Dato, reporte: Dato, demo: [string],
               recibo: null | { cmd, exit: Dato, resultado, ejecutados: Dato, fallidos: Dato, ts, head, salida (first line) } }
  eventos: [{ ts, tipo, paso?, resultado?, detalle? }]   // last 5 for this slice, newest first
  comandos: [string]                 // full commands, built from binario; empty when nothing to do
}
```

Columns follow plan §3 exactly. Commands: `aprobacion` gives `orq2 slice aprobar NN`, `construccion` gives
`orq2 slice estado`, and `decision` gives `orq2 slice decidir NN` plus `orq2 slice cerrar --slice NN --aceptado`.
👉 (`now`) marks the first **known** step that is not done. A step whose state is unknown is skipped.

The Go types in `modelo.go` are the source of truth. `TestJSONIdaYVuelta` and the CLI test (`DisallowUnknownFields`
decode) keep the struct and the output in lock-step. The golden is `internal/panel/testdata/vista.golden.json`.

## 3. Verification

- `gofmt -l .`: clean. `go vet ./...`: clean. `go test ./...` and `-race`: green except one pre-existing,
  machine-dependent test (see §6).
- Panel tests:
  - goldens `vista.golden.json` and `panel.golden.html` from the fixture `testdata/orq/` (trimmed real S-01
    plus synthetic slices covering all 8 columns, a closed accepted and a closed rejected record, a broken
    diario line, and decoy `.env`/`config.json`)
  - `TestSinDatoNuncaCero`, `TestFaseDesconocida`, `TestCadaSliceUnaColumna`, `TestCerradoMuestraTreinta`,
    `TestDificultadYPasos`
  - `TestLeerNoEscribe` (hashes name, mode, size, mtime and bytes before and after; plants a v0.4 `slice.json`
    that `slice.Repo` would migrate)
  - `TestLeerNuncaLeeEnvNiConfig`, `TestArchivoRotoEsAviso`
  - `TestEscala` (50 MB diario plus 500 slices builds in under 1 s and keeps 200 events)
  - `TestHTMLEscapa` (a `<script>` title and an `<img onerror>` motivo stay text), `TestHTMLAutonomo` (no
    `innerHTML`, no URLs, every command visible in `<code>` and on a copy button, one drawer per card, script
    ≤60 lines)
- CLI tests:
  - `TestPanelNoEscribeOrq`: runs `panel`, `--json`, `--html` and `--html --json` against a project copy and
    checks its hash is identical
  - `TestPanelJSONEsElContrato`, `TestPanelSinOrq` (never creates `.orq`)
  - `TestPanelComandosEstanEnElUso`: each command's subcommand and flags appear in the usage text
  - `TestPanelNoExisteEnOrq`: under `orq`, `panel` gives byte-identical output and exit code to an unknown
    command, and the `usage` constant has no panel line
  - `TestPanelEnUsoDeOrq2`
  - The existing `version_test`, `version_orq2_test` and `orq-init.golden` tests still pass.
- Tests set a temp `HOME` and `ORQ_ROOT`. No network, and no real claude, codex or herdr.

## 4. Real State run (read-only)

`ORQ_NOMBRE=orq2 ORQ_ROOT=<Real State> orq2 panel --html <scratchpad>`, built from this branch into the scratchpad,
not installed. Before and after, I hashed `find .orq` (path, size, mtime) and `git status --porcelain`. Both were
identical.

- Rendered HTML: `~/cthulhu-orchestrator-evidence/2026-11-19/orq2-panel-real-state.html`
- Screenshots (headless Chromium): `orq2-panel-real-state-light.png`, `-dark.png`, `-phone.png` (400 px, drawer
  open, no horizontal scroll), in the same folder.
- Board: S-01 "Outreach controlado 10-20 prospectos salud con preview exacto" sits in **En construcción**, with
  tags `#01 · slice · alta · lleva 2h10m · sin recibo` and command `orq2 slice estado`. This is correct: the
  card was approved at 04:49 UTC (`tarjeta.aprobada`, diario `tarjeta/aprobada`), after the backlog prototype
  showed it as "Te toca". Steps: Historia ✅, Plan debatido ✅, Examen en rojo ✅, Tarjeta lista ✅, Tu
  aprobación ✅, Workers 👉 0/6 hechas.

**Sin dato on Real State today:** `por_qué` (no field exists yet), `estimado` (no estimate exists), story group
(no `historias/`, shown as "sin historia"), and receipt counts (no receipt yet, shown as "sin recibo").
Difficulty comes from the plan, labelled "del plan". There is no per-story field.

## 5. Not built, by decision

- **Level 2 `--servir`**: not built. The Owner's update says agents, not humans, run orq2, and a future TUI in a
  herdr pane will reuse `Vista`. Plan §8 stays a design note only. With that direction the TUI should consume
  `orq2 panel --json` (or `panel.Construir` in-process), and a write path, if ever needed, should go through
  the existing commands, not an HTTP server.
- **`orq2 watch --panel` (optional step 7)**: skipped. `orq watch` currently ignores every argument. Making it
  reject an unknown flag under `orq`, as the plan asked, would change orq 1.0.0 behavior, which the brief
  forbids.

## 6. Known limits

- Canal is read from its tail (≤256 KiB, ≤400 lines). On a very long project, an old open slice's story line can
  fall out of the window. Its "Historia" step then shows sin dato instead of ✅.
- A closed card only has its `slices.jsonl` record, so steps 1–7 show sin dato. Only "Tu decisión" is ✅.
- Fonts fall back to system faces. The page has no network fetch, so the Google Fonts link was not copied.
- `go test ./...` and `go test -race ./...`: every package green except one pre-existing test,
  `internal/cli` `TestStatusMuestraMaquinaYCapacidad`. It reads the machine's real `/proc` load (15 live agents,
  load ~45 on 10 cores), so CPU, not RAM, becomes the limit and its RAM message assertion fails. It fails the
  same way on base commit `75bb0be` (extracted with `git archive`, same test alone), and this branch does not
  touch status or recursos. `internal/panel` passes with and without `-race`, and the panel CLI tests pass.
  The fix belongs to that test (fake the load the way RAM is faked), not to this branch.
