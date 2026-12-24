# atd, first version: structural design

Status: approved by the owner, 2026-12-22

How the code gets from [architecture.md, section 7](architecture.md#7-where-the-code-differs-from-what-is-decided)
to the [master spec](master-spec.md), under the [growth rules](growth.md). That
section is the map; it isn't repeated here.

## 1. The target

```
  commands (cmd/)                      one ExitError, one output each
     |        |           |
     |     indexer     coverage     rename      operations over a project
     |        |           |           |
     |        +-----------+-----------+
     |                    v
     |               exploration                one project's graph
     |                    |
     |        +-----------+-----------+
     v        v           v           v
             links       atom     workspace     the readers
                           |          |
                           +--> config <+       one `.atd`, read and returned
```

| Component | Its one responsibility | What changes |
|---|---|---|
| `workspace` | Which project a file belongs to, which files and atoms a project has, which atom a reference means | Becomes the only owner. Always present, workspace file or not |
| `config` | Reads one `.atd` and returns it, or an error | Loses everything about workspaces. The global stays for the commands, set once from the current project |
| `exploration` | The graph of **one** project | No file walk, no resolver, no model code |
| `coverage` | What a change touches | No model code |
| `rename` (new) | Plans and applies the renaming of an atom | Takes `UpdateLinks` out of `atom` |
| `atom`, `links` | One atom file; one source file | `atom` writes only the file it is given; `links` gains the rewriting of a tag's ID |
| `indexer` | The search index: building it and asking it | Takes the semantic half of `exploration/search.go`; the only importer of `store` and `cosine` |

All references are concrete and point down. No interface is needed: nothing
below has to ask something of what is above.

The single workspace loader is part of the first version: both of today's choose
the current project, each from a different starting point, and the rules below
would have to be written in each.

## 2. Projects and atoms

### What a project is

- **Its root** is the nearest directory upward that holds an `.atd` or is
  registered in the workspace file. If there is none, it is the workspace root
  when a workspace file exists, else the current directory, as today.
- **Its files** are those git doesn't ignore under that root, less the ones
  below another project's root and less its own `gitignore_patterns`.
  Outside a git repository, today's walk stays as the fallback, in the same
  function.
- **Each file has one project.** A directory with its own `.atd` is another
  project, registered or not, so the project around it doesn't count its files.
  Otherwise a rename in the outer project would rewrite the inner one's tags,
  where the same plain ID means another atom.
- **Its atoms** are the `*.atom.md` files among them under its docs path.
- **Its settings** come from its own `.atd` over the defaults, never over
  another project's. Without an `.atd`, a registered project gets the defaults
  and the docs path of its entry.

`-p <name>` picks a registered project; nothing else about it is special.

### The key

**An atom is a pair: the project, and the ID.** The pair is a Go type, not a
string with a colon in it. Text such as `lib:x` exists only where a file or a
message is read or written.

**The ID is the file's name.** `lint` refuses an atom file whose `id` field
differs from its name, and two files with one ID in a project. Today one hides
the other silently.

- The graph holds one project's own atoms, by plain ID. Another project's atom
  is fetched through its pair and kept apart. So `stats`, `query`, `crawl`,
  `lint` and `check --full` count the same atoms with no filter of their own.
- `stats --workspace` and `crawl --workspace` build one graph per project, each
  with its own settings, and add them up.

### What a reference means

One function: *this text, written in a file of this project*.

| Written | Meaning |
|---|---|
| `x` | The atom `x` of the file's own project. Never another's |
| `lib:x` | `x` of the project registered as `lib` |
| `shared:x`, `parent:x` | `x` of the workspace root's project |

It answers with a pair, or says why not: **unknown**, with the right spelling
when there is one (`lib:x` for a plain `x` that only `lib` has, `mechanic_foo`
for `rule_mechanic_foo`); or **not checked**, when there is no workspace file or
the project is registered but its directory isn't on this machine. Such a tag is
counted and never fails the hook, so a machine with one of two repositories can
still commit.

The second argument matters. A parent read in another project's atom means that
project's atom, so `trace` and `weave` pass the project the text came from.

**IDs typed on the command line** go through a second, lenient function, which
tries the exact ID first and then drops a redundant type prefix. Only the
commands that name one atom use it. `links add` writes the ID it found, never
the one typed.

### The root and the unregistered

- **The workspace root is one project.** If an entry registers it, that is its
  name, and `shared` and `parent` are other spellings of it. If not, it is a
  project called `shared`.
- **An unregistered project is its own current project.** Its plain IDs are its
  own and its `[[lib:x]]` are checked. Nobody can name it: in a worktree of
  infinite_flow, `[[infinite_flow:x]]` means the registered checkout.

### `weave`

One algorithm instead of two. It writes the current project's atoms only, and
reads the parents of the other registered projects to fill in dependents such
as `[[app:y]]`. With `--workspace` it does the same for each registered project
in turn.

- A dependent from a project it could not read (absent, unregistered, or when
  weaving an unregistered project) is kept and named. Otherwise a weave in a
  worktree would delete links that are right in the main checkout.
- It no longer rewrites a plain parent into `[[lib:x]]`. That parent is now an
  error `lint` reports, with the spelling to write.

## 3. The rename

**It lives in its own package, beside `coverage`.** It needs the file list, the
graph and the tag reader, and `atom` is below all three. It isn't in
`exploration`: the graph would then write across the source tree, and grow with
each operation of this kind.

1. **Plan.** `atom` computes the final ID and the new content without writing.
   If the ID changes, `rename` collects every change in memory: tags, through
   the scanner's own reading of each file; parents, dependents and
   `superseded_by`; `[[id]]` in the project's Markdown.
2. **Check.** A taken ID, or a file that can't be read back with the same tags,
   stops everything with nothing written.
3. **Write.** References first, the atom under its new name next, the old file
   removed last, and only if every other write succeeded. If one fails, it goes
   on, names the files left, and ends with status 1. Running the same command
   again finishes the job.

**When the new ID is taken by the rename's own copy.** A run stopped before the
last step leaves both files. The next run takes the new file for its own only if
it is at the exact path it would write **and holds, byte for byte, what it would
write**. It then skips that write and does the rest. Anything else is another
atom, and the rename is refused: a different atom, the copy edited since, the old
file edited since, or a run with other options. The message names both files.
So no atom's content can be lost: the only file ever accepted already holds the
result.

This needs three things of the write:

- **The same command gives the same bytes.** Today the fields `update` adds come
  out in a random order (it walks a Go map); they get a fixed one.
- **The old file isn't changed on the way.** Its references to itself are
  rewritten only in the new content.
- **The new file appears whole, and never over another.** It is written under a
  temporary name in the same directory, then linked to its final name, which
  fails if that name exists.

It writes only in files of the project's list, so nothing git ignores and
nothing of another project. It then lists the references other registered
projects hold. With `--workspace` those are part of the plan. An unregistered
project can't be named by others, so there is nothing to list.

## 4. The order of the cuts

**Preconditions, outside this repository.** `~/.config/opencode/opencode.jsonc`
stops starting `atd serve`, and the team's atd reference and skills stop naming
dropped commands. Cut 2c waits for the first; everything that calls a dropped
command waits for the second. Cut 1 waits for neither.

| Cut | What | Why here | It worked when |
|---|---|---|---|
| 1. One module, and the guards | Merge the modules. Add the comparison script, the allowed-imports test with today's exceptions listed, the size check with its list | One test command must cover the commands before anything is deleted, and dependencies are then tidied once. A guard added after a change proves nothing about it | All tests run from `atd/`. Each guard fails on a planted fault. Comparison: identical |
| 2a. Web UI | Its packages. The fallback helper `map` calls moves to its caller | It holds `assemble`, `heatmap`, search and most dependencies in place | Comparison identical; gin and genai gone from `go.mod` |
| 2b. Heatmap, roadmap | Their commands and server tools | Only the server still calls them | Identical |
| 2c. MCP server | `pkg/mcp`, `serve` | It calls every command below | Identical |
| 2d. Model commands | The dropped commands. The semantic search moves to `indexer`; `map` fails cleanly without a model | Their last callers are gone | Identical, except that `check`'s "Semantic" column goes: `check --semantic` is dropped, and without it every cell is `-`. The imports test has no model exception left. `map` with no model: status 1, no file |
| 2e. Skills, harness, scripts | With the install script | Any time | Install works |
| 3. Go 1.27.5 and the dependencies left | As the spec says | Fewest packages to move | Identical |
| 4a. One loader, one file list | `workspace` owns projects, files, atoms, settings; `config` returns an error on a bad `.atd`; `lint` refuses a wrong or repeated ID | Everything after uses it. After the removals, because five of the old lookup's callers are then gone | Identical on every project. atd itself: 162 atoms, not 204. `lint` fails on a planted wrong ID and a planted repeated one |
| 4b. References | The pair, the strict function and the lenient one, one graph per project | Needs 4a | The identity test (section 5). Identical alone. A tag naming an absent project is counted, and the hook passes |
| 4c. `weave` and `--workspace` | Section 2 | Needs 4b | A weave in one project changes no other. Totals are the sum of the projects |
| **Stop: the owner looks** | Results on copies of infinite_flow and its library registered together | Before anyone creates a workspace file in `~/work` | |
| 5. Rename | Section 3 | Needs the file list, the pair and the lookup | The round trip and the interruption test (section 5); a taken ID and an ignored directory left untouched |
| 6. Extension | It asks the CLI, from the open file's directory (`trace` already gives an atom's file); its two bugs | Needs the CLI's answers settled | Its tests; the stored JSON examples |
| Small faults | The hook kept, the comma, `query`'s fields | Any time after 2 | Their tests |

