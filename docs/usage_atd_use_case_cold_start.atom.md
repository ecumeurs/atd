---
id: usage_atd_use_case_cold_start
human_name: "Use Case: Cold Start with ATD"
type: USAGE
version: 1.0
status: STABLE
priority: 5
tags: [atd, usecase, coldstart, legacy]
parents:
  - [[domain_atd_usage_protocol]]
dependents: []
layer: IMPLEMENTATION
---

# Use Case: Cold Start with ATD

## INTENT
To illustrate how to bootstrap ATD in an existing, undocumented codebase.

## THE RULE / LOGIC
1. **Initialize**: Run `atd init` to create the `.atd` config, the `docs/` directory and the commit hook.
2. **Author**: Write atoms in `docs/` for the source files that matter most. Where an Ollama server answers, `atd map --file <path> --new` drafts one to start from.
3. **Weave**: Run `atd weave` to fill in the `dependents` of the parents.
4. **Link**: Run `atd links add <atom_id> <file>:<declaration>` to tag the declarations the atoms describe.
5. **Verify**: Run `atd lint` and `atd check --full`.
6. **Index** (optional, needs an embedding model): Run `atd index --mode all` to build the semantic search database.

## TECHNICAL INTERFACE
- **Command:** `atd init`, `atd weave`, `atd links add`, `atd lint`, `atd check --full`, `atd index`.

## EXPECTATION
- A `docs/` directory populated with atoms.
- Source files containing `@spec-link` tags matching atom IDs.
- After indexing, `atd search --query` finds the atoms and code.
