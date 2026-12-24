---
id: mechanic_atd_weave
human_name: "ATD Weave"
type: MECHANIC
version: 1.0
status: DRAFT
priority: 5
tags: [atd, cli, weave, links, dependencies]
parents:
  - [[module_atd_cli]]
dependents: []
layer: IMPLEMENTATION
---

# ATD Weave

## INTENT
To propagate bidirectional parent↔dependent links across all ATD atoms, ensuring that every atom listing a parent is also listed as a dependent of that parent.

## THE RULE / LOGIC
Reads all `.atom.md` files, builds a map of parent→dependent relationships from the `parents:` frontmatter field, then rewrites each atom's `dependents:` field to include all atoms that declare it as a parent. Only modifies files where the dependents list actually changes.

In a workspace, weave writes only the current project's atoms. It keeps every dependent that belongs to another project, or may, and names it. It leaves a parent as written: a plain one that only another project has is an error for `atd lint` to report. `--workspace` only requires that there is a workspace.

(Not built: weave reads the parents of the other listed projects to fill its own `dependents`, with entries such as `[[app:y]]`, keeping only those from a project it cannot read, and with `--workspace` does so for each listed project in turn.)

Weave is also the repair pass for governance graph isolation — the rule that `CONTRACT`/`VISION` atoms are read for governance from the side and never sit in any atom's ancestry: a `parents:` entry naming a `CONTRACT`/`VISION` atom is dropped rather than propagated, a governance atom's own `parents:` are emptied, and the dropped edges are excluded from the parent→dependent map so neither end regains a `dependents:` entry. Removals are named in the command's output. An atom holding no forbidden link has its `parents:` block left untouched.

## TECHNICAL INTERFACE (The Bridge)
@spec-link [[mechanic_atd_weave]]
Code location: `atd/pkg/exploration/weave.go`
