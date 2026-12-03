# Mission Control TUI

`cthulhu` is the Founder's read-only terminal dashboard for Cthulhu. It renders live state from `panel.Snapshot(root)` (the Mission Control v1 view model) using Variant B (**Focus List**) and the AER Noir style tokens (`#0a0a09` ground, `#e9e7e1` bone text, `#8b887f` dim, `#c1121f` alert).

## Usage

```bash
# Open interactive Mission Control TUI (refreshes every 5s or on 'r')
cd harness && go run ./cmd/cthulhu

# Specify an explicit project root
cd harness && go run ./cmd/cthulhu --root /path/to/repo

# Render a single frame and exit (respects --width/--height or COLUMNS/LINES)
cd harness && COLUMNS=80 go run ./cmd/cthulhu --root /path/to/repo --once
```

## Layout & Visual Rules

1. **Masthead:** 1-bit block silhouette of The Dreamer (`8×3`), product name & purpose, priorities (`NOW`), RAM (`free/total`), live agents, and read-only feed status.
2. **Focus List sections (in order):**
   - `NEEDS YOU` — pending Owner decisions (`approveCard`, `acceptOrReject`); when decisions exist, the `▌` cursor parks on the first decision on launch.
   - `WORKSTREAMS` — open slices and linked Git worktrees (`BRANCH`, `OWNER`, `STATE`).
   - `VERIFICATION EVIDENCE` — recorded receipts (`COMMIT`, `ARTIFACT`, `VERDICT`).
   - `IDEA INBOX` — unpulled inbox items.
3. **Pinned footer & key bar:** sorted role-to-model map (`MODELS`), live `FOCUS` preview for the selected row, and keyboard hints with `READ-ONLY` indicator.
4. **Workstream Drill-Down (`Enter`):** opens a scrollable dossier sheet showing the `T·C·A·D·D` stage strip (`T·Translate · C·Context · A·Analyze · D·Develop · D·Doc&Demo`), only the recorded slice phase (no derived per-stage outcomes), provenance sources, and prefixed related backlog tasks.
5. **Truthfulness & Monochrome Safety:**
   - Every status pairs colour with an explicit bracketed text prefix: `[!]`, `[✗]`, `[✓]`, `[·]`, `[?]`.
   - Known-empty collections render as empty (`none`), never as `unknown`. Only `null` fields render `unknown (<source>)`, and their provenance source text is never truncated away.
   - AER crimson (`#c1121f`) is applied exclusively to `[!]` and `[✗]` status lines and cursors.
   - Refresh allows at most one snapshot load in flight and tags each result with a sequence number so stale results are dropped.

## Key Bindings

| Key | Action |
| :--- | :--- |
| `j` / `k` (or `↓` / `↑`) | Move `▌` cursor in Focus List, or scroll open dossier sheet |
| `Tab` / `Shift+Tab` | Jump to next / previous section |
| `Enter` | Open read-only dossier sheet |
| `Esc` / `Backspace` | Return from dossier sheet to Focus List |
| `g` / `G` | Jump to first / last row (or top / bottom of open dossier sheet) |
| `r` | Request snapshot refresh |
| `q` / `Ctrl+C` | Quit |
