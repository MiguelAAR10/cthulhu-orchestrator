# orq2 panel — plan (Level 1 build now, Level 2 designed, behind a flag)

Branch `v2/panel`. Go 1.25, standard library only. Code is under `harness/` (module `orq`): new package
`harness/internal/panel`. Style source: `~/cthulhu-orchestrator-evidence/2026-11-19/orq2-backlog.html` (copy its
`:root` tokens, the dark blocks, `.col`, `.k` card, `.tag`, drawer, scrim, theme button).

## 1. What it is
`orq2 panel [--html RUTA] [--json]` reads `.orq/`, read-only: one card per slice, one column per real phase.
Default prints a text board; `--html` writes one self-contained file; `--json` prints the view model.

## 2. Architecture
- `internal/panel/modelo.go`: `Fuentes` (plain data already read) → `Construir(f Fuentes, now time.Time) Vista`.
  Pure: no I/O, no clock, no env. This is the reliability core.
- `internal/panel/leer.go`: `Leer(orqDir string) (Fuentes, []string avisos)`. Only reader of disk. Opens files
  read-only. It must NOT call `slice.Repo.Abiertos()` or `Load()`: they run `migrar()`, which can write.
  Decode `slices/*.json` into `slice.Estado` directly. A broken file becomes an aviso, never a crash.
- `internal/panel/html.go`: `html/template` + `HTML(v Vista) ([]byte, error)`; `Texto(w, v)` for stdout.
- `internal/cli/panel.go`: flags, calls Leer → Construir → output. Writes with `os.WriteFile(ruta, raw, 0o644)`.
- Layer: add `"panel": 1` to `capa` in `internal/arch_test.go`. panel imports `slice`, `plan`, `diario`
  (layer 1) for types only; nothing imports panel except `cli`.
- Optional type in the view model: `type Dato struct{ Valor string; Sabe bool }`. Template prints `sin dato`
  when `!Sabe`. No numeric field in `Vista` is a bare int that could render as 0.

## 3. Columns (order fixed; a card is in exactly one)
| # | Column | Rule | Copy button |
|---|--------|------|-------------|
| 1 | Historia acordada | `canal.jsonl` line `tipo=historia` whose S-NN has no slice file and no record | none |
| 2 | Tu aprobación | fase IMPLEMENTANDO, ruta≠fix, `tarjeta.lista` set, `tarjeta.aprobada` empty | `orq2 slice aprobar NN` |
| 3 | En construcción | fase IMPLEMENTANDO otherwise | `orq2 slice estado` |
| 4 | Bloqueado | fase BLOQUEADO (show `motivo`) | none |
| 5 | Tu decisión | fase VERIFICADO | `orq2 slice decidir NN`; `orq2 slice cerrar --slice NN --aceptado` |
| 6 | Cerrando | fase INTEGRANDO or CERRANDO | none |
| 7 | Cerrado | `slices.jsonl` record (`resultado` aceptado/rechazado as a tag) | none |
| 8 | Sin dato | any fase string not listed above | none |
Column 8 is hidden when empty; a card is never dropped. Commands are built in `Construir` from the binary
name passed in `Fuentes`, not typed in the template.

## 4. Data mapping
| View field | Source | Today |
|---|---|---|
| id, title | `slices/NN.json` `nn`, `titulo`; closed: `slices.jsonl` | present |
| column | `fase` + `tarjeta` + `ruta` (table above) | present |
| tag order | `nn` (opening order) | priority is missing: show `#NN`, label "orden de apertura" |
| tag type | `ruta` (`fix`/`slice`), `ascendido` | present |
| tag difficulty | max `dificultad` over `planes/NN.json` tasks, label "del plan" | per-story field missing; no plan → sin dato |
| tag time | elapsed since `abierto` (or `abierto`→`cerrado`) | estimate missing: tag says "lleva 2h05m", estimate = sin dato |
| tag data | receipt counts if `recibo.contado`; else `test` path | no receipt → "sin recibo" |
| story group | `historia` → `historias/ID.json` `titulo`, `pausada` | absent in example: group "sin historia" |
| ¿Qué es? | `tarjeta.historia` lines; fallback canal `historia` text (first 600 chars) | present when the card exists |
| ¿Por qué importa? | nothing | missing: sin dato. Later: a `## Valor` section in the card (not now) |
| Fuera / Preguntas | `tarjeta.fuera`, `tarjeta.preguntas` | present |
| steps ✅👉⬜ | 1 Historia (canal) · 2 Plan debatido (`planes/NN.json` `debatido`) · 3 Examen en rojo (`sha_rojo`) · 4 Tarjeta lista · 5 Tu aprobación · 6 Workers (`tareas` hecha x/y) · 7 Verificación (`recibo`) · 8 Tu decisión (record) | derived; 👉 = first not done; unknown step = ⬜ + "sin dato" |
| plan tasks | `planes/NN.json` `id`, `zona`, `dificultad`, `estado`, `worker` | present |
| evidence | `test`, `recibo.cmd/exit/ejecutados/fallidos/ts/head`, `reportes/sNN.xml` path, `sha_rojo`, `demo` | counts only if `contado` |
| last events | `diario.jsonl` tail filtered by `slice` | present |
| header | project slug, generation time, avisos, global pause file `pausa` | present |
Never read `.env*`. Do not show `config.json` commands, `salida_rojo` or `recibo.salida` bodies (first line only).

## 5. Qualities → design → test
- **Reliable.** `Construir` is pure; `now` injected. Tests: golden `testdata/vista.golden.json` and
  `panel.golden.html` from fixture `testdata/orq/` (trimmed copy of the real-estate `.orq`, no secrets);
  `TestSinDatoNuncaCero` (no plan, no receipt → `sin dato`, never `0`); `TestFaseDesconocida` (column 8);
  `TestCadaSliceUnaColumna`; commands compared with the usage text in `cli.go`.
