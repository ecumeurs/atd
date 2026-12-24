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
- The graph holds one project's own atoms, keyed by plain id, the file's name. Another project's atom is identified by its project and id and kept apart, so that `stats`, `query`, `crawl`, `lint` and `check --full` count the same atoms with no filter of their own. The project's files and atoms are those the owner of projects and workspaces lists. (Not built for the whole workspace: `LoadWorkspace`, behind `stats --workspace` and `crawl --workspace`, puts every project in one graph, keyed by project name and id, and drops the second of two atoms that share an id.)
- A `DependencyGraph` holds an `Atoms` map from each id to its atom's data.
- **`CrawlDocs`:** reads the listed atom files and walks nothing. A file that can't be read as an atom keeps its place when its id can be made out.
- **`CrawlSrc`:** reads, of the listed files, those that are source, with each link tag and the declaration it belongs to. A tag that names an atom becomes a spec link or a test link carrying its file, line and declaration; one that names none is kept in a list of unresolved tags, and one that can't be checked in a list of unchecked tags.
- **`WalkUp` / `WalkDown`:** from a starting atom, return each ancestor or dependent once, to the configured maximum depth, reading each reference in the project of the atom that holds it. They also say whether every parent or dependent met names an atom; one that can't be checked is passed over.

## TECHNICAL INTERFACE (The Bridge)
- **Functions:** `CrawlDocs`, `Explorer.CrawlSrc`, `Explorer.WalkUp`, `Explorer.WalkDown`
- **Code Tag:** `@spec-link [[mechanic_atd_exploration_graph]]`

## EXPECTATION (For Testing)
When generating the graph, no cycles cause panic. A tag `@spec-link` naming an atom adds the implementation's file, line and declaration to the graph; the same text inside a string literal adds nothing.
