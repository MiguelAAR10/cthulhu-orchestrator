<!--
Path: docs/PRODUCT.md. When: drafted at discovery (§1, §2, §4 at least), before the project ticket's
«aprobado», and read back with it; then kept alive: every delivery spec that changes the product says
"Changes §X of docs/PRODUCT.md", and Atena's doc diff edits this file as the last commit of the
deliverable's last PR, written by its builder; only a change found after integration is Atena's own
docs commit.
Who fills it: Atena drafts from the Owner's words and the evidence; the Owner decides; nobody else edits
§4 (discarded) or §6 (principles) without an Owner decision. If a page disagrees with this file, this file wins.
-->
# Product: <name>

- **Status:** <draft|accepted> · last changed <YYYY-MM-DD> by <delivery or decision>
- **Sibling docs:** `CONTEXT.md` (repo root); `docs/ARCHITECTURE.md`, `docs/CONSTRAINTS.md`, `docs/BACKLOG.md`, `docs/adr/`; one folder per delivery in `docs/deliveries/NN/`

## 1. Problem and users
<The real problem in two or three sentences, from the user's side, not the solution.>

| Symptom | Evidence (path:line, quote with date, or metric) |
|---|---|
| <what hurts today> | <where it is proven> |

| User | What they do with the product | How often |
|---|---|---|
| <role, not a name> | <their job> | <daily, weekly...> |

## 2. Value and success test
- **Value:** <who gains what, measurable: "the Owner sees X in one view instead of asking Y">
- **Success test:** <an observable check with a threshold and a date, e.g. "after 2 weeks of use, 0 status questions asked in chat">
- **Stop rule:** <what result would make us stop or switch option §4>

## 3. Out of v1
- <capability>: <why it waits, and what would pull it in>

## 4. Discarded options, in order, with the reason
Newest last. Never delete a row: a discarded option keeps future agents from proposing it again.
1. <option> (<date>, decided by <Owner|ADR-NNNN>): <the reason it lost, one line>
2. <option> (<date>): <reason>

## 5. Evidence on hand
- <real data set, export or log, with its path and date>
- <what is missing: "no real usage metrics; every sample value must be marked as sample">

## 6. Principles
Numbered and stable. Reviews and specs cite them as P1, P2...
1. <a rule that decides trade-offs, e.g. "state is derived from where it already exists before asking a person">
2. <...>
3. <...>

## 7. Idea parking lot
Ideas that came up and are not in the backlog. Each has a date and what would make it worth doing.
- <date> · <idea> · <trigger that would promote it to BACKLOG>

## 8. Open decisions for the Owner
- <question with 2-3 options and Atena's recommendation> · blocks <slice or nothing>
