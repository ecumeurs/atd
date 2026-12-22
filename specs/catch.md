# atd inventory (`/home/bastien/work/atd-catch`, `main` at `catch-start`, 2e1677c)

**How to read this.** "Ran" means executed here: the gate in the worktree; `dogfood`, coverage floors and the commands in a `git archive` copy in the scratchpad, with Ollama pointed at a dead port. "Read" means from source. "Tested" was judged from test names and call sites, not by reading every assertion. Paths are relative to the repo root; `cmd/` = `atd/cmd/atd/cmd/`.

`git status` in the worktree now shows an untracked `.tech`, written at 16:13:19 during this inventory, apparently by a security-advisor pass. This inventory did not write it, and it was left alone.

## 1. Running it

| Action | Command | Result today (ran) |
|---|---|---|
| Build | `cd atd/cmd/atd && go build .` | Works. CGO needed (go-sqlite3). |
| Gate | `make -C atd verify` | Passes, about 12 s with warm caches; tree clean after it. |
| Dogfood | `make -C atd dogfood` | Passes (162 atoms; lint is ratcheted against a baseline). |
| Coverage floors | `make -C atd coverage-floors` | exploration 72.6%, coverage 78.2%, atom 88.1%; all pass. |
| `atd lint` on this repo | | **Exit 1**: 60 missing sections, 26 traceability gaps, 9 tags naming no atom. |
| Documentalist harness tests | `python3 -m unittest tests/documentalist/test_runner.py` | **16 of 19 error**: needs `upsilon-hub/`, which is gitignored and absent. |

- **Toolchain:** installed Go is 1.24.4 and `atd/go.mod` asks for 1.25.0. It builds through `GOTOOLCHAIN=auto` and `go.work`, so a fresh machine would download 1.25.
- **Install:** `compile_tools.sh` (read) kills running `atd`, replaces `~/.local/bin/atd`, and deletes then copies the VS Code and Antigravity extension directories.
- **CI:** `.github/workflows/ci.yml` runs verify-race, coverage floors, dogfood and scenario tests. `live.yml` is manual only.
- **Needs Ollama, no fallback:** `index`, `search --query`, web UI search and document context.
- **Ollama, or falls back to writing prompt files for an "IDE agent":** `audit`, `compare`, `congruence`, `reconcile`, `fix`, `map`, `assemble`, `trace --summary`, `check --semantic`.
- **Needs an API key:** web UI chat (Gemini or an OpenAI-compatible provider).
- **Needs git:** `check` change scopes, `roadmap`, update heat, `links --staged`.
- **Not run:** verify-race, extension tests (no `node_modules`), `compile_tools.sh`, `tests/workspace_e2e_test.sh`, the live LLM lane, anything with a real model.

## 2. Behaviours by entry point

D = deterministic, M = model-backed. Usage, last month (Claude Code only): `assemble`, `compare`, `congruence`, `continue`, `fix`, `heatmap`, `reconcile`, `roadmap`, `serve`, `webui` and all MCP tools were unused.

### CLI

