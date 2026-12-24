---
id: specification_atd_atom_reference
status: DRAFT
type: SPECIFICATION
layer: ARCHITECTURE
version: 1.0
priority: 5
human_name: What A Reference To An Atom Means
parents:
  - [[module_atd_projects]]
dependents: []
---

# What A Reference To An Atom Means

## INTENT
Give every reference to an atom one meaning, decided by the project of the file it is written in.

## THE RULE / LOGIC
An atom is identified by its project and its id together. The id is the file's name.

| Written in a file of a project | Meaning |
|---|---|
| `x` | The atom `x` of that project. It never falls through to another |
| `lib:x` | `x` of the project listed as `lib` |
| `shared:x`, `parent:x` | `x` of the workspace root's project |

- The answer is an atom, or why not. **Unknown**, with the right spelling when there is one: `lib:x` for a plain `x` that only `lib` has, `mechanic_foo` for `rule_mechanic_foo`. **Not checked**, when there is no workspace file, or the project is listed but its directory is not on this machine: the reference is counted, is not an error and does not fail the hook. A project name the workspace does not list is an error.
- A parent read in another project's atom means that project's atom.
- A reference in a tag or an atom is the exact id: a redundant type prefix makes it unknown.
- An id typed on the command line to name one atom (`trace`, `check --atom`, `links --atom`, `links add`, `links move --atom`, `map --atom`) tries the exact id first, then drops a redundant type prefix. `links add` writes the id it found, never the one typed.
- A project the workspace does not list gets the results it gets alone: its plain ids are its own, its `[[project:id]]` references are checked against the listed projects, and nothing can name it. (Not built in `map` run there: it searches the listed projects' indexes and not the project's own.)

## TECHNICAL INTERFACE
Link tags, `parents`, `dependents`, `superseded_by`, and ids given as arguments.

## EXPECTATION
- `[[b:x]]` finds b's atom when project a has an `x` too.
- A plain `x` that only b has is reported with `[[b:x]]` as the correction.
- With b listed but absent, `[[b:x]]` is counted as not checked and the hook passes.
- `rule_mechanic_foo` in a tag is reported with `mechanic_foo` as the correction, while `trace rule_mechanic_foo` answers.
