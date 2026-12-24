---
id: mechanic_index_chunking
human_name: "Index Chunking & Embedding Pipeline"
type: MECHANIC
layer: IMPLEMENTATION
version: 1.0
status: DRAFT
priority: 3
tags: [atd, index, chunking, embedding, nomic]
parents:
  - [[service_atd_index]]
dependents: []
---

# Index Chunking & Embedding Pipeline

## INTENT
To describe the file discovery, content chunking, and embedding generation pipeline used by `atd index` to build the semantic vector index.

## THE RULE / LOGIC
1. **File Discovery:** takes the project's files under `--dir`, as the owner of projects lists them: what git does not ignore, less other projects' and less what `gitignore_patterns` excludes; outside git, a walk with the fallback exclusions.
2. **Extension Filtering:** by mode:
   - `code`: files whose extension is in `supported_extensions` of `.atd` (the default list holds no `.md`).
   - `docs`: `.atom.md` files under the docs path.
   - `all`: both.
3. **Mtime Caching:** each row holds its file's modification time. A file whose time is unchanged is skipped; a file no longer on disk is passed over.
4. **Chunking Strategy:**
   - **Atom files:** split at `## ` (H2 headers); each section is one passage.
   - **Code files:** split at blank lines; pieces of 20 characters or fewer are discarded.
   - Every passage starts with `File: <path>`; one longer than 8,000 bytes is cut, at line breaks where it can.
5. **Embedding:** before anything is written, one short fixed text is embedded; if that fails, the command stops. Each passage is embedded with the model of the `embed` task (typically `nomic-embed-text`).
6. **Refused for length:** a passage the model refuses as too long is cut in two, at a line break near its middle, and stored in parts, down to 200 bytes; a text of 200 bytes or fewer still refused is a failure.
7. **One file at a time:** all the passages of a file are embedded, by at most 10 workers that insert nothing, then the file's rows are replaced. A file with a passage that failed is left as it was.

## TECHNICAL INTERFACE (The Bridge)
- **Code Tag:** `@spec-link [[mechanic_index_chunking]]`
- **Implementation:** `Index`, `splitPassages` and `embedInParts` in `atd/pkg/indexer/index.go`
- **Depends on:** `ollama.QueryEmbed()`, `config.ActiveConfig.SupportedExtensions`

## EXPECTATION (For Testing)
- Given a directory with 3 Go files and 2 `.atom.md` files under the docs path, mode `all` should index all 5.
- Files unchanged since last indexing should be skipped (mtime check).
- Code pieces of 20 characters or fewer do not appear in the database.
- A passage too long for the model is stored in parts that put end to end are the passage.