- **Flexible.** `--json` prints `Vista` with stable snake_case tags and `"esquema": 1`. Test: JSON round-trips
  into `Vista` and equals the golden; the HTML is rendered from that same `Vista` (no second data path).
- **Reversible.** Test `TestPanelNoEscribeOrq`: hash every file under a temp `.orq` (names, bytes, mtimes)
  before and after `panel --html` and `--json`; identical, and no lock file created. Test under identity `orq`:
  `orq panel` returns the same unknown-command output and exit code as before this branch, and
  `orq-init.golden` still passes. Removal = delete `internal/panel`, `cli/panel.go`, one `case`, one map entry.
- **Scalable.** `leer.go` reads `diario.jsonl` and `slices.jsonl` from the tail: seek to `size-256KiB`, drop the
  first partial line, keep the last 200 events / 100 records. Per-slice files capped at 1 MiB (bigger → aviso).
  Board shows all open slices; Cerrado shows the last 30 with "y N más". Test: a 50 MB synthetic diario and 500
  slices build in <1 s within the byte cap. Later projects: `Vista.Proyectos` is a list from day one (one element).
- **Maintainable.** One package, three files, no dependencies; template logic is only `range`/`if`. Test: arch_test and `go vet ./...`.

## 6. HTML rules
Cards and drawers (one hidden `<aside>` per card) are rendered by `html/template` auto-escaping; no `innerHTML`,
no `template.JS`/`template.HTML`. Inline script ≤60 lines: drawer open/close (Esc, scrim), theme toggle, type
chips, and copy via `navigator.clipboard.writeText(btn.dataset.cmd)` with a fallback that selects a visible
`<code>` (some browsers have no clipboard API on file://). The command text is always visible, so it works with
JS off. Phone width: columns stack, no horizontal page scroll.

## 7. `orq2 watch --panel RUTA` (optional, last commit)
After the normal run, if cwd is inside a project, regenerate the HTML. A panel error prints one warning line and
never changes watch's exit code or HALT. Under `orq` the flag is rejected like any unknown flag.

## 8. Level 2 design: `orq2 panel --servir` (flag `ORQ2_PANEL_SERVIR=1`, off by default)
- Listens on `127.0.0.1:0` only (refuse any other bind; no flag for it). Prints URL with a per-run random token.
  Requests need the token, `Host: 127.0.0.1:<port>`, and for POST a matching `Origin`. GET serves the Level 1
  page rebuilt on each request plus a pending-requests strip.
- `POST /pedir {accion, nn, motivo}`: `accion` from a closed list (`aprobar`, `aceptar`, `rechazar`, `pausar`,
  `reanudar`). The server builds argv itself; no command string, no shell. Requests live in memory only, max 20, 5 min TTL.
- Confirmation: the terminal prints the origin (navegador / agente), the exact argv and `¿ejecutar? [s/N]`. It
  reads from `/dev/tty`, flushes pending input before the prompt, ignores keys for 500 ms, one request at a
  time. Only `s` runs it: `exec` of `identidad.Binario()` with that argv, output in the terminal, result back
  to the page. The existing command does the write, the journal entry and its own checks.
- Start conditions: stdin and stdout are a TTY (`ModeCharDevice`), and `ORQ_ROL` is empty (same test
  `runAprobar` uses). Otherwise exit 1 with "es del Owner, en su terminal".
- Agents: `orq2 panel pedir ACCION NN` posts to the running server (URL+token from `identidad.StateDir()/panel.json`,
  mode 0600). They can create, never confirm. There is no HTTP confirm endpoint at all.
- Gate (`internal/gate/reglas.go`), under orq2 only: (a) deny any agent command that runs `panel --servir`;
  (b) deny `herdr pane send-keys|run|send-text` and `orca terminal send` whose target is the pane recorded in
  `panel.json` (`HERDR_PANE` at start), and deny them with a dynamic target while a panel serves; (c) deny
  agent writes to `panel.json`. Tests in `gate_test.go`, one per rule, plus allow for `panel`, `panel --json`, `panel pedir`.
- Residual risk: a process outside the gate, same user, can inject keys. Later option: a 4-character code instead of `s`.

## 9. Not now
No server code, no new `.orq` fields, no multi-project board, no live reload, no change to `orq` or to `slice`/`plan`/`diario`/`canal`.

## 10. Builder brief (tests first, one commit each, `cd harness && go test ./...` green before the next)
1. `panel: view model types and fixture`: `Vista`, `Dato`, `Fuentes`; `testdata/orq/` fixture; failing golden test.
2. `panel: Construir`: columns, tags, steps, commands; goldens green; sin-dato, unknown-phase, one-column tests.
3. `panel: bounded read-only reader`: `Leer`, tail reader; no-write hash test; 50 MB / 500 slices test.
4. `arch: panel is layer 1`: map entry; arch test green.
5. `panel: html template in prototype style`: golden HTML; escaping test (title `<script>` stays text).
6. `orq2 panel command`: `cli/panel.go`, flags, text output, orq2 usage line; `orq` byte-identical test.
7. `orq2 watch --panel` (optional): warning-only failure test.
8. Run it against the real-estate `.orq` (read-only), open the HTML in light and dark, save both screenshots to
   `~/cthulhu-orchestrator-evidence/2026-11-19/`, and write `docs/harness-v2/panel-report.md` (what passed, what is sin dato).
Stop and ask if a field is only reachable through a function that writes, or `orq` output would change.
