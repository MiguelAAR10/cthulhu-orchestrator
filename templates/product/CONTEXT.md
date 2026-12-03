<!--
Path: CONTEXT.md at the repo root. When: created at discovery, before «aprobado», as soon as the first
domain term is resolved, each term after the Owner's OK; updated the moment a term is sharpened (see
~/.agents/skills/domain-modeling). Every spec, plan, test name and UI text uses these words.
Who fills it: Atena, at discovery and in each delivery's doc diff (the builder commits it as the last
commit of the deliverable's last PR; a spec that adds or renames a term
names it in its "Changes" line); reviewers flag code or copy that uses an "avoid" word.
Rules: a glossary and nothing else. No implementation details, no general programming concepts.
One or two sentences per term. Define what it IS, not what it does. Pick one word; list the others.
-->
# <Product name>

<One or two sentences: what this context is and why it exists.>

## Language

### <Cluster, e.g. Work>

**<Term>**:
<What it is, in one or two sentences.>
_Not to be confused with_: <nearby term and the difference, e.g. "Task: a Feature is what the Owner accepts; a Task is what gets assigned">
_Avoid_: <synonyms nobody should use>

**<Term>**:
<Meaning.>
_Not to be confused with_: <term>
_Avoid_: <words>

### <Cluster, e.g. People and agents>

**<Term>**:
<Meaning.>
_Not to be confused with_: <term>
_Avoid_: <words>

### <Cluster, e.g. State and evidence>

**<Term>**:
<Meaning. If it is computed, say "computed; nobody sets it".>
_Not to be confused with_: <term>
_Avoid_: <words>

## Relationships
- A **<Term>** has one or more **<Term>**.
- A **<Term>** belongs to exactly one **<Term>**.

## Example dialogue
> **Owner:** "<a sentence using the terms the way the Owner talks>"
> **Builder:** "<the same idea, using the canonical terms>"

## Flagged ambiguities
- "<word>" was used for both **<A>** and **<B>**; resolved: <which is which> (<date>).

## Names in other systems
| Here | In the reference or external tool | Note |
|---|---|---|
| <Term> | <their word> | <why we do not use theirs> |
