---
id: specification_atd_atom_retirement
status: DRAFT
layer: ARCHITECTURE
version: 1.0
priority: 4
parents:
  - [[domain_atd_structure]]
  - [[domain_atd_usage_protocol]]
dependents: []
human_name: ATD Atom Retirement Lifecycle
type: SPECIFICATION
tags: [atd, lifecycle, status, deprecation, superseded_by]
---

# ATD Atom Retirement Lifecycle

## INTENT
To let an atom leave the graph through a visible deprecation step that names its replacement before its file is removed.

## THE RULE / LOGIC
- **Status set.** `status` is one of `DRAFT`, `REVIEW`, `STABLE`, `DEPRECATED`, compared case-insensitively. `atd lint` fails on any other value and `atd update` refuses to set one. There is no `ARCHIVED` status.
- **Deprecation.** `status: DEPRECATED` marks an atom as retired, whatever status it had before. It still exists and resolves, but no new code, test or atom should link to it.
- **Replacement pointer.** An optional frontmatter field `superseded_by` names one atom, as `[[id]]` or a bare id, that replaces the deprecated one. A `DEPRECATED` atom without it has no replacement. When set, it must name an existing atom other than the atom itself, and following `superseded_by` from it must reach an atom that is not `DEPRECATED` without revisiting any atom. `atd lint` fails on a missing target, a self-reference, a cycle, or a chain ending at a `DEPRECATED` atom that names no successor.
- **Removal.** Retirement takes two commits: the first sets `DEPRECATED` (and `superseded_by` when there is a replacement) and moves the links that should survive to the replacement; a later one deletes the file once nothing links to it. Git history is the archive; no archived copy is kept in the docs directory.
- **Link warnings.** `atd lint` warns, without failing, on every `parents`/`dependents` entry of a non-`DEPRECATED` atom and every `@spec-link`/`@test-link` tag that names a `DEPRECATED` atom. Each warning names the first live atom on the `superseded_by` chain, or says no replacement is named. `atd check` reports a `DEPRECATED` atom's row with status `DEPRECATED` and warns when code or tests still link to it, naming its `superseded_by` target.
- **Search and query.** `atd search`, in semantic and grep mode, always leaves `DEPRECATED` atom files out, and no option brings them back; the MCP `atd_search` tool and the WebUI search share this behaviour. `atd query` and the MCP `atd_query` tool leave `DEPRECATED` atoms out unless the queried field is `status` or `id`.
- **Statistics.** `atd stats` and the MCP `atd_stats` and `atd_workspace_stats` tools count `DEPRECATED` atoms in `deprecated_atoms` and leave them out of every other figure. The WebUI stats count them in `Deprecated` and leave them out of `Total`, the coverage counts, `Orphans`, `ByLayer` and `ByStatus`.
- **Other listings.** The WebUI atom tree lists `DEPRECATED` atoms with all the others.
- **Contract surface.** Moving a `STABLE` atom that the Contract Surface Grid classifies as surface to `DEPRECATED` counts as removing it: a breaking contract change that takes the `CONTRACT` MAJOR bump, with human confirmation, in the deprecation commit. This is a governance rule; no tool checks it.

## TECHNICAL INTERFACE
- **Frontmatter:** `status: DEPRECATED`; `superseded_by: [[<atom_id>]]` or a bare id (optional).
- **Validated by:** `atd lint` (status value, `superseded_by` target, self-reference, cycle, chain end) and `atd update` (status value).
- **Warned by:** `atd lint` and `atd check` (links still pointing at a `DEPRECATED` atom).
- **Honoured by:** `atd search`, `atd query`, `atd stats`, their MCP tools, and the WebUI search and stats.
- **Code Tag:** `@spec-link [[specification_atd_atom_retirement]]`

## EXPECTATION
- An atom with `status: ARCHIVED`, or any value outside the four, fails `atd lint`; `atd update --set status=ARCHIVED` is refused.
- An atom whose `superseded_by` names a missing atom, itself, a cycle, or a chain ending at a `DEPRECATED` atom with no successor fails `atd lint`.
- A `@spec-link` to a `DEPRECATED` atom whose chain leads to live atom `x` produces a lint warning naming `x`, and `atd lint` still passes.
- `atd check` shows a `DEPRECATED` atom's row as `DEPRECATED` and warns when it still has impl or test links.
- `atd search` never returns a `DEPRECATED` atom; `atd query --field status --search DEPRECATED` lists them, a query on any other field omits them.
- `atd stats` reports `deprecated_atoms` and excludes those atoms from `total_atoms` and every other figure; the WebUI stats do the same with `Deprecated`.