| Command | What it does | Where | D/M | Tested | Atom (mismatch noted) | MCP / web |
|---|---|---|---|---|---|---|
| `init [--upgrade]` | Writes `.atd`, pre-commit hook, tech-debt atom | `cmd/init.go:153,190` | D | Hook and backfill | `service_atd_init` (says it walks up for an existing `.atd`; only the target dir is checked, :243) | CLI only |
| `update` | Frontmatter, sections, exact passages, batch `--filter`, `--spec-link`; renaming the id rewrites links | `cmd/update.go:16`, `pkg/atom/update.go`, `edit.go` | D | Yes | `service_atd_update`, `_passages` | MCP same code, without passages; web calls `atom.Update` |
| `lint` | Atom structure, references, tag problems | `cmd/lint.go:41,93` | D | Yes | `service_atd_lint` | MCP same |
| `check` (`--since/--staged/--atom/--file/--full/--strict`) | Impl and test links for atoms in scope; exit 0/1/2/3 | `cmd/check_coverage.go:13`, `pkg/coverage/` | D; `--semantic` M | Yes | `service_atd_check`, `specification_atd_check_scope`, `rule_atd_*` | MCP has only base/target/full/file/semantic; exit status lost |
| `links`, `links add`, `links move`, `--problems`, `--staged` | Tag-to-declaration reading, writing, moving | `cmd/links.go:21,400`, `links_move.go:18`, `pkg/links/` | D | Yes | `service_atd_links*`, `specification_atd_link_placement` | CLI only |
| `query` | Regex match on atom fields | `cmd/query.go:15` | D | Yes | `service_atd_query` | MCP same |
| `trace` | Ancestry and coverage snapshot; `--summary` narrates | `cmd/trace.go:16,49`, `pkg/exploration/trace.go` | D; M | Yes | `service_atd_trace`, `atd_health_snapshot_schema` (both say CUSTOMER). `--workspace` unwired (:39) | MCP same; VS Code calls it |
| `crawl [--gaps]` | Dumps graph, or STABLE atoms with no code. `--src` is ignored (`crawl.go:43-58`, ran with a nonexistent path) | `cmd/crawl.go:19` | D | Yes | `service_atd_crawl` (intent and rule empty) | MCP same |
| `stats` | Counts and coverage ratios | `cmd/stats.go:34,57` | D | Golden | `service_atd_stats` (says "by domain") | MCP same; **web has its own** (`handlers.go:346`) with a different orphan rule |
| `weave` | Fills `dependents:` from `parents:` | `cmd/weave.go:14`, `pkg/exploration/weave.go` | D | Yes | `mechanic_atd_weave` | MCP and web share `Explorer.Weave` |
| `search --grep` / `--query` | Literal or embedding search | `cmd/search.go:15`, `pkg/exploration/search.go` | D / M | Yes (fake model) | `service_atd_search`, `mechanic_search_*` | MCP and web share `exploration` |
| `index` | Embeds code and atoms into SQLite | `cmd/index.go:11`, `pkg/indexer/index.go` | M | Argument checks only | `service_atd_index`, `mechanic_index_*` (location and schema stale) | MCP same |
| `map` (discover / `--atom` confirm / `--new` propose) | Source file against atoms | `cmd/map.go:22,370` | M | Yes (fake) | None current; `service_atd_discover` and `mechanic_atd_recon` use removed command names | MCP `atd_map`, `atd_recon` |
| `audit` | Bloat check and embedding collisions | `cmd/audit.go:11`, `pkg/audit/audit.go` | M | Yes (fake) | `service_atd_audit` | MCP same, never `--workspace` |
| `fix` | Splits `[BLOATED]` atoms from an audit report | `cmd/fix.go:22,79` | M | Report parsing only | `mechanic_atd_fix` (task name stale) | CLI only |
| `compare` | Two-atom overlap report | `cmd/compare.go:17` | M | Keyword helper only | `mechanic_atd_compare` (task name stale) | CLI only |
| `congruence` | Contradictions against related atoms | `cmd/congruence.go:100` | M | Yes (fake) | `mechanic_atd_congruence` | CLI only |
| `reconcile` | Matches new text against existing atoms | `cmd/reconcile.go:16` | M | Yes (fake) | `mechanic_atd_reconcile` (relationship values differ) | CLI only |
| `assemble` | Stitches an atom tree into an LLM document | `cmd/assemble.go:13`, `pkg/exploration/assemble.go` | M | No behaviour test found | `mechanic_atd_assemble` | MCP same; web summary and documents |
| `continue` | Ticks a task list when `.result` files exist; never reads their content | `cmd/continue.go:11` | D | Task-list parser only | `mechanic_atd_continue` | CLI only |
| `roadmap` | Regex list of declarations, tagged or not | `cmd/roadmap.go:49,70` | D | No (wiring only) | `service_atd_roadmap` (rule empty) | MCP same |
| `heatmap atom/code/project/report` | Coupling, link density, git churn | `cmd/heatmap.go:15`, `pkg/exploration/heatmap.go` | D | Calculation yes, commands no | `mechanic_atd_heatmap_calculation` | MCP (no `report`), web |
| `config list`, `bloating-factor` | Read config | `cmd/config.go:23,36` | D | Partly | `api_atd_serve_config` only | MCP `atd_config` can also **reassign** a task's model; the CLI cannot |
| `config model` | Provider and model reachability | `cmd/config.go:132,169` | Network | No | None | MCP `atd_env` |
| `workspace init/add/list` | Edits `.atd.workspace` | `cmd/workspace.go:13` | D | Commands no | None | MCP has list/use/stats instead |
| `serve [--http --port]` | MCP server | `cmd/serve.go:12`, `pkg/mcp/` | D | Contract tests; transports no | `service_atd_serve` (paths stale) | |
| `webui` | Web server, default port 8080 | `cmd/webui.go:9`, `pkg/webui/` | mixed | One stats handler | `module_webui` | |
| `version`, `completion`, `help`; `-p`, `-v` | | `cmd/version.go:12`, `cmd/root.go` | D | No | None | |

### MCP (24 tools, `cmd/mcp_tools.go:109-757`)

`query crawl weave update roadmap stats check assemble trace test_links index search audit recon map env config lint workspace_list workspace_use workspace_stats heatmap heatmap_code heatmap_project`. Each has an `api_atd_serve_*` atom, and most call the CLI's `run*` function.

Defects:
- **`atd_recon` fails with the input its schema asks for** (ran). It asks for an atom *path* (:536), but `resolveAtomPath` treats the value as an id (`cmd/map.go:361-367`).
- **`atd_test_links` without `atom` returns a change-scope check**, not test links (ran). `GenerateReport` ignores the mode (`pkg/coverage/coverage.go:93`).
- **IDE fallback prints plain text on stdout in stdio mode**, ahead of the JSON-RPC reply (ran with `atd_map`; `pkg/llmservice/fallback.go:23`).
- **HTTP mode** listens on all interfaces. Its Origin check is a prefix match, so `http://localhost.example.com` passes (read, `pkg/mcp/http.go:151-161`).

### Web UI (routes in `pkg/webui/handlers.go:21-43`, `handlers_llm.go:17-29`)

Screens: an **Explorer** tab (waterfall, tree with bulk bar, details panel, Ctrl+K search, document modal, health indicator, workspace switcher, heatmap) and a **Spec Builder** chat tab.

