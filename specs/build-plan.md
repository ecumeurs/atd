# atd, first version (v1): build plan

Status: v21 (2026-12-24): after wave 4's structural review and sync, chunk 21 added to
wave 5, 16 to 19 corrected. **Chunk 21 waits for the owner's approval (G5),** and what is
marked *proposed* for the answers to O13, O14, O15 and O17 (G6). The rest: the
architect's verdict is STRUCTURE OK; approved by the owner, 2026-12-23. Written
from the [master spec](master-spec.md) and [design.md](design.md), both approved
on 2026-12-22, and from the atoms of 5448979 and fe265ae. The model is dev_team's `build-plan-model.md`; this file
states only what differs from it. "Items" are those of the spec's
[definition of done](master-spec.md#definition-of-done).

## Read first

- **"[Not built]" in the spec and "(Not built)" in an atom mark work to do,**
  even where `atd check` shows the atom as linked: the tag sits on the code that
  will change.
- **`CLAUDE.md` and `AGENTS.md` describe another project** until chunk 5 is
  merged. Ignore them in chunks 1 to 4.
- **The atd on the PATH is not the one being built.** It still serves every
  project's commits. Use the binary built in the worktree; install nothing
  (gates I1 to I3).
- **atd's own atoms and checks move with it.** Its commit hook uses the PATH's
  atd, its gate the code of the branch.

## Gates

| Gate | What | Cleared by | Blocks | Status |
|---|---|---|---|---|
| G0 | The architect's verdict on this plan, then the owner's approval | architect, owner | all | done (2026-12-23): STRUCTURE OK, then the owner's approval, the 96 atoms and the two usage atoms to retire included |
| G1 | `~/.config/opencode/opencode.jsonc` stops starting `atd serve` | top-level session, on the owner's yes | 7b, I1 | done (2026-12-23): entry removed; a running OpenCode service drops it at its next restart |
| G2 | dev_team's `references/atd-atoms.md` and its `atd-cold-start`, `atd-post-task-sync`, `atd-preflight` and `atd-spec-ingestion` skills stop naming dropped commands and options (both ports) | top-level session, on the owner's yes | I1 | done (2026-12-24): dev_team 3b91aa1 |
| G3 | Versions to move to: Go modules, SQLite binding, the extension's packages | security-advisor (dependency check before 9 and 12, and again after each) | 9, 12 | done (2026-12-24): versions for 12 and 9 in the wave log |
| G4 | **Owner's stop.** After wave 5: the results on copies of infinite_flow and its library registered together, both orders, and a `weave` in each. With them, the time `stats --workspace` takes when the root isn't registered and isn't a git repository, as `~/work` would be: its files are then found by a walk. Until then nobody creates a workspace file in `~/work` | the owner | 13, 18, I2 | open |
| G5 | The owner's approval of chunk 21, which wasn't in the plan approved on 2026-12-23. On a yes, a decision records it and the sentence on `shared` and `parent` in section 8 of the spec loses its *(proposed)*. If refused, its faults are listed as known weaknesses and 16 depends on 15 alone | the owner, before wave 5's preflight | 21, 16 | open |
| G6 | The owner's answers to O13 to O15 and O17 ([open questions](open-questions.md)). On a yes, `spec-writer` writes it in the spec and takes the *proposed* off here; on a no, the lines so marked go | the owner, before wave 5's preflight | 21b (O14, O15), the marked parts of 19 (O13, O17) | open |
| M1 | With a real model: `index`, `search --query` and the three forms of `map` on a clone answer as before chunk 10 | wave driver, wave 3's gate (Ollama on this machine) | I1 | done (2026-12-24): same answers |
| M2 | The extension in VS Code: a tag's link and hover, the tree, the graph, a project switch, and a rename in a project of a workspace whose root has no `.atd` | the owner, or the driver if they prefer, wave 5's gate | I2 | open |
| I1 | Install the binary of wave 3 (the drops, one module, the small faults) | top-level session, on the owner's yes | release | done (2026-12-24): bb60a13; the one before is `atd.previous` |
| I2 | Install the binary and the extension of wave 5 (files, references, `weave`) | top-level session, on the owner's yes | release | open |
| I3 | Install the released binary and extension | top-level session, on the owner's yes | release | open |

After each install, `atd links --staged` and `atd lint` are run in two other
projects before anyone goes on. The previous binary is kept beside it until the
next one.

There is no data gate: the repository has no data register, and atd holds
nothing about people.

**Where the work can stop.** Not after wave 4: `weave` is then between two rules,
so nothing is installed from it. Stopping after wave 3 would take:

- G1, G2 and M1 cleared, then I1;
- chunk 13 brought forward, without what it says of renames and workspaces;
- what stays open named in the README, its marks left in the spec and the atoms:
  items 1, 4 to 12, 14 to 16 and 20, and the broken `.atd` of item 17;
- no `v1` tag, and no workspace file in `~/work`.

## Waves

| Wave | Chunks | Waits for | Status |
|---|---|---|---|
| 1. Guards | 1, 2, 3, 4, 5 | G0 | merged into `main` (2026-12-23) |
| 2. The edge comes off | 6, 7 (a, b), 8 | wave 1; G1 for 7b | merged into `main` (2026-12-24) |
| 3. Models above the engine | 10 (a, b), 11, 12, 20 | wave 2; G3 for 12 | merged into `main` (2026-12-24) |
| 4. Projects and references | 9, 14, 15 | wave 3; G3 for 9 | gate passed (2026-12-24), waiting for the merge |
| 5. Across projects | 21 (a, b), 16, 17, 19 | wave 4; G5; G6 | planned |
| 6. Rename and documents | 18, 13. Two chunks: both wait for the owner's stop, and everything else is done | wave 5, G4 | planned |

```
1 -> 3 -> 5
1 -> 4         6 -> 7a -> 7b -> 10a -> 10b -> 12 -> 20
1, 2, 4 -> 6                            |
                              10b -> 14 -> 15 -> 21 -> 16 -> G4 -> 18
5, 8, 11: no chunk waits on them         |     -> 17               -> 13
                                         +----> 19 (also after 9)
```

**Chains inside a wave.** 1 before 3 and 4, 6 before 7, 10 before 12: the second needs
only that something is gone, so there is no interface to record. 20 comes after 12
because it was found at the wave's gate, and uses nothing 12 made. 1, 3, 5 is three
long where the model allows two: it is safe because chunk 5 only names commands
this plan already fixes. 14 before 15, 21 before 16,
and 18 before 13: the interface is in atoms already written
(`module_atd_projects`, `specification_atd_atom_reference`, `module_atd_rename`),
with 21b's capture for 16.

## Workflow deltas

- **Branches:** `v1-w<n>`, `v1-c<id>-<slug>`. **κ:** 1.
- **21a, 21b and 16 each get a fresh owner.** Chunks 14 and 15 were projected at 278k and
  249k and reached 359k and 365k, 1.3 to 1.5 times as much. If a condition of
  design section 4 isn't met, work stops and goes to the owner.
- **The captures of chunk 9** are written by the wave preflight and committed by the
  chunk, on its branch, together with their tests: the commit hook refuses an atom
  whose code is tagged and has no test.
- **Extra line in a chunk, `Deletes:`** files it removes, tests included.
- **Commands.** Chunk checks: `go build ./... && go vet ./...` and the tests of
  the packages touched, from `atd/`; `make -C atd dogfood-quick`; from chunk 3
  on, the guards (`go test ./internal/guards/`); from chunk 9 on, `npm test` and
  `npm run lint` in `extension/` when it changed. Wave gate: `make -C atd
  verify-race`, `coverage-floors`, `dogfood`, and the comparison below; until
  chunk 9 puts it in CI, the driver also runs `bash tests/install_test.sh` by
  hand (Linux, with Go), at wave 3's gate above all, since I1 follows it.
- **The comparison** (chunk 2) runs on clones of arch_gm, infinite_flow,
  library-project, writer, slime_train, app-project, retro-hamsters-ds and this
  one. A chunk from 6 on that changes Go code compares with the commit it
  branched from, and only the differences its own **Done when** allows may show.
  A wave gate compares with fe265ae, and only the differences accepted so far may
  show: the driver keeps them as one list in the wave log.
- **Removing atoms.** The chunk removes code and tags and touches no atom. The
  wave sync then retires the atoms listed under **Revisions** in two commits, as
  `specification_atd_atom_retirement` says: DEPRECATED, then deleted once
  nothing links to them. Approving this plan is the owner's word for the STABLE
  BUSINESS atoms among them, which need `--force`. An atom outside the lists
  that names something removed is drift, and is reported.
- **"(Not built)" marks** come off an atom at the sync of the wave that builds
  it, and off the master spec by `spec-writer` at the same time.
- **Shared lists:** `atd/testdata/dogfood_baseline.txt`,
  `atd/internal/guards/size-list.txt`, `atd/internal/guards/imports-allowed.txt`.
  Each may only lose lines, with one exception: in the size list, a `func` or
  `nesting` line follows its item when a chunk moves or renames it, in the same
  commit and at a figure no higher than the old one; a `file` line never follows.
  A figure that shrank is lowered in the list by the chunk that shrank it. The
  baseline is regenerated by its target; a line that holds a count ("41 file-wide
  tags") may come back with a lower one. In wave 4
  it is regenerated once, at the gate, since 9 and 14 both change it: until then
  a chunk names in its report each finding `dogfood-quick` shows as new.

## Chunks

### Chunk 1 — One Go module

Status: merged (w1, 66d27a3)
Record: a44436e. As designed. The module keeps the name `atd-tools`; no version moved.
Wave: 1
Owner: builder
Depends on: G0
Architecture capture: none
Architecture doc: section 2

- Goal: one module, so that one command builds and tests everything.
- Scope: the module files, the one import that names the old module, the targets
  and CI steps that loop over two. No package moves.
- Changes: `atd/go.mod`, `atd/go.sum`, `atd/cmd/atd/main.go`, `atd/Makefile`,
  `.github/workflows/ci.yml`, `.github/workflows/live.yml`.
- Deletes: `atd/cmd/atd/go.mod`, `atd/cmd/atd/go.sum`, `atd/go.work`,
  `atd/go.work.sum`. `.tech` lists the first as a lockfile and cites it for the Go
  version: `security-advisor`'s post-change check brings `.tech` up to date at
  wave 1's gate, not this chunk.
- Interfaces: `make -C atd verify`, `verify-race`, `dogfood`, `dogfood-quick`
  and `coverage-floors` keep their names; the installed hook calls
  `dogfood-quick`.
- Spec sections: [the first version](master-spec.md#12-the-first-version), items 2
- Design docs: [design.md, section 4](design.md#4-the-order-of-the-cuts), cut 1
- Atoms: `module_atd_cli`
- Done when: `go test ./...` from `atd/` runs the commands' tests; the number of
  tests is the same as before; no `replace` and no `go.work` is left; the
  Makefile has no loop over modules.
- Verification: chunk checks, plus `make -C atd verify` and `make -C atd dogfood`.

### Chunk 2 — The comparison with today's atd

Status: merged (w1, 2f8b5b3)
Record: b1a75c4, 3ca1ddd. As planned; `__pycache__/` added to `.gitignore`.
Wave: 1
Owner: builder
Depends on: G0
Architecture capture: none
Architecture doc: none

- Goal: a script that shows whether a new binary answers as the old one does on
  real projects.
- Scope: it builds a base commit and the current tree, clones each project given
  on its command line into a temporary directory, runs both binaries, and
  reports differences in output and exit status. Read commands: `stats`,
  `check --full`, `lint`, `links`, `links --problems`, `crawl --gaps`, `query`
  on each field, `trace` on ten atoms. Writing commands, one clone per binary,
  then `git diff` of both: `update --set`, `update --replace`, `links add`,
  `weave`, a commit through the hook. `search --grep` is among the read commands.
  The hook calls the `atd` on the PATH, so each side runs with its own binary
  first on it. `update` adds missing fields in a random order today: the script
  updates atoms that already have every field, or compares added fields without
  their order. It builds from `atd/cmd/atd`, which works before and after chunk 1.
  Project names aren't in the script. No network, no model.
- Creates: `atd/scripts/compare.py`, `atd/scripts/test_compare.py`
- Design docs: [design.md, section 5](design.md#5-what-proves-that-behaviour-stayed-the-same)
- Atoms: none
- Done when: comparing a commit with itself on the eight projects reports no
  difference; a planted change in one count, one status and one written file is
  reported each time; a planted change in the hook's link check is reported,
  which proves each side ran its own binary; the original projects are untouched;
  output in a different order that means the same (`trace`'s file lists) isn't
  reported.
- Verification: chunk checks, plus the run on the eight projects.

### Chunk 3 — Guards for the coding rules

Status: merged (w1, edbe06f)
Record: 6117796. As designed. 14 lines in the size list, 42 in the import list.
Wave: 1
Owner: builder
Depends on: 1
Architecture capture: none
Architecture doc: section 2 ("What holds the direction")

- Goal: the size limits and the direction of dependencies fail the gate instead
  of waiting for a reader.
- Scope: Go only, tests excluded; the extension gets its own in chunk 9. Size:
  function 200 lines, nesting 5, file 600, measured on the syntax tree. Imports:
  the allowed ones of design section 1, with today's exceptions listed, each
  with the chunk that removes it. `rename`, which chunk 18 creates, is declared
  now: `exploration` and what is below it, never `coverage` or `indexer`. Both
  run inside `go test ./...`, so `verify` has them.
- Creates: `atd/internal/guards/size_test.go`,
  `atd/internal/guards/imports_test.go`, `atd/internal/guards/measure.go`,
  `atd/internal/guards/size-list.txt`,
  `atd/internal/guards/imports-allowed.txt`
- Spec sections: [the first version](master-spec.md#12-the-first-version), items 18
- Design docs: [growth.md](growth.md) rules 2 and 3;
  [coding-rules.md](coding-rules.md)
- Atoms: `rule_atd_model_code_above_engine`
- Done when: the lists hold exactly what is over or forbidden today; each guard
  fails on a planted case of every kind (a long function, deep nesting, a long
  file, a listed item that grew, a forbidden import, a listed exception that no
  longer exists); the message names the file, the figure and the limit.
- Verification: chunk checks.

### Chunk 4 — Tests for kept behaviour that has none

Status: merged (w1, 618e123)
Record: eb2de8d. Tests only. Status of `links --problems --json` left unpinned: it is wrong today.
Wave: 1
Owner: builder
Depends on: 1
Architecture capture: none
Architecture doc: none

- Goal: what the owner keeps is pinned before anything around it is removed.
- Scope: through the commands, on the fixture projects, offline. Exit statuses
  0 to 3 as the process returns them; `init` (refuses, `--force`, `--upgrade`,
  no hooks directory); `update --filter`; `links` in each listing form and
  `--json`; `search --grep` and `-P`; `workspace init`, `add`, `list`;
  `config list`; `index` skipping an unchanged file, with the fake provider; a
  stored example of the `trace` and `crawl` JSON, and of what `update` prints
  after a rename. The scenario tests and the
  `trace`, `map` and update cases that today go through the MCP registry are
  rewritten on the commands. Out: the small faults and everything marked
  [Not built], which get their tests where they are built.
  Three sentences in the atoms are known to be wrong, and the tests follow the
  code instead: `service_atd_search` says `-p` for paths only (the code: `-P`);
  `service_atd_index` puts the index in docs as `.atd_index.db` (the code: under
  `~/.cache/atd/`); `service_atd_trace` says "CUSTOMER layer" (the code:
  business). Chunks 10 and 6 list the corrections under **Revisions**.
- Creates: `atd/cmd/atd/cmd/exit_status_test.go`,
  `atd/cmd/atd/cmd/init_command_test.go`,
  `atd/cmd/atd/cmd/listing_commands_test.go`,
  `atd/cmd/atd/cmd/index_command_test.go`, `atd/testdata/golden/trace.json`,
  `atd/testdata/golden/crawl.json`, `atd/testdata/golden/update_rename.txt`
- Changes: `atd/cmd/atd/cmd/scenario_test.go`,
  `atd/cmd/atd/cmd/workspace_integration_test.go`,
  `atd/cmd/atd/cmd/golden_test.go`, `atd/cmd/atd/cmd/update_test.go`
- Interfaces: `Sandbox`, `Golden` — `atd/pkg/testutil/testutil.go`;
  `InstallOllama` — `atd/pkg/testutil/fakeprovider/fakeprovider.go`
- Spec sections: [writing](master-spec.md#6-writing-atoms-and-tags),
  [checking and reading](master-spec.md#7-checking-and-reading)
- Atoms: `service_atd_init`, `service_atd_links`, `service_atd_search`,
  `mechanic_search_grep`, `service_atd_index`, `service_atd_crawl`,
  `service_atd_trace`, `service_atd_update`, `service_atd_check`,
  `specification_atd_config`, `requirement_atd_workspaces`,
  `rule_atd_new_link_problems_fail`, `rule_atd_check_empty_scope_is_not_a_pass`,
  `rule_atd_check_strict_is_opt_in`, `rule_atd_update_passage_must_match_once`
- Done when: no test of a kept command imports `pkg/mcp`, apart from the MCP
  server's own; each behaviour of the scope has a test that fails when the
  behaviour is broken by hand.
- Verification: chunk checks.

### Chunk 5 — atd's own project instructions

Status: merged (w1, a64158d)
Record: 8f64186. As planned; 157 lines, `AGENTS.md` links to `CLAUDE.md`.
Wave: 1
Owner: builder
Depends on: 1, 3
Architecture capture: none
Architecture doc: none

- Goal: an agent opening this repository reads atd's rules, not UpsilonBattle's.
- Scope: what atd is, in a few lines; how to build, test and check it; where the
  documents are; the coding rules, whole; the "Declared intent" section. Under
  200 lines. `AGENTS.md` is a link to `CLAUDE.md`, so they can't differ. The
  commands are named as they are after chunks 1 and 3.
- Changes: `CLAUDE.md`, `AGENTS.md`, `specs/coding-rules.md` (one line at its
  top: the rules now live in `CLAUDE.md`)
- Interfaces: the guards and their commands — chunk 3
- Design docs: [coding-rules.md](coding-rules.md), [growth.md](growth.md)
- Atoms: none
- Done when: `CLAUDE.md` has "Declared intent" and "Coding rules" sections, each
  rule marked checked (with its command) or reviewed; nothing in either file
  names UpsilonBattle, the MCP server or a command that is going.
- Verification: chunk checks; every command quoted is run at the wave gate.

### Chunk 6 — Remove the web UI

Status: merged (w2, 9f668b4)
Record: 6d66bfc; no difference from the spec or the design.
Wave: 2
Owner: builder
Depends on: 1, 2, 4
Architecture capture: none
Architecture doc: section 8

- Goal: the web UI, its chat and its dependencies are gone.
- Scope: `webui`, `chat`, all of `llmservice`. Its fallback helper, still called
  by six commands, moves next to them until chunk 10a. The `webui` field leaves
  `Config`, so a new `.atd` no longer gets it. The `webui` keys of
  `.atd` are still accepted. `.gitignore` loses the lines of the web UI and of
  what chunk 8 removes.
- Creates: `atd/cmd/atd/cmd/ide_fallback.go`
- Changes: `atd/cmd/atd/cmd/compare.go`, `atd/cmd/atd/cmd/congruence.go`,
  `atd/cmd/atd/cmd/fix.go`, `atd/cmd/atd/cmd/map.go`,
  `atd/cmd/atd/cmd/reconcile.go`, `atd/cmd/atd/cmd/trace.go`,
  `atd/cmd/atd/cmd/mcp_docs_equality_test.go`, `atd/config/config.go`,
  `atd/pkg/testutil/fakeprovider/fakeprovider.go`, `atd/go.mod`, `atd/go.sum`,
  `.gitignore`
- Deletes: `atd/pkg/webui/`, `atd/pkg/chat/`, `atd/pkg/llmservice/`,
  `atd/cmd/atd/cmd/webui.go`
- Shared: `atd/testdata/dogfood_baseline.txt`,
  `atd/internal/guards/size-list.txt`, `atd/internal/guards/imports-allowed.txt`
- Spec sections: [what atd is not](master-spec.md#11-what-atd-is-not)
- Design docs: [design.md, section 4](design.md#4-the-order-of-the-cuts), cut 2a
- Atoms: `module_webui`
- Revisions: retire the 56 `*webui*` atoms. Before their files can be deleted,
  three come off the `dependents` of kept atoms: `requirement_webui_platform`
  (`domain_atd_philosophy`), `rule_webui_health_classification`
  (`domain_atd_structure`) and `ui_webui_heatmap_explorer`
  (`rule_atd_atom_overrides`). `service_atd_trace`: "CUSTOMER" becomes
  "BUSINESS", "When triggered from the API" goes, and its source file is
  `atd/cmd/atd/cmd/trace.go`.
- Done when: no package or command of the web UI is left, nor any tag on its
  atoms; `gin` and `genai` are gone from `atd/go.mod`; an `.atd` holding a
  `webui` block still loads; the comparison is identical.
- Verification: chunk checks, plus the comparison.

### Chunk 7 — Remove heatmap, roadmap and the MCP server

Status: merged (w2, 7a e3ae670, 7b 08b3df8)
Record: 7a: 1b3c1ed, 7b: a2bc112; no difference from the spec or the design.
Wave: 2
Owner: builder
Depends on: 6, G1 (for 7b)
Architecture capture: none
Architecture doc: section 8

- Goal: the two unused reports go, then the server that was their last caller.
- Scope: 7a and 7b below. What only the server called goes with it:
  `runConfigUpdate` (`config`'s task-to-model writing), `runCoverageCheck`,
  `runIndex`, `runFullAudit`, and `coverage.GenerateReport`, which only
  `runCoverageCheck` called. The kept tests that call `runCoverageCheck` or
  `GenerateReport` call `coverage.Run` instead, with the same assertions, golden
  files and test links. 7a puts a `@test-link` to `rule_atd_atom_overrides` on
  `TestBuildContentParseRoundTrip`, which checks that the `heatmap` field is
  kept: the atom's only test link goes with `heatmap_test.go`.
- Changes: 7a: `atd/cmd/atd/cmd/mcp_tools.go`,
  `atd/cmd/atd/cmd/mcp_contract_test.go`,
  `atd/cmd/atd/cmd/mcp_docs_equality_test.go`,
  `atd/cmd/atd/cmd/mcp_schema_completeness_test.go`,
  `atd/cmd/atd/cmd/mcp_schema_honesty_test.go`,
  `atd/pkg/atom/roundtrip_test.go`.
  7b: `atd/cmd/atd/cmd/config.go`, `atd/cmd/atd/cmd/check_coverage.go`,
  `atd/cmd/atd/cmd/check_coverage_test.go`, `atd/cmd/atd/cmd/golden_test.go`,
  `atd/cmd/atd/cmd/index.go`, `atd/cmd/atd/cmd/audit.go`,
  `atd/pkg/coverage/coverage.go`, `atd/pkg/coverage/coverage_test.go`,
  `atd/pkg/testutil/testutil.go`
- Deletes: 7a: `atd/cmd/atd/cmd/heatmap.go`, `atd/cmd/atd/cmd/roadmap.go`,
  `atd/pkg/exploration/heatmap.go`, `atd/pkg/exploration/heatmap_test.go`.
  7b: `atd/pkg/mcp/`, `atd/cmd/atd/cmd/serve.go`,
  `atd/cmd/atd/cmd/mcp_tools.go`, the five `mcp_*_test.go` files and
  `atd/cmd/atd/cmd/audit_mcp_scoping_test.go`,
  `atd/cmd/atd/cmd/config_test.go`.
- Shared: `atd/testdata/dogfood_baseline.txt`,
  `atd/internal/guards/size-list.txt`, `atd/internal/guards/imports-allowed.txt`
- Spec sections: [what atd is not](master-spec.md#11-what-atd-is-not)
- Design docs: [design.md, section 4](design.md#4-the-order-of-the-cuts), cuts
  2b and 2c
- Atoms: `rule_atd_atom_overrides`, `module_atd_cli`
- Revisions: 7a: retire `mechanic_atd_heatmap_calculation` and
  `service_atd_roadmap`. 7b: retire the 24 `api_atd_serve_*`, `api_atd_mcp_ops`,
  `service_atd_serve`, and `specification_atd_test_links`: its command existed
  only as a server tool, and its tag is defined in
  `specification_atd_link_placement`. Take the server and the web UI out of
  `specification_atd_atom_retirement`, and the "MCP Tool" line out of
  `service_atd_search` and `service_atd_index`. Before the retired files can be
  deleted, their IDs come off the `dependents` of kept atoms: 7a:
  `service_atd_roadmap` (`module_atd_cli`) and `mechanic_atd_heatmap_calculation`
  (`rule_atd_atom_overrides`); 7b: `service_atd_serve` and
  `specification_atd_test_links` (`module_atd_cli`), and `api_atd_serve_lint`
  (`service_atd_lint`).
- Done when: 7a: neither command nor any function computing heat is left. 7b: no
  code speaks the protocol or listens on a port; nothing is left that only the
  server called: `deadcode ./cmd/atd`, run before and after 7b, lists no function
  that it didn't list before. An atom with a `heatmap` field still parses and
  keeps it.
- Verification: chunk checks, plus the comparison after each half.
- Split rule: always split. 7a: heatmap and roadmap. 7b: the MCP server. If G1
  isn't cleared, 7b moves to wave 3 and chunk 10 waits for it.

### Chunk 8 — Remove the shipped skills, the harness and the broken scripts

Status: merged (w2, c9d72e6)
Record: 54a5060; no difference from the spec or the design.
Wave: 2
Owner: builder
Depends on: G0
Architecture capture: none
Architecture doc: section 8

- Goal: the repository ships the tool and the extension, nothing else.
- Scope: the files below and the install script. It stops killing running `atd`
  processes and replaces the binary by renaming a new file over it; it keeps the
  previous one as `atd.previous`; it still copies the extension, only to the
  editors that are there. `.agent/logs` stays ignored. `README.md` loses its
  section "Documentalist Evaluation" and `ATD.md` the line on
  `atd-cold-start.sh`, nothing more: chunk 13 rewrites both.
- Creates: `tests/install_test.sh`
- Changes: `compile_tools.sh`, `atd/Makefile`, `README.md`, `ATD.md`
- Deletes: `atd_management_skill/`, `.agent/rules/`, `.agent/skills/`,
  `tests/documentalist/`, `atd/atd-cold-start.sh`, `atd/atd-full-audit.sh`,
  `atd/lib/logging.sh` and its committed copy `atd/bin/lib/logging.sh`
- Spec sections: [what atd is not](master-spec.md#11-what-atd-is-not)
- Design docs: [design.md, section 4](design.md#4-the-order-of-the-cuts), cut 2e
- Atoms: none
- Done when: the script, run with a temporary home directory, installs a working
  binary while another `atd` runs, keeps the previous one, and creates no editor
  directory; nothing refers to a deleted file outside `specs/`, `issues/`, the
  README's table of issues, and the reports and notes at the root.
- Verification: chunk checks. Never run it against the real home directory.

### Chunk 9 — The extension: tests, its two bugs, its packages

Status: merged (w4, b769933)
Record: f3f4047. Also creates `extension/lib/graph-page.js`, the graph page's HTML, to keep
`extension.js` under its size limit.
Wave: 4
Owner: builder
Depends on: G3
Architecture capture: `mechanic_vscode_rename_atom` and
`mechanic_vscode_switch_project`, which its code already names. This chunk commits
them, with their entries in the two parents, in the commit that adds their tests
(Workflow deltas)
Architecture doc: section 3 ("The VS Code extension")

- Goal: the extension reads the whole of what atd prints, renames in order, and
  has tests that say so.
- Scope: running atd moves to a module that needs no editor, tested with a fake
  `atd`. A warning on the error output doesn't discard the answer; a failure is
  shown. Rename waits, stops on failure, and opens the file under the id atd
  reports. Packages at the exact versions of G3 (wave log, "Wave 4"), those it lists
  as removed gone, and the lockfile made again from nothing. Tests use `node:test`;
  the scripts `compile`, `watch` and `package` go. `tsconfig.json` stays for the
  editor's checks (`// @ts-check`): it includes `lib/`, and `noEmit` may replace the
  options that only served the build (`outDir`, `sourceMap`, `rootDir`). ESLint checks the size limits, in
  `lib/` too, with `activate` split to meet them. A CI job on Node 24 runs `npm ci`,
  the lint and the tests. In the same file, the `verify` job, which has Linux and Go, gains a step that runs
  `bash tests/install_test.sh`. Out: which file an ID means (chunk 19).
- Creates: `extension/lib/atd.js`, `extension/test/atd.test.js`,
  `extension/test/rename.test.js`, `extension/test/fake-atd.js`
- Changes: `extension/extension.js`, `extension/package.json`,
  `extension/package-lock.json`, `extension/.eslintrc.json`,
  `extension/tsconfig.json`,
  `extension/README.md`, `extension/test/extension.test.js`,
  `.github/workflows/ci.yml`
- Deletes: `extension/test/suite.js`
- Interfaces: what `update` prints after a rename —
  `atd/testdata/golden/update_rename.txt`, which the rename test reads
- Spec sections: [the extension](master-spec.md#10-the-vs-code-extension), items
  20
- Atoms: `service_vscode_linker_features`, `service_vscode_atd_ui`,
  `specification_vscode_atd_linker`, `mechanic_vscode_codelens_provider`,
  `mechanic_vscode_sidebar_tree`
- Revisions: "(Not built)" off `mechanic_vscode_rename_atom`, and off
  `specification_vscode_atd_linker` for the rename and for rule 3 (the whole output
  is read).
- Done when: an answer of 200 KB arrives whole; nothing under `extension/` needs
  `mocha`; `weave` never starts before
  `update` has ended with status 0; `.github/workflows/ci.yml` runs
  `bash tests/install_test.sh`; no function outside `lib/atd.js` starts a
  process; both new atoms have a test; `extension.js` has no function over 200
  lines; at the wave gate, the baseline has lost its two extension lines.
- Verification: chunk checks.

### Chunk 10 — Drop the other model commands, and lift the rest above the engine

Status: merged (w3, 10a 1712ef0, 10b db9f5fa)
Wave: 3
Owner: builder
Depends on: 7
Architecture capture: none
Architecture doc: sections 2, 3 ("The model side") and 8

- Goal: only `index`, `search --query`, `map` and `config model` know that models
  exist, and they fail plainly when none answers.
- Scope: 10a and 10b below. `check`'s report loses its Semantic column, which
  nothing fills any more, and the comparison learns to accept exactly that: it
  parses each row, compares ID, impl, tests, status and the summary line exactly,
  and accepts the missing column only when the base has it, the new binary
  doesn't, and every base cell is `-`. The `bloating`, `verify`,
  `diff_similarity_threshold` and `passthrough` settings are accepted and
  ignored. `init` goes on writing a `passthrough` provider until chunk 11, so the
  provider's `Type` field stays. The `verify` field leaves `Config`. `DiffSimilarityThreshold` and
  `BloatingFactor` stay until chunk 14, since `init` fills them until chunk 11,
  but are tagged `omitzero`: `init` writes the whole `Config`, and `omitempty`
  doesn't drop an empty struct. The test of `trace` in
  `congruence_workspace_test.go`, `TestTraceCmd_HasWorkspaceFlag`, is kept in a
  file of its own. In 10b, the moved search and its deprecated-atom test keep
  their `@spec-link` and `@test-link [[specification_atd_atom_retirement]]`; the
  `WorkspaceSearch` half of `workspace_search_test.go` moves to `indexer`, its
  `CrawlWorkspaceDocs` half stays. `map --file` embeds the intent once per run,
  in a workspace too: the search in `indexer` returns the embedding's error to
  `map` instead of falling back, and the extra `QueryEmbed` call in `map.go` goes.
  How `map` asks for that is the builder's choice; a project without an index is
  treated as today, and `search --query` answers as today, its fallback to a
  literal search included. `config model` no longer lists the `text_generation`
  task, which nothing uses; an `.atd` that names it stays valid.
- Creates: `atd/pkg/indexer/search.go`, `atd/pkg/indexer/search_test.go`,
  `atd/cmd/atd/cmd/trace_workspace_test.go`,
  `atd/cmd/atd/cmd/no_model_test.go`,
  `atd/testdata/golden/check_full_text.txt`
- Changes: `atd/scripts/compare.py`, `atd/scripts/test_compare.py`,
  `atd/cmd/atd/cmd/golden_test.go`, `atd/pkg/coverage/coverage.go`, `atd/pkg/coverage/coverage_test.go`,
  `atd/cmd/atd/cmd/check_coverage.go`,
  `atd/cmd/atd/cmd/check_coverage_test.go`, `atd/cmd/atd/cmd/trace.go`,
  `atd/cmd/atd/cmd/map.go`, `atd/cmd/atd/cmd/map_test.go`,
  `atd/cmd/atd/cmd/map_llm_test.go`, `atd/cmd/atd/cmd/live_llm_test.go` (10b: it
  calls `exploration.SemanticSearch`),
  `atd/cmd/atd/cmd/map_link_recommendation_known_defects_test.go`,
  `atd/cmd/atd/cmd/config.go`,
  `atd/cmd/atd/cmd/listing_commands_test.go` (10b: the tasks `config model` lists),
  `atd/cmd/atd/cmd/search.go`,
  `atd/cmd/atd/cmd/index.go`, `atd/config/config.go`,
  `atd/config/dropped_keys_test.go` (the test that the four settings above are
  still accepted),
  `atd/pkg/exploration/search.go`,
  `atd/pkg/exploration/workspace_search_test.go` (10b), `atd/pkg/indexer/index.go`,
  `atd/pkg/ollama/provider.go`, `atd/pkg/ollama/provider_test.go`,
  `atd/pkg/store/migrations.go`, `atd/pkg/store/store_test.go`,
  `atd/pkg/prompt/golden_test.go`, `atd/pkg/prompt/prompt_test.go`,
  `atd/cmd/atd/cmd/scenario_test.go`
- Deletes: 10a: in `atd/cmd/atd/cmd/`: `audit.go`, `fix.go`, `compare.go`,
  `congruence.go`, `reconcile.go`, `assemble.go`, `continue.go`,
  `verify_helpers.go`, `ide_fallback.go` and the tests of these;
  `atd/pkg/audit/`, `atd/pkg/pipeline/`, `atd/pkg/exploration/assemble.go`,
  `atd/pkg/store/audit.go`; in `atd/pkg/prompt/`: `audit_bloat.go`,
  `audit_code.go`, `compare.go`, `congruence.go`,
  `congruence_findings_test.go`, `fix_split.go`, `reconcile.go`,
  `snapshot.go`, `trace_summary.go`, and their golden files.
  10b: `atd/pkg/exploration/semantic_search_test.go`,
  `atd/pkg/exploration/search_deprecated_test.go` and
  `atd/pkg/exploration/semantic_search_staleness_known_defect_test.go`, their
  cases moved to `indexer`; `atd/testdata/golden/prompts/chat_manifesto.txt`,
  which nothing reads.
- Shared: `atd/testdata/dogfood_baseline.txt`,
  `atd/internal/guards/size-list.txt`, `atd/internal/guards/imports-allowed.txt`
- Interfaces: `LinkProblems`, `ListFiles` — `atd/pkg/exploration/explorer.go`
- Spec sections: [commands that use a model](master-spec.md#9-commands-that-use-a-model),
  [the formats](master-spec.md#3-the-formats-frozen), items 19
- Design docs: [design.md, section 4](design.md#4-the-order-of-the-cuts), cut 2d
- Atoms: `rule_atd_core_needs_no_model`, `rule_atd_model_code_above_engine`,
  `requirement_atd_model_commands`, `service_atd_tiered_provider`,
  `service_atd_map`, `service_atd_index`, `service_atd_search`,
  `mechanic_search_semantic`, `rule_atd_formats_stay_valid`
- Revisions: retire `service_atd_audit`, `mechanic_atd_compare`,
  `mechanic_atd_congruence`, `mechanic_atd_fix`, `mechanic_atd_reconcile`,
  `mechanic_atd_assemble`, `mechanic_atd_continue`,
  `usage_atd_use_case_auditing`, and those already without code:
  `service_atd_verify`, `usage_atd_use_case_code_sync`, `service_atd_discover`,
  `mechanic_atd_recon`, `mechanic_test_atom`. Rewrite
  `usage_atd_use_case_cold_start` on the kept commands, without `atd roadmap` or
  the web UI. Bring up to date
  `module_atd_cli`, `service_atd_search`, `service_atd_index`,
  `service_atd_check`, `service_atd_tiered_provider`, `specification_atd_config`,
  `rule_atd_atom_overrides`, `mechanic_search_semantic`,
  `mechanic_index_chunking`, `mechanic_index_schema`,
  `domain_atd_philosophy`, `domain_atd_type_interface`,
  `domain_atd_type_ops_req`, `domain_atd_usage_protocol`; among these,
  `service_atd_search` gets `-P` for paths only, not `-p`, and
  `service_atd_index` and `mechanic_index_schema` the index's place under
  `~/.cache/atd/`, not `.atd_index.db` in docs; `mechanic_search_semantic` names
  `SemanticSearch` where 10b puts it, in `atd/pkg/indexer/search.go`, not
  `search.go:runSemanticSearch()`, the command's wrapper; the two `mechanic_index_*` name
  the functions that do the work after 10b, today `Index` in
  `atd/pkg/indexer/index.go` and the table's definition in
  `atd/pkg/store/migrations.go`, not `runIndex()`, and `mechanic_index_schema`
  gives that table's real columns; `specification_atd_config` is loaded by
  `atd/config/config.go`, not `scripts/config/config.go`;
  `rule_atd_atom_overrides` loses the effects of both fields, the heatmap borders
  included, and `audit.go` and `heatmap.go` from its files. "(Not built)" comes off
  the first four of the **Atoms** line, `rule_atd_atom_overrides` and
  `rule_atd_formats_stay_valid`.
- Done when: 10a: none of the dropped commands or prompts is left, nor the
  options `check --semantic` and `trace --summary`, nor `config bloating-factor`,
  nor the hand-over to an IDE agent; `map` in its three forms, `index` and
  `search --query` with no model give status 1, name the missing model and leave
  no file. 10b: `store` and `cosine` are imported by `indexer` alone, no package
  below `indexer` imports a model package, and the list of allowed exceptions is
  empty of them; a test counts one embedding for a `map --file` run, alone and in a
  workspace, and `TestMapDiscoverWithoutAnEmbeddingModelFails` still passes
  unchanged. The exact text `check --full` prints is pinned by a test
  (`check_full.txt` holds only the parsed rows). The comparison is identical but
  for the Semantic column, and its own tests show it still reports a changed
  count, status or summary and a base cell that isn't `-`.
- Verification: chunk checks, plus the comparison after each half; M1 at the
  wave gate.
- Split rule: always split. 10a: the removals. 10b: the search moved to
  `indexer`.

Record: 10b adds `atd/pkg/exploration/search_test.go`, not in Creates: the literal search
stays in `exploration`, and so does its half of the deprecated-atom test.

### Chunk 11 — Eight small faults

Status: merged (w3, 9d4b51d)
Wave: 3
Owner: builder
Depends on: 4, 10
Architecture capture: none
Architecture doc: none

- Goal: a mistake an agent makes is refused or kept safe, not hidden.
- Scope: `init` keeps a hook it didn't write in a file beside the new one and
  names it; it recognises its own older hooks. The starting atom recommends no
  query atd can't answer, and a new `.atd` holds no setting of a removed part.
  `--set` keeps a comma inside brackets, still taking several fields.
  `query` refuses an unknown field and lists the known ones.
  `links --problems --json` ends with status 2 when it lists a problem, as
  without `--json`. `init --upgrade` leaves the hook executable, whatever its
  mode was. A tag without brackets whose word is no existing atom's ID is prose:
  `links` neither lists nor counts it, in any of its forms. The filter sits in the
  explorer, in `addScan` and `ScanOne`: `pkg/links` imports nothing and can't know
  which atoms exist, so it goes on marking such a tag `Bare`.
  `config` and `workspace` refuse a word that is none of their subcommands, with
  status 1 and the word named, as `atd` itself does; today they print their help
  with status 0. Without a word, both still print it with status 0.
  When the embedding of `search --query` fails, the literal search that replaces
  it looks in the current project, from `config.ProjectRoot()` like `search --grep`,
  in a workspace too; today it gets no `Root` and finds nothing. It obeys `--scope`
  and `--limit`, its results aren't headed "Semantic Matches" nor given a
  similarity, and the notice goes to stderr, so that `-P` prints paths only.
  Unchanged: with no embedding model on any server that answers, or no index, the
  command fails with status 1 and searches nothing.
  One more fault, an invalid `.atd`, is in chunk 14.
- Changes: `atd/cmd/atd/cmd/init.go`, `atd/cmd/atd/cmd/update.go`,
  `atd/cmd/atd/cmd/query.go`, `atd/cmd/atd/cmd/links.go`,
  `atd/cmd/atd/cmd/config.go`, `atd/cmd/atd/cmd/workspace.go`,
  `atd/cmd/atd/cmd/workspace_integration_test.go`,
  `atd/cmd/atd/cmd/search.go`, `atd/cmd/atd/cmd/no_model_test.go`,
  `atd/pkg/indexer/search.go`, `atd/pkg/indexer/search_test.go`,
  `atd/pkg/exploration/query.go`, `atd/pkg/exploration/explorer.go`,
  `atd/pkg/exploration/query_test.go`, `atd/cmd/atd/cmd/update_test.go`,
  `atd/cmd/atd/cmd/listing_commands_test.go`,
  `atd/cmd/atd/cmd/init_command_test.go`,
  `atd/cmd/atd/cmd/init_precommit_hook_test.go`,
  `atd/cmd/atd/cmd/init_generate_timeout_backfill_test.go`
- Spec sections: [writing](master-spec.md#6-writing-atoms-and-tags),
  [checking](master-spec.md#7-checking-and-reading),
  [looking things up](master-spec.md#looking-things-up),
  [commands that use a model](master-spec.md#9-commands-that-use-a-model), items 17
- Atoms: `service_atd_init`, `service_atd_update`, `service_atd_query`,
  `service_atd_links`, `service_atd_search`, `specification_atd_link_placement`,
  `req_tech_debt_backlog`
- Revisions: `service_atd_init`, `service_atd_update`, `service_atd_query`: the
  new behaviour, marks off; `service_atd_init` also says that the hook is
  executable after `--upgrade`, and its binary is `atd/cmd/atd/cmd/init.go`.
  `req_tech_debt_backlog`: the query it recommends. `service_atd_search`: the
  literal search when the embedding fails, and the two cases that fail instead.
- Done when: each case of item 17 but the broken `.atd` has a test; a second
  `init --upgrade` doesn't save atd's own hook as if it were foreign; a hook saved
  earlier is never overwritten; hooks written by earlier versions of atd are
  recognised by their header line; a test shows that `init --upgrade` makes a
  non-executable hook executable; `TestLinksProblemListing` asserts status 2 for
  `--problems --json`, with the same JSON as before, and the comparison may show
  that status change; a test shows that `links` and `links <file>`, `--json`
  included, leave out `// no matching @test-link anywhere`, and keep a tag without
  brackets that names an existing atom; the comparison may show the counts of
  `links` lower by such prose, each case named in the report; a test shows that a
  new `.atd` has none of the
  keys `webui`, `verify`, `diff_similarity_threshold` and `bloating_factor`, and
  no provider of type `passthrough` (`init.go` writes one, `ide_agent`, which this
  chunk removes), and that no model in it has the task `text_generation`; a test
  shows that `config bloating-factor` and `workspace` with an unknown word give
  status 1, and both without a word status 0; the comparison may show that status
  change; a test of the command, seen to fail before the fix, has an index and a
  server that lists the embedding model but fails to embed: a text that is in the
  project gives its file, a text that isn't gives 0 results, both with status 0
  and the notice; `--scope`, `--limit` and `-P` are each tested on that search; the
  comparison shows nothing of it, since it never runs `search --query`.
- Verification: chunk checks, plus the comparison.

Record: also changes `atd/cmd/atd/cmd/root.go`. `init --upgrade` writes two other lines
in the starting atom, which Done when doesn't name (accepted in the wave log).

### Chunk 12 — Go 1.27.5 and the dependencies that are left

Status: merged (w3, ee16c15)
Wave: 3
Owner: builder
Depends on: 10, G3
Architecture capture: none
Architecture doc: none

- Goal: supported versions of what atd is still built on.
- Scope: Go 1.27.5, then the remaining modules, `mattn/go-sqlite3` at 1.14.55,
  at the versions G3 gives. No code change beyond what they require.
- Changes: `atd/go.mod`, `atd/go.sum`
- Spec sections: [the first version](master-spec.md#12-the-first-version)
- Atoms: none
- Done when: `go version -m` on the binary shows these versions; an index written
  by the old binary is still read; the comparison is identical;
  security-advisor's second check is clean and `.tech` is up to date (its file).
- Verification: chunk checks, plus the comparison.

### Chunk 20 — An index that failed says so

Status: merged (w3, 34a7669)
Wave: 3
Owner: builder
Depends on: 10, 12
Architecture capture: none
Architecture doc: none

- Goal: `atd index` never reports a success it didn't have, and never loses what
  the index held.
- Scope: today a passage that fails to embed is only a warning: its file is stored
  as up to date without it, and a changed file loses its old rows before anything
  is embedded. Instead:
  - The mode is checked and the servers are asked for the model first, as today, so
    no reachable model is status 1 even when every file is up to date (item 19).
  - The files to index are worked out next, with the rows of an existing database;
    a missing one isn't created for that. No file to index: status 0, nothing
    embedded, nothing written.
  - Otherwise one short fixed text is embedded before any write. If that fails, the
    command fails, names the model and writes nothing.
  - The file is the unit: all its passages are embedded, then its rows are replaced
    in one transaction, by a new method of `store`. Two identical passages of a file
    share an ID, so the insert keeps its `ON CONFLICT`.
  - When a passage, the reading of the file or the write fails, the file keeps its
    old rows and their date. The others go on. The command keeps the complete files,
    names those left and ends with status 1; run again, it finishes. `Index` returns
    the files left and the command prints them. A listed file that is no longer on
    disk is passed over, as today.
  - A passage the model refuses for its length isn't a failure: it is cut in two, down
    to 200 bytes, and stored in parts. `ollama.ErrTooLong` marks that refusal, known
    by Ollama's words; any other refusal leaves the file.
  - An empty vector is a failed embedding, in `ollama.QueryEmbed`, so for `search`
    and `map` too.

  `Index` is 163 lines long: it is split, not added to. A method of `store` that
  nothing calls any more goes. In this repository's `.atd`, the embedding model's task
  `embedding` becomes `embed`. Out: recording which model made the index, and which
  model may embed (chunk 14).
- Creates: `atd/pkg/indexer/index_test.go`
- Changes: `atd/pkg/indexer/index.go`, `atd/pkg/store/index.go`,
  `atd/pkg/store/store_test.go`, `atd/pkg/ollama/provider.go`,
  `atd/pkg/ollama/provider_test.go`, `atd/pkg/ollama/client.go`,
  `atd/pkg/ollama/client_timeout_test.go`, `atd/cmd/atd/cmd/index.go`,
  `atd/cmd/atd/cmd/index_command_test.go`, `atd/cmd/atd/cmd/no_model_test.go`,
  `atd/pkg/indexer/search_test.go`, `.atd`
- Spec sections: [commands that use a model](master-spec.md#9-commands-that-use-a-model),
  items 19
- Atoms: `service_atd_index`, `mechanic_index_chunking`, `mechanic_index_schema`,
  `requirement_atd_model_commands`, `rule_atd_model_code_above_engine`
- Revisions: `service_atd_index`: a file is indexed whole or keeps what the index
  held; with no embedding, status 1, the model named, nothing written; with some
  files left, they are named, status 1, and the same command finishes. What it says
  of Nomic is chunk 14's. `mechanic_index_chunking`: the file is embedded whole
  before it is stored, its workers no longer insert, and a passage too long for the
  model is stored in parts. `mechanic_index_schema`: a
  file's rows are replaced in one transaction.
- Done when: tests, each seen to fail first, show that: every embedding failing with
  no database gives status 1, the model named and no database file; the same with a
  changed file leaves the old rows as they were; one failed passage gives status 1
  and names its file, the other files are indexed, and a healthy run then completes
  it; a passage refused for its length is stored in parts that make up the whole
  text; an empty vector is an error of `QueryEmbed` that names the model; a write that
  fails halfway leaves the file's old rows. `TestIndexSkipsUnchangedFiles` passes
  unchanged. No new line in the size or import lists. The comparison shows nothing of
  it, since it never runs `index`.
- Verification: chunk checks, plus the comparison. The wave gate is run again after
  it, before M1.

### Chunk 13 — README and ATD.md

Status: planned
Wave: 6
Owner: builder
Depends on: 18, G4
Architecture capture: none
Architecture doc: none

- Goal: what a reader finds first describes the atd that exists.
- Scope: `README.md`: what it is, install, the commands, workspaces, the
  extension; no list of issues. `ATD.md`: the formats and the method, with every
  removed command and field gone; what the spec says is linked, not repeated.
  Issues about removed parts are closed with that reason. Out: the dated reports
  at the root.
- Changes: `README.md`, `ATD.md`, `issues/ISS-007_20260304_webui_binary_link.md`,
  `issues/ISS-039_20260324_reconcile_mcp.md`,
  `issues/ISS-048_20260325_atd_graph_visualization_improvements.md`,
  `issues/ISS-066_20260403_webui_atd_reformulate_modal.md`,
  `issues/ISS-067_20260403_webui_atd_tree_view.md`,
  `issues/ISS-089_20260419_webui_search_docgen_regression.md`,
  `issues/ISS-096_20260505_llm_api_key_management_gap.md`
- Interfaces: `atd update --set id=` as it ends up — chunk 18
- Spec sections: [purpose](master-spec.md#1-purpose),
  [the formats](master-spec.md#3-the-formats-frozen),
  [workspaces](master-spec.md#8-workspaces)
- Atoms: none
- Done when: every command and option either file names exists in the binary, and
  every kept command is in the README; each closed issue concerned only a removed
  part, the others stay open.
- Verification: chunk checks.

### Chunk 14 — One owner of projects, files, atoms and settings

Status: merged (w4, c7eca38)
Record: 86f9717. 14a and 14b in one commit. This repository's atoms go from 126 to 84, those
of its nested test projects being theirs; a key of the wrong type in `.atd` is still
passed over in silence (wave log).
Wave: 4
Owner: senior (the same files and atoms as today on every project; only seven of
the cases that differ are pinned)
Depends on: 10
Architecture capture: none (`module_atd_projects` holds it)
Architecture doc: sections 2, 3, 4 and 7 (items 2, 6 to 10)

- Goal: one part says what a project is, which files and atoms it has and what
  its settings are; every command asks it.
- Scope: design section 2, "What a project is". The two loaders become one, in
  `workspace`; `config` reads one `.atd` and returns it or an error; one default
  list of types allowed without code. git is asked with its environment
  variables cleared; outside git the walk stays. Another project's atoms are
  listed from its docs path alone. The atom list keeps two files with one ID as
  two entries, or chunk 17 couldn't see them. The explorer's `LoadWorkspace`
  stays until chunk 16, but takes its files from `workspace`. An invalid `.atd`
  stops every command with status 1, except `init --force`. Help isn't a command
  in that sense: `config` and `workspace` without a word print theirs with status 0
  whatever the `.atd` holds, as `--help` does; their subcommands fail. Two small
  faults, in the search this chunk changes anyway: a negative `--limit` makes
  `search --query` panic, and is refused before any model is asked; the notice that
  a project of the workspace has no usable index, which `map` prints on stdout,
  goes to stderr. `indexer.Search` no longer prints nor calls its caller back
  (growth rule 2): it returns its results, whether they are those of the literal
  search, and its notices, which `search` and `map` print on stderr;
  `SearchOptions.OnFallback` goes. Only a model whose tasks name `embed` serves that
  task: neither `*`, `fallback_model`, the old `model` key nor the built-in default
  does. Without one, `index`, `search --query` and the search of `map --file` fail
  with status 1 before any server is asked, and name the setting to add; loading the
  `.atd` never fails for it, and the other tasks keep their fallbacks. The two unused
  settings chunk 10 left in `Config` go. The test sandbox loads the current
  project through `workspace`, as the commands do; `workspace` imports only
  `config`, and its own tests that use the sandbox are in package
  `workspace_test`. `config.LoadFromDir` and `config.LoadedFromFallback` are
  also called in files not listed under **Changes**: `atd/pkg/atom/update.go`
  (which may import only `config`) and `update_scope_test.go` beside it,
  `atd/pkg/testutil/testutil_test.go`, `atd/config/dropped_keys_test.go`, and in
  `atd/cmd/atd/cmd/` `trace_test.go`, `map_test.go`, `map_llm_test.go`,
  `live_llm_test.go`, `stats_deprecation_test.go` and `dogfood_lint_test.go`.
  Keep both names, without `config` choosing the project, or change those files
  too. Optional, in `imports_test.go`: the planted import of the removed
  `pkg/webui` takes an invented name, such as `pkg/nowhere`. Out: what a reference means (chunk 15).
- Creates: `atd/pkg/workspace/project.go`, `atd/pkg/workspace/files.go`,
  `atd/pkg/workspace/project_test.go`, `atd/pkg/workspace/files_test.go`
- Changes: `atd/pkg/workspace/config.go`, `atd/pkg/workspace/loader.go`,
  `atd/pkg/workspace/registry.go`, `atd/config/config.go`,
  `atd/config/workspace_test.go`, `atd/config/config_casing_test.go`,
  `atd/pkg/exploration/explorer.go`, `atd/pkg/exploration/explorer_test.go`,
  `atd/pkg/exploration/crawl.go`, `atd/pkg/exploration/crawl_test.go`,
  `atd/pkg/exploration/orphan.go`, `atd/pkg/exploration/orphan_test.go`,
  `atd/pkg/exploration/search.go`, `atd/pkg/exploration/weave.go`,
  `atd/pkg/exploration/workspace_search_test.go`,
  `atd/pkg/exploration/workspace_ref_test.go`, `atd/pkg/coverage/coverage.go`,
  `atd/pkg/coverage/coverage_test.go`, `atd/pkg/indexer/index.go`,
  `atd/pkg/indexer/search.go`, `atd/pkg/indexer/search_test.go`,
  `atd/cmd/atd/cmd/map.go`, `atd/Makefile`,
  `atd/cmd/atd/cmd/root.go`, `atd/cmd/atd/cmd/lint.go`,
  `atd/cmd/atd/cmd/lint_test.go`, `atd/cmd/atd/cmd/lint_deprecation_test.go`,
  `atd/cmd/atd/cmd/stats.go`, `atd/cmd/atd/cmd/query.go`,
  `atd/cmd/atd/cmd/crawl.go`, `atd/cmd/atd/cmd/update.go`,
  `atd/cmd/atd/cmd/init.go`, `atd/cmd/atd/cmd/workspace.go`,
  `atd/cmd/atd/cmd/config.go`, `atd/cmd/atd/cmd/search.go`,
  `atd/cmd/atd/cmd/listing_commands_test.go`, `atd/cmd/atd/cmd/no_model_test.go`,
  `atd/pkg/ollama/provider.go`, `atd/pkg/ollama/provider_test.go`,
  `atd/pkg/testutil/testutil.go`,
  `atd/internal/guards/imports_test.go` (one row: pkg/testutil may import config
  and pkg/workspace)
- Deletes: `atd/pkg/exploration/gitignore.go`
- Shared: `atd/internal/guards/size-list.txt`
- Interfaces: `ScanFile` — `atd/pkg/links/links.go`; `ReplaceFile`, the only way
  to write in the index, a whole file at a time — `atd/pkg/store/index.go`
- Spec sections: [configuration](master-spec.md#configuration),
  [which atoms and files count](master-spec.md#4-which-atoms-and-files-count),
  [commands that use a model](master-spec.md#9-commands-that-use-a-model),
  items 4, 9, 13, 17
- Design docs: [design.md, section 2](design.md#2-projects-and-atoms);
  [section 7](design.md#7-tried)
- Atoms: `module_atd_projects`, `rule_atd_atoms_are_those_under_docs_path`,
  `rule_atd_file_has_one_project`, `rule_atd_project_own_settings`,
  `specification_atd_config`, `module_atd_exploration`, `service_atd_search`,
  `service_atd_map`, `service_atd_index`, `service_atd_tiered_provider`
- Revisions: "(Not built)" off the first four and `specification_atd_config`, and
  off `specification_atd_link_placement` for the files scanned.
  `specification_atd_config` also says that help is printed whatever the `.atd`
  holds; `service_atd_search`, that a negative `--limit` is refused.
  `service_atd_index` and `service_atd_tiered_provider`: any model given the task
  `embed` makes the embeddings, Nomic being only the one `init` writes; nothing
  stands in for it, and without one the command fails and names the setting.
  `specification_atd_config` says the same where it describes `llm.models` (a `*`
  doesn't cover `embed`) and `llm.fallback_model` (never used for `embed`).
  Who lists the files: `module_atd_exploration` loses the paragraph that sends the
  commands to `pkg/exploration` to walk files, and the one on `.gitignore` parsing;
  in `mechanic_atd_exploration_graph`, `CrawlDocs` and `CrawlSrc` read the files
  `workspace` lists and walk nothing; `mechanic_index_chunking` step 1,
  `service_atd_index` and `service_atd_crawl` take the project's files instead of
  walking directories; `mechanic_search_grep` steps 1 to 3 become that same list,
  with what its interface and its expectations say of `config.ProjectRoot()` and of
  `.atd` directories, while the extension filter of step 4 stays and applies to the
  list. `specification_atd_link_placement`: the sentence that names directories never
  scanned is rewritten for the git rule, those directories being left out only
  outside git; the kinds of file never scanned stay.
  "(Not built)" also comes off `service_atd_lint`, "One set of atoms" only, and off
  the first rule of `user_story_atd_owner` (the same counts in every command).
- Done when: `workspace` holds the only walk of a project's files, apart from the
  two in `atom.UpdateLinks`, which chunk 18 removes, and the only choice of the
  current project; `config` knows no workspace; `exploration` walks nothing; two
  files with one ID are two entries, with a test; `workspace` has a coverage
  floor; `check --full`, `stats`, `lint`, `query` and `crawl` give this
  repository's atoms as one number, with no filter of their own; every
  difference the comparison shows, `search --grep` included, is a file the git
  rule adds or drops, listed one by one in the wave log; the untried cases of design section 8 (`-p`, a
  listed project without an `.atd`, settings per project) each have a test; with a
  broken `.atd`, `config` and `workspace` alone print their help with status 0, and
  `config list` and `workspace list` give status 1 and name the file; `search
  --query x --limit -1` gives status 1 and names the option, with no model
  reachable; `indexer.Search` writes nothing on stdout or stderr itself, and its
  notices, that of a project without an index included, come out on stderr from the
  command; with an `.atd` that has a `*` model and a `fallback_model`, both on a
  server that answers, but no `embed` model, `index`, `search --query` and
  `map --file` give status 1, name the task `embed` and `llm.models` and write
  nothing, `map --atom` and `map --new` answer, `config model` shows `embed` as
  missing, and `stats` and `lint` work;
  `config.go` is off the size list.
- Verification: chunk checks, plus the comparison, and a commit through the hook
  in a git worktree.
- Split rule: when the owner's context passes 280k. 14a: `config` and
  `workspace`, with their tests, beside the old code. 14b: every caller moved and
  the old code deleted.

### Chunk 15 — What a reference means

Status: merged (w4, 2695497)
Record: dc5f1ba, and 0cbf885 for the sample script. `lint` already has the two errors of
chunk 17: an ID that isn't its file's name, and an ID that several files have.
Wave: 4
Owner: senior (an ID found in the wrong project is a plausible answer, not an
error)
Depends on: 14
Architecture capture: none (`specification_atd_atom_reference` holds it)
Architecture doc: sections 3 and 7 (items 1, 3 to 5)

- Goal: one function says which atom a reference written in a file means.
- Scope: design section 2, "The key" to "The root and the unregistered". An atom
  is a pair, project and ID; a graph holds one project's atoms. A strict function
  for what files hold, a lenient one for the ID typed in `trace`,
  `check --atom`, `links --atom` and `links add`. Unknown with the right
  spelling, or not checked.
  Left to chunk 16: the explorer's `LoadWorkspace`, `stats --workspace` and
  `crawl --workspace`, which only move off the resolver, and `weave`. Between the
  two, `weave`, with or without `--workspace`, writes its own project's atoms
  only and keeps every dependent that belongs to another project.
  The explorer's `namesAtom` loses the resolver it asks. A tag without brackets is
  kept when its word names an atom under the new rule, so a plain ID that only
  other projects have is prose, as it is when the project is alone: registering a
  project changes no result of another.
  One small fault, in the walk this chunk changes anyway: `trace`'s
  `ancestry_complete` is true when every ancestor is DRAFT, REVIEW or STABLE,
  asked of `atom.IsKnownStatus` and `atom.IsDeprecated`, no longer only when all are
  STABLE. A parent the new function finds unknown, at any level of the walk, makes it
  false; one it answers "not checked" for, in a listed project that isn't on the
  machine, doesn't count. No new field, and neither is added to `parents`.
- Creates: `atd/pkg/workspace/reference.go`,
  `atd/pkg/workspace/reference_test.go`,
  `atd/cmd/atd/cmd/identity_test.go`
- Changes: `atd/pkg/workspace/registry.go`, `atd/pkg/exploration/resolve.go`,
  `atd/pkg/exploration/resolve_test.go`, `atd/pkg/exploration/explorer.go`,
  `atd/pkg/exploration/explorer_test.go`,
  `atd/pkg/exploration/scenario_helpers_test.go`,
  `atd/pkg/exploration/types.go`, `atd/pkg/exploration/problems.go`,
  `atd/pkg/exploration/trace.go`, `atd/pkg/exploration/trace_test.go`,
  `atd/pkg/exploration/weave.go`, `atd/pkg/exploration/weave_test.go`,
  `atd/pkg/exploration/workspace_ref_test.go`,
  `atd/pkg/exploration/workspace_search_test.go`,
  `atd/pkg/coverage/change.go`, `atd/pkg/coverage/coverage.go`,
  `atd/pkg/coverage/coverage_test.go`, `atd/cmd/atd/cmd/scenario_test.go`,
  `atd/cmd/atd/cmd/map.go`, `atd/cmd/atd/cmd/stats.go`,
  `atd/cmd/atd/cmd/lint.go`, `atd/cmd/atd/cmd/lint_test.go`,
  `atd/cmd/atd/cmd/links.go`, `atd/cmd/atd/cmd/links_test.go`,
  `atd/cmd/atd/cmd/trace.go`, `atd/cmd/atd/cmd/trace_test.go`,
  `atd/cmd/atd/cmd/check_coverage.go`,
  `atd/cmd/atd/cmd/map_link_validation.go`,
  `atd/cmd/atd/cmd/trace_workspace_test.go`
- Deletes: `atd/pkg/workspace/resolver.go`,
  `atd/pkg/workspace/resolver_test.go`
- Shared: `atd/internal/guards/size-list.txt`
- Spec sections: [workspaces](master-spec.md#8-workspaces), items 6, 7, 8, 10, 11
  and 14; [looking things up](master-spec.md#looking-things-up)
- Design docs: [design.md, section 2](design.md#2-projects-and-atoms);
  [section 5](design.md#5-what-proves-that-behaviour-stayed-the-same)
- Atoms: `specification_atd_atom_reference`,
  `rule_atd_unknown_atom_tags_are_reported`, `module_atd_exploration`,
  `mechanic_atd_exploration_graph`, `service_atd_links_add`,
  `requirement_atd_workspaces`, `specification_atd_link_placement`,
  `atd_health_snapshot_schema`
- Revisions: "(Not built)" off the first two; on `module_atd_exploration` and
  `mechanic_atd_exploration_graph` it is narrowed to what chunk 16 still has to move:
  the explorer's `LoadWorkspace`, `stats --workspace` and `crawl --workspace`.
  `service_atd_links_add`: a redundant prefix is accepted and the right ID written. `contract_atd`,
  invariant 2: "(Not built for the absent project...)" comes off. The atom is
  STABLE, so this needs `--force`; approving this plan covers it, since it only
  removes a mark (Workflow deltas). `atd_health_snapshot_schema`, STABLE too, takes
  the rule for `ancestry_complete` of spec section 7, and what `trace` prints already:
  the `context` field (each atom met, by ID, with its summary), `code_links` and
  `test_links` as lists of strings, `atd/pkg/exploration` as source. The owner's
  rulings (D35 to D37) cover `--force` for these. `specification_atd_link_placement`:
  a tag without brackets counts when its word names an atom under the new rule; a
  plain ID that only another project has is prose.
- Done when: the identity test gives the same answers for two projects sharing an
  ID, each alone, registered first, registered last, unregistered and at the
  root, a tag without brackets included; outside the four paths left to chunk 16, no graph has a key made of a
  project name, a colon and an ID, and no code but `workspace` tests whether a
  workspace exists; a weave in a workspace leaves the other project's files and
  its dependents as they were, with a test; tests that pinned
  the old rule are changed by name (design section 5, item 5); parents are
  followed through another project's atoms, with a test; `ancestry_complete` is
  tested with an ancestor that is DRAFT, REVIEW and STABLE (true), DEPRECATED, also
  above a STABLE parent, and of a status that doesn't exist (false), for a parent
  that doesn't exist, the atom's own and an ancestor's (false), for a parent in a
  listed project that isn't on the machine (true), and for an atom without parents
  (true). The comparison is identical but for better suggestions and
  `ancestry_complete`: it may go from false to true, and from true to false only
  because a parent doesn't exist, each such case named in the chunk's report.
- Verification: chunk checks, plus the comparison; on clones of infinite_flow and
  its library registered in both orders, against each alone.

### Chunk 21 — Another project never changes or stops this one's answers

Status: planned
Wave: 5
Owner: 21a builder; 21b senior (a project wrongly taken for unreadable turns an error
into a hook that passes)
Depends on: 15, G5; G6 for 21b
Architecture capture: *proposed*, for 21b, on a yes to O15: in `module_atd_projects`, how
the projects that couldn't be read, and why, reach the commands. 21a: none
Architecture doc: section 3 ("`workspace`", "`coverage`", "The model side")

- Goal: what a project answers depends on its own files, whatever stands beside it.
- Scope: 21a, which waits for no answer but G5:
  - **`check` takes an `.atom.md` file outside the docs path for one of the atoms,** by
    its name (`resolveScope`). An edited copy brings the real atom into the report;
    a deleted one hides that the same change removed the real atom's only tag.
    `workspace` answers whether a path, on disk or not, is one of the project's atoms,
    as `Owns` does for files, and `check` asks it. An atom is deleted when no file
    has its ID any more: one moved within the docs path isn't, and today its lost link
    is hidden in the same way.
  - **`check` doesn't report a link removed in a tracked file under `build/`, `dist/`,
    `vendor/`, `node_modules/` or a hidden directory,** the file deleted or only its tag
    (`outsideScan`). Chunk 14 has those files read for tags, so the fault is new, and is
    fixed before I2. `check` asks `workspace` for this too, and `outsideScan` goes.
  - **`map` searches only the registered projects' indexes.** An unregistered project
    never searches its own, and a registered one gets its own atoms suggested as
    `mine:x`. The current project's index is searched first, its atoms under plain IDs,
    then the others'. Without its own index `map` fails as it does alone; without
    another's, it says so on stderr as today. Two tests pin the old rule and change:
    `TestMapSaysOnStderrThatAProjectHasNoIndex` and
    `TestWorkspaceSearchFallsBackForAProjectWithoutAnIndex`.
  - **`workspace add` accepts the names `shared` and `parent` for another directory than
    the root,** which nothing can then name. It refuses them there. In a file that
    already has such an entry, the message on an unknown `[[shared:x]]` or
    `[[parent:x]]` says that the name always means the root's project, and to list
    that one under another.

  21b, all of it *proposed*:
  - **O15.** A project other than the current one that can't be read, whatever the
    reason, is not checked, as if it weren't on the machine: a broken `.atd` in a
    registered project or at a root that no entry lists, or files git can't list. This
    holds for references, for the suggestions of an unknown ID and for `map`. A project
    given to `-p`, and any project with `--workspace`, must be readable: `workspace`
    gives its list of projects for both uses. It returns those it couldn't read with
    their errors, and prints nothing (growth rule 2). One place in `root.go` prints them
    on stderr, one line per project and once per run, whatever the exit status.
  - **O14.** One warning line on stderr for each key of the wrong type in the current
    project's `.atd`: the key, the file, the type expected. The exit status doesn't
    change. `config` returns them all, where Go's JSON reader reports the first; the
    same place in `root.go` prints them.
- Changes: 21a: `atd/pkg/workspace/files.go`, `atd/pkg/workspace/files_test.go`,
  `atd/pkg/workspace/registry.go`, `atd/pkg/workspace/reference.go`,
  `atd/pkg/workspace/reference_test.go`, `atd/pkg/exploration/explorer.go`,
  `atd/pkg/coverage/change.go`, `atd/pkg/coverage/scope_test.go`,
  `atd/pkg/indexer/search.go`, `atd/pkg/indexer/search_test.go`,
  `atd/cmd/atd/cmd/map.go`, `atd/cmd/atd/cmd/no_model_test.go`,
  `atd/cmd/atd/cmd/workspace.go`, `atd/cmd/atd/cmd/workspace_integration_test.go`,
  `atd/cmd/atd/cmd/identity_test.go`.
  21b, besides those of `workspace` and `indexer` above but the two on files:
  `atd/pkg/workspace/project.go`, `atd/pkg/workspace/project_test.go`,
  `atd/config/config.go`, `atd/config/config_test.go`, `atd/cmd/atd/cmd/root.go`,
  `atd/cmd/atd/cmd/project_test.go`
- Shared: `atd/internal/guards/size-list.txt`
- Interfaces: `InstallOllama` — `atd/pkg/testutil/fakeprovider/fakeprovider.go`
- Spec sections: [workspaces](master-spec.md#8-workspaces),
  [configuration](master-spec.md#configuration),
  [which atoms and files count](master-spec.md#4-which-atoms-and-files-count), items 8
  and 10
- Design docs: [growth.md](growth.md) rules 1, 2 and 4
- Atoms: `module_atd_projects`, `specification_atd_atom_reference`,
  `specification_atd_config`, `requirement_atd_workspaces`,
  `rule_atd_atoms_are_those_under_docs_path`, `rule_atd_removed_links_are_in_scope`,
  `specification_atd_check_scope`, `service_atd_map`, `mechanic_search_semantic`
- Revisions: 21a: "(Not built)" off `specification_atd_check_scope`,
  `rule_atd_atoms_are_those_under_docs_path` and `specification_atd_atom_reference`; off
  `module_atd_projects` for `check`'s own list of directories. The first of the two
  marks of `requirement_atd_workspaces` comes off with 21b; if O15 is refused, it comes
  off with 21a, and the sentence names that exception. `service_atd_map`: which indexes
  are searched, in what order, and how
  each project's atoms are written; `module_atd_projects`: the names `shared` and
  `parent` belong to the root's project. *Proposed (O15):*
  `specification_atd_atom_reference` and `module_atd_projects`, a project that can't be
  read counts as not read, and references to it are not checked. *Proposed (O14):*
  `specification_atd_config`, the warning.
- Done when: 21a: an `.atom.md` outside the docs path, edited, brings no atom into
  scope, and deleted with the real atom's only tag, leaves the atom in scope and the
  lost link reported; so does an atom file moved within the docs path in the same
  change; a link removed in a tracked file under `build/` and in one under a hidden
  directory is reported, by a deleted tag and by a deleted file; the identity test
  runs `search --grep` and, with the fake provider, `index` then `map --file`, with the
  same answers in every place; another project's atom is still suggested, as
  `other:x`; `workspace add --name shared` and `--name parent` give status 1 and write
  nothing, unless the path is the root; the message for an existing file is tested;
  `coverage` works out no project's atoms or files by their path.
  21b (*proposed*): with a registered project whose `.atd` is broken, one
  whose git index is corrupt, and a broken `.atd` at an unlisted root, each in turn, the
  commands of the identity test give the current project the same answers and statuses
  as when that project isn't on the machine, but for the reason given, plus one stderr
  line that names it and the error, printed once; a commit through the hook passes; `-p` on that project and
  `stats --workspace` give status 1 and name the file; a broken `.atd` of the current
  project still stops every command; an `.atd` with two keys of the wrong type gives two
  lines, and the same answer and status as today; the packages `workspace` and `config`
  print nothing.
- Verification: chunk checks, plus the comparison: identical for 21a; for 21b, only the
  warning on the one project that has such a key.
- Split rule: always split, a fresh owner each. 21a, then 21b. If the owner refuses both
  O14 and O15, 21b goes and 21a is the whole chunk; if only one, its lines go.

### Chunk 16 — `weave` and the whole workspace

Status: planned
Wave: 5
Owner: senior (it rewrites atom files, and a link dropped wrongly leaves no
trace)
Depends on: 15, 21
Architecture capture: none (`mechanic_atd_weave` holds it)
Architecture doc: sections 3 and 7 (items 1, 2 and 6)

- Goal: `weave` writes in its own project only, and totals over a workspace are
  the sum of its projects.
- Scope: design section 2, "`weave`". One algorithm; `--workspace` runs it on
  each registered project, and reads them all before it writes the first file.
  `stats --workspace` and `crawl --workspace` add up one graph per project, each with
  its own settings; the commands do the adding, so `exploration` exports the explorer
  of one project (`newProjectExplorer` today).
  An atom file that can't be parsed, one with a line over 64 KB for example: the graph
  holds only its ID (`readAtom`), so `weave` empties its `dependents` of what other
  projects hold, and takes it off its parents' lists, in silence. `weave` has to know
  such an atom from one without parents.
  Going with `LoadWorkspace`: `CrawlWorkspaceDocs`, `CrawlDocsWithTag` and
  `AtomData.GetProject`, which only tests call, with those tests.
- Changes: `atd/pkg/exploration/weave.go`, `atd/pkg/exploration/weave_test.go`,
  `atd/pkg/exploration/crawl.go`, `atd/pkg/exploration/crawl_test.go`,
  `atd/pkg/exploration/explorer.go`, `atd/pkg/exploration/explorer_test.go`,
  `atd/pkg/exploration/types.go`, `atd/pkg/atom/parse.go`,
  `atd/cmd/atd/cmd/weave.go`, `atd/cmd/atd/cmd/stats.go`,
  `atd/cmd/atd/cmd/crawl.go`,
  `atd/cmd/atd/cmd/workspace_integration_test.go`
- Deletes: `atd/pkg/exploration/workspace_search_test.go`
- Shared: `atd/internal/guards/size-list.txt`
- Interfaces: the reference function — chunk 15; the workspace's projects, for a use
  that needs them all — chunk 21
- Spec sections: [workspaces](master-spec.md#8-workspaces), items 15 and 16
- Design docs: [design.md, section 2](design.md#2-projects-and-atoms)
- Atoms: `mechanic_atd_weave`, `rule_atd_governance_graph_isolation`,
  `service_atd_stats`, `service_atd_crawl`, `module_atd_projects`,
  `rule_atd_project_own_settings`
- Revisions: "(Not built)" off `mechanic_atd_weave`, `rule_atd_project_own_settings`,
  `module_atd_exploration` and `mechanic_atd_exploration_graph`, and off
  `module_atd_projects` for `--workspace`, twice.
  `service_atd_crawl`: `--src` is accepted and does nothing (a known weakness of the
  spec, section 12); `--gaps` lists the STABLE atoms without code, less the
  types that code never links or that the settings exclude, business atoms when
  the setting says so, and, when the setting says so, parents of an implemented
  atom.
- Done when:
  - a weave in one project leaves the other's git status clean; a plain parent is left
    as written; a second weave changes nothing;
  - dependents of an absent and an unregistered project are kept and named, each with a
    test, and so are those of an unreadable one (*proposed*, O15; if it is refused,
    the weave stops with status 1 and has written nothing);
  - a dependent of a project that was read, and has no such atom or none with that
    parent, goes: `TestWeaveWorkspace_LeavesTheOtherProjectsAndTheirDependents` pins the
    interim rule, which keeps `zzweave_b:gone`, and changes for that entry;
  - an atom file that can't be parsed is left byte for byte as it was and named, and the
    dependents it accounts for are kept in its parents, whether it is the project's own
    or another's, each with a test;
  - `weave --workspace` with a registered project that can't be read gives status 1 and
    writes in none;
  - `stats --workspace` is the sum of the projects, the root's included when no entry
    lists it, tags too (today they are left out), and an ID that two projects share
    counts twice, with a test; its orphans, and those of `crawl --workspace --gaps`, are
    judged by each project's own settings, with a test on two projects whose
    `orphan_excluded_types` differ;
  - `crawl --workspace` keeps the keys of its JSON, `project:id` and the plain ID for
    the root's atoms, whether an entry lists the root or not: the command writes them as
    it prints (growth rule 8), with a test on two projects that share an ID; `--gaps`
    names its atoms the same way;
  - `LoadWorkspace` and what only tests called are gone; without exception, no graph has
    a key made of a project name, a colon and an ID, and no code outside `workspace`
    tests whether a workspace exists.
- Verification: chunk checks, plus the comparison, and the runs that G4 shows the
  owner, timed.
- Split rule: when the owner's context passes 280k. 16a: `weave`, `--workspace`
  included, with the atom that can't be parsed. 16b: the two totals, and the removal of
  `LoadWorkspace`.

### Chunk 17 — `lint`: an atom's ID is its file's name

Status: planned
Wave: 5
Owner: builder
Depends on: 15
Architecture capture: none
Architecture doc: section 7 (item 7)

- Goal: `lint` is a list of rules that return findings, and always says why it fails.
- Scope: chunk 15 built the two errors on IDs. Left here: `runLint` (255 lines, limit
  200) cut into rules that each return their findings (growth rule 6), so that it leaves
  the size list; and the error that `lintCmd` drops. When an atom file can't be parsed,
  or the graph can't be loaded, it prints "Lint Errors Found:" and nothing else. It also
  ends the process itself (`os.Exit`), where the other commands return an `ExitError`.
  What it prints otherwise stays, on the same output.
- Changes: `atd/cmd/atd/cmd/lint.go`, `atd/cmd/atd/cmd/lint_test.go`
- Shared: `atd/internal/guards/size-list.txt`
- Spec sections: [lint](master-spec.md#atd-lint-are-the-atoms-well-formed), items
  12
- Atoms: `service_atd_lint`, `rule_atd_naming_convention`
- Revisions: `service_atd_lint`: it names a file it can't parse, with the reason.
- Done when: an atom file that can't be parsed gives status 1, its path and the reason,
  with a test, and so does a graph that can't be loaded; `lint.go` calls no `os.Exit`; each
  rule is a function that returns findings and prints nothing; `runLint` is off the size
  list and no function of `lint.go` is over the limit; `TestLintIDIsTheNameOfOneFile`
  still covers a wrong name and two files with one ID, one of them in a subdirectory,
  and also checks that both paths are named; no rule changed its answer: the comparison
  is identical.
- Verification: chunk checks, plus the comparison.

### Chunk 18 — Rename reaches everything and loses nothing

Status: planned
Wave: 6
Owner: senior (the order of writes, and what a second run accepts as its own)
Depends on: 16, G4
Architecture capture: none (`module_atd_rename` holds it)
Architecture doc: sections 2, 3, 5 and 7 (item 11)

- Goal: after a rename nothing names the old ID, and no atom is ever replaced.
- Scope: design section 3, whole, in a package of its own beside `coverage`.
  `atom` only computes and writes the file it is given, its new fields in a fixed
  order. `links` gains the rewriting of a tag's ID. `--workspace` on `update`.
  Whether a reference means the renamed atom is asked of `References.Written`, which
  gives the pair, project and ID. `SpecLink.AtomID` and `TestLink.AtomID` hold text
  meant for output and aren't compared: the root's atom has three spellings.
  `update` refuses a field of `--set` or a part of `--filter` that has no `=` or no
  name before it. Today it skips the first kind in silence, so a filter matches
  more atoms than asked, and writes `--set =5` as a nameless line. The refusal to
  change a STABLE BUSINESS atom no longer offers "force:true (MCP)", in `update.go`
  and `edit.go`: the MCP server is gone.
- Creates: `atd/pkg/rename/plan.go`, `atd/pkg/rename/write.go`,
  `atd/pkg/rename/plan_test.go`, `atd/pkg/rename/write_test.go`,
  `atd/cmd/atd/cmd/rename_test.go`
- Changes: `atd/pkg/atom/update.go`, `atd/pkg/atom/edit.go`,
  `atd/pkg/atom/update_force_test.go`, `atd/pkg/atom/update_scope_test.go`,
  `atd/pkg/atom/update_links_substring_test.go`,
  `atd/pkg/atom/update_known_defects_test.go`, `atd/pkg/links/write.go`,
  `atd/pkg/links/links_test.go`, `atd/cmd/atd/cmd/update.go`,
  `atd/cmd/atd/cmd/update_test.go`, `atd/cmd/atd/cmd/scenario_test.go`,
  `atd/testdata/golden/update_rename.txt`, `atd/Makefile`
- Shared: `atd/internal/guards/size-list.txt`
- Interfaces: a project's files, the reference function — chunks 14 and 15
- Spec sections: [writing](master-spec.md#6-writing-atoms-and-tags),
  [workspaces](master-spec.md#8-workspaces), items 5, 9 and 15
- Design docs: [design.md, section 3](design.md#3-the-rename)
- Atoms: `module_atd_rename`, `service_atd_update`, `requirement_atd_workspaces`,
  `module_atd_projects`, `rule_atd_file_has_one_project`
- Revisions: "(Not built)" off the five, the last two having it for the rename's own
  walk; `service_atd_update` also says what
  `--set` and `--filter` refuse. The marks also come off `user_story_atd_owner` (related
  projects not confused, which chunks 15, 16 and 19 build with this one) and
  `user_story_atd_intent_keeper` (renaming).
- Done when:
  - `atom` writes no file but the one it is given, and `UpdateLinks` and its two
    walks are gone: `workspace` holds the only walk;
  - the round trip of design section 5 passes with every kind of reader;
  - a run stopped after each write in turn, then run again, leaves the same files
    as one that wasn't, on an atom that refers to itself and gains several fields;
  - a reference that can't be written leaves the old file in place, names the
    files left and gives status 1; a second run finishes;
  - a tag written `[[shared:x]]`, `[[parent:x]]` or with the root's own name follows the
    rename of the root's `x`, and one that means another project's `x` doesn't, with a
    test;
  - a taken ID, an edited copy, an edited old file and a second run with other
    options are each refused with nothing written;
  - the new file never replaces an existing one, even one that appears after the
    check;
  - a tag in a project inside the renamed atom's one, with its own `.atd` and not
    registered, is left as it is, with a test: today it is rewritten;
  - ignored directories and other projects are untouched, the references other
    projects hold are listed, and `--workspace` updates them;
  - `--set status`, `--set status,priority=4`, `--set =5` and
    `--filter status=DRAFT,foo` each give status 1, name the faulty part and write
    nothing; `--set priority=` is accepted as today;
  - no message of atd names MCP, and the refusal still names `--force`;
  - the same command gives the same bytes ten times;
  - `rename` has a coverage floor; `atom/update.go` is off the size list.
- Verification: chunk checks, plus the comparison, `npm test` in `extension/`
  (its rename reads the new ID from what `update` prints), and on clones of
  arch_gm and slime_train a rename of their most linked atom, then
  `links --problems`.

### Chunk 19 — The extension asks atd what an ID means

Status: planned
Wave: 5
Owner: builder
Depends on: 9, 15
Architecture capture: none
Architecture doc: section 3 ("The VS Code extension") and 7 (item 14)

- Goal: a tag opens the atom that atd would find.
- Scope: every call to atd runs from the open file's directory: `trace`, and also
  `update` and `weave` in a rename. Today `atdOptions`, in `extension.js`, gives them
  all the workspace folder. When that folder has no `.atd`, a rename leaves the tags
  as they were, with a warning and status 0, and looks for the atoms that name the
  old ID in the wrong docs path. With no file open, atd runs from the selected
  project's directory. `trace`'s answer gives the atom's file: the `file_path` of the entry `context[target_id]`, and no other,
  since `context` also holds parents and dependents, where another project's atom
  can have the same `id`. `trace` is lenient, so the extension compares `target_id`
  with the ID in the tag, the project prefix of each aside; if they differ,
  the tag names no atom and opens nothing. It doesn't compare the entry's `id`: that is
  the field in the file, which may differ from the file's name, and the name is the ID.
  A link is worked out when it is followed, not for every tag of a
  file. Reading `.atd` to build a path goes; the project switch only chooses what
  the graph and the tree show when no atom is open. `extension.js` has 576 lines of
  the 600 allowed: reading the atom's file out of `trace`'s answer goes in
  `lib/atd.js`.
  *Proposed (O13):* the hover is no longer marked as trusted, shows the atom's text as
  plain text and opens the file by an ordinary link; the graph page escapes all it
  inserts and lets only its own scripts run, and takes over the loading and error pages
  still written in `extension.js`. If refused, this goes, with the two `graph-page` files
  below and the last condition of **Done when**.
  *Proposed (O17):* the command titled "ATD: Show Full System Graph" becomes "ATD: Show
  Atom Graph", in `extension/package.json` and the README; its identifier stays.
- Creates: `extension/test/resolve.test.js`, `extension/test/graph-page.test.js`
  (*proposed*, O13)
- Changes: `extension/extension.js`, `extension/lib/atd.js`,
  `extension/test/extension.test.js`, `extension/test/fake-atd.js` (one answer per
  directory, not only per command), `extension/lib/graph-page.js` (*proposed*, O13;
  otherwise `graphPage` is used as it is), `extension/package.json` (*proposed*, O17),
  `extension/README.md`
- Interfaces: `trace`'s JSON — `atd/testdata/golden/trace.json`; `runAtd`, `trace` and
  `renameAtom`, which take the directory as `cwd` — `extension/lib/atd.js`
- Spec sections: [the extension](master-spec.md#10-the-vs-code-extension), items
  20
- Design docs: [growth.md](growth.md) rule 8
- Atoms: `requirement_atd_editor_reading_aid`, `mechanic_vscode_link_provider`,
  `mechanic_vscode_hover_provider`, `mechanic_vscode_atd_config`,
  `mechanic_vscode_atom_parser`, `mechanic_vscode_switch_project`,
  `specification_vscode_atd_linker`
- Revisions: "(Not built)" off `requirement_atd_editor_reading_aid`,
  `mechanic_vscode_switch_project` and `specification_vscode_atd_linker` (rule 2,
  path resolution, whose two steps on `docs_path` go); the other four say who
  decides the path. *Proposed (O17):* `specification_vscode_atd_linker` says the graph
  panel shows the open atom's neighbourhood, from `atd trace`, and names no `atd crawl`.
- Done when: no code of the extension joins a docs path and an ID; the tests read
  the same stored `trace` answer as atd's own; with two projects sharing an ID, a
  plain ID opens the open file's own, whichever project is selected; a tag with a
  redundant prefix, which `trace` answers, opens nothing; a tag opens its atom even when
  the `id` field in the file differs from the file's name; when the context also
  holds another project's atom with the same ID, the right file opens; in a workspace
  whose root has no `.atd`, with another project selected, `update` and `weave` both
  start in the renamed atom's directory, and so does the `trace` of a hover in the
  hovered file's, each with a test on the directory the fake `atd` records.
  *Proposed (O13):* text of an atom that holds HTML, a script or a command link is shown
  and never acted on, in the hover and in the graph page, each with a test.
- Verification: chunk checks, plus one rename with the binary built in the worktree, on
  a temporary workspace whose root has no `.atd`: the tags in Go files and the
  `dependents` name the new ID; M2 at the wave gate.

## Release gate

1. Every item of the spec's
   [definition of done](master-spec.md#definition-of-done), on the merged code, with the comparison on the eight projects. Item 6 on fresh clones
   of infinite_flow and its library. Item 21 by a search of both ports of
   dev_team and of OpenCode's configuration.
2. No "(Not built)" is left in an atom, no "[Not built]" in the spec, and no
   exception on the list of allowed imports. On the size list: `lex.go`, the nesting of `atom.Parse` (6), and the
   functions that trace and update an atom, if still over.
3. `architecture.md` is up to date (architect). `atd check --since catch-start`
   shows no problem.
4. I3, then the tag `v1` on the owner's word.
5. The milestone's archive: `catch.md` and the closed decisions.
