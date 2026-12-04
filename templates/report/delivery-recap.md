<!--
Path: docs/deliveries/NN/recap.md, beside recap-slice.md, whose metric rows it draws
When: a slice or project closes, after the gate passes; also on request while it is open, with pending fields.
Who fills it: an agent that reads the diff, the ticket, the receipt, the exam record and the review files.
Rules: four screens, in this order. Every gate row names its evidence and its SHA.
Before the merge, every field only a merge can fill is [?] pending (<what fills it>); a running clock is not a cycle time.
It does not replace templates/delivery/recap-slice.md: that file keeps the metric table the reviewer blocks on.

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
# Delivery recap · ticket <NN> · <short name> · `<short sha>`

```text
▄█▀▀▀▀ ▀▀██▀▀ ██  ██ ██  ██ ██     ██  ██ ██  ██                  DELIVERY RECAP
██       ██   ██▀▀██ ██  ██ ██     ██▀▀██ ██  ██        <ticket NN · short name>
▀█▄▄▄▄   ██   ██  ██ ▀█▄▄█▀ ██▄▄▄▄ ██  ██ ▀█▄▄█▀  <closed | not closed> · <date>
```

```text
┌─ 1 · VALUE DELIVERED ──────────────────────────────────── <ticket NN> · 1/4 ─┐
│ PROMISED                                                                     │
│   <the ticket's Value line, shortened, in the Owner's words>                 │
│                                                                              │
│ DELIVERED TO THE OWNER                                                       │
│ [✓] <what the user can do now> · <merge sha>                                 │
│ <before the merge: [?] pending (no merge)>                                   │
│                                                                              │
│ MEASURED BY                                                                  │
│ [✓] <the ticket's success test and its result on the merged commit>          │
└─ next › 2 gate chain ────────────────────────────────────────────────────────┘
```

```text
┌─ 2 · GATE CHAIN ─────────────────────────────────── evidence per step · 2/4 ─┐
│  approved ━━ red ━━━━ build ━━━━━ ci ━━━━━ exam ━━━ review ━━ merged         │
│    [✓]       [✓]       [✓]       [✓]       [✓]       [✓]       [✓]           │
│ [✓] approved  <aprobado sha, time> · revision <sha256, 8 chars>              │
│ [✓] red       <the acceptance failed on the parent> · <file>                 │
│ [✓] build     <n candidates, by whom> · <shas>                               │
│ [✓] ci        <the CI entry point on the merged sha> · <run id>              │
│ [✓] exam      <n of n on the merged sha> · <exam hash, 8 chars>              │
│ [✓] review    <verdict, by whom, another vendor> · <file>                    │
│ [✓] merged    <merge sha> · <PR number> · base contains it                   │
│ <a gate with no evidence is [?] pending (<what fills it>), never [✓]>        │
└─ source <evidence folder> · next › 3 time ───────────────────────────────────┘
```

```text
┌─ 3 · CYCLE TIME AND REPAIR ROUNDS ───────────────────────────────────── 3/4 ─┐
│ CYCLE TIME   <h> h <min> min, from the «aprobado» commit to the merge commit │
│              <git log -1 --format=%cI of both commits>                       │
│ REPAIR ROUNDS   <n> · <the blocker of each, in a few words>                  │
│              <over the limit of the architecture doc? say so with [!]>       │
│ OWNER        <minutes> min · looks: plan, receipt, riskiest hunk             │
│              interventions <n> · not read: <what>                            │
│ ORCHESTRATOR product commits <n> (must be 0)                                 │
│ MODE         <Trusted Local | Isolated> · <builder, provider>                │
└─ source git log · review files · next › 4 lesson ────────────────────────────┘
```

```text
┌─ 4 · THE LESSON ─────────────────────────────────────────────────────── 4/4 ─┐
│ ONE LESSON                                                                   │
│   <what this delivery taught, in two or three lines the Owner can repeat>    │
│                                                                              │
│ WHAT CHANGES BECAUSE OF IT                                                   │
│ [·] <the check, rubric line or rule that now exists> · <owner> · <file>      │
│                                                                              │
│ NEXT  <the next ticket and what the Owner will see from it>                  │
└─ back to 1 value ────────────────────────────────────────────────────────────┘
```
