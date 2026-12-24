---
id: atd_health_snapshot_schema
human_name: "ATD Health Snapshot Schema"
type: ENTITY
layer: IMPLEMENTATION
version: 1.0
status: STABLE
priority: 3
tags: [schema, json, trace]
parents:
  - [[service_atd_trace]]
dependents: []
---

# ATD Health Snapshot Schema

## INTENT
Define the formal JSON structure of the health snapshot produced by the `atd trace` command.

## THE RULE / LOGIC
The output must be a JSON object with the following structure:
- `target_id`: String (ID of the traced atom)
- `layer`: Enum (BUSINESS, ARCHITECTURE, IMPLEMENTATION, etc.)
- `health_summary`:
  - `ancestry_complete`: Boolean. True when every ancestor's status is `DRAFT`, `REVIEW` or `STABLE` and every parent met, at any level up to the configured maximum depth, names an atom. A `DEPRECATED` or unknown status, or a parent that doesn't exist, makes it false. A parent that can't be checked, such as one in a listed project that isn't on this machine, doesn't count. An atom without parents is complete
  - `has_business_origin`: Boolean
  - `implementation_rate`: Number (0.0 to 1.0)
  - `test_coverage_rate`: Number (0.0 to 1.0)
- `metrics`:
  - `total_dependents`: Integer
  - `implemented_dependents`: Integer
  - `total_code_files`: Integer
  - `total_tests`: Integer
- `graph_slice`:
  - `parents`: List of Strings (every ancestor met)
  - `dependents`: List of Strings (every dependent met)
  - `code_links`: List of Strings (source file paths of the atom and its dependents)
  - `test_links`: List of Strings (test file paths of the atom and its dependents)
- `context`: Object. For each atom met, the traced one included, by id: `id`, `human_name`, `type`, `layer`, `intent`, `logic`, `file_path`
- `warnings`: List of Strings

## TECHNICAL INTERFACE
- **Source Module**: `atd/pkg/exploration`
- **Output Format**: JSON

## EXPECTATION
The `atd trace` command produces valid JSON that adheres strictly to this schema for any target atom.
