---
id: mechanic_index_schema
human_name: "Index Database Schema"
type: MECHANIC
layer: IMPLEMENTATION
version: 1.0
status: DRAFT
priority: 3
tags: [atd, index, sqlite, schema, database]
parents:
  - [[service_atd_index]]
dependents: []
---

# Index Database Schema

## INTENT
To define the SQLite database schema used by the ATD semantic vector index.

## THE RULE / LOGIC
The index is one SQLite database per docs directory, `atd/<hash>/index.db` under `$XDG_CACHE_HOME`, or `~/.cache` when that is unset; `<hash>` comes from the docs directory's absolute path. `--db` names another file. It holds one table:

```sql
CREATE TABLE IF NOT EXISTS atom_index (
    chunk_id TEXT PRIMARY KEY,
    mtime INTEGER,
    content TEXT,
    embedding BLOB,
    atom_id TEXT,
    atom_path TEXT
);
```

| Column | Type | Purpose |
|---|---|---|
| `chunk_id` | TEXT PK | Hash of the file's path and the passage; two identical passages of a file share one row. |
| `mtime` | INTEGER | The file's modification time, in Unix seconds, when it was indexed. |
| `content` | TEXT | The passage, or a part of one, starting with `File: <path>` unless it is a later part. |
| `embedding` | BLOB | The vector, as a JSON array of numbers. |
| `atom_id` | TEXT | Left empty. |
| `atom_path` | TEXT | The path of the indexed file, code or atom, joined to `--dir` as given. |

**Replacing a file:** its rows are deleted and the new ones inserted in one transaction, so a write that fails leaves the old rows.

## TECHNICAL INTERFACE (The Bridge)
- **Code Tag:** `@spec-link [[mechanic_index_schema]]`
- **Database file:** `~/.cache/atd/<hash>/index.db`
- **Implementation:** `createAtomIndexTable` in `atd/pkg/store/migrations.go`; `ReplaceFile` in `atd/pkg/store/index.go`

## EXPECTATION (For Testing)
- The `atom_index` table must exist after `atd index` runs.
- Each row must have a non-null `embedding` BLOB that deserializes to a vector of numbers.
- `mtime` must match the file's mtime at indexing time.
