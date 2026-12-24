---
id: module_atd_exploration
human_name: "ATD Graph Exploration"
type: MODULE
layer: ARCHITECTURE
version: 1.0
status: DRAFT
priority: 3
tags: [atd, exploration, ast, graph, dependency]
parents:
  - [[module_atd_cli]]
dependents:
  - [[mechanic_atd_exploration_graph]]
---

# ATD Graph Exploration

## INTENT
To centralize and provide a unified, predictable method for traversing, mapping, and reading the ATD atom dependency graph and corresponding source implementations.

## THE RULE / LOGIC
The graph is one project's. It walks no files, resolves no references and holds no model code: which files and atoms a project has, and what a reference means, are asked of the component that owns projects and workspaces. Another project's atom is fetched by its project and id and kept apart from the graph's own. (Not built for the whole workspace: `stats --workspace` and `crawl --workspace` still have this module load every project into one graph, keyed by project name and id, through `LoadWorkspace`.)

Commands build no graph of their own. This module generates the bidirectional atom graph, handles circular dependencies, keeps a stub for an atom file that can't be read as an atom, and links implementations through `@spec-link` tags.

## TECHNICAL INTERFACE (The Bridge)
- **Library Package:** `atd/pkg/exploration`
- **Exposed Types:** `Explorer`, `DependencyGraph`
- **Code Tag:** `@spec-link [[module_atd_exploration]]`

## EXPECTATION (For Testing)
When generating an exploration graph, the engine correctly assembles all nodes, attributes parents and dependents bidirectionally, links specified source implementations accurately across the given search path, and returns deterministic sizes.
