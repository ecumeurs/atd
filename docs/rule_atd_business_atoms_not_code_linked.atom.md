---
id: rule_atd_business_atoms_not_code_linked
status: DRAFT
type: RULE
version: 1.0
tags: [atd, links, types]
human_name: Requirement-Level Atoms Are Not Linked From Code
layer: ARCHITECTURE
priority: 5
parents:
  - [[domain_atd_structure]]
dependents: []
---

# Requirement-Level Atoms Are Not Linked From Code

## INTENT
Keep `REQUIREMENT`, `USER_STORY`, `VISION` and `CONTRACT` atoms out of code and unit-test tags: they state what is wanted, and no single declaration implements one.

## THE RULE / LOGIC
- An atom of type `REQUIREMENT`, `USER_STORY` (and its synonyms `USECASE`, `WORKFLOW`), `VISION` or `CONTRACT` is never linked from code or from a unit test.
- Such an atom is therefore never reported as missing an implementation or missing tests: its coverage status is `N/A`, and it is not counted as an orphan.
- A tag that links one from code or from a unit test is reported as a link problem with code `type-not-linkable`.
- Atoms of every other type, including a `RULE` in the business layer, are linked from the code that enforces them.
- End-to-end tests are the exception: they may link an atom of any type.

## TECHNICAL INTERFACE
- **Function:** `atom.IsCodeLinkable(type)`.
- **Seen in:** `atd check` (status `N/A`, summary line "not linked from code by type"), `atd links --problems`, `atd lint` (warning count), `atd links add` (refusal).
- **Code Tag:** `@spec-link [[rule_atd_business_atoms_not_code_linked]]`

## EXPECTATION
- `atd check --full` on a project with a `REQUIREMENT` atom that no code links shows it with status `N/A`, and `--strict` does not fail because of it.
- `atd links add <requirement id> src/x.go:Foo` is refused.
- An existing tag naming a `USER_STORY` atom in a Go source file is listed by `atd links --problems` as `type-not-linkable`.
