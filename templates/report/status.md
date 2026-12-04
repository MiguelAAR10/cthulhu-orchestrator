<!--
Path: the reply to a status request, or docs/status/<YYYY-MM-DD>.md when the Owner asks to keep it
When: the Owner asks «status», «cómo vamos», «qué pasa con…», or a milestone closes.
Who fills it: Atena or the Orchestrator, from files and commands only; every line names its source.
Rules: the five screens always appear, in this order, even when one is empty. Screen 1 comes first because it is the only one the Owner must act on.
The % is two counts (gates, tickets) and its definition is printed every time. Never a blended or estimated number.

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
# Status · <product> · <YYYY-MM-DD HH:MM>

```text
▄█▀▀▀▀ ▀▀██▀▀ ██  ██ ██  ██ ██     ██  ██ ██  ██                   STATUS REPORT
██       ██   ██▀▀██ ██  ██ ██     ██▀▀██ ██  ██         <YYYY-MM-DD HH:MM zone>
▀█▄▄▄▄   ██   ██  ██ ▀█▄▄█▀ ██▄▄▄▄ ██  ██ ▀█▄▄█▀          base <branch> @ <sha7>
```

```text
┌─ 1 · NEEDS YOU ──────────────────────────────────────────────────────── 1/5 ─┐
│ [!] 1  <the decision, as a verb: approve, choose, accept, apply>             │
│        <options, or the one line the Owner answers with>                     │
│        <recommendation and why, in one line> · <what it blocks>              │
│        decide with: <path to its decision dossier>                           │
│ [!] 2  <next decision>                                                       │
│                                                                              │
│ [·] Not yours: <what is moving without the Owner, and where to see it>       │
│ <with nothing to decide, one line: none (<sources read>)>                    │
└─ next › 2 capabilities ──────────────────────────────────────────────────────┘
```

```text
┌─ 2 · CAPABILITIES ───────────────────────────────────────────────────── 2/5 ─┐
│ VALIDATED  PASS with evidence on a named SHA                  <n> of <N>     │
│ [✓] <gate or capability>           <sha> · <evidence file>                   │
│ BUILT, NOT YET VALIDATED  partial or in progress               <n> of <N>    │
│ [·] <gate or capability>           <what is missing, in a few words>         │
│ NOT YET  never run                                             <n> of <N>    │
│ [?] <gate or capability> · <gate or capability>                              │
└─ source <the gate file> · next › 3 % to close ───────────────────────────────┘
```

```text
┌─ 3 · % TO CLOSE ─────────────────────────────────────────────────────── 3/5 ─┐
│ DEFINITION  closed = <the counted condition: every gate PASS, every ticket   │
│             integrated>. Two counts, never blended.                          │
│                                                                              │
│ GATES     <n> of <N> PASS = <n/N> %                                          │
│   <one cell per gate: █ PASS  ▒ partial or in progress  ░ not run>           │
│ TICKETS   <n> of <N> integrated = <n/N> %                                    │
│   <one cell per ticket: █ integrated  ▒ approved  ░ draft>                   │
│                                                                              │
│ WHAT MOVES IT  <the two events that change a count>; nothing else            │
│ NEXT TO TURN   <the gate or ticket closest to turning, and the new count>    │
└─ source <gate file> · tickets/*.md#Status · next › 4 blocked ────────────────┘
```

```text
┌─ 4 · BLOCKED, AND WHO UNBLOCKS ──────────────────────────────────────── 4/5 ─┐
│ [✗] <what is stopped> · <on which SHA, by which finding>                     │
│       <the finding in one or two lines> · <evidence file>                    │
│       unblocks: <one role or person> · <what they do next>                   │
│ [?] <what cannot be known yet>: unknown (<source that is missing>)           │
│       unblocks: <who produces it>                                            │
│ [!] <what waits on the Owner> · you, screen 1                                │
│ <with nothing blocked: none (<sources read>)>                                │
└─ next › 5 running now ───────────────────────────────────────────────────────┘
```

```text
┌─ 5 · RUNNING NOW ────────────────────────────────────────────────────── 5/5 ─┐
│ [·] <agent> · <role, provider, attempt> · <state> · <run record source>      │
│ [?] <agent or front with no record>: unknown (<source>)                      │
│ [·] <n> worktrees · <last commit, time, branch>                              │
│ [·] RAM <free> of <total> free · <source>                                    │
│                                                                              │
│ <then paste one Mission Control frame: cthulhu --view map --once>            │
└─ source orq2 panel --json · git log · back to 1 needs you ───────────────────┘
```
