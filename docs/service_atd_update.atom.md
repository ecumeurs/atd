---
id: service_atd_update
human_name: "ATD Update"
type: MECHANIC
version: 1.0
status: DRAFT
priority: 5
tags: [atd, cli, update, frontmatter]
parents:
  - [[module_atd_cli]]
dependents: []
layer: IMPLEMENTATION
---

# ATD Update

## INTENT
To be the one writer of ATD atom files: it sets YAML frontmatter fields, replaces whole body sections, and replaces exact passages inside the body.

## THE RULE / LOGIC
Reads an atom file (or multiple atom files matched via `--filter`), applies field-level updates to the YAML frontmatter (`-set key=value`), replaces body sections (`--intent`, `--logic`, `--interface`, `--expectation`; the value `-` reads the text from standard input), and optionally propagates status changes to linked atoms. Passing a section flag with an empty text is an error and writes nothing. A section text that holds a line starting with one of the four section headings is refused, because written as given it would open a second section of that name. Exact passages of the body are replaced with `--replace`/`--with` pairs or an `--edit` script; each must occur exactly once or nothing is written. A `STABLE` atom of the business layer is changed only with `--force`. Every successful call prints the id and file of the atom it wrote. `--set` takes several fields separated by commas. (Not built: a comma inside brackets belongs to the value, so `tags=[a, b]` is kept whole; today it is cut at the comma.) A new `id` renames the atom: it gets its type as prefix if it has none, the file is renamed to match and the references follow. A `status` value outside `DRAFT`, `REVIEW`, `STABLE`, `DEPRECATED` (case-insensitive) is refused. The `--spec-link <id> <file>:<declaration>` mode (also accepted as `<id>,<file>`) writes a `@spec-link` tag above the named declaration of a source file, in that language's comment syntax, without touching the atom; it refuses an id that does not exist.

## TECHNICAL INTERFACE (The Bridge)
- **Command:** `atd update [--file <atom.md> | --filter <query>] [--set key=value] [--intent <text>] [--logic <text>] [--interface <text>] [--expectation <text>] [--replace <old> --with <new>] [--edit <script|->] [--force] [--spec-link <id> <source_file>[:<declaration>]]`
- **LLM Task:** None (deterministic)
- **Code Tag:** `@spec-link [[service_atd_update]]`
