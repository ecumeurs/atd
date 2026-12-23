---
id: user_story_atd_intent_keeper
status: DRAFT
layer: BUSINESS
priority: 4
parents:
  - [[requirement_atd_traceability]]
type: USER_STORY
version: 1.0
human_name: Keeping Atoms True
dependents:
  - [[module_atd_rename]]
---

# Keeping Atoms True

## INTENT
As the agent that keeps the atoms of a project, I want to keep them true to the code and prove it, so that the record can be relied on.

## THE RULE / LOGIC
- I learn which atoms a change could have made false without reading the whole project again.
- I correct one sentence of an atom without sending or damaging the rest.
- I rename, retire or re-parent an atom and nothing is left pointing at the old one. (Renaming is not built for every tag: today a rename misses tags in many files.)
- I can tell "nothing is wrong" from "nothing was checked".

I work in a shell with a limited context: long output is a cost, and I read exit statuses and last lines first.

## TECHNICAL INTERFACE
`atd check`, `atd update`, `atd weave`, `atd lint`.

## EXPECTATION
- A check with nothing to check is told apart from a check that passed by its exit status.
- After a rename, no tag or atom still names the old id.
