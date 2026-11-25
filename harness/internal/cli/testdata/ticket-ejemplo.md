# Ticket 01 · Filter listings by maximum price

## Type and value
Type: feature
Value: a buyer sees only the homes they can afford, so they stop scrolling past listings above their budget (today 7 of 10 listings on the first page are above the median budget).

## Functional requirements
- FR1: the listings page has a "max price" field; entering 250000 shows only listings priced at 250000 or less.
- FR2: an empty field shows every listing, as today.
- FR3: the filter survives a page reload (it lives in the URL query string).

## Non-functional requirements
- NFR1 (performance): the filtered page renders in under 300 ms with 5,000 listings on the dev machine.
- NFR2 (accessibility): the field has a label and works with the keyboard only.

## Implementation criteria
- Filter in the existing SQL query, not in the browser.
- Red acceptance test first: `tests/acceptance/max_price.spec.ts` with three listings at 200000, 250000 and 300000.
- No new dependency.

## Flow
1. Buyer opens /listings.
2. Buyer types 250000 in "max price" and presses Enter.
3. The URL becomes /listings?max=250000; the server runs the query with `price <= 250000`.
4. The page shows the two matching listings.

## C4
- Context: buyer → Real State web app.
- Container: web app (Next.js) → listings API → Postgres `listings` table (src/db/schema.ts:12).
- Component: `ListingsPage` reads `max` from the query string and passes it to `getListings(max)` (src/api/listings.ts:40).

## Trade-offs
| Option | For | Against | Decision |
|---|---|---|---|
| Filter in SQL | fast, one source of truth | touches the API | chosen |
| Filter in the browser | no API change | loads every listing | rejected |

## ADR
Status: accepted
Context: buyers cannot narrow listings by budget; the API already filters by city.
Decision: add an optional `max` query parameter to the listings API and filter in SQL.
Consequences: the API grows one parameter; an index on `price` may be needed past 50,000 rows.

## Out of scope
Minimum price, currency conversion, saved searches.

## Acceptance criterion
Given listings priced 200000, 250000 and 300000, when the buyer sets max price 250000, then exactly the first two are shown and the URL carries `max=250000`.

## Ceremony
slice: two layers change (API and page) and an accessibility requirement exists, so it fails fix criterion 3 (three files or fewer).

## Greenfield or brownfield
brownfield: package.json, src/api/listings.ts and docs/CONTEXT.md exist.

## Models per role
- plan: fable · plans only
- build: opus · builds every slice
- scout: haiku · cheap, read-only
- review: grok · read-only reviewer

## Status
approved
Approved by: Owner, 2026-11-24
