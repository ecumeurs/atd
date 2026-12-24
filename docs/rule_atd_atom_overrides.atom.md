---
id: rule_atd_atom_overrides
human_name: "ATD Atom Metadata Overrides"
type: RULE
layer: ARCHITECTURE
version: 1.0
status: DRAFT
priority: 5
tags: [core, audit, heatmap]
parents:
  - [[rule_atd_formats_stay_valid]]
dependents: []
bloating: on
heatmap: all
---

# ATD Atom Metadata Overrides

## INTENT
Keep atoms that carry the per-atom override fields `bloating` and `heatmap` valid.

## THE RULE / LOGIC
An atom may hold `bloating: on|off` and `heatmap: all|no_dep|no_code|none` in its frontmatter. Both are accepted and kept, and do nothing.

## TECHNICAL INTERFACE (The Bridge)
- **Code Tag:** `@spec-link [[rule_atd_atom_overrides]]`
- **Related Files:** `atd/pkg/atom/parse.go`

## EXPECTATION
1. `atd lint` reports nothing against an atom for holding either field.
2. An atom read and written back keeps both values.
