---
id: requirement_atd_editor_reading_aid
status: DRAFT
version: 1.0
priority: 4
parents:
  - [[requirement_atd_traceability]]
human_name: Reading Aid In The Editor
dependents: []
type: REQUIREMENT
layer: BUSINESS
---

# Reading Aid In The Editor

## INTENT
Let a person reading code or atoms in the editor see the intent behind them.

## THE RULE / LOGIC
- The VS Code extension is a reading aid that calls the command line. It starts in a folder holding `.atd` or `.atd.workspace`.
- In code, tags are links to their atom, and hovering an implementation tag shows the atom's intent and health.
- On an atom it shows implementation and test percentages, a rename action, a tree of parents and dependents and a graph of its neighbourhood.
- It can switch between the projects of a workspace.
- (Not built) It holds no rule of its own: which atom an id means and what a rename changes come from the command line.

## TECHNICAL INTERFACE
The extension under `extension/`.

## EXPECTATION
- Hovering a tag in code shows the intent of the atom it names.
