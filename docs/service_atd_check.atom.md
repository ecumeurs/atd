---
id: service_atd_check
human_name: ATD Check
type: SERVICE
version: 1.0
status: DRAFT
priority: 5
tags: [atd, cli, check, coverage]
parents:
  - [[module_atd_cli]]
dependents: []
layer: ARCHITECTURE
---

# ATD Check

## INTENT
To report, for the atoms a piece of work touches, which have code that implements them and tests that verify them, and to say exactly what was looked at.

## THE RULE / LOGIC
- For each atom in scope, lists its implementation links (`@spec-link` tags outside test files) and its test links (`@test-link` tags), and gives it a status: `OK` (both), `NO_TESTS`, `NO_IMPL` (neither or tests only), `N/A` (a type that code never links), `DEPRECATED`.
- The scope is chosen by flag: `--since <base>` (everything changed since a base: committed, staged, unstaged, untracked), `--staged`, `--diff <git diff args>`, `--file <path>`, `--atom <id>`, `--full` (every atom); with none of them, the working tree against `HEAD`.
- The report begins with what was looked at (the scope in words, the base, the number of changed source, test, atom and other files) and ends with a summary of counts.
- After the table it explains why each atom is in scope (which changed declaration carries its tag) and lists the link problems the change adds.
- `--untagged` lists the changed declarations that no tag covers. `--whole-files` widens the scope from changed declarations to every tag of the changed files.
- `--strict` makes missing implementation or tests a failure. `--semantic` additionally asks the configured model whether each implementation complies with its atom (decided, not built: this option is removed, and no check uses a model). `--out <file>` writes the report to a file.
- Exit status: 0 checked and nothing fails; 1 the command could not run; 2 the check fails; 3 nothing was checked.
- Without `--semantic` the command is deterministic and uses no model and no network.

## TECHNICAL INTERFACE (The Bridge)
- **Command:** `atd check [--since <base> | --staged | --diff <args> | --file <path> | --atom <id> | --full] [--strict] [--whole-files] [--untagged] [--semantic] [--out <file>] [--docs <dir>]`
- **Package:** `pkg/coverage` — `Run(Options) Result`.
- **Code Tag:** `@spec-link [[service_atd_check]]`

## EXPECTATION
- `atd check --full` on a project lists every atom with its status and exits 0.
- `atd check --since <base>` names the base and the number of changed files before the table.
- `atd check --atom <id>` shows the files and lines that link the atom.
