# Review · delivery 01 · round 4 (convergence) · `bb58e22`

Commit: bb58e22db4d3f3c2b5a6517a578e8e47af355f2f
Verdict: accept

Blockers: spec 0 · standards 0
Follow-ups (non-blocking): 4

- **Reviewer:** Claude Opus 5.5, read-only. This is the same frozen reviewer role and model as rounds 1–3. **Date:** 2026-12-03.
- **Anchor:** the clean clone `scratchpad/exam5-bb58e22`, head `bb58e22`, previous head `7b0cc4c` (rejected in `review-7b0cc4c.md` for one blocker: U+00AD width 81). The contract `tickets/01-mission-control-tui.md` has sha256 `1b8096bd…d8fc`, which matches. `exam.sh` has sha256 `d0f37c62…98f7`, which matches.
- **Convergence rule applied:** a blocker can come only from (a) the round-3 blocker not being fixed, (b) a regression in FR3/FR4/FR5/FR10/FR11, or (c) a defect in `git diff 7b0cc4c..bb58e22`. None was found.
- **Probes:** all under `scratchpad/rev4/`. Nothing in the clone was edited: `git status` is clean.

## 1. Round-3 blocker: fixed

| Check | Result | Evidence |
|---|---|---|
| Predicate | **Fixed** | `styles.go:159` is `unicode.In(r, unicode.Cc, unicode.Cf, unicode.Zl, unicode.Zp)` → `?`. |
| One model-entry point | **Yes** | `snapshot.go:setSnapshot` is the only path from `panel.ViewV1` into the `Model`. Both `New` and `Update(SnapshotMsg)` call it. It copies the view into a private `snapshotView` and sanitizes every displayed `Sourced` value and source. The refresh error, the other data input, is sanitized once at `model.go:152`. All 25 or so scattered render-time call sites from round 3 are gone. The only remaining one is in `padCell`, and it is documented as a defence (`styles.go:127`). This closes round-3 finding 2. |
| Entry point alone is enough | **Yes** | I removed the `padCell` backstop and kept the entry point. The full missioncontrol suite then passes, including the all-Cf/Zl/Zp/Cc payload test (§4 baseline). |
| Orchestrator's u09 claim | **Confirmed** | The `u09/root/.orq/PROYECTO.md` fixture holds U+00AD, U+200B, U+202E and U+2028. With `COLUMNS=80` and `COLUMNS=100`: **0** ESC bytes, **0** `C2 AD` bytes, max width **80** and **100**. |
| `--once`, all widths | **PASS** | `rev4/check.py` covers 6 fixtures (u09, the hostile `rev3/root`, `r_shy`, `r_bidi`, `r_ls`, `r_benign`) at widths 10/19/20/40/60/79/80/81/100/120/160. Every run gives `wc -L` = w, 0 Cc, 0 Cf/Zl/Zp and 0 ESC. `r_shy` gave 81 at width 80 in round 3 and now gives **80**. |
| Interactive mode | **PASS** | `rev4/pty4.py` runs a pty at 80×24, walking j/Enter/Esc, on u09, r_shy, root and benign. It finds no data-origin OSC, ESC[31m, C1, DEL or BEL, and no Cf/Zl/Zp rune in the stream. Every rendered segment is at most 80 cells. The one 160-cell match was two 80-cell lines joined by `ESC[H`, which is not an overflow. |
| Model grid, narrow widths | **PASS** | `rev4/src/.../zz_r4grid_test.go` uses a payload of SHY, LS, PS, RLO, LRI, ZWSP, ZWJ, BOM, LRM, WJ, OSC, C1 and NEL. It covers w 1–120 × h 1–30, Ascii and styled renderers, list → sheets → refresh error: **72,000 frames, 0 failures**. In every frame each line is exactly w by `lipgloss.Width`, the frame is exactly h lines, and there are no Cc/Cf/Zl/Zp runes. |

## 2. Regressions (FR3, FR4, FR5, FR10, FR11): none

- `go test -race -count=1 ./internal/missioncontrol/... ./cmd/cthulhu/...` passes (missioncontrol 2.5 s, cmd/cthulhu 1.2 s). Per the brief, the full suite was not run.
- I re-ran the round-2/3 FR4/FR5/FR10/FR11 grid probes on `7b0cc4c` (from `git archive`) and on `bb58e22`. Both heads give the same 42 messages (`diff` is empty). These are the accepted `joined()` RAM-split heuristic and the FR10 20×4 trade-off (round-2 N3).
- I re-ran the hashed exam on a clean copy: `0 80 100 0 0 4 3 0 '#0a0a09 #8b887f #c1121f #e9e7e1' 7`, **9/9**. This matches `exam-bb58e22.txt`.
- FR10 identity: navigation, cursor restore (`model.go:309`), decision→workstream and workstream→task joins now use the **raw** IDs (`workstreamIDs`, `decisionIDs`, `evidenceIDs`, `taskIDs`), which are kept before sanitizing. So two IDs that sanitize to the same text (`slice­` and `slice​`) stay distinct. Raw IDs are never rendered: `Row.ID` is compared, not printed. The caller's `ViewV1` is not changed, because `sanitizeList` clones the slice and `sanitizeNullableText` allocates a new string. Mutants pin both properties (§4).

## 3. Diff (5 files): in zone, no weakened assertions

- `git diff --stat 7b0cc4c..bb58e22` changes only `harness/internal/missioncontrol/{control_text_test.go, model.go, snapshot.go (new), styles.go, view.go}`, all inside the builder zone. `go.mod` and `main.go` are untouched. `gofmt -l harness` is **empty**, and `go vet` passes on both packages.
- **Tests:** the old inline `checkFrame` body moves into `checkDataFrame`. The control check widens from `IsControl` to Cc+Cf+Zl+Zp and runs per line. The height and per-line width assertions are kept, so nothing is weakened. New tests: `TestViewReplacesAllDataControls` (every Cc/Cf/Zl/Zp rune in Unicode, every source field, w 80/100/19, every sheet, unknown/empty sources, unknown tasks, refresh error), `TestSnapshotSourceIsReplacedBeforeFormatting` and `TestSnapshotKeepsDistinctIdentifiers`.
- **`bb58e22` ("preserve full evidence identity on refresh") is in scope.** It is test-only (+24 lines) and adds no product code. The refactor in `a269f37` moved evidence identity into `evidenceIDs`. This test pins that a refresh which reorders two evidence rows sharing a 12-character SHA prefix keeps the cursor on the same artifact. That is FR10 (cursor retention on refresh) for an identity path the fix itself rewrote, so it is a regression guard for (b)/(c), not scope creep. The mutant that truncates `evidenceIDs` to 12 characters is **killed** (§4).

## 4. Mutation on the new entry point

`mutar -j 2` on `snapshot.go:{setSnapshot,sanitizeText,sanitizeSourced,sanitizeList,sanitizeNullableText}` and `styles.go:sanitizeSingleLine` gives only **3 mutants, 3 killed**. So I wrote 40 hand mutants (`rev4/tools/manmut.py`; results in `rev4/manmut.txt` and `rev4/manmut_nobackstop.txt`).

| Group | As shipped (padCell backstop present) | Backstop removed (entry point alone) |
|---|---|---|
| Predicate: drop Cf / Zl / Zp / Cc, delete instead of `?` (5) | 5 killed | 5 killed |
| Entry point skipped (1) | killed | killed |
| `sanitizeSourced` raw Source / raw Value (2) | 1 killed, **raw Value lived** | 2 killed |
| `sanitizeList` no clone / raw Source (2) | 2 killed | 2 killed |
| `sanitizeNullableText` returns raw (1) | **lived** | killed |
| Identity: sanitized ws/decision/task IDs, evidence ID cut to 12 (4) | 4 killed | 4 killed |
| Models map collapse to one role (1) | killed | killed |
| Drop one field line in `sanitizeText` (24) | 4 killed, **20 lived** | **22 killed, 2 lived** |
| **Total** | **18 killed / 22 lived** | **38 killed / 2 lived** |

The 2 that live even without the backstop drop `BacklogItem.Dependencies` and `Agent.LastSeen`. Neither field is rendered anywhere in missioncontrol (grep), so both are equivalent mutants. The entry point alone is therefore fully pinned: every rendered field is killed. The 20 that live as shipped live only because `padCell` re-sanitizes every cell. Follow-up F1.

## 5. Spec list (delta from round 3)

| Id | Verdict | Evidence |
|---|---|---|
| FR2 | **PASS** | §1. The u09 and r_shy fixtures give 80 and 100. Exam A2/A3 give 80/100. |
| FR3 | PASS | §1. 0 ESC in pipes and the pty. Exam A4 gives 0. |
| FR4, FR5 | PASS (no regression) | §2: identical probe output. Exam A5 gives 0; A7 gives 3/0. |
| FR10 | PASS (no regression) | §2. `bb58e22` adds a guard. |
| FR11 | **PASS** | §1: 72,000 frames, plus the pty. |
| NFR1 | **PASS** | A2 gives 80, also with soft-hyphen data. |
| Others | unchanged from round 3 | not in the diff |

## 6. Follow-ups (non-blocking)

| # | FR | Where | What | Suggested fix |
|---|---|---|---|---|
| F1 | FR3/FR11 (QT6) | `styles.go:128` | The `padCell` backstop masks the entry point in tests: 20 single-field removals in `sanitizeText` live as shipped (§4). This is not a defect, because output is safe either way, but the suite cannot tell which layer protects a new field. | Drop the backstop, or keep it and add one test that asserts on `Rows()`/`FocusHead` text (which bypasses `padCell`) for a payload field. |
| F2 | FR3 | `snapshot.go:100`, `model.go:611` (`shortSHA`) | `TrimSpace` now runs **after** sanitizing. A model in `config.json` such as `"opus\n"`, or a SHA with a trailing newline, used to show as `opus` and now shows as `opus?`. It is visible and safe, but a cosmetic change for benign trailing whitespace. | Run `TrimSpace` before `sanitizeSingleLine` in both places. |
| F3 | FR3 | `snapshot.go:65,92` | `Dependencies` and `LastSeen` are sanitized but never rendered. This is harmless dead work. | Keep it for future use, or drop it. Either is fine. |
| F4 | — | carried over | Round-3 N2 (`classifyRecordedStatus`/`shortSHA` null-flag mutants), round-2 N1/N2/N3/N5, and round-1 R1–R4 (crimson FE4 waiver, OSC 11 delay, snapshot timeout, human look in a real terminal) are still open. Add a hostile-Unicode fixture (C0/C1/ESC/U+00AD) to the next exam revision (round-3 R2). | Orchestrator / Atena |

## Commands run (clone read-only; work in `scratchpad/rev4/`)
```sh
git log/diff 7b0cc4c..bb58e22 (stat, source, tests); git show bb58e22
gofmt -l harness                                     # empty
go build ./... ; go vet ./internal/missioncontrol/... ./cmd/cthulhu/...
go test -race -count=1 ./internal/missioncontrol/... ./cmd/cthulhu/...   # ok, ok
sha256sum exam.sh ticket                             # match
bash exam.sh rev4/ex                                 # 0 80 100 0 0 4 3 0 palette 7 → 9/9
python3 -I rev4/check.py rev4/cthulhu {u09/root, rev3/root, r_shy, r_bidi, r_ls, r_benign}   # bad 0 everywhere
python3 -I rev4/pty4.py  rev4/cthulhu {u09/root, r_shy, root, r_benign}                    # no data-origin sequences, no Cf/Zl/Zp
go test -run TestR4Grid (rev4/src)                   # 72,000 frames, 0 fails
go test -run 'TestZZ|TestProbe' on 7b0cc4c and bb58e22   # identical 42 lines
go run ./tools/mutar -j 2 snapshot.go:{5 funcs} styles.go:sanitizeSingleLine   # 3/3 killed
python3 -I rev4/tools/manmut.py ; manmut_nobackstop.py   # 18/40 ; 38/40 (2 equivalent)
```
