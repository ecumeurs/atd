---
id: rule_atd_check_strict_is_opt_in
status: DRAFT
human_name: Check Fails On Coverage Gaps Only When Asked
type: RULE
layer: ARCHITECTURE
version: 1.0
priority: 5
tags: [atd, check, strict, exit-status]
dependents: []
parents:
  - [[module_atd_cli]]
---

# Check Fails On Coverage Gaps Only When Asked

## INTENT
Let a pipeline demand full coverage of the atoms a change touches, without making every exploratory `atd check` fail.

## THE RULE / LOGIC
- Without `--strict`, an atom in scope that has no implementation link or no test link is shown in the report and does not change the exit status.
- With `--strict`, `atd check` exits with status 2 when at least one atom in scope that can be linked from code lacks an implementation link or lacks a test link, and names those atoms.
- Atoms whose type is never linked from code, and `DEPRECATED` atoms, never count as gaps.

## TECHNICAL INTERFACE
- **Command:** `atd check --strict` (with any scope).
- **Code Tag:** `@spec-link [[rule_atd_check_strict_is_opt_in]]`

## EXPECTATION
- With one atom in scope that has an implementation but no test, `atd check --since <base>` exits 0 and `atd check --since <base> --strict` exits 2.
