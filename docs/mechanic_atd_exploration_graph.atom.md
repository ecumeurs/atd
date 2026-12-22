---
id: mechanic_atd_exploration_graph
human_name: "Exploration Graph Logic"
type: MECHANIC
layer: IMPLEMENTATION
version: 1.0
status: DRAFT
priority: 3
tags: [atd, exploration, graph, ast]
parents:
  - [[module_atd_exploration]]
dependents: []
---

# Exploration Graph Logic

## INTENT
To implement robust structs and walker functions capable of ingesting the disk files into an interoperable in-memory graph, mapped by Atom IDs.

## THE RULE / LOGIC
- (Not built) The graph holds one project's own atoms, keyed by plain id. Another project's atom is identified by its project and id and kept apart, so that `stats`, `query`, `crawl`, `lint` and `check --full` count the same atoms with no filter of their own. The project's files and atoms are those the owner of projects and workspaces lists.
- Export a `DependencyGraph` structure containing an `Atoms` map linking IDs to their specific metadata and topology structure (`AtomNode`).
- **`CrawlDocs(dir)`:** Walk all `.atom.md` files handling broken structures safely but mapping as much parent and directional data as mathematically possible.
- **`CrawlSrc(dir)`:** Walk non-ignored source files and read each file's link tags together with the declaration each tag belongs to. A tag whose id resolves to an atom becomes a spec link or a test link carrying its file, line and declaration; a tag whose id resolves to nothing is kept in a list of unresolved tags so that it can be reported.
- **`WalkUp(id, visited...)` / `WalkDown(id, visited...)`:** Accept a starting ID and yield or map ancestors or dependents respectively, avoiding infinite repetition through an internal or passed `visited` set.

## TECHNICAL INTERFACE (The Bridge)
- **Functions:** `CrawlDocs`, `CrawlSrc`, `DependencyGraph.WalkUp`, `DependencyGraph.WalkDown`
- **Code Tag:** `@spec-link [[mechanic_atd_exploration_graph]]`

## EXPECTATION (For Testing)
When generating the graph, no cycles cause panic. A tag `@spec-link` naming an atom adds the implementation's file, line and declaration to the graph; the same text inside a string literal adds nothing.
