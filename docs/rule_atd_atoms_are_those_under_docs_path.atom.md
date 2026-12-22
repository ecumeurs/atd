---
id: rule_atd_atoms_are_those_under_docs_path
status: DRAFT
type: RULE
layer: BUSINESS
version: 1.0
priority: 5
human_name: Which Atoms Count
dependents: []
parents:
  - [[requirement_atd_traceability]]
---

# Which Atoms Count

## INTENT
Make every command count the same atoms, so that a fixture or a stray copy can never stand in for a real atom.

## THE RULE / LOGIC
(Not built: today commands take different sets, from the docs path alone to the whole tree.)

A project's atoms are the `*.atom.md` files under its docs path, at any depth, for every command. An atom file elsewhere, such as a test fixture, belongs to nobody: it is not counted, cannot hide a real atom and cannot satisfy a tag.

## TECHNICAL INTERFACE
Every command that reads atoms.

## EXPECTATION
- With a copy of an atom in a fixture directory outside the docs path, `stats`, `lint`, `check --full` and `query` report the same count, and it does not include the copy.
