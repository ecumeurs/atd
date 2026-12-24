---
id: specification_atd_check_scope
status: DRAFT
human_name: Check Scope
type: SPECIFICATION
version: 1.0
priority: 5
parents:
  - [[module_atd_cli]]
dependents: []
layer: ARCHITECTURE
tags: [atd, check, scope, git]
---

# Check Scope

## INTENT
Define what `atd check` looks at for each way of asking, so that one command answers "what does the work done since this point touch".

## THE RULE / LOGIC
A scope is a set of changed files, each with the line ranges that changed.

- `--since <base>` — everything that differs between the merge base of `<base>` and `HEAD`, and the working tree: committed changes, staged changes, unstaged changes, and untracked files that are not ignored. Test files are included. A renamed file is followed.
- `--staged` — what is staged for commit.
- no scope flag — the working tree against `HEAD` (staged, unstaged and untracked).
- `--diff <args>` — exactly the diff that `git diff <args>` describes.
- `--file <path>` — one whole file; `--atom <id>` — one atom; `--full` — every atom.

An untracked or newly added file is changed in whole. A deleted file is in the scope by name only.

An atom is in scope when:

1. its own atom file is in the scope;
2. a tag naming it belongs to a declaration, block or line whose range overlaps a changed line range;
3. a file-wide tag naming it is in a changed file (a file-wide tag covers the whole file);
4. the change removed a link to it: a tag, a tagged declaration, or a whole file that linked it is gone. (Not built for a deleted file under a dot-directory, `vendor`, `node_modules`, `dist` or `build`: the link it held is not reported.)

With `--whole-files`, every tag of a changed file brings its atom into scope regardless of line ranges.

The report starts by saying what was looked at: the scope in words, the base it resolved to, and the number of source, test, atom and other files. A file of a project nested in this one counts as an other file. It ends with the atoms in scope and the counts with and without implementation and tests.

## TECHNICAL INTERFACE
- **Package:** `pkg/coverage` — `SinceScope`, `StagedScope`, `DiffArgsScope`, `Scope.Describe`, `ChangedFile.Touches`.
- **Code Tag:** `@spec-link [[specification_atd_check_scope]]`

## EXPECTATION
- After one commit, one staged edit, one unstaged edit and one new untracked file since a tag `v1`, `atd check --since v1` lists the atoms tagged on the declarations touched by all four, and its header counts four changed files.
- Editing only function `A` in a file where `A` and `B` carry different atoms brings only `A`'s atom into scope; `--whole-files` brings both.
