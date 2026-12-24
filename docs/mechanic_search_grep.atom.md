---
id: mechanic_search_grep
human_name: "Keyword Search (Grep Mode)"
type: MECHANIC
layer: IMPLEMENTATION
version: 1.0
status: DRAFT
priority: 2
tags: [atd, search, grep, keyword]
parents:
  - [[service_atd_search]]
dependents: []
---

# Keyword Search (Grep Mode)

## INTENT
To describe how `atd search --grep` performs literal keyword matching across project files.

## THE RULE / LOGIC
1. **Files:** takes the project's files, as the owner of projects lists them: what git does not ignore, less other projects' and less what `gitignore_patterns` excludes; outside git, a walk with the fallback exclusions.
2. **Extension filter:** of these, only files matching `supported_extensions` from `.atd` config or ending in `.atom.md` are read.
3. **String match:** Performs a case-sensitive `strings.Contains()` check on file content. A matching `.atom.md` file whose `status` is `DEPRECATED` is dropped.
4. **Output:** 
   - Default: Prints each matching file path (relative to project root) with a `Grep: Found match in <path>` prefix.
   - Paths Only: Prints unique absolute file paths, one per line.

This mode does NOT use the vector index or any LLM. It is a pure filesystem operation.

## TECHNICAL INTERFACE (The Bridge)
- **Code Tag:** `@spec-link [[mechanic_search_grep]]`
- **Implementation:** `GrepSearchWithConfig` in `atd/pkg/exploration/search.go`, printed by `runGrepSearch` in `atd/cmd/atd/cmd/search.go`
- **Depends on:** the project's file list, `supported_extensions`

## EXPECTATION (For Testing)
- Searching for a known string should return at least one match.
- Files under `.git/`, files git ignores and files of another project never appear in results.
- Binary files and unsupported extensions must be excluded.
- A `DEPRECATED` atom file must never appear in results.
- When `paths_only` is true, the response must contain only unique absolute file paths.