| Route | Does | State |
|---|---|---|
| `/`, `/static` | Embedded SPA | Ran |
| `GET /api/info, tree, atd/:id, atd/:id/code, stats, heatmap, workspace/info` | Reads | info, atd, stats, heatmap ran |
| `POST /api/workspace/switch`, `atd/weave` | Switch project, weave | Read |
| `POST /api/atd/:id/update` | `atom.Update` | See below |
| `GET /api/search`, `POST /api/search-document-context` | Semantic search | 500 without an index (ran) |
| `GET /api/summary/:id`, `POST /api/generate-document`, `GET /api/documents[/:id]` | `assemble`; last 10 documents held in memory | Read; summary looks double-encoded (:266) |
| `GET /api/health` | Provider and model status | Read |
| `/api/llm/*`, duplicated as `/api/gemini/*`: chat, models, atoms, atom/:id, apply-proposal | Chat; apply creates, updates or **deletes** atoms | Read |

Broken:
- `static/js/api.js:19,25,32,38,68,93,100` use single quotes with `\${id}`, so the literal `${id}` is sent. The details panel's **save** (`details.js:232`) and **summary** (:134) use these. The server returns 404 for the literal id (ran with curl; not tried in a browser).
- **Bulk status** (`treeview.js:45`) posts to `/api/bulk-update`, which is not registered (404, ran).
- `/api/atd/:id/tests` is not registered (404, ran).

The server binds all interfaces by default with no authentication (`server.go:76-91`). `apply-proposal` builds a CREATE path from the request's `atom_id` without cleaning it (`handlers_llm.go:121-123`; read, not exploited).

### Other entry points

| Entry | Does | State |
|---|---|---|
| Pre-commit hook (`cmd/init.go:16-118`) | `links --staged`; blocks new ARCHITECTURE/IMPLEMENTATION atoms without parents; runs `dogfood-quick` if present | D; tested |
| VS Code extension (`extension/extension.js`) | Links, go-to, hover, CodeLens, tree, graph, rename, project switch; shells out to `atd` | Tests only check the file exists. `runAtd` awaits `spawn` and takes the first stdout chunk (:20-29); rename does not wait for `update` before `weave` (:267-273); graph needs `vis-network`, not vendored (read, not run). Atoms `*_vscode_*` |
| `compile_tools.sh` | Build and install (see §1) | Read |
| `atd/atd-cold-start.sh` | Copies READMEs, roadmap, index, weave, background recon | **Broken**: `roadmap -dir` is rejected (ran), `recon` does not exist (ran); `set -e` stops at phase 2 |
| `atd/atd-full-audit.sh` | Audit, fix, compare, report | **Broken**: `audit -docs` is rejected (ran) |
| `tests/documentalist/runner.py` (`make documentalist-eval`) | Live evaluation of an OpenCode agent | Fixture source missing |
| `tests/workspace_e2e_test.sh`, `atd/scripts/setup_test_workspace.sh` | Workspace e2e and fixture builder | Not run |
| `fable/replay.sh`, `measure_labels.py` | Measurements for the 22 December work | Hard-coded paths into `~/work/atd_fable` |
| Shipped skills: `.agent/skills/` (atd-create-atom, atd-alter-atom, atd-pre-code-change, issue_management), `.agent/rules/`, and a second copy in `atd_management_skill/` | Agent instructions | Copies differ (atd-create-atom, ATD.md) |

## 3. Data

**Reads:** `.atd` (found by walking up), `.atd.workspace`, `docs/*.atom.md`, every scannable file under the project root, git log and diff, and `.env` in the working directory (web UI only).

**Writes:**

| What | Where | By |
|---|---|---|
| Atoms | `docs/` | update, weave, fix, init, web UI, rename |
| Source files | project tree | `links add`/`move`, `--spec-link`, id rename propagation (`pkg/atom/update.go:439`) |
| Config | `.atd`, `.atd.workspace` | init, MCP `atd_config`, workspace |
| Git hook | `.git/hooks/pre-commit` | init |
| Search index | `~/.cache/atd/<hash>/index.db` | index |
| Audit cache | `<docs>/.atd_audit.db` | audit, fix |
| Prompts and tasks | `<root>/pipeline_output/` (not gitignored at the root) | IDE fallback |
| Log | `.agent/logs/atd_trace.log` | update, weave |
| Reports | `roadmap.json`, `--out`, `--output` | roadmap, check, compare, heatmap |

**Sent out:**
- **Ollama** (`/api/tags`, `/api/generate`, `/api/embeddings`): atom text and source files. `init` writes `http://192.168.1.10:11434`, a LAN host, as the first provider, then localhost.
- **Google Gemini** (`GEMINI_API_KEY`): chat messages, atom context, action history.
- **OpenAI-compatible** (`<NAME>_API_KEY`): chat.
- **Any URL given in the `X-LLM-Base-URL` header**: the server calls it (`llmservice/service.go:94-103`).
- **Browser:** Google Fonts, jsDelivr (`marked`).

**Config keys** (`atd/config/config.go:37-76`, defaults :361-396):

| Read | `docs_path`, `docs_dir`, `docs_dir_override`, `code_paths`, `supported_extensions`, `gitignore_patterns`, `max_depth`, `e2e_paths`, `orphan_excluded_types`, `hierarchical_orphan_check`, `business_layer_exception`, `diff_similarity_threshold`, `bloating_factor`, `model`, `logging.log_path`, `llm.{providers,models,fallback_model,health_ttl_ms,model_ttl_ms,generate_timeout_ms,num_ctx}`, `webui.{host,port,toolkit_path}` |
|---|---|
| Only printed | `discovery_method` (`indexer/index.go:58`) |
| Never read | `verify.*`; workspace `shared_libraries`, `common_settings` |

