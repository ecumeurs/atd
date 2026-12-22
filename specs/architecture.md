# atd: architecture

Status: current at de9a8c3, before the first version

The code as it stands, for the parts the owner keeps. What the tool does is in
the [master spec](master-spec.md); how it may grow is in
[growth.md](growth.md). Section 7 lists where the code differs from what is
decided. Paths are under `atd/`; `cmd/` means `cmd/atd/cmd/`. Sizes are lines
of Go without tests.

## 1. The shape

One binary, one process per command, no server. A command loads the
configuration, builds a graph of the project's atoms and tags in memory, asks
it one question, prints the answer and exits.

```
  VS Code extension            pre-commit hook
        | runs `atd`                | runs `atd links --staged`
        v                           v
  commands (cmd/)     flags, output, exit status; also lint and stats rules
        |
        +------> indexer --------+     search index (a model)
        v                        v
     coverage ------------> exploration     what a change touches | the graph
                                 |
              +------------------+------------------+
              v                  v                  v
            atom               links            workspace
        one atom file     tags and declarations   projects and IDs

  Commands also call exploration, atom, links and workspace directly.
  config: one global value, read by the commands, atom, exploration, coverage,
  indexer and ollama
  ollama, prompt, store, cosine: the model side (section 7 for who imports it)
```

## 2. The modules

