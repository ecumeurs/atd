---
id: service_atd_map
status: DRAFT
layer: ARCHITECTURE
version: 1.0
parents:
  - [[requirement_atd_model_commands]]
human_name: ATD Map
dependents: []
type: SERVICE
priority: 4
---

# ATD Map

## INTENT
Show a source file against the atoms: which it relates to, whether it carries one out, or what a new one could say.

## THE RULE / LOGIC
- `atd map --file <file>` suggests which atoms the file relates to.
- `atd map --atom <id> --file <file>` judges one atom against the file and returns a confidence and the mismatches.
- `atd map --new --file <file>` drafts an atom for it.
- It only prints: it writes no atom and no tag.
- A path is taken relative to the project root.

## TECHNICAL INTERFACE
`atd map --file <file> [--atom <id>] [--new] [--docs <dir>]`; `runMap` in `atd/cmd/atd/cmd/map.go`.

## EXPECTATION
- With a model reachable, `map --atom` returns a confidence and a list of mismatches, and no file of the project changes.