- **Embedding model name mismatch:** this repo's `.atd` assigns `nomic-embed-text` the task `embedding`, but the code asks for `embed` (`ollama/provider.go:214`). Only `*` models match, so a text model (`llama3.1:8b`) would be picked for embeddings. `init` writes `embed` correctly (`init.go:276`). Read, not run against Ollama.

## 4. Structure

**Two modules:** `atd-tools` (`atd/`: libraries) and `atd` (`atd/cmd/atd/`: CLI and MCP tool registrations), joined by `replace` and `go.work`. No record says **why** they are split. The Makefile documents the hazard: `go test ./...` from `atd/` skips the CLI, which once shipped a compile break.

| Package | Role | Internal imports |
|---|---|---|
| `cmd/atd/cmd` | All commands and MCP tools | nearly all below |
| `config` | `.atd` and workspace config, global state | none |
| `pkg/atom` | Parse, update, status, self-sufficiency | config |
| `pkg/links` | Per-language tag and declaration readers | none |
| `pkg/exploration` | Graph, search, weave, trace, heatmap, assemble | config, atom, cosine, links, ollama, pipeline, prompt, store, workspace |
| `pkg/coverage` | `check` | config, atom, exploration, links, ollama, pipeline, prompt |
| `pkg/audit` | Bloat and collisions | config, atom, cosine, ollama, pipeline, prompt, store |
| `pkg/indexer` | Embedding index | config, exploration, ollama, store |
| `pkg/workspace` | Multi-project resolver | none |
| `pkg/ollama` | Provider resolution and client (CLI, MCP) | config |
| `pkg/chat`, `pkg/llmservice` | Gemini and OpenAI chat (web), IDE fallback | llmservice: config, chat, ollama, pipeline |
| `pkg/pipeline` | Prompt files and task lists | config |
| `pkg/mcp` | JSON-RPC server | config |
| `pkg/webui` | Gin server and embedded SPA | config, atom, chat, exploration, llmservice, ollama |
| `pkg/prompt`, `pkg/store`, `pkg/cosine` | Prompts, SQLite, similarity | none |
| `pkg/dogfood`, `pkg/testutil` | Lint baseline, test harness | none / config |

**Parallel implementations:**
- Workspace loading: `config.LoadWorkspaceConfig` (:517) and `pkg/workspace.LoadWorkspace`.
- Two model stacks: `pkg/ollama` and `pkg/chat` + `llmservice`.
- Health figures: `cmd/stats.go`, `webui/handlers.go:346`, and coverage's summary.
- Orphan type defaults: `config.go:304` and `:379` differ.
- Tag parsing: `pkg/links`, plus regexes in `roadmap.go`, `explorer.go:20`, `UpdateLinks` and the extension.
- Frontmatter parsing: `atom.Parse`, plus `update.go:201`, `congruence.go:155`, the hook's awk and the extension.
- `getSnippet`: `cmd/verify_helpers.go` and `coverage.go:413`.
- IDE fallback: two helpers plus direct task-list writes in coverage and assemble.

**Scope difference (ran):** `stats` reports **204 atoms** while `check --full` and lint see **162**. `stats`, `query`, `heatmap`, `crawl` and the web UI walk the whole root, fixtures included (`tests/trace/docs` and others); `check --full` filters to `docs/` (`coverage.go:127`).

## 5. Faked, stubbed, unfinished or dead

Broken entry points are listed in §2. Beyond those:

| Item | Where | How established |
|---|---|---|
| Uncalled in production code: `executeTestCommand` (leftover of `verify`), `SetHierarchicalOrphanCheck`, `SetBusinessLayerException`, `SetMaxDepth`, `LoadLegacy`, `GetVerifyDefaults`, `SrcDir`, `findATDConfigFile`, `CrawlSrc`, `GetTestLinks`, `extractLinks`, `formatCheckReport`, `HandleSimpleIDEFallbackMulti`, `AddProvider`, `GetOpenAIProviderFromConfig`, `GetCollisionCache`, `PutCollisionCache`, `GetEmbedding`, `DeleteAll`, `CanonicalForm` | various | Name search over non-test `.go`; some may be used by tests |
| IDE fallback is one-way: results are written to files that no command consumes; `continue` only ticks boxes | `cmd/continue.go` | Read |
| `audit` with no model marks all 162 `PENDING_IDE`, then prints "0 bloated, 0 collisions, 0 errors", exit 0 | `pkg/audit/audit.go:185-188` | Ran |
| IDE message printed twice | `fallback.go:23` plus callers | Ran (map, congruence, compare) |
| `compare` always prints "SEMANTIC OVERLAP DETECTED" | `cmd/compare.go`, header text | Read; ran |
| `map --new` skeleton has `Logic: TODO` | `cmd/map.go:204` | Read |
| `trace --workspace` reserved, unused | `cmd/trace.go:39` | Read |
| Hard-coded model lists and default for web chat | `chat/openai.go:63`, `llmservice/service.go:83`, `handlers_llm.go:41` | Read |
| `links move` moves little by design (2 of 19 labelled tags) | `FABLE_NOTES.md:262-286` | Note only |
| Only Go has a real parser; other language readers are hand-written | `FABLE_NOTES.md:311-322` | Note only |
| `mechanic_test_atom`, a test artifact in the real corpus | `docs/` | Read |

