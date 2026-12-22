---
id: rule_atd_removed_links_are_in_scope
status: DRAFT
human_name: A Removed Link Puts Its Atom In Scope
version: 1.0
priority: 5
tags: [atd, check, scope, links]
parents:
  - [[module_atd_cli]]
dependents: []
type: RULE
layer: ARCHITECTURE
---

# A Removed Link Puts Its Atom In Scope

## INTENT
Make sure a change that takes away the code or the test behind an atom is seen by the check, since the code that would have brought the atom into scope is no longer there to do it.

## THE RULE / LOGIC
- For every changed file that existed before the change, `atd check` reads the file as it was at the start of the change and compares its link tags with the ones it has now.
- An atom that the file linked more often before than now has lost a link. This covers a tag that was deleted, a declaration that was deleted together with its tag, and a whole source or test file that was deleted.
- Each such atom is in scope. The report lists the removed links in their own section, naming the file, the kind of link, the atom, the declaration the tag was on, and whether the file was deleted.
- The atom appears in the coverage table with what it has left. If the removed link was its only implementation or its only test, its status is `NO_IMPL` or `NO_TESTS`, and with `--strict` the check exits with status 2.
- Without `--strict`, a removed link does not change the exit status.
- Renaming a tagged declaration, moving a tag within its file (for example from the header comment onto a declaration), or renaming the file removes nothing.
- A tag that named no atom, or whose atom is deleted by the same change, is not counted.
- The start of the change is the merge base for `--since <base>`, `HEAD` for `--staged` and for the default scope, and the first revision for `--diff A`, `--diff A..B` and `--diff A...B` (its merge base). For other `--diff` arguments the start cannot be told; the report then says that removed links were not looked for.

## TECHNICAL INTERFACE
- **Command:** `atd check --since <base>` (and `--staged`, `--diff`, the default scope).
- **Report section:** `Links removed by this change (N)`.
- **Function:** `changeScope.findRemoved` in `pkg/coverage`.
- **Code Tag:** `@spec-link [[rule_atd_removed_links_are_in_scope]]`

## EXPECTATION
- Deleting the only `@spec-link` of an atom and running `atd check --since <base>` lists the atom with status `NO_IMPL` and a line saying the link was removed; adding `--strict` exits 2.
- Deleting a test file brings every atom its `@test-link` tags named into scope.
- Renaming the tagged function reports no removed link.
