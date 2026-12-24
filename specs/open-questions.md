# Open questions

Status: current, 2026-12-24

Neither blocks a chunk.

- **O11: what should `ancestry_complete` say when a parent doesn't exist?** Today
  `trace` skips it: it isn't in `parents`, and the field stays true; only `lint`
  reports it. Recommended: false, since the ancestry has a hole, but not for a parent
  in a project that isn't on the machine, which is not checked. D35 doesn't settle
  it, and chunk 15 leaves it as it is.
- **O12: may the rest of `atd_health_snapshot_schema` (STABLE) be corrected?** It has
  no `context` field, calls `code_links` and `test_links` lists of objects where they
  are lists of strings, and names `internal/trace` as its source instead of
  `atd/pkg/exploration`. Recommended: yes, the output doesn't change.

Settled questions are in the [decisions log](decisions.md).