## 6. Who chose what

**History:** 168 commits, 2 March to 22 December 2026, all authored under the owner's name. There are 78 `Co-Authored-By: Claude` lines (Sonnet, Opus, Fable). Authorship therefore does not show who decided anything.

**Traceable to the owner:**
- `atd_feedback_2026-07-07.md`: "Reporter: Bastien (findings collected by Claude)".
- The 22 December brief: per-declaration tags, `check` scope and exit status, passage edits. `FABLE_NOTES.md` cites it; the brief is not in the repo. It put the web UI and extension out of scope.
- `investigation_atd_07_26.md:232,387`: refers to the user's interest in skills and create/alter/pre-change workflows.

**Recorded as the builder's own** (`FABLE_NOTES.md`, "Who a changed meaning could surprise" and "Choices the brief did not settle"): exit 3 on an empty check, exit 2 on new bad tags by default, per-declaration scope, the `N/A` status, the header-comment rule, the end-to-end definition, lint severity, refusing reserved headings, the per-language readers ("asked for after the first delivery", asker not named).

**Waiting on a human, no ratification found:**
- `investigation_atd_07_26.md:36`: CONTRACT and VISION were drafted by an agent and "await human ratification". Commit 19eb843 later made them STABLE without recording one.
- Commit 8514eed: a STABLE BUSINESS edit "awaiting owner sign-off".
- `test_atd_07_26.md:361`: "Needs a human decision".

**Unknown:** who asked for the web UI, extension, MCP server, workspaces, heatmap, audit/fix/compare family, governance atoms, self-sufficiency rule and deprecation flow. `issues/` entries mostly name no reporter (ISS-097 and 098: "found while benchmarking"). `failures/` reads as agent field reports. `CLAUDE.md`/`AGENTS.md` are copied from another project (ISS-078, per the README table). `ATD.md` does not say who set its rules.

## 7. Notes the code contradicts

| Claim | Place | Code |
|---|---|---|
| Build with `cd scripts/cmd/atd` | `README.md:25` | Directory is `atd/cmd/atd` |
| 19 MCP tools | `README.md:16` | 24 |
| `atd recon` | `README.md:47,63` | No such command |
| Open Issues table of about 50 files | `README.md:187-238` | `issues/` has 13; ISS-097/098 are not listed |
| Some listed as open | same table | DEPRECATED status (ISS-033, not in the table as open in code terms) and parent-directory `.atd` search (ISS-082) exist (`config.go:401`) |
| `upsilon-hub` source, `upsilonbattle` reference project | `README.md:96,101` | Neither is in the repo |
| "UpsilonBattle Development Guide", code paths, `docs/business/` layout, 243 atoms | `CLAUDE.md`, identical `AGENTS.md` | This is atd; `docs/` is flat, and lint globs only its top level |
| `atd_index --force`; `atd_audit` "checks new code violates atoms" | `CLAUDE.md:545,386` | No `--force`; audit never reads code |
| Pre-commit hook enforces a BUSINESS ancestor | `ATD.md:231` | Requires only one parent of any layer |
| Extension version 1.0.2 | `extension/README.md` | `package.json` says 1.0.0 |
| No live tests exist yet | `.github/workflows/live.yml` header | `cmd/live_llm_test.go` has `TestLive*` |
| Same diagnostic as `atd check` | `api_atd_serve_env` | It is `atd config model` |

Not checked: most of `ATD.md` §2-4.

## 8. Existing atoms (162 in `docs/`)

| Layer | DRAFT | REVIEW | STABLE | Total |
|---|---|---|---|---|
| BUSINESS | 6 | 0 | 11 | 17 |
| ARCHITECTURE | 34 | 5 | 45 | 84 |
| IMPLEMENTATION | 38 | 4 | 19 | 61 |

`check --full`: 86 have implementation links, 28 have tests.

**Method:** about 55 bodies were read (first 500-650 characters each), plus keyword and schema searches across all of them. This is a sample, in every layer. "Status" is not a guide: many wrong atoms are STABLE.

**Describes something gone (12):** `service_atd_verify`, `service_atd_discover`, `usage_atd_use_case_code_sync` (`atd verify`), `api_webui_atom_tests`, `mechanic_webui_atom_tests`, `api_webui_bulk_update`, `mechanic_webui_bulk_update`, `mechanic_webui_coverage_mapper`, `ui_webui_explorer_layout` and `rule_webui_blob_sizing` (no treemap), `mechanic_webui_breadcrumb_navigation`, `mechanic_test_atom`.

**Stale (at least these):**
- CUSTOMER layer: `service_atd_trace`, `atd_health_snapshot_schema`, `mechanic_webui_ancestry_validator`, `ui_webui_traceability_explorer`, `ui_webui_waterfall_explorer`, `api_webui_health_stats`.
- Old `scripts/` paths: `module_atd_cli`, `service_atd_serve`, `api_atd_mcp_ops`, `api_atd_serve_lint`.
- MCP schemas missing parameters (compared with `tools/list`): `api_atd_serve_update`, `_assemble`, `_trace`, `_audit`; also `_env`.
- Index: `service_atd_index`, `mechanic_index_schema` (says `docs/.atd_index.db` and other columns).
- Command or task names and values: `mechanic_atd_recon`, `_reconcile`, `_compare`, `_fix`, `_congruence`, `service_atd_tiered_provider`.
- Behaviour: `service_atd_stats`, `service_atd_init`, `specification_atd_test_links`, `mechanic_webui_atom_update` (says it runs the CLI), `mechanic_webui_search_handler` and `api_webui_search` (substring; code is semantic).

