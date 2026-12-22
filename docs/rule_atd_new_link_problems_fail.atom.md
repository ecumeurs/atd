---
id: rule_atd_new_link_problems_fail
status: DRAFT
layer: ARCHITECTURE
version: 1.0
priority: 5
dependents: []
tags: [atd, links, check, hook]
parents:
  - [[module_atd_cli]]
human_name: A Change May Not Add A Bad Tag
type: RULE
---

# A Change May Not Add A Bad Tag

## INTENT
Stop new misplaced or wrong tags at the moment they are written, without making the thousands of file-wide tags that projects already carry block anyone.

## THE RULE / LOGIC
- A link problem is a tag that names no atom (`unknown-atom`), is attached to no declaration (`file-wide`), or links a requirement-level atom outside an end-to-end test (`type-not-linkable`).
- A problem is **new** when the tag's line is among the lines the change adds or modifies. A problem on a line the change did not touch is **old**.
- `atd check` over a change (`--since`, `--staged`, the default working-tree scope) exits with status 2 when the change has at least one new problem, and lists them. Old problems in the changed files are counted in a note and do not change the exit status.
- `atd links --staged` applies the same test to the staged lines only and exits 2 when there is a new problem; the pre-commit hook installed by `atd init` runs it and aborts the commit.
- A tag in a file whose structure could not be read is never treated as a new problem: the tool does not block on what it could not determine.

## TECHNICAL INTERFACE
- **Commands:** `atd check [--since <base> | --staged]`, `atd links --staged`.
- **Exit status:** 2.
- **Code Tag:** `@spec-link [[rule_atd_new_link_problems_fail]]`

## EXPECTATION
- Staging a new file whose only tag is in the header comment makes `atd links --staged` exit 2.
- Editing a function in a file that already has a file-wide tag, without touching the tag, exits 0.
- Moving the tag onto the function and staging again exits 0.
