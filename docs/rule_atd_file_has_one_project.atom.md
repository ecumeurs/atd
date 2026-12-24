---
id: rule_atd_file_has_one_project
status: DRAFT
layer: ARCHITECTURE
version: 1.0
priority: 5
parents:
  - [[module_atd_projects]]
human_name: A File Has One Project
dependents: []
type: RULE
---

# A File Has One Project

## INTENT
Make sure no file is counted, or rewritten, by two projects, since the same plain id means a different atom in each.

## THE RULE / LOGIC
Each file belongs to exactly one project: the nearest one above it that has its own `.atd` or is listed in the workspace file. A directory below a project's root that is itself a project is not part of the outer one, whether listed or not: its files and atoms are not counted there.

## TECHNICAL INTERFACE
The list of a project's files, used by every command that reads or writes files.

## EXPECTATION
- A project with an `.atd` inside another, unlisted, changes none of the outer one's results, and a rename in the outer one leaves its files alone. (Not built for the rename: it still rewrites the tags in a project inside the outer one.)
