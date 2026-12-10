# Mission Control view model v1

`orq2 panel --json` and `panel.Snapshot(root)` expose the same model. Pass the checkout root that owns the project's `.orq` directory to the Go API. Each call takes one read-only snapshot. The CLI writes JSON to stdout, including when an HTML export is requested in the same invocation.

The top-level `schemaVersion` is the integer `1`. The [v1 golden fixture](../../harness/internal/panel/testdata/view-model.v1.golden.json) shows the wire format. Each data field has a `value` and a `source`. A `null` value carries the expected source even when that source is unavailable. The source label `unrecorded` means the harness has no authoritative field for that value. Collections return `[]` or `{}` when their readable sources contain no applicable records. Aggregated collections can include partial results when some sources are unavailable.

Sources name a project-relative path, a host source, or the read-only command used for the value. A suffix after `#` identifies a field or heading. For aggregate sources, `+` lists the contributing inputs. Source labels are descriptive strings. Text and status values preserve the source language and spelling. Times are UTC RFC 3339 and can include fractional seconds.

| JSON field | Value and source |
| --- | --- |
| `product.name` | Markdown title from `.orq/PROYECTO.md`, with the generated ` · ficha viva` suffix removed. |
| `product.purpose` | First nonblank line under `## Qué es` in `.orq/PROYECTO.md`, with the bullet marker removed. The generator's `(sin datos)` placeholder yields null. |
| `priorities` | Ordered list of strings when an authoritative priority source exists. V1 emits null with `unrecorded`. |
| `backlog.items` | Markdown tickets directly under `tickets/`, open slices under `.orq/slices/`, recent closed slices from `.orq/slices.jsonl`, and tasks from `.orq/planes/*.json`. Open slice records take precedence over closed records of the same ID. The latest close timestamp wins among closed records of that ID. Items sort by ID. |
| `backlog.items[].id` | Ticket path, slice `S-<nn>`, or task `S-<nn>/<tareas[].id>`. Slice and plan filenames supply the number if the record omits it. |
| `backlog.items[].title` | Ticket's first-line Markdown title, slice or closed record's `titulo`, or plan task's `que`. |
| `backlog.items[].status` | Ticket's recorded `Status` as parsed by the harness ticket checker, open slice's `fase`, closed slice's `resultado`, or plan task's `estado`. The panel applies the same readiness check as `orq2 ticket check --ready` with the configured Owner. It reports `approved` only when ready and `stale` with `tickets/<file>#Status (revision)` when the recorded approval fails validation. Owner lookup uses the default, user config and project config in that order. |
| `backlog.items[].dependencies` | Plan task's recorded `depende_de`, with IDs qualified by its slice. An explicit empty list stays empty. The harness has no dependency field for ticket or slice rows. |
| `workstreams` | Branches with a run, then recorded open slices and other branches checked out in linked Git worktrees. Branches sort by name within each Git group. The Git source excludes the primary worktree, detached heads, and prunable worktree records. |
| `workstreams[].id` | Slice ID matching the backlog ID, or the Git branch ref. |
| `workstreams[].name`, `branch` | Slice `titulo` and `rama`. Git rows use the checked-out branch name for both. |
| `workstreams[].ownerRole` | Role from the latest run start, with `.orq/diario.jsonl#op=<op>` as source. Legacy worker rows retain their recorded `equipo` role. A branch with neither source carries null with `unrecorded`. |
| `workstreams[].state` | V1 state from the latest run and its evidence, detailed below. Legacy rows retain the recorded slice `fase`. Git-only rows with no run carry null with `unrecorded`. |
| `workstreams[].lastActivity` | Latest timestamp from slice `abierto`, embedded receipt `ts`, and the bounded journal tail for that slice. Journal events that specify an attempt must match the open slice. V1 and Git-only rows carry null. |
| `decisions[].workstreamId`, `kind` | `approveTicket` identifies a complete draft by its ticket path, with `tickets/<file>#Status` as source. `answerQuestion` identifies a branch by its `refs/heads/<branch>` ref and names the question file recorded in its latest run. It applies to unanswered contract questions. A technical question appears in the workstream state. Legacy `approveCard` and `acceptOrReject` retain their recorded slice IDs, with slices that have a close decision excluded. |
| `evidence[].sha`, `verdict`, `path` | V1 receipt SHA, exam verdict and absolute receipt path, detailed below. Legacy verification receipts preserve `head`, `resultado` and `artefacto` from `.orq/recibos.jsonl` and open slices. The receipt log takes precedence for matching attempt, SHA, timestamp, and verdict. |
| `resources.ramFreeBytes`, `ramTotalBytes` | Linux `/proc/meminfo` fields `MemFree` and `MemTotal`, converted from KiB to bytes. |
| `resources.liveAgents[].name`, `lastSeen` | Name and last-seen timestamp from `orq vida` records in `vivos/*.json`. The state root follows `CTHULHU_ESTADO`, then `XDG_STATE_HOME/cthulhu`, then `~/.local/state/cthulhu`. A process record requires the same PID and Linux start time as its live process, and the name source ends in `#pid`. A pane-only record requires the pane to report an agent in `herdr pane list`. The panel queries Herdr only when a record names a pane. A failed Herdr query makes the live-agent collection null. Records cover the host. |
| `models` | Role-to-model map from `.orq/config.json` at `roles.*.modelo`. Only explicit, nonblank project role models are included. |
| `ideas` | Inbox as a list of strings when a source exists. V1 emits null with `unrecorded`. |

