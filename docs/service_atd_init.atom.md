---
id: service_atd_init
human_name: "ATD Init Command"
type: MECHANIC
version: 1.0
status: DRAFT
priority: 5
tags: [atd, cli, init, bootstrap]
parents:
  - [[module_atd_cli]]
dependents: []
layer: IMPLEMENTATION
---

# ATD Init Command

## INTENT
Bootstrap a `.atd` configuration file in any project directory, enabling all other `atd` subcommands. The single required first step for any new or legacy project.

## THE RULE / LOGIC
- Accepts `--dir <path>` (default: CWD), `--docs <path>` (default `docs/`), `--model <name>` (default `llama3.2`), `--force` (overwrite)
- Refuses when the target directory already has a `.atd`, unless `--force` is set, which overwrites it. `--upgrade` keeps it and refreshes the hook and the missing starting atom
- Writes a starting atom for technical debt, which recommends no query the tool cannot answer
- Without a writable `.git/hooks`, as in a git worktree, it says the hook was skipped and still succeeds
- A pre-commit hook that atd did not write is kept beside the new one, as `pre-commit.saved`, then `.saved.1` and so on, and the output names that file. A saved hook is never overwritten. A hook atd wrote, known by its header line, is replaced
- After `init` or `--upgrade` the hook is executable, whatever its mode was
- Writes a complete `.atd` JSON config with: docs path, tiered provider chain (`remote → local`), model-to-task routing, and logging config. It holds no setting of a removed part
- Creates `--docs` directory if it does not exist
- Installs a git pre-commit hook. The hook first runs `atd links --staged` (when the installed `atd` has that flag) and aborts the commit if a staged line adds a tag that names no atom, is attached to no declaration, or links a requirement-level atom outside an end-to-end test; it then refuses a staged architecture or implementation atom that has no parent
- Deterministic: no LLM, no network calls
- It is a one-time bootstrap operation

## TECHNICAL INTERFACE (The Bridge)
- **Binary:** `atd/cmd/atd/cmd/init.go`
- **Usage:** `atd init [--dir PATH] [--docs PATH] [--model NAME] [--force] [--upgrade]`
- **Code Tag:** `@spec-link [[service_atd_init]]`

## EXPECTATION (For Testing)
- Running `atd init --dir /tmp/testproject` creates `/tmp/testproject/.atd` and `/tmp/testproject/docs/`
- Running again without `--force` or `--upgrade` returns an error
- Running with `--force` overwrites without error
