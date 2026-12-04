<!--
Path: docs/decisions/<NN>-<slug>.md, or beside the ticket, ADR or plan it explains
When: before the Owner is asked to approve a ticket of ceremony slice or project, to accept an ADR, or to pick a plan.
Who fills it: Atena, from the ticket, ADR or plan and the architecture doc. It adds no fact: the source document stays the contract.
Rules: an abstraction ladder. The Owner reads L0 and stops when that is enough; each level down adds detail, never a new claim.
Each level is one screen and links to the level above and below. L0 has no file name; L4 has every unproven limit of the source, copied, not softened.
L3 holds 2 or 3 options, one of them recommended, and says what the recommendation gives up.

Grammar, shared with Mission Control (the terminal) and with the HTML render:
- Every screen is a frame of exactly 80 columns and at most 24 rows: 76 columns of text between the bars. Wrap, never cut a source with "…".
- Prefixes, the only status marks: [!] needs the Owner · [✗] failed or blocked · [✓] proven, with its evidence beside it · [·] in progress or partial · [?] unknown, pending or not run.
- A fact with no evidence is written unknown (<source>), an empty list none (<source>), a field only a later step can fill pending (<what fills it>).
- Four colours in the render: field #0a0a09, bone #e9e7e1, dim #8b887f, alert #c1121f. Alert only on [!] and [✗] rows. The text alone must carry the meaning.
- Numbers are counts with their denominator (4 of 15), never an estimate. A meter has one cell per unit.
- The gate chain is always the same rail: approved, red, build, ci, exam, review, merged. A link is ━ only between two recorded gates, ┄ otherwise; the current gate is ▌held▐.
- Diagram boxes: ╔═╗ new · ┌─┐ with CHANGED = edited · ┌─┐ existing · ┌┄┐ frozen or out of scope.
- Language: screens in English like the ticket's technical sections; quote the Owner's words and the ticket's Value line as written.

Rendered example: ~/cthulhu-evidence/design/2026-12-03-report-kit/ (HTML and .txt). Delete this comment in the filled report.
-->
# Decision dossier · <ticket NN | ADR NNNN | plan> · <short name>

```text
▄█▀▀▀▀ ▀▀██▀▀ ██  ██ ██  ██ ██     ██  ██ ██  ██                DECISION DOSSIER
██       ██   ██▀▀██ ██  ██ ██     ██▀▀██ ██  ██        <ticket NN · short name>
▀█▄▄▄▄   ██   ██  ██ ▀█▄▄█▀ ██▄▄▄▄ ██  ██ ▀█▄▄█▀  <status> · awaits <whose word>
```

```text
┌─ L0 · VALUE ─────────────────────────────────── <ticket | ADR | plan> · 1/5 ─┐
│ IN ONE SENTENCE                                                              │
│   <what changes for the user, in words the Owner can repeat. No file names.> │
│                                                                              │
│ WHO GAINS                                                                    │
│   <person or role>   <what they stop doing, or can do now>                   │
│                                                                              │
│ THE MEASURE                                                                  │
│   <a count that exists today> -> <the same count after>, with its source     │
│                                                                              │
│ IF WE DO NOT  <the cost of doing nothing, with its evidence>                 │
└─ zoom in › L1 flow ──────────────────────────────────────────────────────────┘
```

```text
┌─ L1 · FLOW ────────────────────────────────────────── how value moves · 2/5 ─┐
│  <actor>            <actor>                               <outside system>   │
│  <input> ─────────> <step 1> ─────────> <step 2> ─────────> <effect>         │
│                        │                                                     │
│                        v                                                     │
│                     <what the user ends up holding>                          │
│                                                                              │
│  <6 boxes at most. Mark the one irreversible step. Name every way out.>      │
└─ zoom out ‹ L0 value · zoom in › L2 architecture ────────────────────────────┘
```

```text
┌─ L2 · ARCHITECTURE ──────────────────── C4 · container and components · 3/5 ─┐
│ CONTAINER  <which binary or service; say «no new one» when true>             │
│                                                                              │
│   ╔═ <component> ═══ NEW ═╗        ┌─ <component> ── CHANGED ─┐              │
│   ║ <its one job>         ║ ─────> │ <what is added>          │              │
│   ╚═══════════╤═══════════╝        └──────────────────────────┘              │
│               v                                                              │
│   ┌─ <component> ─────────┐        ┌┄ <component> ┄┄ FROZEN ┄┄┐              │
│   │ existing, reused      │        ┆ not touched              ┆              │
│   └───────────────────────┘        └┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┘              │
│                                                                              │
│   ╔═╗ new   ┌─┐ CHANGED = edited   ┌─┐ existing   ┌┄┐ frozen, not touched    │
│   <the one rule of the architecture this change keeps or changes>            │
└─ zoom out ‹ L1 flow · zoom in › L3 decision ─────────────────────────────────┘
```

```text
┌─ L3 · DECISION ───────────────────────────────────── <2 or 3> options · 4/5 ─┐
│ A  <option, as an action>                                     RECOMMENDED    │
│    + <what it buys>                                                          │
│    − <what it costs>                                                         │
│ B  <option>                                                                  │
│    + <for>                                                                   │
│    − <against, with its evidence>                                            │
│ C  <option; «do nothing» is always a candidate>                              │
│                                                                              │
│ WHAT WE GIVE UP WITH <A>                                                     │
│    <each thing the recommendation closes off or delays>                      │
│                                                                              │
│ [!] YOUR CALL  <the one line the Owner answers, and what each answer does>   │
└─ zoom out ‹ L2 architecture · zoom in › L4 evidence ─────────────────────────┘
```

```text
┌─ L4 · EVIDENCE ──────────────────────────── proven, pending, unproven · 5/5 ─┐
│ EXISTS TODAY                                                                 │
│ [✓] <what was run and seen> · <sha> · <file>                                 │
│ PENDING, UNTIL <the build | the merge>                                       │
│ [?] <n> acceptance checks · <n> named tests · <review by whom>               │
│ RISK  <none | money | data | auth | external | irreversible>: <why>          │
│ STAYS UNPROVEN AFTER THIS                                                    │
│   · <each limit, stated plainly; copy the ticket's own list>                 │
│ TO REVERT  <how, in one line>                                                │
└─ zoom out ‹ L3 decision · top ‹ L0 value ────────────────────────────────────┘
```