| Package | Responsibility | Imports (atd's own) | Size |
|---|---|---|---|
| `pkg/links` | Reads a source file: its declarations, its tags, which belongs to which; computes the text of an added or moved tag | none | 3,443 |
| `pkg/atom` | Reads, checks and rewrites one atom file; statuses, linkable types, exact edits. Also renames across the project | config | 1,852 |
| `pkg/workspace` | Finds `.atd.workspace`, indexes the projects' atom IDs, resolves a reference | none | 574 |
| `pkg/exploration` | Lists the project's files, builds the graph, answers query, trace, weave, search and tag problems | atom, links, workspace, config, model side | 2,610 |
| `pkg/coverage` | `check`: from a git scope to the atoms it touches, and the report | exploration, links, atom, config, model side | 1,307 |
| `cmd/` | One file or a few per command | all | 6,332 |
| `config` | Finds and parses `.atd`; holds it as a global; the log | none | 753 |
| `pkg/ollama`, `prompt`, `store`, `cosine`, `pkg/indexer` | Model client, prompt texts, SQLite index, similarity, building the index | config; indexer also exploration | 1,600 |
| `pkg/testutil`, `pkg/dogfood` | Test scenarios; the baseline of atd's check on itself | config; none | 658 |

About a third of `cmd/`, 500 lines of `exploration` and parts of the model side
belong to dropped commands (section 8).

**What holds the direction:** the compiler refuses import cycles, and nothing
else is checked.

The repository has two Go modules: `atd-tools` (`atd/`) and `atd`
(`atd/cmd/atd/`). `make -C atd verify` runs both; a plain `go test ./...` from
`atd/` skips the commands.

## 3. The core components

### `links`: what a tag is

Owns the table of languages (`lang.go`), the lexers, the declaration readers
and the rule that ties a tag to a declaration. It is given a relative path, the
content and the project's end-to-end patterns, and returns a `FileScan`. It
opens no file and knows no atom. `Add` and `Move` return new content; the
command writes it.

### `atom`: one atom file

`Parse` gives an `AtomData`. `Update` and `EditFile` write one atom, with their
refusals. `UpdateLinks` is the exception: it walks and writes across the whole
project (section 7).

### `workspace`: projects and IDs

`LoadWorkspace` walks up from a directory, with no limit, to the first
`.atd.workspace`. `BuildIndex` takes IDs from file names under each project's
docs path, plus `docs/` at the workspace root, called `shared`. The `Resolver`
turns a reference into a location, given a current project.

### `exploration`: the graph

An `Explorer` holds one project's graph: atoms by ID, spec and test links with
the declaration each sits on, tags that name no atom, and tags it could not
check. `Load` fills it once. `ListFiles` decides which files are read;
`LinkProblems` is the only list of wrong tags, used by `links`, `lint`, `check`
and the hook. `Weave` writes.

Atoms of another project are keyed `project:id` in the same map as plain IDs.

### `coverage`: what a change touches

`scope.go` turns git's output into changed files and lines, `change.go` finds
the declarations, atoms, removed links and new problems, `coverage.go` runs the
check and writes the report. It is the only core package that runs git.

### The commands

A command reads flags, calls a package, prints, and returns an `ExitError` for
statuses 2 and 3. Two hold rules of their own: `lint.go` (every rule about an
atom's form) and `stats.go` (which atoms count). The hook's script is a string
in `init.go`; its parent check is written in shell and awk.

### The model side

`indexer` embeds the files the explorer lists into SQLite; `search --query`
reads it from `exploration/search.go`. `cmd/map.go` builds a prompt, calls
Ollama, and checks the suggested IDs against a loaded graph.

### The VS Code extension

`extension/extension.js`, 584 lines, one file. It runs `atd trace`, `update`
and `weave`. It also reads `.atd`, `.atd.workspace` and atom files itself and
turns an ID into a path on its own (section 7).

## 4. The path of a command

1. `root.go` loads the configuration from the current directory upward; `-p`
   loads another project's over it.
2. `NewExplorer` copies the configuration, looks for a workspace and, if there
   is one, indexes all its projects.
3. `Load` lists the files, parses every atom, scans the source files that hold
   a tag, on up to 8 workers, and resolves each tag.
4. The command asks its question, prints, and returns its status.

Step 3 is the cost, and it is paid in full by each command: 0.1 to 0.35 s on
arch_gm and infinite_flow (measured). Nothing is cached between runs.

## 5. State

**The files are the state.** atd keeps nothing else that can't be rebuilt.

| What | Written by |
|---|---|
| Atom files | `atom` (update, edit, rename), `exploration` (weave), `cmd/init.go` |
| Tags in source files | `cmd/links.go`, `cmd/links_move.go`; `atom.UpdateLinks` on a rename |
| `.atd`, `.atd.workspace`, the hook | `cmd/init.go`, `cmd/workspace.go` |
| Log, when `logging.log_path` is set | `config.Log`, for update, weave and index |
| Search index, `~/.cache/atd/<hash>/index.db` | `indexer`; disposable |

## 6. Where things are added today

| To add | Change |
|---|---|
| A language with a syntax already read | One line in `links/lang.go` |
| A new syntax | A reader in `links`, a family in `ScanFile`, a line in the table |
| A command | One file in `cmd/`, which registers itself |
| A tag problem | `exploration/problems.go`, then its count in `cmd/lint.go` |
| A rule on an atom's form | `runLint` in `cmd/lint.go` |
| A project | An entry in `.atd.workspace` |

## 7. Where the code differs from what is decided

Tried on scratch projects unless marked (read).

**Identity in a workspace** (D5, D16)

1. **The index holds one location per ID**, the first registered project's.
   A plain ID can miss its own project, and `[[lib:x]]` is reported unknown
   when `app` also has `x`. `weave` skips the second `x` (read).
2. **The current project is decided twice:** in `config` and in `workspace`,
   from different starting directories (read). `weave` resolves parents with no
   current project at all (read).
3. **A project that isn't registered breaks when a workspace file appears above
   it.** All its tags become unknown, its implemented atoms drop to 0, its hook
   refuses correct tags, and `weave` works on the registered projects instead.
   Git worktrees beside their repository are in this case.
4. **With and without a workspace are two code paths.** They differ on more
   than scope: a tag with a redundant type prefix (`rule_mechanic_foo` for
   `mechanic_foo`) is accepted in a workspace and unknown without one.
5. **A project at the workspace root has two identities**, its own name and
   `shared`. `check --full` lists its atom under each, with the links on one
   side. It also reads the files of the projects registered below it, and any
   project reads those of a directory below it that has its own `.atd`.
6. **`--workspace` reads every project with the current one's settings:**
   docs path, end-to-end patterns, ignore patterns (read). `-p` loads the
   chosen `.atd` over the previous one, so keys it doesn't set leak (read).

**Which atoms and files count** (D3)

7. Four rules for atoms: `Explorer.Load` takes the whole tree, `check --full`
   filters it by docs path, `lint` also globs the top level of docs, and
   `update --filter` walks docs itself. One key per ID, so a fixture can replace
   a real atom in the graph.
8. "Ignored by git" is approximated: patterns of the root `.gitignore` only,
   negations skipped, and any path containing `build/`, `dist/` or `vendor/`
   left out, `rebuild/` included (read).
9. Five more walks of their own: the rename (two), `search --grep`,
   `workspace.listAtoms`, and `LoadWorkspace` in the explorer.
10. Two default lists of types that may be without code, both in `config`.

**The rename** (D4, D11)

11. It lives in `atom`, below the graph and the tag reader, so it has its own
    file walk, extension list and pattern. It writes the new file before
    looking at anything else and ignores write errors.

**The model side** (D6, D10)

12. `exploration` and `coverage` import `ollama`, `prompt`, `pipeline`, and the
    first also `store` and `cosine`. So every command links SQLite.

**The rest**

13. Two Go modules (D9).
14. The extension decides by itself which file an ID means, against section 10
    of the spec: a plain ID is looked up in the project last selected, not in
    the project of the open file (read).
15. Three functions and three files are over the size limits
    ([coding rules](coding-rules.md#size-limits-not-built)); no check exists.

Items 1 to 9 and 11 meet in one place, how the explorer is built and what it
is handed. [design.md](design.md) says how each is settled and in what order.

## 8. Going, in this order

Not described above. The order is the spec's (section 12).

1. Web UI: `pkg/webui`, `pkg/chat`, `pkg/llmservice` except `fallback.go`,
   which the kept `map` still calls until step 4; `cmd/webui.go`.
2. Heatmap and roadmap: their `cmd/` files, `exploration/heatmap.go`.
3. MCP server: `pkg/mcp`, `cmd/serve.go`, `cmd/mcp_tools.go`.
4. The other model commands: their `cmd/` files, `pkg/audit`,
   `exploration/assemble.go`, `pkg/pipeline`, `fallback.go`, the unused parts
   of `pkg/prompt`; the model code moves out of the engine.
5. Any time: `.agent/`, `atd_management_skill/`, `tests/documentalist/`,
   `atd-cold-start.sh`, `atd-full-audit.sh`.

## 9. Rules for writing the code

[coding-rules.md](coding-rules.md).
