---
id: service_atd_links_add
status: DRAFT
type: SERVICE
version: 1.0
parents:
  - [[module_atd_cli]]
dependents: []
human_name: ATD Links Add
layer: ARCHITECTURE
priority: 5
tags: [atd, cli, links, write]
---

# ATD Links Add

## INTENT
Write a link tag on the declaration it is about, in the comment syntax of the file's language, and refuse to write one that would be wrong.

## THE RULE / LOGIC
- `atd links add <atom id> <file>:<declaration>` inserts `@spec-link` followed by the bracketed id as a comment directly above the named declaration, below any existing comment of that declaration, with the declaration's indentation.
- The target may be a declaration name (`Attack`, `(*Game).Attack`, `Game.Attack`, a test title) or a line number. Without a target the file must have exactly one declaration; otherwise the command lists the declarations and writes nothing.
- `--test` writes `@test-link` instead.
- An id typed with a redundant type prefix is accepted, and the tag holds the atom's own id.
- The comment marker is the language's own: `//` for Go, C, JavaScript and TypeScript, `#` for Python, shell, YAML and Dockerfiles, `--` for SQL, an HTML comment in a Vue template. A tag is never written above an interpreter line (`#!`).
- Refusals, each with nothing written: the atom does not exist (the closest existing id is suggested); the atom's type is never linked from code and the file is not an end-to-end test; a `@spec-link` is asked for in a test file; the target is not found or is ambiguous.
- After inserting, the file is scanned again and the write happens only if the tag reads back as attached to the target. Asking for a tag that is already there changes nothing.
- `atd update --spec-link <id> <file>[:<declaration>]` and the older `--spec-link <id>,<file>` form do the same.

## TECHNICAL INTERFACE
- **Command:** `atd links add <id> <file>[:<declaration|line>] [--test]`
- **Functions:** `links.Add`, `links.FindDecl`.
- **Code Tag:** `@spec-link [[service_atd_links_add]]`

## EXPECTATION
- Adding to `tools/run.py:main` writes `# @spec-link ...` directly above `def main():` and leaves the first line `#!/usr/bin/env python3` in place.
- Adding an id that does not exist exits non-zero, suggests the nearest id, and leaves the file unchanged.
