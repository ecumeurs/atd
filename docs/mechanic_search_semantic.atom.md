---
id: mechanic_search_semantic
human_name: "Semantic Search Mechanism"
type: MECHANIC
layer: IMPLEMENTATION
version: 1.0
status: DRAFT
priority: 3
tags: [atd, search, semantic, cosine, embedding]
parents:
  - [[service_atd_search]]
dependents: []
---

# Semantic Search Mechanism

## INTENT
To describe how `atd search` performs semantic similarity search against the vector index.

## THE RULE / LOGIC
1. **Index Load:** all rows of `atom_index` are read. A missing or empty index is an error that says to run `atd index`, and an unreadable one is an error.
2. **Query Embedding:** the query is embedded with `ollama.QueryEmbed()`, using the model resolved for the `embed` task. A failure is returned as such; `atd search` then searches the literal text instead, and `atd map` fails.
3. **Deprecation Filtering:** rows from an `.atom.md` file whose current `status` is `DEPRECATED` are dropped.
   **Scope Filtering:** rows are filtered by `scope`:
   - `code`: exclude rows of `.atom.md` files.
   - `docs`: keep only rows of `.atom.md` files.
   - `all`: no filtering.
4. **Cosine Similarity:** each passage's stored embedding is compared to the query embedding with `cosine.Similarity()`.
5. **Ranking:** results are sorted by descending similarity.
6. **Top-N:** only the top `limit` results are kept (default: 5).
7. **Result Formatting:**
   - Default: passages with their file and similarity.
   - Paths Only: the unique absolute paths of the matching files, one per line.

## TECHNICAL INTERFACE (The Bridge)
- **Code Tag:** `@spec-link [[mechanic_search_semantic]]`
- **Implementation:** `SemanticSearch` and `semanticSearch`, with `indexEntries` and `rank`, in `atd/pkg/indexer/search.go`
- **Depends on:** `cosine.Similarity()`, `ollama.QueryEmbed()`, `atom_index` table

## EXPECTATION (For Testing)
- A query semantically similar to a documented atom should return that atom's chunks with high similarity scores (>0.7), or its absolute file path if `paths_only` is true.
- `scope=code` must never return `.atom.md` file results.
- `scope=docs` must only return `.atom.md` file results.
- Results must be sorted by descending similarity.
- A `DEPRECATED` atom's chunks never appear in results, in any scope.
- When `paths_only` is true, the response must contain only unique absolute file paths.
