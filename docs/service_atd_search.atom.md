---
id: service_atd_search
human_name: "ATD Search"
type: SERVICE
version: 1.0
status: DRAFT
priority: 5
tags: [atd, cli, search, semantic, grep]
parents:
  - [[service_atd_index]]
dependents:
  - [[mechanic_search_grep]]
  - [[mechanic_search_semantic]]
layer: IMPLEMENTATION
---

# ATD Search

## INTENT
To find relevant code or documentation by semantic meaning (embedding + cosine similarity) or by keyword (grep mode).

## THE RULE / LOGIC
- **Semantic mode** (`--query`): embeds the query, compares it with every passage of the project's index, and returns the `--limit` nearest (default 5), sorted by similarity. A negative `--limit` is refused before any model is asked.
- **Grep mode** (`--grep`): matches the text in the files of the project and returns the matching files. It uses no model.
- **Failures of the semantic mode:** with no model given the task `embed`, or none on any server that answers, or no index, or an index that cannot be read, the command exits 1 and searches nothing.
- **Literal fallback:** when a model is there but the embedding of the query fails, the query is searched as literal text in the files of the current project, also in a workspace. The fallback obeys `--scope` and `--limit`, gives no similarity, and says on stderr that it stands in for the semantic search.
- Both modes leave out every atom file whose `status` is `DEPRECATED`; no option includes them.
- `--scope code|docs|all` keeps code, atoms or both.
- `--paths-only` (`-P`) returns only the unique absolute paths of the matching files, one per line.

## TECHNICAL INTERFACE (The Bridge)
- **CLI Command:** `atd search --query <text> | --grep <keyword> [--limit N] [--scope code|docs|all] [--paths-only|-P] [--db <path>]`
- **LLM Task:** `embed` (semantic mode only)
- **Code Tag:** `@spec-link [[service_atd_search]]`

## EXPECTATION (For Testing)
- Semantic search should return results ranked by cosine similarity, or unique absolute paths if `--paths-only` is provided.
- Grep search should find literal string matches across project files, or unique absolute paths if `--paths-only` is provided.
- Scope filtering should correctly exclude/include results by file type.
- When the embedding of a query fails, a text that is in the project gives its file, with status 0 and the notice on stderr.
- With no embedding model or no index, `--query` exits 1.
- Neither mode returns a `DEPRECATED` atom.
