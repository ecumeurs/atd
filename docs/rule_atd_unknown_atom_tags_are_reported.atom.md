---
id: rule_atd_unknown_atom_tags_are_reported
status: DRAFT
type: RULE
version: 1.0
tags: [atd, links, lint]
parents:
  - [[domain_atd_structure]]
dependents: []
human_name: A Tag Naming No Atom Is An Error
layer: ARCHITECTURE
priority: 5
---

# A Tag Naming No Atom Is An Error

## INTENT
Make sure a tag that names an atom that does not exist is caught by the tool and not by a person reading the code.

## THE RULE / LOGIC
- A bracketed tag whose id resolves to no atom (after resolving a `project:id` prefix and renamed-id aliases) is kept and reported with code `unknown-atom`; it is never silently dropped.
- The report names the file and line and, when an existing id is within a small edit distance, suggests it.
- `atd lint` fails on every such tag.
- (Not built) A tag resolves in the project of its own file only, and holds the exact id. A plain id that only another project has, or an id with a redundant type prefix, is unknown, and the message gives the reference to write.
- (Not built) A `project:id` naming a listed project whose directory is not on this machine is counted as not checked, like one read without a workspace. A project name the workspace does not list is an error.
- A tag written `project:id` names an atom of another project. When no workspace is loaded there is nothing to check it against: it is counted as not checked, shown as a warning, and is not an error.
- `atd links --problems` lists them; `atd check` fails when the change under check adds one.
- `atd links add` and `atd update --spec-link` refuse to write a tag for an id that does not exist.

## TECHNICAL INTERFACE
- **Functions:** `Explorer.Unresolved`, `Explorer.LinkProblems()`, `ClosestAtomID`.
- **Code Tag:** `@spec-link [[rule_atd_unknown_atom_tags_are_reported]]`

## EXPECTATION
- A source file with a tag naming `api_auth_logn` when `api_auth_login` exists makes `atd lint` exit non-zero with a line naming the file, the line, and "did you mean" the existing id.
