# Mission Control TUI

`cthulhu` is the Founder's read-only terminal dashboard for Cthulhu. It renders live state from `panel.Snapshot(root)` (the Mission Control v1 view model) using Variant B (**Focus List**) and the Noir / Chamber Lip Gloss token palette.

## Usage

```bash
# Open interactive Mission Control TUI (refreshes every 5s or on 'r')
cd harness && go run ./cmd/cthulhu

# Specify an explicit project root
cd harness && go run ./cmd/cthulhu --root /path/to/repo

# Render a single frame and exit (useful for CI and smoke checks)
cd harness && go run ./cmd/cthulhu --root /path/to/repo --once
```

## Layout & Visual Rules

1. **Masthead (3 lines):** 1-bit block silhouette of The Dreamer (`8×3`), product name & purpose, priorities (`NOW`), RAM (`free/total`), live agents, and read-only feed status.
2. **Focus List sections (in order):**
   - `NEEDS YOU` — pending Owner decisions (`approveCard`, `acceptOrReject`); when decisions exist, the `▌` cursor parks on the first decision on launch.
   - `WORKSTREAMS` — open slices and linked Git worktrees (`BRANCH`, `OWNER`, `STATE`).
   - `VERIFICATION EVIDENCE` — recorded receipts (`COMMIT`, `ARTIFACT`, `VERDICT`).
   - `IDEA INBOX` — unpulled inbox items.
3. **Pinned footer & key bar:** sorted role-to-model map (`MODELS`), live `FOCUS` preview for the selected row, and keyboard hints with `READ-ONLY` indicator.
4. **Workstream Drill-Down (`Enter`):** opens a dossier sheet featuring a compact `T·C·A·D·D` stage strip (`T·Translate`, `C·Context`, `A·Analyze`, `D·Develop`, `D·Doc&Demo`), provenance sources, and related backlog tasks.
5. **Truthfulness & Monochrome Safety:**
   - Every status pairs colour with an explicit bracketed text prefix: `[!]`, `[✗]`, `[✓]`, `[·]`, `[?]`.
   - Null fields render literally as `unknown (<source>)`; no values are invented.
   - AER crimson (`#c1121f`) is applied exclusively to `[!]` and `[✗]` rows.
   - Adapts cleanly to both `100×30` and `80×24` terminals alongside Herdr.

## Key Bindings

| Key | Action |
| :--- | :--- |
| `j` / `k` (or `↓` / `↑`) | Move `▌` cursor down / up across actionable rows |
| `Tab` / `Shift+Tab` | Jump to next / previous section |
| `Enter` | Open read-only dossier sheet (includes `T·C·A·D·D` strip on workstreams) |
| `Esc` / `Backspace` | Return from dossier sheet to Focus List |
| `g` / `G` | Jump to first / last row |
| `r` | Force immediate snapshot refresh |
| `q` / `Ctrl+C` | Quit |