**If a condition isn't met, work stops and comes to the owner.** 4a to 4c go in
that order and by one builder: they change the same files.

**The size list** starts with all that is over at cut 1 and loses lines as code
goes. `config.go` should fall under the limit with the workspace code (4a), and
`atom/update.go` with the rename (5). What should be left: `lex.go`, and the
functions that lint, trace and update an atom.

## 5. What proves that behaviour stayed the same

1. **The comparison.** The binary built before cut 1 is kept. A script runs it
   and the new one on clones of the eight active projects and compares `stats`,
   `check --full`, `lint`, `links`, `links --problems`, `crawl --gaps` and
   `query`, exit statuses included. It takes seconds. It runs at every cut, by
   hand, since those projects aren't in the repository.
   **Allowed differences:** in 2d, `check`'s "Semantic" column, gone; in 4a,
   atd's own counts and any file the new git
   rule adds or drops, each explained; in 4b and later, better suggestions in
   messages, and `trace`'s `ancestry_complete` (D35, D36). Nothing else.
2. **In the gate:** the existing tests and golden files, the allowed-imports
   test, the size check.
3. **The identity test, in the gate.** Two small projects that share an ID,
   each run alone, registered first, registered last, unregistered, and at the
   root. Same answers each time.
4. **The rename round trip, in the gate.** Every tag of a fixture with each kind
   of reader is renamed and read back: same number, same declarations.
   **And the interruption test.** The rename is stopped after each write in turn,
   and once by a reference that can't be written. Run again, it ends with the same
   files as a run that wasn't stopped, on an atom that refers to itself and gains
   several fields. With both files present, one byte changed in the new file, or
   in the old one, gives a refusal, status 1, and every file as it was.
