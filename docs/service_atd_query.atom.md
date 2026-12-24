---
id: service_atd_query
human_name: "ATD Query"
type: SERVICE
version: 1.0
status: DRAFT
priority: 5
tags: [atd, cli, query, frontmatter]
parents:
  - [[module_atd_cli]]
dependents: []
layer: IMPLEMENTATION
---

# ATD Query

## INTENT
To search ATD atoms by frontmatter field values, enabling quick filtering by id, type, status, priority, or tags.

## THE RULE / LOGIC
- **Search Capability**: Extracts YAML frontmatter from each `.atom.md` file and matches the specified field against the search term (case-insensitive substring or regex).
- **Deprecated Atoms**: Atoms whose `status` is `DEPRECATED` are left out of the results unless the searched field is `status` or `id`, so `--field status --search DEPRECATED` lists them.
- **Unknown Field**: a field the command does not know fails with status 1 and lists the fields it knows: `id`, `name` (or `human_name`), `status`, `layer`, `type`, `tags`. With no field, the id, the name and the tags are searched.
- **Paths Only Mode**: If `--paths-only` or `-P` is provided, the command returns only a JSON array of strings (the absolute file paths) instead of full atom objects.

## TECHNICAL INTERFACE (The Bridge)
- **Command:** `atd query [--field <field_name>] --search <term> [--paths-only|-P]`
- **LLM Task:** None (deterministic)
- **Code Tag:** `@spec-link [[service_atd_query]]`
