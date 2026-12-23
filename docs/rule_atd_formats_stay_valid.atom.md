---
id: rule_atd_formats_stay_valid
status: DRAFT
layer: BUSINESS
priority: 5
dependents:
  - [[rule_atd_atom_overrides]]
type: RULE
version: 1.0
parents:
  - [[requirement_atd_traceability]]
human_name: The File Formats Stay Valid
---

# The File Formats Stay Valid

## INTENT
Keep every project's existing files usable as the tool changes.

## THE RULE / LOGIC
Every existing atom, tag, `.atd` and `.atd.workspace` stays valid. A new version may change what atd does with these files, not what they may contain.

A field or key that served a removed part is accepted, kept and does nothing. (Not built: the parts they served still exist and still read them.)

## TECHNICAL INTERFACE
Atom files, link tags, `.atd`, `.atd.workspace`.

## EXPECTATION
- On every existing project, a new version reports no file as malformed that the previous one accepted, apart from the new checks on an atom's id.