5. **Tests that pin the old rule are changed by name in the plan,** not found
   on the way: `resolve_test.go` and the workspace cases of `weave_test.go`,
   `workspace_ref_test.go` (a plain ID falling through to another project), and
   five `lint` tests that run without a loaded configuration.

The comparison doesn't cover `update`, `weave`, the hook or `search`. For the
first three, the plan adds a before-and-after run on a clone: same command, then
`git diff` of both.

## 6. Walked through: moving an atom to another project

Not a proposal: the hardest newcomer these rules should absorb.

It would be a package beside `rename`, with one command. It asks `workspace` for
both projects and refuses a taken ID; plans `[[x]]` to `[[lib:x]]` in one and
the reverse in the other, with the same tag rewriting; and writes as the rename
does. `workspace`, `links`, `atom`, `exploration` don't change.

**What doesn't fit:** an atom that belongs to two projects at once. The pair
has one project, and that is the point of it.

## 7. Tried

A prototype of 4a to 4c, in scratch, on clones of the eight projects.

| Tried | Result |
|---|---|
| Prototype against today's binary, each project alone, 7 commands | Identical on all 8 |
| infinite_flow and its library registered, both orders, against alone | Identical, except that one message now suggests an ID. Today's binary, same layout: the library goes from 214 implemented atoms to 0 |
| A worktree and app-project, unregistered under that file | Identical to alone |
| `stats --workspace` | 865 atoms, 755 implemented: exactly the two sums. Today: 1,114 and 542 |
| `weave` in one project | Nothing written in the other; dependents across projects filled, and kept when unverifiable |
| Commit hook in a checkout and in a worktree | Passes |
| Speed | No slower: 0.28 s in the workspace, 0.24 s alone, against 0.34 and 0.32 |
| Every tag of the 8 projects renamed in memory, then read again | 25,609 of 25,609, same declarations |
| References that need the redundant prefix | None, in 1,984 atoms and their tags |
| One module | 520 tests pass; only imports and `go.mod` changed |
| Removals, all at once | Builds; same output on two projects |

What the prototype taught, for the plan:

- **Asking git about another project must clear git's environment variables.** A
  hook in a worktree sets them for the project being committed. The probe
  passed, but only because of how the two lists overlapped.
- **Another project's atoms are listed from its docs path alone.** The full file
  list is made for the current project only. With a workspace file in `~/work`,
  the root project would otherwise read every directory there.
- A project counts as read, for `weave`, only if its directory exists.

## 8. Not known

- **Not tried:** `-p`; a registered project without an `.atd`; settings per
  project; parents followed through another project's atoms; the removals one by
  one; the write phase of the rename. The plan gives each a test before the code.
- upsilon was not run. Its plain cross-project references will show as unknown,
  as the spec says.
- What a `weave` finds in another project depends on the branch checked out
  there. That is so today, and stays.
- Submodules without an `.atd` or an entry are no longer read by the project
  around them, because git doesn't list their files. No active project has any.