**Empty or missing sections:** lint reports 60, including `service_atd_crawl`, `service_atd_roadmap`, `mechanic_atd_recon`, `api_webui_atd_router`.

**Duplicates:**
- ARCHITECTURE/IMPLEMENTATION pairs for one endpoint: `api_webui_X` with `mechanic_webui_X` for atom_code, atom_detail, atom_update, health_stats, info, search, summary, tree, atd_weave (and the two gone pairs above).
- 24 `api_atd_serve_*` atoms restating tool schemas, plus `api_atd_mcp_ops`.
- `mechanic_search_grep`/`_semantic` against `service_atd_search`; `mechanic_index_*` against `service_atd_index`.
- `rule_webui_health_classification` against `mechanic_webui_health_categorization`.

**Matches the code (of those read):** `service_atd_audit`, `mechanic_search_grep`, `mechanic_search_semantic`, `mechanic_atd_heatmap_calculation`, `mechanic_atd_continue`, `mechanic_atd_assemble`, `mechanic_webui_health_stats`, `mechanic_webui_document_generation`, `rule_webui_context_history_management`, `rule_atd_atom_overrides`, `mechanic_vscode_codelens_provider`.

**Not verified:** all the others, including the 22 December atoms (links, check scope, passage edits, `rule_atd_*`), which carry test tags, and most BUSINESS atoms. Do not read them as confirmed.

## Structure of atd as it stands: assessment

**Verdict.** Catch the core, drop most of what hangs off it, and don't rewrite the core. In a scratch copy I cut the tool down to the part the agents use. It built with 12,755 of about 21,000 non-test Go lines. The binary went from 44 MB to 8 MB, and the external dependencies became cobra and its flag library only (no CGO). On arch_gm and infinite_flow it gave byte-identical `stats`, `check --full`, `lint` and `links --problems` output.

**Three facts for the owner that the inventory doesn't have**

1. **The MCP server is in use, through OpenCode.**
   - `~/.config/opencode/opencode.jsonc` runs `atd serve`, with the comment "Expose atd's tools directly, as the agents expect them".
   - OpenCode's database holds about 1,550 atd MCP calls from 10 July to 24 September, and 51 more dated 18 December. The most used are `query` 436, `update` 222, `trace` 202, `map` 136, `search` 111.
   - "Unused" is true of Claude Code only.
2. **Renaming an atom silently leaves tags behind.**
   - `atd update --set id=` rewrites tags only in a fixed list of extensions, skips every `_test.go`, and matches only `[[id]]` (`atd/pkg/atom/update.go:439-509`).
   - Across seven projects, about 5,070 of 22,150 tags are out of its reach. The largest groups are 2,183 `_test.go` tags in arch_gm and 1,285 `.gd` tags in slime_train.
   - In the probe it reported success ("across 3 files") and left 13 of 15 source files stale. It also rewrote a file inside a gitignored `node_modules/`. `links --problems` does list the stale tags afterwards.
3. **An atom file outside `docs/` can hide a real atom.**
   - The graph is keyed by id over the whole tree, so the last file read wins (`pkg/exploration/explorer.go`, `Load`), and `check --full` then drops it by path (`pkg/coverage/coverage.go:127`).
   - With one duplicate fixture, `check --full` said "the project has no atoms" while `stats` said 1.
   - No tracked project has duplicate ids today, so this is latent.

### 1. The structure

atd is one binary over one engine. `pkg/exploration` walks the project, parses atoms (`pkg/atom`), reads tags through per-language readers (`pkg/links`, no internal imports) and builds a graph. `pkg/coverage` answers `check` from that graph. `lint`, `stats`, `query` and `links` put their own rules directly in the command package. Dependencies point one way, with no package cycles. The weakness is that model code is imported inside the engine (`exploration`, `coverage`), and nearly everything reads one global configuration.

```
 CLI + pre-commit hook          MCP server     web UI        VS Code ext.
 (cmd: lint, stats, query,      (calls the     (calls        (shells out:
  links rules live here)         cmd run*)      packages)     trace, weave,
        |                           |              |           update)
        +------------+--------------+--------------+
                     v
   coverage (check) -> exploration (walk, graph, weave, trace)
                          |        |         |
                         atom    links    workspace      config (global)
   - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
   imported from inside the engine, not needed by it:
   ollama, prompt, pipeline, store (SQLite), cosine;  audit, indexer, llmservice
```

### 2. The optional parts

"Lines" are rounded. Atom counts are by file name.