## V1 runs and delivery evidence

The panel joins run events by operation and attempt in `.orq/diario.jsonl`. The latest start for a branch supplies the ticket number, role and process identity. For workstream state the panel applies these rules in order.

| State | Condition and source |
| --- | --- |
| null | The run's ticket has a stale approval. The source is `tickets/<file>#Status (revision)`. |
| `integrated` | The ticket's `integrated-<sha8>.txt` names the full current tip. The marker is the source. |
| `question` | The run ended with a question and has no response event. The run operation is the source. |
| `building` | The run has no end event and its PID and start time match a live process. The run operation is the source. |
| null | The run has no end event and no matching live process. The source ends in `#op=<op> (no end event)`. |
| `verifying` | The run ended and a receipt for its ticket and branch names the current tip. The source is the receipt's `#Commit` line. |
| `cancelled` | The run ended with the detail `cancelled`. The run operation is the source. |
| `stopped` | The run has a terminal result and its available evidence supplies no matching receipt or integration marker. The run operation is the source. |
| null | The state requires evidence or a branch tip that the panel could not read. The source is `<evidence>/<product>/<NN>/receipt-*.md` or `refs/heads/<branch>`. |

The evidence root is `CTHULHU_EVIDENCE`, with `~/cthulhu-evidence` as the default. The panel lowercases the product title and replaces each run of characters other than Unicode letters and numbers with `-` to form the product directory. It reads `<evidence>/<product>/<NN>/receipt-*.md` in path order. A readable evidence root with no receipts for the product yields an empty list. An unavailable root, an unavailable product name, or a scan that cannot establish an empty list yields null when legacy evidence also has no readable source.

The receipt's `**Commit:**` line gives the full 40-hex SHA and branch. A missing or invalid SHA yields null with the receipt's `#Commit` source. A missing branch head gives a null verdict with `refs/heads/<branch>` as source. A different branch tip gives `stale` with the source label `refs/heads/<branch> = <full tip SHA>`. At the tip the panel reads `exam-<sha8>.json`. Matching `sha` and `exit_code: 0` give `PASS`. A matching SHA and nonzero exit code give `FAIL`. Both cite the record's `#exit_code`. A missing, unreadable or mismatched record yields null with the expected JSON path.

V1 evidence sources start with the literal `<evidence>`. The `path.value` is absolute. V1 rows precede legacy rows in combined collections and their aggregate source labels use ` + `. Legacy rows carry their original `.orq/` provenance and a legacy-only collection with recorded rows retains its original aggregate label.

The reader caps input files at 1 MiB, directory scans at 1,024 entries, and JSONL reads at the last 256 KiB. It keeps up to 100 close records, 100 legacy receipts from the receipt log, 100 V1 receipts, and 200 journal events. RAM input has a separate 64 KiB cap. The local worktree and branch-head Git queries share a one-second deadline. Herdr uses a separate one-second deadline. The API reports an invalid project root as an error. A valid root can return a partial snapshot, including when the project has yet to initialize `.orq`.
