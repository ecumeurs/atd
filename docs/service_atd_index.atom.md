---
id: service_atd_index
human_name: "ATD Index"
type: SERVICE
version: 1.0
status: DRAFT
priority: 5
tags: [atd, cli, index, nomic, embedding]
parents:
  - [[module_atd_cli]]
dependents:
  - [[mechanic_index_chunking]]
  - [[mechanic_index_schema]]
  - [[service_atd_search]]
layer: IMPLEMENTATION
---

# ATD Index

## INTENT
To build and maintain a semantic vector index of source code and ATD documents using embeddings stored in SQLite, enabling fast semantic search across the project.

## THE RULE / LOGIC
Takes the project's files under `--dir`, chunks content (code by double-newline blocks; docs by `##` sections), and embeds each chunk with the model given the task `embed`. Uses mtime-based caching to skip unchanged files on re-indexing. `--mode code|docs|all` (default `code`) chooses code, atoms or both, stored in a single database per project in the user's cache directory, outside the repository. Any model whose tasks name `embed` makes the embeddings, `nomic-embed-text` being only the one `init` writes. Nothing stands in for it: without one the command fails and names the setting.

- A file is indexed whole or keeps what the index held of it.
- When no embedding can be made, the command exits 1, names the model and writes nothing.
- When some files cannot be indexed, the others are kept, those left are named and the status is 1; the same command run again finishes them.

## TECHNICAL INTERFACE (The Bridge)
- **CLI Command:** `atd index [--dir <path>] [--db <path>] [--mode code|docs|all]`
- **LLM Task:** `embed`
- **Code Tag:** `@spec-link [[service_atd_index]]`

## EXPECTATION (For Testing)
- Running `atd index` creates or updates the project's database in the user's cache directory, and no file in the project.
- A changed file whose passages cannot be embedded keeps its old rows.
- Unchanged files should be skipped on re-indexing.
- The tool should fail with a clear error if no embedding model is available.