| Part | Clean to remove? | Goes with it | What holds it |
|---|---|---|---|
| **Web UI** | Yes (built) | About 9,200 lines: `webui`, `chat`, most of `llmservice`. gin, genai and their trees: 78 external modules down to 4, binary 44 to 19 MB. 56 atoms | `llmservice/fallback.go` sits in the same package but serves the CLI. A test helper (`testutil/fakeprovider`) imports `chat` |
| **MCP server** | Yes in code (built), **no in use** | About 1,500 lines plus 900 of tests. No dependency. 26 atoms | OpenCode's configuration, `references/atd-atoms.md:158,274` in dev_team, and the Claude project entries for writer and upsilon |
| **VS Code extension** | Yes, touches no Go | About 3,650 lines, mostly the lock file; 584 are code. 10 atoms | Installed in VS Code and Antigravity by `compile_tools.sh`. Uses core commands only |
| **Model-backed commands** (`audit fix compare congruence reconcile map assemble continue index`, `search --query`, `trace --summary`, `check --semantic`) | Yes, after small edits in three engine or command files (built) | About 4,400 lines plus 3,000 of tests: `audit indexer ollama prompt pipeline store cosine`. SQLite, and CGO with it. About 15 atoms | Web UI and MCP both call them. Engine edits: `coverage.go:318-375`, `exploration/search.go`, `cmd/trace.go`. dev_team's skills name `map`, `index`, `search`, `audit`, `fix`, `congruence` |
| **Heatmap, roadmap** | Yes (built) | About 650 lines plus 200 of tests. 7 atoms | Web UI and MCP |
| **Workspaces** | **No** | `pkg/workspace` 574 lines and `cmd/workspace.go` 122, plus branches in config, explorer, resolve, stats, lint, weave and search. No atoms of its own | upsilon. Single-project id lookup also uses it (`resolve.go:36`), and cross-project `[[project:id]]` is part of the file format |
| **Shipped skills** | Yes | `atd_management_skill/` (7 files, 3,700 lines) and `.agent/` (10 files, 2,000 lines) | `compile_tools.sh:7,25,45-46` only. dev_team's own skills replaced them |
| **Python evaluation harness** | Yes | About 740 lines | One Makefile target. Its fixture is already missing |

**If the owner wants one of these:**

- **Web UI wanted.** Rebuild it later from its own spec, over the CLI's JSON. Its save, summary and bulk status are broken, and it listens on all interfaces without authentication. Keeping it also keeps `assemble`, `heatmap`, semantic search and most dependencies. *Not wanted:* drop it first, because it holds the others in place.
- **MCP wanted.** Keep it as a thin adapter with only the core tools (`query update check lint weave links trace crawl stats`, `search --grep`). Drop the HTTP mode, stop anything printing to stdout, and return the exit status. *Not wanted:* move the OpenCode agents to the CLI first, or they lose atd.
- **Extension wanted.** Keep it outside this catch, with its two known bugs filed. *Not wanted:* delete it and uninstall it from both editors.
- **Model commands wanted.** Keep only `map` and `index`/`search --query`, which are the ones with real use. Move them out of `exploration` and `coverage` into packages above the engine. The "IDE agent" fallback goes in either case, since nothing reads its results. *Not wanted:* the build becomes pure Go, and dev_team's skills need an edit first.

### 3. What in the core would not survive growth, worst first

| # | Weakness | Breaks on | Verdict |
|---|---|---|---|
| 1 | **Rename propagation** has its own file walk, extension list and pattern | Every new language; already wrong today | **Now.** Reuse the explorer's file list and the tag reader |
| 2 | **No single rule for which atoms belong to the project.** `check --full` and lint use `docs/`; `stats`, `query`, `crawl` and `heatmap` use the whole tree (204 against 162 here) | A project with fixtures or nested docs | **Now.** One rule, applied when the graph is built. Tags naming a fixture atom will start to show as problems, so run it over every project first |
| 3 | **Checks live in several places.** `runLint` is one long function in the command package (`cmd/lint.go:93`), link problems are in `exploration/problems.go`, statuses in `coverage` | A new check | **Later**, with the first new check: one package of rules that lint, check and the hook all call |
| 4 | **Global configuration.** About 95 reads in the command package, 21 in the engine. Even code handed a configuration reads the global (`orphan.go:25` against `:29`). MCP reloads it in a goroutine (`pkg/mcp/handler.go:136`) | Several projects in one process | **Leave** for the CLI (one project per run). **Now** only if MCP stays, limited to loading once before serving |
| 5 | **Language lists in several places**: `links/lang.go:58`, `config.go:367`, `update.go:503` | Another language | The third goes with #1; the other two **later**. `pkg/links` itself is a good seam: a new language is one reader and one table line. GDScript has no reader today, so slime_train's `.gd` tags attach to blocks, not declarations |
| 6 | **Two Go modules** | Any contributor running the tests from `atd/` | **Now**, cheap. Merged in the scratch copy: 520 tests pass. Only import paths and `go.mod` changed; the Makefile, hook and CI still need the edit |
| 7 | **Two workspace loaders** (`config.go:517`, `pkg/workspace`) | Reviving upsilon | **Later**, with upsilon as the test |
| 8 | **Several frontmatter readers**: `atom.Parse`, `cmd/update.go:201`, the hook's awk, the extension | A format change, which is ruled out | **Leave**, except `update.go:201` when that file is next opened |
| 9 | **Duplicate small logic**: two model stacks, two fallback helpers, two `getSnippet`, a third health count in the web UI, two orphan default lists (`config.go:304`, `:379`) | | Mostly disappears with the drops. Fix the orphan defaults with #2 |

### 4. Catch or new version?

