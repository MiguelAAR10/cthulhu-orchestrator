# Frontend and UX criteria

Read by Atena (references, design lab), the Planner (spec) and the Reviewer (change type `frontend`).

## When it applies
- The ticket names a screen, page, form, component or journey a person sees.
- The diff touches templates, components, styles or client code.
- Not for a CLI or an API with no rendered surface.

## Decisions to make, in this order
| # | Decision | Options | Criterion | Default and threshold | Not when |
|---|---|---|---|---|---|
| 1 | Data map, before any layout | map first · sketch first | One row per field the view shows or edits: source (`path:line` or endpoint), type, nullable, min/max length, cardinality (0, 1, n and the realistic n), update frequency, who may edit. The component follows the row: n > 50 needs pagination or virtualisation; nullable needs an unknown state | Map first, in the spec | The view shows only static text |
| 2 | Design lab | 3–5 variations · one design | Run it when a new screen or flow has an open UX decision and no existing pattern in the product covers it. Variations differ in layout, density or flow, not in colour | `design-lab` (it produces five); the Owner picks one or names what to combine | A fix, the design system already holds the pattern, or the ticket names a pattern to reuse: reuse it with `normalize` |
| 3 | Evaluating variations | ranked by evidence · by taste alone | Before the Owner sees them, run `critique` and `audit` on each and drop any with an accessibility or state blocker. Show the Owner the survivors with one trade-off line each | At most 3 shown | No design lab ran (decision 2's Not when) |
| 4 | Taste references | extract patterns · copy | From 3–6 references, extract layout, hierarchy, density, flow length and state handling, each with adopt, defer or reject. Assets, copy text and code are never taken | Same-category products first, galleries second | The ticket names a pattern to reuse: skip the gallery references |
| 5 | Design system and tokens | reuse · extend · create | Reuse existing tokens and components. Extend when a value recurs in ≥ 2 places. Create a minimal set (colour, space, type scale, radius) only when the product has none and ≥ 2 screens | Reuse; no raw colour or pixel literal in a component | A one-off prototype that is deleted: literals allowed |
| 6 | States | all five · happy path | Every data-bound view defines empty, loading, error, partial (some rows or fields failed) and unknown (null, stale, not yet computed). Each has copy and a next action | All five, listed in the spec | A view with no async data: empty and unknown only |
| 7 | Accessibility level | WCAG 2.2 AA · less | AA: text contrast ≥ 4.5:1, every action reachable and visible by keyboard, every input labelled, targets ≥ 24 px, motion respects reduced-motion | AA | — |
| 8 | Core Web Vitals budget | set · unset | At the 75th percentile: LCP ≤ 2.5 s, INP ≤ 200 ms, CLS ≤ 0.1; compressed JavaScript < 300 KB per route | These, written as NFRs | An internal tool on a known device: keep INP and CLS, relax LCP with the reason |
| 9 | Interaction latency | optimistic · pessimistic UI | Feedback within 100 ms of every input. Optimistic update when the write is reversible and its failure can be shown and undone. A skeleton when the wait exceeds 300 ms; progress text beyond 2 s | Pessimistic with immediate feedback | Money, deletion or anything irreversible: never optimistic |
| 10 | Viewport | mobile first · desktop first | The width where the primary user does the journey, from the ticket | The main journey works at 390 px and at desktop | — |

**Asked to the Owner:** which variation (decision 2), in product words. Never asked: tokens, breakpoints, budgets.

## References to gather
| Where | Extract |
|---|---|
| The API or schema behind the view (`path:line`) | the data map of decision 1, including real maxima from the data |
| The product's tokens, components and `DESIGN.md` when present | what exists to reuse; naming |
| 3–6 real products of the same category | patterns for the same job: flow steps, density, empty and error states |
| Dribbble, Pinterest, Mobbin | visual direction and current patterns, as a second source; Mobbin for real shipped flows |
| `docs/deliveries/NN/references.md` | where the above lands, each pattern with its verdict |
| `docs/PRODUCT.md` | users, tone, anti-references (`impeccable` requires it) |

## Skills to load
| Skill (`~/.agents/skills/…`) | For |
|---|---|
| `design-lab` | decision 2. Its interview questions are answered from the ticket; only the choice of variation goes to the Owner. It deletes its temporary files when it ends |
| `critique`, `audit` | decision 3: UX critique and a severity-rated audit, report only |
| `impeccable` | building or polishing the chosen variation; `frontend-design` is its preparation |
| `web-design-guidelines` | the review pass over UI files, findings as `file:line` |
| `accessibility` | decision 7 |
| `core-web-vitals`, `performance` | decision 8 |
| `extract`, `normalize` | decision 5: move repeated values into tokens; align to the system |
| `harden` | decision 6 and extreme inputs: long text, no data, many items, failures |
| `onboard`, `clarify` | empty-state and error copy |
| `principle-exhaust-the-design-space` | why decision 2 exists |

## Blocking conditions
| Id | Condition | Principle |
|---|---|---|
| FE1 | A shown field is missing from the data map (in the spec when present; otherwise the ticket contract), or the map's nullable, max or n is not handled | model the domain |
| FE2 | A data-bound view lacks one of its required states | experience first |
| FE3 | The main journey fails at 390 px, or by keyboard alone | accessibility (WCAG 2.2 AA) |
| FE4 | Contrast below 4.5:1 on body text, or an input without a label | accessibility (WCAG 2.2 AA) |
| FE5 | A raw colour or spacing literal in a component when tokens exist | single source of truth |
| FE6 | A budget of decision 8 is exceeded with no measurement and decision row | explain the number |
| FE7 | A reference's asset, text or code appears in the product | references are read for patterns |
| FE8 | An optimistic update on an irreversible action | make operations idempotent |

## Test or evidence that proves it
- The data map is a table in `delivery-spec.md` when present; otherwise in the ticket contract; a test renders the view with the null, empty, n = max and failed-request fixtures of each row.
- A browser run at 390 px and desktop, with screenshots of every state, in the verification receipt. Run `orq2 doctor --ram` before any browser.
- A keyboard-only walk of the acceptance journey, recorded in the receipt.
- The `audit` report on the PR head, with no accessibility blocker open.
- A tokens guard: a test that fails on a raw colour literal in component files, with one sample that must fail.
- Lighthouse or field numbers for LCP, INP and CLS with the run count, against decision 8.
