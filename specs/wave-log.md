# atd, first version: wave log

What each wave found, ran and cost. The plan is [build-plan.md](build-plan.md).

## Differences accepted so far

What the comparison with fe265ae may show at a wave gate.

- `check`: no Semantic column (chunk 10a).
- `links --problems --json`: status 2 when it lists a problem (chunk 11).
- `links`: fewer tags, those without brackets whose word is no atom's ID: 3 in
  infinite_flow, 2 in slime_train, 15 in this repository at 9d4b51d (chunk 11).
- `init --upgrade`: two lines of the starting atom it writes, the query and the cycle
  responsibility, in library-project and writer (chunk 11).
- `config` and `workspace` with an unknown word: status 1 (chunk 11).
- `trace`: `ancestry_complete` from false to true (chunk 15, D35).
- This repository only: the files and atoms of its nested test projects are gone from
  `stats`, `lint`, `links`, `links --problems`, `crawl --gaps`, `search --grep` and `query`
  (chunk 14).

## Wave 1: guards

Started 2026-12-23, branch `v1-w1` in `~/work/atd-wt/v1-w1`, cut from
`project-catch` at e072051 (not from `main`: the spec tree isn't merged there yet).

- **Approval.** The owner approved the plan, the removal of the `atd serve`
  entry from OpenCode (done), the update of dev_team's `atd` reference and
  skills (just before I1), and Vision and Contract as STABLE with two corrections.
- **Preflight** (documentalist, 0eb60cc): chunks 1 to 5 PROCEED, no capture needed.
  `contract_atd` and `vision_atd` are STABLE. The Contract says
  `has_business_origin`, the field's real name.
- **Plan v4** (spec-writer, 70cfa4d): the preflight's corrections. No scope change.
- **To tell the owner at wave 4's gate:** chunk 15's sync removes a "(Not built)"
  mark from the STABLE Contract, with `--force`.
- **Chunk 1** merged (66d27a3). 523 test results before and after, same names and
  outcomes; `verify`, `dogfood` and the coverage floors pass. The CI job is now
  "verify (-race)"; no branch protection names the old one.
  - For chunk 5: `CLAUDE.md`, `AGENTS.md` and `atd_management_skill/CLAUDE.md`
    still describe two modules.
  - For chunk 12: 42 known vulnerabilities in versions already in use, mostly
    `x/crypto` 0.48.0 and `x/net` 0.51.0 (GO-2026-5026 is critical).
  - For the gate: `verify-race`; `.tech`; `compile_tools.sh` not run, since it
    installs over the PATH's atd.
- **Chunk 2** merged (260b6a8, then 2f8b5b3). No difference on the eight projects,
  HEAD against itself and against fe265ae. Planted changes (a count, a status, a
  written file, the hook's link check) each reported.
  - Run it from the root of the checkout under test, with the projects' paths:
    `python3 atd/scripts/compare.py --base <commit> <project>...`. 33 to 46 s, about
    2 min with a cold Go cache. Exit 0 same, 1 different, 2 could not compare.
  - It doesn't see: the order of the fields `update` adds, what the hook does with
    staged atoms (only its text), uncommitted work in the projects.
  - For the gate: the plants were run before the last two edits of the script; plant
    one again.
- **Chunk 3** merged (edbe06f). Six kinds of planted case fail as they should. The
  import table was checked against design section 1: the same. 42 forbidden imports
  today: 20 go with chunk 6, 3 with chunk 7, 19 with chunk 10.
  - For the architect at the gate: a listed function or file that a chunk moves while
    it is still over the limit needs a new line, and the lists may only lose lines
    (chunks 10, 14 and 18 move code). Which wins?
  - For the sync: `coding-rules.md` gives figures one off for `update.go`, `lex.go`
    and three functions, and `mcp_tools.go`, `handlers.go`, two functions and four
    nestings were not in it.
- **Chunk 4** merged (618e123). 43 breakages planted one at a time, all caught. The
  commands' tests take 1.7 to 2.0 s (1.1 s before).
  - **Fault found:** `atd links --problems --json` exits 0 when there are problems;
    the spec (section 7) and `service_atd_links` say 2. To place in a later chunk.
  - **Fault found:** `atd init --upgrade` leaves a non-executable hook
    non-executable, so git skips it. To place too.
  - **Seen:** `atd links` takes "no matching @test-link anywhere" in a comment's
    prose for a tag, and `--problems` doesn't report it.
  - `TestAuditCmd_AtomFlagScopesAudit_Fixed` fails under `-count=3`, before this
    chunk too; it goes with the audit command.
  - For chunk 9: `trace.json` and `update_rename.txt` are its fixtures.
- **Chunk 5** merged (a64158d). `CLAUDE.md` is 157 lines, `AGENTS.md` links to it.
  - Not carried from the old file: stop when an atom has no parent ("No Parent, No
    Code"; still in `ATD.md`), the order of statuses, and the ban on pointing at other
    documents beyond atoms.
  - `atd_management_skill/CLAUDE.md` still has a section on two modules.
- **Plan v5** (0a990d8): the two faults chunk 4 found are in chunk 11.
- **Gate** (2026-12-23, 12 cores, one after another), all pass: `verify-race` 27 s,
  `coverage-floors` (exploration 72.6, coverage 78.6, atom 88.1), `dogfood`,
  `dogfood-quick`, the guards, the script's own tests, and the comparison with fe265ae:
  0 differences, 8 projects, 264 commands, 42 s. A fault planted in `stats` is
  reported by the final script. The baseline lost 3 lines: `crawl`, `index` and
  `init` have tests now.
- **Structural review** (architect): ON COURSE. The import table matches the design;
  chunk 14 lacks one row for `testutil`. Counting rule of the size guard: kept as built.
- **Documentation sync** (documentalist, e84f372): `module_atd_cli` only. Older drift
  given to chunks 6, 10, 11 and 16.
- **Dependencies** (security-advisor, bdd1f15): CLEAR, no version moved. 113 findings at
  medium or above from before: 42 in Go modules, all gone with chunk 6; Go's standard
  library and SQLite move with chunk 12; the extension's 19, development only, are for
  chunk 9. GO-2026-5026 isn't reachable. Until then, `atd webui` and `atd serve --http`
  listen on every interface with an old Go: not on an untrusted network.
- **Plan v6** (d806dcd): the reviews' corrections. A third fault, the tag read in a
  comment's prose, is in chunk 11.
- **The owner decided** (2026-12-23), applied in the plan, `CLAUDE.md` and
  `size-list.txt`:
  1. In the size list, a function's line follows it when it is moved or renamed, at a
     figure no higher (chunks 15 and 18).
  2. `atom.Parse` stays at nesting 6 in this version.
  3. `CLAUDE.md`: stop and propose a missing parent atom before coding; a comment
     points at no other document, a design note may.
  4. The merge into `main`.
- **For the next driver:** wave 2 is chunks 6, 7a, 7b, 8; G1 is cleared. A stale
  `scripts/` path in `module_atd_exploration` can go with chunk 14.

## Wave 2: the edge comes off

Started 2026-12-23, branch `v1-w2` in `~/work/atd-wt/v1-w2`, cut from `main` at
008d9fc. Chunks 6, 7a, 7b, 8, in that order; G1 is cleared.

- **Preflight** (documentalist, nothing to commit): chunks 6, 7a, 7b and 8 PROCEED, no
  capture needed. The 85 atoms to retire are the right ones, and none governs kept code.
  Its plan corrections went to spec-writer.
- **For the sync:** a retired atom can't be deleted while a kept atom's `dependents`
  names it; five kept atoms do. Deleting `tests/documentalist` removes the only test
  link of `domain_atd_usage_protocol`.
- **For the dependency check:** `.tech` line 50 cites the web UI's `index.html`.
- **For the owner:** may `atd_health_snapshot_schema` (STABLE, outside the plan) be
  corrected at this sync? It says `has_customer_origin`; the output has
  `has_business_origin`. It blocks no chunk.
- **Plan v7** (spec-writer, f2f94d9): the preflight's corrections. `runFullAudit` and
  `coverage.GenerateReport` go with 7b, whose Done when now includes a dead-code run.
  The owner's question is O9 in [open-questions.md](open-questions.md).
- **Chunk 6** merged (9f668b4). The comparison shows no difference. `go.mod` requires
  four modules; the baseline lost 18 lines, `imports-allowed.txt` all of chunk 6's.
  1 agent, 22 tool calls, 1.1M tokens in, 14k out, largest context 78k, $0.43.
  - `config model set-task-model` seemed to drop an existing `webui` block from `.atd`:
    see the structural review.
  - For the sync: `mechanic_atd_assemble` and `usage_atd_use_case_cold_start` still name
    the web UI (chunk 10). The baseline is regenerated once the atoms are retired.
  - `internal/guards/imports_test.go` still plants an import of `pkg/webui`: harmless.
- **Chunk 7a** merged (e3ae670). The comparison shows no difference. `mcp_tools.go` went
  from 757 to 674 lines.
  1 agents, 16 tool calls, 750k tokens in / 10k out, max context 76k, $0.35 at API prices
  - `mcp_docs_equality_test.go` exempts four server atoms whose tools are gone; the
    exemption goes with the file in 7b.
- **Chunk 7b** merged (08b3df8). The comparison shows no difference; the dead-code list is
  the same before and after.
  1 agents, 37 tool calls, 2.8M tokens in / 21k out, max context 125k, $0.78 at API prices
  - Three behaviours of kept commands were tested only through the server (`query`'s paths,
    `weave` filling `dependents`, `config model` listing every task): they have command
    tests now.
  - For the sync: `mechanic_index_chunking` and `mechanic_index_schema` point at
    `runIndex()`, which is gone; `service_atd_audit` keeps an "MCP Tool" line until chunk 10.
- **Chunk 8** merged (c9d72e6). The installed atd wasn't touched (same checksum).
  1 agents, 12 tool calls, 401k tokens in / 14k out, max context 50k, $0.29 at API prices
  - Installing the same build twice leaves `atd.previous` alone, so the real previous
    version isn't lost.
  - CI doesn't run `tests/install_test.sh`; it needs Linux.
  - Checkouts where the old script ran keep ignored copies of the deleted files.
- **Gate** (2026-12-23, 12 cores, one after another), all pass: `verify-race` 18 s,
  `coverage-floors` (exploration 71.5, coverage 78.4, atom 88.1), `dogfood`,
  `dogfood-quick`, `tests/install_test.sh`, and the comparison with fe265ae:
  0 differences, 8 projects, 264 commands, 41 s. The wave removes 20,286 lines and
  adds 501, in 112 files; in Go, 5,665 and 212.
- **Dependencies** (security-advisor, 72f9c3b): CLEAR, no version moved. Go modules have
  no finding left (43 before). 73 remain from before: Go's standard library 41 and SQLite
  12 for chunk 12, the extension's packages 20 for chunk 9. Nothing in the tree listens
  on a port any more; the installed atd still does, until I1. Run `cve-watch check .`
  from the root: from `atd/` it doesn't see the platforms.
- **Structural review** (architect): ON COURSE, no fix chunk. 19 import exceptions left,
  all chunk 10's; the size list went from 14 to 10 lines; dead functions from 28 to 24.
  - The note under chunk 6 on `set-task-model` no longer applies: 7b removed the code
    that rewrote `.atd`. The planted `pkg/webui` import still proves its point.
  - Plan gaps sent to spec-writer: `live_llm_test.go` missing from chunk 10; the install
    test in no CI job. **At wave 3's gate, run `bash tests/install_test.sh` by hand**: I1
    comes before the CI step.
  - `specs/architecture.md` is brought up to date at the milestone's close, or after
    wave 3 if work stops there: sections 2, 7 (items 13, 15) and 8.
- **Plan v8** (spec-writer, c1903f2): the review's corrections, in chunks 9, 10 and 14.
- **Documentation sync** (documentalist, 0185782, 0fe2c0e, 3a78b1d): 85 atoms retired,
  180 before, 95 after; the baseline lost 34 lines; two missing tags added. `--force`
  once, on an atom plan v6 names.
  - Older stale paths, in no chunk yet: `service_atd_init` and `specification_atd_config`
    point under `scripts/`, like `module_atd_exploration` (chunk 14).
- **After the sync,** `verify-race`, `coverage-floors`, `dogfood` and the comparison with
  fe265ae pass again: 0 differences.
- **Figures:** 11 agents, 229 tool calls, 14.2M tokens in, 186k out, largest context 157k
  (the driver), $8.35: chunk builders 22 %, driver 22 %, spec-writer 21 %, documentalist
  17 %, architect 15 %, security-advisor 4 %. 27 minutes.
- **Waiting for the owner:**
  1. The merge into `main`: approved and done, 2026-12-24.
  2. O9: correct `atd_health_snapshot_schema`, or leave it.
  3. The Contract's version: `specification_atd_atom_retirement` asks for a major bump when
     a STABLE surface atom is retired. Not bumped: none of its guarantees concerns the web
     UI or the server, and it went to 2.0 for this version.
- **For the next driver:** wave 3 is chunks 10a, 10b, 11, 12. G3 (security-advisor's check
  of the versions) comes before 12. At its gate: M1 with a real model, and
  `bash tests/install_test.sh` by hand. G2 (dev_team's `atd` reference and skills), then
  I1, follow it. The chunk branches `v1-c6-*` to `v1-c8-*` go with the wave's worktree
  after the merge.

## Wave 3: models above the engine

Started 2026-12-24, branch `v1-w3` in `~/work/atd-wt/v1-w3`, cut from `main` at
a51b4a3. Chunks 10a, 10b, 11, 12, in that order; 12 waits for G3.

- **Preflight** (documentalist, nothing to commit): 10a, 10b, 11 and 12 PROCEED, no
  capture needed. The retire list is right. Four plan corrections went to spec-writer.
- **For the sync:**
  - `mechanic_search_semantic`, `mechanic_index_chunking` and `mechanic_index_schema` have
    no link tag anywhere: add them on the moved functions and the table's definition.
  - Nothing found in `domain_atd_type_interface`, `domain_atd_type_ops_req` and
    `domain_atd_philosophy` names a removed part: expect no edit. `req_tech_debt_backlog`
    already recommends `atd trace`; the faulty query is in `init.go`'s starting atom.
- **For G2:** dev_team's `atd` reference still relies on `config bloating-factor`, the
  IDE passthrough, `audit`, `congruence` and `fix`.
- **G3 for chunk 12** (security-advisor, read-only): CLEAR. Set `go` 1.27.5, no `toolchain`
  line, `mattn/go-sqlite3` 1.14.55 (SQLite 3.55.0), `spf13/cobra` 1.10.2, `spf13/pflag`
  1.0.10 (not 1.1.0, which `go get -u` would take: its notes warn of breakage);
  `mousetrap` stays at 1.1.0. This clears the 41 findings in Go and the 12 in SQLite.
  - No other file changes: CI reads the version from `atd/go.mod`, and Go 1.24.4 fetches
    1.27.5 by itself.
  - A trial on a copy from before chunk 10 built and passed its 542 tests. One index row
    was read across both SQLite versions; a real index is still to check in the chunk.
  - Go 1.27 may word JSON parse errors differently: look there first if the comparison
    differs.
  - G3 stays open for chunk 9, the extension's packages.
- **Plan v9** (spec-writer, e188515): the preflight's corrections. No scope change.
  - The repository's own `.atd` still has a `passthrough` provider, in no chunk: harmless,
    the setting is ignored. `ATD.md`'s IDE agent fallback (two places) is for chunk 13.
- **Chunk 10a** merged (1712ef0). The comparison shows no difference beyond the Semantic
  column; the four planted changes are reported. 91 files, 5,190 lines out, 524 in.
  1 agent, 46 tool calls, 5.4M tokens in, 53k out, largest context 235k, $1.64.
  - `imports-allowed.txt` lost 16 lines: only `exploration` to `cosine`, `ollama` and
    `store` are left, for 10b. The size list lost 3 lines.
  - **Fault found:** `atd config <unknown word>`, so `config bloating-factor` too, prints
    the help with status 0. Sent to spec-writer to place.
  - `map` without `--atom` embeds the intent once before the search, so that a server
    without an embedding model is an error and not an empty answer.
  - Left over: the `text_generation` task, which nothing uses, in `config model` and
    `init`; `testdata/golden/prompts/chat_manifesto.txt`. Sent to spec-writer too.
  - For the sync: `service_atd_tiered_provider` still has the passthrough steps and the
    `audit_*` tasks. `requirement_atd_model_commands` gets no test link, as the rules say.
- **Plan v10** (spec-writer, 3804a7a): 10a's leftovers. Chunk 11 gets a seventh fault,
  the unknown word after `config` or `workspace`; `text_generation` goes in 10b and 11,
  the unused golden file in 10b; the search embeds a query once, in a workspace too.
  10b and 11 both change `config.go`: in that order, never side by side.
- **Chunk 10b** merged (db9f5fa). The comparison shows no difference. The list of import
  exceptions is empty: no package below `indexer` imports model code.
  1 agents, 24 tool calls, 1.6M tokens in / 27k out, max context 109k, $0.68 at API prices
  - **Fault found,** older than this chunk: when the embedding fails, `search --query`
    announces a literal search that looks in no directory, so it finds nothing. The spec
    (section 9) promises that search. Sent to spec-writer for chunk 11.
  - For the sync: `mechanic_search_semantic` has its link tags now; the steps are in
    `semanticSearch`, `indexEntries` and `rank`, in `atd/pkg/indexer/search.go`.
  - For the architect at the gate: new dependency, `indexer` to `cosine`; `cmd` calls
    `indexer` for the search. No cycle.
- **Plan v11** (spec-writer, 42a744c): the literal fallback of `search --query` is chunk
  11's eighth fault, with `--scope`, `--limit`, its heading and its notice on stderr. An
  index that can't be read falls back too, which the spec doesn't mention: left as it is.
- **Chunk 11** merged (9d4b51d). 5 differences in the comparison: three counts of `links`
  and the starting atom of two projects. The driver read the 20 tags that left `links`:
  all prose. The starting atom isn't in the chunk's Done when but is its Scope: accepted.
  1 agents, 39 tool calls, 4.1M tokens in / 52k out, max context 204k, $1.41 at API prices
  - An index that can't be read is now an error (status 1), no longer a search of nothing.
  - For chunk 14: `config` and `workspace` now load the `.atd` even without a word, so a
    broken one would make bare `atd config` fail.
  - **Faults found,** older: a `--set` field without `=` is ignored in silence; a negative
    `--limit` panics in the search by meaning; in a workspace, `map`'s notice of a literal
    search goes to stdout. All sent to spec-writer to place after this wave.
  - For the architect at the gate: at run time `indexer` calls back into the `search`
    command (`SearchOptions.OnFallback`). No new import, no cycle.
  - For the sync: `req_tech_debt_backlog` says `atd trace` lists the atoms; it does only
    after `atd weave`.
- **Plan v12** (spec-writer, 321799f): chunk 11's leftovers, in chunks 14, 15 and 18; the
  three older faults are real. Bare `config` and `workspace` go on printing their help
  with a broken `.atd` (chunk 14): settled where the spec is silent, to tell the owner.
  - For the sync, master spec section 3, "Tags": a tag without brackets counts only when
    its word is an existing atom's ID. `service_atd_init` can name `pre-commit.saved`.
- **Chunk 12** merged (ee16c15). Go 1.27.5 and the three modules at G3's versions; only
  `go.mod` and `go.sum` changed. The comparison shows no difference. A real index of this
  repository written by the old binary (3,054 chunks) gives the new one the same answers
  to 18 searches.
  1 agents, 18 tool calls, 549k tokens in / 8k out, max context 44k, $0.23 at API prices
  - **Fault found,** older: `atd index` ends with status 0 and "Indexed 0 chunks" when
    every embedding fails. This repository's `.atd` gets there: it gives its embedding
    model the task `embedding`, where the code looks for `embed`.
- **Gate** (2026-12-24, 12 cores, one after another), all pass: `verify-race` 51 s,
  `coverage-floors` (exploration 81.7, coverage 85.1, atom 88.1), `dogfood`,
  `dogfood-quick`, `tests/install_test.sh`, the comparison script's own tests, and the
  comparison with fe265ae: 5 differences, all in the accepted list, 8 projects, 264
  commands, 31 s.
- **Structural review** (architect): ON COURSE. The imports match the design, no cycle, and
  nothing merged breaks what chunks 14 to 19 assume.
  - The `index` fault is wider: a passage that fails never comes back, and a run where all
    fail erases the old rows of a changed file. Fixed in this wave, by chunk 20.
  - `SearchOptions.OnFallback` breaks growth rule 2: chunk 14.
  - `specs/architecture.md` isn't due: only if work stops after this wave, before I1.
  - `growth.md`, rule 3, still says "with exceptions until chunk 10b": a status note in a
    signed file, to tell the owner.
- **Plan v13** (spec-writer, 15a1498): chunk 20 inserted (D29); O10 opened; the index
  doesn't record its model, left out of v1 as a known weakness.
  - After I1, delete the indexes in `~/.cache/atd/` and index again: the fix doesn't repair
    the holes of an index already written.
- **Peek for chunk 20** (documentalist): PROCEED, no capture needed. For the sync, beyond
  the chunk's Revisions: `requirement_atd_model_commands` gets a sentence on the partial
  case (D29); `service_atd_tiered_provider`, an empty vector is a failure;
  `mechanic_index_schema` and `service_atd_index` still put the database in the docs
  directory.
- **Chunk 20** merged (34a7669). The comparison shows no difference; the race detector
  passes on the three packages. `store` is written through `ReplaceFile` only (chunk 14).
  1 agents, 20 tool calls, 1.2M tokens in / 31k out, max context 105k, $0.68 at API prices
  - A passage the model always refuses keeps its whole file out of the index, with status 1
    each time. Files are embedded one after another, so small files index more slowly.
  - For the sync: `mechanic_index_chunking` says files are found with `git ls-files`; the
    code walks the tree.
- **Found before M1:** the embedding model refuses passages dense in tokens, from about
  4,100 characters, where atd cuts at 8,000: 13 of 38 sampled passages over 3,000
  characters, in seven projects. The old atd dropped the passage; chunk 20 left the whole
  file out. Its builder corrects it: such a passage is cut in two and tried again.
- **Dependencies** (security-advisor, dcff0dd): CLEAR. 53 findings gone (Go 41, SQLite 12);
  the 20 left are the extension's packages, for chunk 9. `.tech` is up to date.
  - The installed atd keeps the 53 until I1. The daily sweep reads `~/work/atd`, on another
    branch and without `.tech`, so it doesn't watch atd's platforms: to tell the owner.
- **Chunk 20, correction** merged (ee2de0c): a passage refused for its length is cut in two,
  down to 200 bytes, and stored in parts; the cut at 8,000 no longer splits a character. The
  refusal is known by Ollama's words (`exceeds the context length`): if a version changes
  them, the file is left and named.
  - For the sync: `mechanic_index_chunking` says so too.
- **Gate, run again** at 008e9ad after chunk 20 (2026-12-24, four parts side by side, each in
  its own clone), all pass: `verify-race` 40 s, `coverage-floors` (81.7, 85.1, 88.1),
  `dogfood`, `dogfood-quick`, `tests/install_test.sh`, the script's own tests, and the
  comparison with fe265ae: the same 5 accepted differences.
- **Plan v14 and the spec's sync** (spec-writer, d8dd3a5): the marks of what this wave built
  are off; those left belong to chunks 14 to 19. Section 9 says a passage too long for the
  model is indexed in parts.
  - For the next plan revision, chunk 18: the refusal to change a STABLE BUSINESS atom still
    says "or force:true (MCP)" (`atd/pkg/atom/update.go`, `edit.go`).
  - For the milestone's close: `coding-rules.md`'s heading "Size limits [Not built]" and
    `architecture.md`'s link to it.
- **Documentation sync** (documentalist, 62fa071, 41522d8): 13 atoms retired, 82 left; 19
  brought up to date; 4 link tags added; the baseline lost 9 lines. No `--force`.
  - `specification_atd_config` has no code tag: one on `Config` would take `config.go` over
    its size line. Chunk 14 can add it.
  - O10: `service_atd_index` says Nomic must be there, `service_atd_tiered_provider` says
    any `*` model may serve, as the code does. The answer changes one or the other.
  - Older drift: `module_atd_exploration` still points under `scripts/` (chunk 14).
- **M1** (Ollama 0.40.21, `nomic-embed-text` and `llama3.2`, a clone of this repository, the
  atd of a51b4a3 and that of this wave): `index` stores as many passages (688, then 3,482)
  and three searches answer the same, to the character. The three forms of `map` give the
  same shape of answer with status 0; their wording is the model's. `index` in full takes
  387 s, against 369.
  - Two files dense in tokens, a C source and a literal: the old atd stored 476 of 13,898
    characters of the first and said nothing in its status; the new one stores both whole.
- **Gate, a last time** at fa0d702, after the sync: all pass, the same 5 accepted
  differences. `doc-ids compare` finds no collision with `main`.
- **Figures:** 13 agents, 382 tool calls, 35.2M tokens in / 366k out, max context 242k, $18.12 at API prices. spec-writer 31 %, chunk builders 27 %,
  driver 21 %, documentalist 12 %, architect 6 %, security-advisor 3 %.
- **The owner decided** (2026-12-24): the merge and the push; O9, corrected (cbc85e0); the
  Contract stays at 2.0; O10, only a model given the task `embed` makes embeddings, built
  in chunk 14. Recorded as D31 to D34, plan v15 (adf4982).
- **Waiting for the owner:**
  1. G2 then I1: dev_team's reference and skills, then the install. After it, delete the
     indexes in `~/.cache/atd/` and index again.
  2. Answered after the merge (2026-12-24): `ancestry_complete` is true when every ancestor
     is STABLE, or failing that DRAFT; never with a retired one. Neither the atom nor the
     code says so today. To build in wave 4. The atom's smaller mismatches: no `context`
     field, `code_links` and `test_links` are lists of strings, its source is
     `atd/pkg/exploration`.
  3. `~/work/atd`, on `feat/atd-place` and without `.tech`, is what the daily sweep reads.
- **For the next driver:** wave 4 is chunks 14, 15, 9; G3 is open for 9. 14 and 15 change
  the same files and go to one owner session if its context allows. `agent-stats` finds a
  chunk only when its branch is named in the first 700 characters of its brief.
- **GitHub's checks** on the merge (bb60a13) pass. Branch `v1-w4` is cut from it, in
  `~/work/atd-wt/v1-w4`, for the ruling above: wave 4 itself hasn't started.
- **G2 and I1** (2026-12-24, on the owner's yes): the reference and skills are updated, then
  the binary of bb60a13 is installed by hand, by the script's steps, without the extension:
  its files haven't changed, and the script would drop the installed copy's `node_modules`.
  `links --staged` passes in three projects, and `lint` answers as the old binary does.
  The old indexes are deleted (702 folders, 2.6 GB): each project runs `atd index` again.
- **The owner's rulings after the merge** are D35 to D37, plan v17 (eeb7f65, adac31e).
- **The owner's rule on atoms** (2026-12-24): atoms hold business facts and what follows
  from them. Tooling (telemetry, logging, test tools, install scripts) gets none unless it
  is asked for as a business requirement. It is in dev_team's `documentalist`.

## Wave 4: projects and references

Chunks 9, 14, 15, in that order, on branch `v1-w4`, cut from bb60a13. Started 2026-12-24.

- **G3 for chunk 9** (security-advisor, 385166e for `.tech`): cleared. Tried on a copy: the
  20 findings go to 0, without `overrides`.
  - Exact pins: `vis-network` 9.1.13, `eslint` 8.57.1, `@types/vscode` 1.60.0 (to match
    `engines.vscode`), `@types/node` 20.19.43. Removed: `@types/mocha`, `mocha`,
    `@typescript-eslint/eslint-plugin` and `parser`, `typescript`, `esbuild`.
  - The lockfile is made again from nothing (`rm -rf node_modules package-lock.json && npm
    install`): over the old one, 10 findings stay.
  - Tests use `node:test`; `extension/test/suite.js` needs `mocha` and goes. The scripts
    `compile`, `watch` and `package` go. CI: Node 24, `npm ci`, lint, tests.
  - ESLint 8 is no longer maintained. It has no advisory and only serves development.
  - Before I2: `npm ci --omit=dev` in `extension/`, or the installed graph has no library.
- **Preflight** (documentalist): 9, 14 and 15 PROCEED. 14 and 15 need no capture: their
  atoms hold the interface between them.
  - Captured for 9: `mechanic_vscode_rename_atom`, `mechanic_vscode_switch_project`. The
    commit hook refuses them until they have tests, so chunk 9's branch commits them with
    its tests, and 9 goes first. The baseline gains no line.
  - For the sync, if the code renames them: `rule_atd_governance_graph_isolation` names
    `weaveSingleProject` and `weaveWorkspace`; `mechanic_search_semantic`, `SemanticSearch`.
- **Plan v18** (spec-writer, fc09fc2): the Revisions the preflight found missing, in 9, 14,
  15, 18 and 19. The marks on the explorer's graph are narrowed at this wave's sync, and
  come off with chunk 16. `extension/tsconfig.json` stays, for the editor.
- **O13, for the owner,** before wave 5's preflight: two older weaknesses in the extension's
  hover and graph page. Proposed: fixed in chunk 19.
- **Chunk 9** merged (b769933). The whole output is read, a rename waits for `update`, 19
  tests pass, and `cve-watch` finds nothing in the extension.
  1 agents, 31 tool calls, 1.9M tokens in / 40k out, max context 108k, $0.85 at API prices
  - For the gate: the baseline loses its two extension lines, for the two captures.
  - `specification_vscode_atd_linker`'s tag in `extension.js` stays file-wide: moving it
    changes the baseline's count of such tags.
  - For chunk 19: `lib/graph-page.js` holds the graph page (O13's proposal named a new
    `lib/render.js`). atd still runs from the workspace's root, so a rename in a workspace
    of several projects isn't shown to be right yet; only `atdOptions` has to change.
  - If `weave` fails after a rename, the file is renamed: the extension says so and opens it.
- **Plan v20** (spec-writer, b3cb00a): chunk 19 runs atd, renames included, from the open
  file's directory; O13 uses `lib/graph-page.js`.
- **Chunk 14** merged (c7eca38). 580 tests pass. The comparison with its base: no difference
  on the seven other projects; 14 in this repository, all from the files below.
  1 agents, 67 tool calls, 7.8M tokens in / 115k out, max context 359k, $6.21 at API prices
  - **This repository drops 56 files,** those of a nested project (one with its own `.atd`),
    which are now that project's only: `atd/testdata/fixture_project` (`docs/`: 9 atoms,
    `src/`: 5 files), `atd/testdata/fixture_workspace/zzfix_a` and `zzfix_b` (one atom and
    2 files each), `test-fixtures/workspace-workflow` (`backend`: 1 atom, `frontend`: 2),
    `test-workspace` (`project-a`: 1 atom, 1 file; `project-b`: 1 atom, `docs/recap.md`,
    1 file), `tests/trace` (27 atoms, `src/logic.go`, `tests/logic_test.go`). The cause is
    "one file, one project", not the git rule. Its atoms go from 126 to 84.
  - **It adds 10,** files whose name or directory starts with a dot, which the git rule
    counts: `.atd`, `.github/workflows/ci.yml` and `live.yml`, `.gitignore`, `.tech`, the
    `.atd.workspace` of `atd/testdata/fixture_workspace`, `test-fixtures/workspace-workflow`
    and `test-workspace`, `extension/.eslintrc.json` and `.gitignore`.
  - The seven others drop no committed file and add 6 to 42 of the same kind, without any
    change in what the compared commands print.
  - Its context passed 280k, so chunk 15 goes to a fresh owner.
  - Two tags in `atd/scripts/setup_test_workspace.sh`, a sample written by the script, now
    name no atom: chunk 15's owner fixes them first, in a commit of their own.
  - **The baseline has to be regenerated before the sync's first commit:** until then
    `dogfood-quick` fails, and the hook with it on a commit that stages an atom.
  - For the sync: `CLAUDE.md`, line 72, gives the coverage floors without `workspace` 80.
  - For the owner: a key of the wrong type in `.atd` is passed over in silence, as before;
    one project has one, and refusing it stopped every command there.
- **Two gaps after chunk 14** (spec-writer, ad816c6): a broken `.atd.workspace` stops the
  commands (D38, now in the spec). O14: warn about a key of the wrong type, proposed for
  chunk 17.
  - **O15, a regression of chunk 14:** a broken `.atd` in one listed project stops the
    commands of the others, commit hook included; the atd of wave 3 doesn't. Proposed: the
    others treat it as a project that isn't on the machine, in chunk 16. To settle before
    wave 5's preflight, and in any case before I2. Chunk 15 leaves it as it is.
- **Chunk 15** merged (2695497). No design condition stopped it. infinite_flow and its
  library registered together, in both orders, on clones: each gives the figures it gives
  alone (560 atoms, 541 with code, 550 with tests; 305, 214, 201), where the atd of its base
  gives the second one 0 or 242. `weave` changes no file.
  1 agents, 80 tool calls, 10.4M tokens in / 121k out, max context 365k, $6.89 at API prices
  - The comparison with its base: only `ancestry_complete`, from false to true. Over every
    atom of the eight projects, one goes from true to false: `mechanic_repl_toolkit_library`
    in writer, whose parent `repl_persona_library` doesn't exist.
  - Registered together, the library's `eslint.config.js:9` gets a suggestion from the
    other project. The unknown tag itself is reported either way.
  - Built early: chunk 17's two `lint` errors.
  - Found, not fixed: in an unlisted project under a workspace, `map` searches the listed
    projects' indexes only; `check --since` takes an edited `.atom.md` outside the docs path
    for one of its atoms; `CrawlWorkspaceDocs` serves only tests; a listed project named
    `shared` or `parent`, away from the root, can't be referenced.
  - Until chunk 16, `weave` adds no new dependent to another project's atom.
  - O15's fix stays within `registry.go` and `project.go`.
- **Baseline** regenerated: six lines gone, and the count of file-wide tags from 27 to 10.
- **Gate** at 6c52fbf (2026-12-24, 12 cores, one after another), all pass: `verify-race`
  72 s, `coverage-floors` (exploration 83.3, coverage 85.1, atom 88.5, workspace 90.6),
  `dogfood`, `dogfood-quick`, `tests/install_test.sh`, the comparison script's own tests, the
  extension's lint and tests. The comparison with fe265ae, 42 s: 88 differences in 264
  commands, 70 of `ancestry_complete`, 4 accepted before, 14 in this repository from its
  nested projects.
- **Dependencies** (security-advisor, 06881d6): CLEAR, 0 findings, from 20. No Go dependency
  changed. ESLint 8 is no longer maintained; the CI actions could move to newer releases.
- **Structural review** (architect, at 6c52fbf): ON COURSE. `workspace` is the only owner of
  projects, files, settings and references; no cycle, no import exception. Conditions 4a and
  4b of the design are met. Its findings are for wave 5's plan:
  - O15 is wider: a listed project whose files git can't list, a broken `.atd` at an unlisted
    root, and `map` stop the others too. It proposes a chunk of its own, before 16, with O14.
  - Two older faults for that chunk: `check` takes an `.atom.md` outside the docs path for an
    atom, and deleting one can hide a lost link; `map` in an unlisted project never searches
    its own index. A project may also be named `shared` or `parent`, which nothing can cite.
  - 16 is near the size limit and gets a split rule and a fresh owner; its text has four
    gaps, one of them an atom that can't be parsed, whose references `weave` drops in silence.
  - 17 is smaller, its two errors being built; `lint` hides why an atom can't be parsed. 19
    must compare `target_id`, not `id`.
- **Documentation sync** (documentalist, f35fc3e): 30 atoms brought up to date, 2 link tags
  added; `--force` once, on `contract_atd`, for its mark. The baseline doesn't change.
  - **Found, a fault of chunk 14:** `check --since` misses a lost link when the deleted file
    is under a dot-directory, `vendor`, `node_modules`, `dist` or `build`, which are now
    scanned. To fix before I2.
  - Older: a rename rewrites the tags of a nested project (18); `stats --workspace` counts a
    shared ID once, and its orphans use the current project's settings (16).
  - Two atoms differ from the code since before the wave: the extension's graph said to come
    from `atd crawl`, and `crawl --src`, which does nothing.
- **Plan v21 and the spec's sync** (spec-writer, 3d56378, b1ee0fe): chunk 21 proposed for
  wave 5, always split (21a, faults; 21b, O15 and O14), before 16; every "(Not built)" mark
  has a chunk that takes it off. O17 opened: the extension's "Full System Graph" shows one
  atom's neighbourhood.
- **Gate, run again** at b1ee0fe, after the sync: all pass, the same 88 differences by kind
  and number. `doc-ids compare` finds no collision with `main`.
- **Figures:** 12 agents, 455 tool calls, 46.0M tokens in / 535k out, max context 365k, $33.14 at API prices.
  senior-executor 40 %, spec-writer 24 %, driver 20 %, documentalist 7 %, architect 5 %,
  chunk-builder 3 %, security-advisor 2 %. Over 350k: 14 and 15, each a move of every
  caller, 1.3 to 1.5 times what `chunk-cost` projected.
- **Waiting for the owner:** the merge into `main`, then the push; chunk 21 (G5); O13, O14,
  O15 and O17 (G6), before wave 5's preflight. Nothing is installed from this wave.
- **For the next driver:** wave 5 is 21a, 21b, 16, 17, 19. Once the owner has answered,
  spec-writer writes the answers in the spec and the plan first. 16 gets a fresh owner. Run
  `agent-stats` from dev_team's directory, with `--release v1`. The extension's CI job runs
  for the first time at the push. dev_team's `references/atd-atoms.md` still shows
  `crawl --src`, which does nothing.
- **The owner decided** (2026-12-24): the merge and the push; chunk 21; yes to O13, O14, O15
  and O17, as recommended. spec-writer writes them on wave 5's branch.