- **The core: catch.**
  - The value is in behaviour pinned by about 1,400 atoms and 20,000 tags in real files. A rewrite would have to reproduce that exactly, including 3,443 lines of language readers written this week.
  - The layering is sound, the tests are substantial, and the "rework now" list is three local changes. A new version would spend its effort getting back to today's output.
- **The whole: neither as it stands.**
  - Catching everything would document about 9,200 lines of partly broken web UI and commands nobody runs.
  - Drop first, then catch what is left. A part the owner wants back later (the web UI above all) should be a new build from its own spec, on top of the core.
- Most *rows* of the behaviour table may read "drop", which the skill treats as a sign to start over. Here it isn't one: the drops are at the edge and come off cleanly.

**Order of removal:** web UI, then heatmap and roadmap, then the MCP reduction, then the model commands. Each step frees the next.

### 5. What the owner decides

| # | Question | Recommendation | Cost to reverse |
|---|---|---|---|
| 1 | Are the atom, tag and `.atd` formats frozen? | Yes, including `[[project:id]]` and the old PascalCase keys | Very high: every project's files |
| 2 | Catch the core, or rewrite it? | Catch | High |
| 3 | Which atoms count as the project's? | Those under the configured docs path, for every command | High once projects rely on the counts and new problems |
| 4 | MCP server | Keep, reduced to core tools over stdio, until OpenCode's agents use the CLI | Medium to high: breaks OpenCode |
| 5 | Workspaces | Keep unchanged while upsilon sleeps; no new work | Medium to high: woven through the engine |
| 6 | Model-backed commands | Keep `map`, `index` and `search --query`, moved above the engine; drop the rest and the IDE fallback | Medium: recoverable from git, but prompts and skills drift |
| 7 | Web UI | Drop; new spec if wanted later | Medium: recoverable, but tied to dropped packages |
| 8 | Rename must reach every tag | Fix now | Low; leaving it costs stale tags at each rename |
| 9 | One Go module | Merge now | Low |
| 10 | Heatmap, roadmap, shipped skills, Python harness, the two broken shell scripts; the extension | Drop all but the extension. Drop that too unless the owner uses it in the editor | Low |

### Not checked

- The cut core was compared on two projects and four commands. For that build I stubbed `search` and removed the `config` command; keeping `search --grep` and `config list` adds a little back. The `links`, `atom`, `workspace`, `config` and `coverage` tests pass in it. The `exploration` tests don't compile there, because one of them uses the removed SQLite package.
- `update`, `weave` and the hook were not compared between the full and cut builds.
- No model, browser or editor was run, and upsilon's workspaces were not exercised.
- The unreachable-tag count comes from a text search over tracked files, so it is approximate.
- I read only tool names, dates and counts from OpenCode's database. The 18 December date may be when sessions were migrated, not when the calls were made.

Nothing in `/home/bastien/work/atd-catch` was changed. The probes are in `/tmp/claude-1001/s/467466434874/scratchpad/p` and can be deleted. The inventory used is `/home/bastien/work/atd-catch/specs/catch.md`; its "MCP unused" line should say "in Claude Code" wherever the owner will read it.

## The owner's decisions

Status: **decided** by the owner, or **proposed** and waiting for an answer.

| # | Part | Decision | Status |
|---|---|---|---|
| 1 | Atom, tag and `.atd` formats | Frozen | decided, as recommended (2026-12-22) |
| 2 | Core commands and the hook | Keep | decided, as recommended (2026-12-22) |
| 3 | Which atoms count | Change: those under the docs path, in every command | decided, as recommended (2026-12-22) |
| 4 | MCP server | Drop, on the condition that the agents use only the CLI (2026-12-22) | decided |
| 5 | Workspaces | Keep, as an important feature: infinite-flow may need it as it grows (2026-12-22) | decided |
| 6 | Model-backed commands | Keep `map`, `index`, search; drop `audit`, `fix`, `compare`, `congruence`, `reconcile`, `assemble`, `continue` and the IDE fallback | decided, as recommended (2026-12-22) |
| 7 | Web UI | Drop: working with a coding agent in the terminal replaced it (2026-12-22) | decided |
| 8 | Renaming an atom reaches every tag | Fix | decided, as recommended (2026-12-22) |
| 9 | Two Go modules | Merge | decided, as recommended (2026-12-22) |
| 10 | Heatmap, roadmap, shipped skills, evaluation harness, broken scripts | Drop | decided, as recommended (2026-12-22) |
| 11 | VS Code extension | Keep: a good option, little used lately (2026-12-22) | decided |

What the decisions rest on:

- **MCP:** every OpenCode agent of the team that works with atoms is allowed
  the shell, so none needs the server. OpenCode's own configuration still
  starts it, and must stop doing so before the server goes.
- **Workspaces do not work yet for infinite_flow and library-project.** They
  share 303 atom IDs. With both registered (tried on copies), a plain tag
  resolves to the first registered project: `check --full` in the library goes
  from 214 of 305 atoms implemented to 0, and in infinite_flow from 541 to 242
  when the order is reversed. The version before 22 December does the same.
  **Decided, as recommended (2026-12-22):** a plain ID in a workspace means the
  atom of the project the file is in; an atom of another project is written
  `[[project:id]]`. This is a fix of the first version. Where the 303 shared
  atoms should live is a question for those two projects, not for atd.
- **Extension:** it only calls core commands. Its two known bugs (the first
  chunk of output only, rename not waiting for the update) come with it.
