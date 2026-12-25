# Mission Control TUI

`cthulhu mission-control` is the Founder's read-only terminal dashboard for Cthulhu. It renders live state from `panel.Snapshot(root)` (the Mission Control v1 view model) using Variant B (**Focus List**) and the AER Noir style tokens (`#0a0a09` ground, `#e9e7e1` bone text, `#8b887f` dim, `#c1121f` alert).

## Usage

```bash
# Open interactive Mission Control TUI (refreshes every 5s or on 'r')
cd harness && go run ./cmd/cthulhu mission-control

# Specify an explicit project root
cd harness && go run ./cmd/cthulhu mission-control --root /path/to/repo

# Render a single frame and exit (respects --width/--height or COLUMNS/LINES)
cd harness && COLUMNS=80 go run ./cmd/cthulhu mission-control --root /path/to/repo --once
```

## Layout & Visual Rules

1. **Masthead:** 1-bit block silhouette of The Dreamer (`8×3`), product name & purpose, priorities (`NOW`), RAM (`free/total`), live agents, and read-only feed status.
2. **Focus List sections (in order):**
   - `NEEDS YOU` — pending Owner decisions (`approveTicket`, `answerQuestion`, `approveCard`, `acceptOrReject`); when decisions exist, the `▌` cursor parks on the first decision on launch.
   - `WORKSTREAMS` — recorded runs, open slices and linked Git worktrees (`BRANCH`, `OWNER`, `STATE`). Run states include `building`, `question`, `verifying`, `cancelled`, `stopped` and `integrated`. A null state shows its source.
   - `VERIFICATION EVIDENCE` — recorded receipts (`COMMIT`, `ARTIFACT`, `VERDICT`). Each V1 receipt starts with its 12-character SHA prefix. A stale receipt shows `[!] stale · tip <12-character tip SHA>`. A receipt with no valid SHA starts with `unknown (<source>)` and carries `[!]` by itself.
   - `IDEA INBOX` — unpulled inbox items.
3. **Pinned footer & key bar:** sorted role-to-model map (`MODELS`), live `FOCUS` preview for the selected row, and keyboard hints with `READ-ONLY` indicator.
4. **Workstream Drill-Down (`Enter`):** opens a scrollable dossier sheet showing the `T·C·A·D·D` stage strip (`T·Translate · C·Context · A·Analyze · D·Develop · D·Doc&Demo`), only the recorded slice phase (no derived per-stage outcomes), provenance sources, and prefixed related backlog tasks.
5. **Truthfulness & Monochrome Safety:**
   - Every status pairs colour with an explicit bracketed text prefix: `[!]`, `[✗]`, `[✓]`, `[·]`, `[?]`.
   - Known-empty collections render as empty (`none`), never as `unknown`. Only `null` fields render `unknown (<source>)`, and their provenance source text is never truncated away.
   - AER crimson (`#c1121f`) is applied exclusively to `[!]` and `[✗]` status lines and cursors.
   - Refresh allows at most one snapshot load in flight and tags each result with a sequence number so stale results are dropped.

## V1 fields on the screen

The existing keyboard viewport scrolls through the rows. The screen reads a snapshot on launch, every five seconds and on refresh. The Owner can use the recorded paths to act outside Mission Control.

| Field | Source and shape | Display and limits |
| --- | --- | --- |
| Decision target, kind and source | Ticket path and status heading, or branch ref and journal-recorded question path. One target and kind per decision. | Complete drafts and pending contract questions. The focused question and its dossier show the question file. An absent source collection displays `unknown` with its source. |
| Workstream label, branch, role and state | Linked worktree branch and latest recorded run. One row per recorded branch. Role and state are nullable. | State comes from the run, ticket or evidence as described in the [view model](view-model.md). Null fields retain their source. |
| Receipt SHA, artifact and verdict | One row per receipt, up to 100 V1 rows. The SHA is 40 hex characters or null. The receipt path is absolute. A verdict can be `PASS`, `FAIL`, `stale` or null. | The row reserves room for the commit prefix and stale tip at 80 columns. Long artifact paths are available in the dossier. An invalid SHA keeps its alert and provenance. |
| Live agent name | Vida record with a matching process identity or a live pane. One name per record. | The masthead uses its existing count and name display. An unavailable collection carries its source. |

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
