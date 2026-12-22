---
id: rule_atd_e2e_tests_link_any_type
status: DRAFT
tags: [atd, links, e2e, tests]
parents:
  - [[domain_atd_structure]]
dependents: []
layer: ARCHITECTURE
version: 1.0
human_name: End-To-End Tests Link Any Atom Type
type: RULE
priority: 5
---

# End-To-End Tests Link Any Atom Type

## INTENT
Let end-to-end tests carry the link to requirement-level atoms, since an end-to-end test is the one place where a user story is exercised as a whole.

## THE RULE / LOGIC
- A file is an end-to-end test when its path matches one of the `e2e_paths` patterns of the project configuration, or, by default, when it sits under a directory named `e2e`, `end-to-end`, `end_to_end`, `endtoend`, `playwright` or `cypress`, when its name contains `.e2e.` or ends in `.cy.ts` or `.cy.js`, or when it is a test file (by its name or directory) whose text imports `@playwright/test` or `cypress` or calls `cy.visit(`.
- In an end-to-end test file a `@test-link` may name an atom of any type, including `REQUIREMENT`, `USER_STORY`, `VISION` and `CONTRACT`.
- The tag goes on each `test(...)` (or `it(...)`) it is about.
- A file that holds exactly one test may keep its tags in the comment at the top of the file: they are read as belonging to that single test, not as file-wide.
- The single-test exception applies to end-to-end files only.

## TECHNICAL INTERFACE
- **Configuration:** `e2e_paths` (list of glob patterns) in the project's `.atd` file.
- **Package:** `pkg/links` — `FileScan.IsE2E`; a top tag in a single-test file has `How` = `sole-test`.
- **Code Tag:** `@spec-link [[rule_atd_e2e_tests_link_any_type]]`

## EXPECTATION
- In `e2e/login.spec.ts` with one `test('logs in', ...)`, a `@test-link` to a `USER_STORY` atom in the top comment is attached to the test `logs in` and is not a link problem.
- With two tests in the file, the same top tag is file-wide and reported as such.
- The same tag in a unit test file is reported as `type-not-linkable`.
