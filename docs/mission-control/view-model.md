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
| `backlog.items[].status` | Ticket's recorded `Status` as parsed by the harness ticket checker, open slice's `fase`, closed slice's `resultado`, or plan task's `estado`. Ticket status reports the recorded label. Approval validity is checked separately by `orq ticket check --ready`. |
| `backlog.items[].dependencies` | Plan task's recorded `depende_de`, with IDs qualified by its slice. An explicit empty list stays empty. The harness has no dependency field for ticket or slice rows. |
| `workstreams` | Open slices, then branches checked out in linked Git worktrees, sorted by branch within the Git group. Slice branches appear once. The Git source excludes the primary worktree, detached heads, and prunable worktree records. |
| `workstreams[].id` | Slice ID matching the backlog ID, or the Git branch ref. |
| `workstreams[].name`, `branch` | Slice `titulo` and `rama`. Git rows use the checked-out branch name for both. |
| `workstreams[].ownerRole` | `worker` for a Git branch explicitly listed in an open slice's `equipo`. Other rows carry null. |
| `workstreams[].state` | Recorded slice `fase`. Git-only rows carry null. |
| `workstreams[].lastActivity` | Latest timestamp from slice `abierto`, embedded receipt `ts`, and the bounded journal tail for that slice. Journal events that specify an attempt must match the open slice. Git-only rows carry null. |
| `decisions[].workstreamId`, `kind` | Open slice ID and pending Owner action. `approveCard` comes from an implementation card recorded as ready, with approval still absent. `acceptOrReject` comes from the verified phase. Slices with an existing close decision (`cierre`) are excluded. |
| `evidence[].sha`, `verdict`, `path` | Verification receipt `head`, `resultado`, and `artefacto` from `.orq/recibos.jsonl` or an open slice's embedded `recibo`. The receipt log takes precedence for matching attempt, SHA, timestamp, and verdict. Artifact paths are emitted as recorded. |
| `resources.ramFreeBytes`, `ramTotalBytes` | Linux `/proc/meminfo` fields `MemFree` and `MemTotal`, converted from KiB to bytes. |
| `resources.liveAgents[].name`, `lastSeen` | Name and last-seen timestamp from `orq vida` records in `vivos/*.json`. The state root follows `CTHULHU_ESTADO`, then `XDG_STATE_HOME/cthulhu`, then `~/.local/state/cthulhu`. A live row requires the registered pane to report an agent in `herdr pane list`. Records cover the host. |
| `models` | Role-to-model map from `.orq/config.json` at `roles.*.modelo`. Only explicit, nonblank project role models are included. |
| `ideas` | Inbox as a list of strings when a source exists. V1 emits null with `unrecorded`. |

The reader caps input files at 1 MiB, directory scans at 1,024 entries, and JSONL reads at the last 256 KiB. It keeps up to 100 close records, 100 verification receipts from the receipt log, and 200 journal events. RAM input has a separate 64 KiB cap. Git and Herdr queries use short deadlines. The API reports an invalid project root as an error. A valid root can return a partial snapshot, including when the project has yet to initialize `.orq`.
