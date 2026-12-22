---
id: rule_atd_check_empty_scope_is_not_a_pass
status: DRAFT
human_name: An Empty Check Is Not A Pass
layer: ARCHITECTURE
version: 1.0
priority: 5
tags: [atd, check, exit-status]
parents:
  - [[module_atd_cli]]
dependents: []
type: RULE
---

# An Empty Check Is Not A Pass

## INTENT
Prevent a check that looked at nothing from being read as a check that found nothing wrong, by a person or by a script.

## THE RULE / LOGIC
- When the scope of `atd check` holds no changed file, or holds changed files but no atom, the command prints `NOTHING CHECKED` with the reason and exits with status 3.
- Exit statuses of `atd check`: 0 — atoms were checked and nothing fails; 1 — the command could not run (bad flag, not a repository, unknown base); 2 — the check ran and fails (a new link problem, or a gap under `--strict`); 3 — nothing was checked.
- `--full`, `--atom` and `--file` follow the same rule: a project without atoms, or a file that carries no tag, gives status 3.

## TECHNICAL INTERFACE
- **Command:** `atd check`.
- **Code Tag:** `@spec-link [[rule_atd_check_empty_scope_is_not_a_pass]]`

## EXPECTATION
- `atd check` in a clean working tree prints `NOTHING CHECKED` and exits 3.
- `atd check --since HEAD` right after a commit exits 3.
