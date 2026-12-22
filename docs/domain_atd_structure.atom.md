---
id: domain_atd_structure
human_name: "ATD File Structure"
type: DOMAIN
version: 1.0
status: DRAFT
priority: 5
tags: [atd, structure, format, yaml]
parents:
  - [[domain_atd_philosophy]]
dependents:
  - [[domain_atd_type_architectural]]
  - [[domain_atd_type_interface]]
  - [[domain_atd_type_logic]]
  - [[domain_atd_type_ops_req]]
  - [[domain_atd_usage_protocol]]
  - [[rule_atd_atom_self_sufficiency]]
  - [[rule_atd_business_atoms_not_code_linked]]
  - [[rule_atd_e2e_tests_link_any_type]]
  - [[rule_atd_governance_graph_isolation]]
  - [[rule_atd_naming_convention]]
  - [[rule_atd_tags_in_declaration_less_files]]
  - [[rule_atd_unknown_atom_tags_are_reported]]
  - [[rule_webui_health_classification]]
  - [[specification_atd_atom_retirement]]
  - [[specification_atd_link_placement]]
layer: BUSINESS
---

# ATD File Structure

## INTENT
To define the mandatory fields and sections of an Atomic Traceable Document (ATD) file, ensuring consistency for automated parsing and human readability.

## THE RULE / LOGIC
Every ATD must be a Markdown file with a strict YAML frontmatter and specific Markdown headers.

### 1. YAML Frontmatter
- `id`: Lowercase identifier starting with its type or an accepted short form (`mech_`, `req_`), the same as the file name `<id>.atom.md`.
- `human_name`: Readable title.
- `type`: Category (e.g., `MECHANIC`, `API`, `DOMAIN`, `RULE`).
- `layer`: Documentation hierarchy: `BUSINESS`, `ARCHITECTURE`, or `IMPLEMENTATION`. Named `layer` (not `domain`) to avoid collision with the `DOMAIN` type.
- `version`: Document version (e.g., `1.0`).
- `status`: `DRAFT`, `REVIEW`, `STABLE`, or `DEPRECATED` (retired; an optional `superseded_by` field names its replacement).
- `priority`: Importance, an integer from 1 (low) to 5 (highest), or `CORE`.
- `tags`: List of relevant keywords.
- `parents`: List of parent atom IDs in `[[id]]` format.
- `dependents`: List of dependent atom IDs in `[[id]]` format, written by `atd weave`.
- Optional: `superseded_by`, `description`, `bloating`, `heatmap`.

A parent or dependent may name another project's atom as `[[project:id]]`.

### 2. Mandatory Sections (Markdown H2)
- `## INTENT`: A single-sentence "Why?".
- `## THE RULE / LOGIC` (or `## LOGIC`): The core technical or functional specification.
- `## TECHNICAL INTERFACE`: Linking information (API endpoints, `@spec-link`, tests).
- `## EXPECTATION`: Traceable criteria for verification.

### 3. Granularity & Bloat Control
ATD enforces the "Minimum Atomic Scale" to prevent overly broad atoms:
- **The "One Rule" Rule:** If a section contains more than one state-changing rule, it must be split.
- **Intent Clarity:** If an intent requires "and" or "also", the granularity is too low.
- **By type:** Rules, mechanics, entities and UI atoms hold one rule each; user stories and interface atoms allow broader narrative.

## TECHNICAL INTERFACE
- **Code Tag:** `@spec-link [[domain_atd_structure]]`
- **Parser Logic:** `atd`'s atom parser and `Go` YAML unmarshalers.

## EXPECTATION
- Files must pass `atd lint` without errors.
- YAML header must be valid and contain all mandatory fields.
