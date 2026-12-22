---
id: rule_atd_paths_any_spelling
status: DRAFT
human_name: A File Is The Same File However Its Path Is Written
layer: ARCHITECTURE
version: 1.0
priority: 5
dependents: []
type: RULE
tags: [atd, check, paths]
parents:
  - [[module_atd_cli]]
---

# A File Is The Same File However Its Path Is Written

## INTENT
Give the same answer for a file whether the caller writes its path relative to the current directory, with a leading `./`, or as an absolute path.

## THE RULE / LOGIC
- A path given to `--file` (and to `atd links`) is resolved against the current directory, symbolic links are followed, and the result is expressed relative to the project root before it is compared with the paths of tags.
- A path outside the project is an error that says so.
- The file may be a source file or a test file: for a test file the atoms are those of its `@test-link` tags.

## TECHNICAL INTERFACE
- **Function:** `coverage.ProjectRel(root, path)`.
- **Code Tag:** `@spec-link [[rule_atd_paths_any_spelling]]`

## EXPECTATION
- `atd check --file src/a.go`, `atd check --file ./src/a.go` and `atd check --file /abs/project/src/a.go` print the same atoms.
- `atd check --file src/a_test.go` lists the atoms that the tests of that file link.
