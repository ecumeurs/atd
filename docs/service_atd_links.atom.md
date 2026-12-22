---
id: service_atd_links
status: DRAFT
type: SERVICE
version: 1.0
parents:
  - [[module_atd_cli]]
dependents: []
human_name: ATD Links
layer: ARCHITECTURE
priority: 5
tags: [atd, cli, links]
---

# ATD Links

## INTENT
Show, for a project, a directory, a file or an atom, each link tag together with the declaration it belongs to, and list the tags that are wrong or misplaced.

## THE RULE / LOGIC
- `atd links` — a summary: number of tags, how many are on a declaration, on a block or line, file-wide, and unreadable; then the count of each kind of problem.
- `atd links <file|dir>...` — every tag under those paths with its line, kind, atom id and what it is attached to (declaration name and line range, or `FILE-WIDE`).
- `atd links --atom <id>` — every place that links the atom.
- `atd links --problems` — every tag that names no atom, is file-wide, links a requirement-level atom outside an end-to-end test, or sits in a file that could not be read; exits 2 when there is at least one.
- `atd links --staged` — only the problems on lines staged for commit; exits 2 when there is at least one.
- `atd links --untagged <file|dir>` — the declarations no tag covers.
- `--json` prints the same data as JSON.
- Deterministic: no model, no network.

## TECHNICAL INTERFACE
- **Command:** `atd links [paths] [--atom <id>] [--problems] [--staged] [--untagged] [--json]`
- **Subcommands:** `atd links add`, `atd links move`.
- **Code Tag:** `@spec-link [[service_atd_links]]`

## EXPECTATION
- `atd links src/combat.go` prints one line per tag naming the function it is attached to.
- `atd links --problems` on a project with a file-wide tag exits 2 and prints the tag with the reason.
