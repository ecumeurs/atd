---
id: requirement_atd_workspaces
status: DRAFT
human_name: Workspaces Of Related Projects
layer: BUSINESS
version: 1.0
priority: 4
parents:
  - [[requirement_atd_traceability]]
dependents:
  - [[module_atd_projects]]
type: REQUIREMENT
---

# Workspaces Of Related Projects

## INTENT
Let related projects, usually in their own repositories, name each other's atoms without being confused with one another.

## THE RULE / LOGIC
- A workspace is a set of projects, each with its own atoms, that may name each other's atoms.
- A project is added, listed and named through the `atd workspace` commands.
- (Not built) A project gives the same results alone, listed in a workspace, and unlisted beneath a workspace file. Listing a project changes no result of the others, except that their references to it are now checked. Two projects may share any number of atom ids.
- (Not built) A command run in one project writes only in that project, unless the whole workspace is asked for.

## TECHNICAL INTERFACE
`atd workspace init|add|list`, `.atd.workspace`, the `--workspace` and `-p` flags.

## EXPECTATION
- Two projects that share ids, listed together in either order, each give the results they give alone.
