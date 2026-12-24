---
id: module_atd_projects
status: DRAFT
dependents:
  - [[rule_atd_file_has_one_project]]
  - [[rule_atd_project_own_settings]]
  - [[specification_atd_atom_reference]]
type: MODULE
layer: ARCHITECTURE
version: 1.0
parents:
  - [[requirement_atd_workspaces]]
priority: 5
human_name: Projects And Workspaces
---

# Projects And Workspaces

## INTENT
Give the question of which project something belongs to a single owner, so that every command works from the same projects, files, atoms and settings.

## THE RULE / LOGIC
- One component owns which project a file belongs to, which files and atoms a project has, each project's settings, and which atom a reference means. Every other part asks it and works nothing out again. (Not built: a rename still walks the files itself, and `atd check` decides with its own list which deleted files could have held a link.)
- It is present whether or not a workspace file exists: a project alone is a workspace of one, and no other part has a separate path for it.
- A project's root is the nearest directory upward that holds an `.atd` or is listed in the workspace file. With neither, it is the workspace root when a workspace file exists, else the current directory.
- A project's files are those under its root that git does not ignore, less other projects' and less those its own `gitignore_patterns` setting excludes. A git submodule is not part of the project around it. Outside a git repository, the directory is walked with the fallback exclusions.
- The workspace root is a project too and holds the files no other project does. If an entry lists it, that is its name; otherwise it is called `shared`.
- Another project's atoms are listed from its docs path alone, and asking git about another project is done with git's environment variables cleared.
- A project whose directory is not there counts as not read.
- `-p <name>` picks a listed project; nothing else about it is special.
- With `--workspace`, `stats` and `crawl` build one graph per project, each with its own settings, and add them up, each atom once. (Not built: both build one graph for the whole workspace, judge orphans by the current project's settings and keep one of two atoms that share an id.)

## TECHNICAL INTERFACE
The `workspace` package. `atd workspace init|add|list`, `-p`, `--workspace`, `.atd.workspace`.

## EXPECTATION
- The same project gives the same answers alone, listed first, listed last, unlisted beneath a workspace file, and at the workspace root.
- `stats --workspace` equals the sum of the projects. (Not built when two projects share an id.)
