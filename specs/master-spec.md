# atd: master spec

Status: approved by the owner, 2026-12-22

## 1. Purpose

atd keeps a project's declared intent next to its code and tells whether the
two still match. Intent is a set of **atoms**, small Markdown files that each
state one rule, need or decision. A **tag** in a comment ties a declaration
in the code to the atom it carries out. atd writes and checks atoms and tags,
and says which atoms a change touches.

It is a command-line tool run mostly by coding agents. Except for the commands
in section 9, everything it does is deterministic, offline and needs no model.

**How to read this.** The present tense describes what the tool does today.
**[Not built]** marks what the owner has decided and the code doesn't do yet;
section 12 collects it.

## 2. For whom

One owner, one local account, no roles: there is no access model. Personas
are in [personas.md](personas.md).

| Persona | Goals served |
|---|---|
| P1, the intent keeper (agent), primary | P1.G1 know which atoms a change could have made false; P1.G2 correct one sentence without damaging the rest; P1.G3 rename, retire or re-parent and leave nothing pointing at the old one (**partly** until the first version); P1.G4 tell "nothing wrong" from "nothing checked" |
| P2, the builder (agent), primary | P2.G1 place a tag correctly without having read a rule; P2.G2 learn of a wrong tag before the commit; P2.G3 not be stopped by older faults |
| P3, the explorer (agent), secondary | P3.G1 go from a file, a word or an idea to its atoms; P3.G2 see an atom's ancestry and code |
| P4, the owner, secondary | P4.G1 trust a green result; P4.G2 keep existing atoms and tags valid; P4.G3 let related projects grow without confusion (**not yet**); P4.G4 see a tag's intent in the editor (**partly**, two bugs); P4.G5 carry little |

A change fails on what it adds. Problems that were already there are counted
and listed on request, and don't block it.

## 3. The formats (frozen)

Every existing atom, tag, `.atd` and `.atd.workspace` stays valid. A version
may change what atd does with these files, not what they may contain.

### Atoms

One file per atom, `<id>.atom.md`, under the docs path. YAML frontmatter, then
an H1 title and four sections.

| Field | Values |
|---|---|
| `id` | Lowercase, starts with its type or an accepted short form (`mech_`, `req_`) |
| `human_name` | Title; the H1 follows it |
| `type` | CONTRACT, VISION, REQUIREMENT, USER_STORY, USECASE, WORKFLOW, RULE, DOMAIN, MECHANIC, MODULE, ENTITY, API, UI, SERVICE, DATA, BUILD, USAGE, SPECIFICATION |
| `layer` | BUSINESS, ARCHITECTURE, IMPLEMENTATION |
| `status` | DRAFT, REVIEW, STABLE, DEPRECATED |
| `priority` | 1 to 5, or CORE |
| `version`, `tags` | Free |
| `parents`, `dependents` | Lists of `[[id]]` or `[[project:id]]`. `dependents` is written by `weave` |
| Optional | `superseded_by`, `description`, `bloating`, `heatmap`. The last two served dropped parts; they are accepted and kept, and do nothing |

Sections: `## INTENT`, `## THE RULE / LOGIC` (or `## LOGIC`),
`## TECHNICAL INTERFACE`, `## EXPECTATION`. Only an H2 starts a section.

### Tags

`@spec-link [[id]]` says the declaration carries out the atom;
`@test-link [[id]]` says the test checks it. Both sit in a comment.

- **A tag belongs to one declaration.** It is directly above it with no blank
  line, inside its body, or at the end of its line. A tag in a file's header
  comment is file-wide, which is a problem, unless it is directly above a
  named declaration. An end-to-end test file with a single test may carry it
  at the top. In a file without declarations it belongs to the block below it.
- **REQUIREMENT, USER_STORY, VISION and CONTRACT atoms are linked from
  end-to-end tests only,** never from code or unit tests. A business RULE is
  linked where it is enforced.
- A tag written without brackets counts only when the word after it is an
  existing atom's ID; otherwise it is prose.
- A tag inside a string, quotes or backticks is not a tag.
- End-to-end tests are recognised by path (`e2e`, `playwright`, `cypress`),
  by name (`.e2e.`, `.cy.ts`), by the framework they import, or by the
  configuration key `e2e_paths`.
- Go is read with its own parser. TypeScript, JavaScript, Vue, C, C++ and PHP
  have dedicated readers; other brace languages, Python, shell, SQL, CSS and
  markup have simpler ones. In any other language, GDScript included, a tag
  belongs to the block below it.
- Markdown and JSON files, and files over 4 MB, are never read for tags.

### Configuration

`.atd` is JSON, found by walking up from the current directory; its directory
is the project root. A project the workspace lists needs none: it gets the
defaults and the docs path of its entry. Where neither is found, the root is
the workspace's, or the current directory without a workspace, and the defaults
apply. A project's settings are its own `.atd` over the defaults, never over
another project's [Not built]. An `.atd` that isn't valid JSON stops every
command with status 1, naming the file and the error; `init --force` can still
replace it [Not built: it is ignored and the defaults apply]. Help is printed
whatever the file holds, by `config` and `workspace` without a word too. The old
PascalCase keys are read too. Keys that served dropped parts (`webui`, `verify`, `bloating_factor`,
`diff_similarity_threshold`, a provider of type `passthrough`) are still
accepted and ignored.

`.atd.workspace` is JSON at the root of a group of projects: a name, and each
project's name, path and, optionally, docs path. One that isn't valid JSON stops
the commands of every project below it with status 1, naming the file and the
error: without it, which project a file belongs to and what `[[project:id]]` names
can't be told. It is corrected by hand, and help is still printed.

## 4. Which atoms and files count

**The project's atoms are the `*.atom.md` files under its docs path, at any
depth, for every command** [Not built]. An atom file elsewhere, such as a test
fixture, belongs to nobody: it isn't counted, can't hide a real atom, and
can't satisfy a tag.

Today `check --full` uses the docs path, `lint` only its top level, and
`stats`, `query`, `crawl` and `trace` the whole tree. In this repository that
gives 204 atoms against 162. In the other active projects every atom is already
at the top of the docs path, so their counts will not change.

Source files are those under the project root that git doesn't ignore, less
what the project's own `gitignore_patterns` setting excludes [Not built: only
the root `.gitignore` is read, its negations (`!`) are skipped, and hidden files
and any path containing `build/`, `dist/` or `vendor/` are left out, `rebuild/`
included]. A git submodule is not part of the project around it [Not built].
Outside a git
repository there is nobody to ask, and today's approximation stays: a walk of
the directory with those same exclusions.

**One file, one project** [Not built]. A directory below the root that has its
own `.atd`, or that the workspace lists, is another project: its files and
atoms don't count in the one around it. Today they do.

## 5. Common behaviour

| Status | Meaning |
|---|---|
| 0 | Done, or nothing wrong |
| 1 | The command could not do it, or `lint` found an error |
| 2 | Wrong tags were found or added, or `check --strict` found a gap |
| 3 | `check` had nothing to check. Not a pass |

`-p <project>` picks a project of the workspace, `-v` prints more.
`atd version` prints the revision the binary was built from.

`update`, `weave` and `index` append a line to a log in the project
(`logging.log_path`, by default `.agent/logs/atd_trace.log`).

## 6. Writing atoms and tags

### `atd init`

Writes `.atd`, the docs directory, the pre-commit hook and a starting atom for
technical debt.

- Refuses when `.atd` exists. `--force` overwrites it. `--upgrade` keeps it
  and refreshes the hook and the missing atom; the hook is executable
  afterwards.
- Without a writable `.git/hooks`, which is the case in a git worktree, it says
  the hook was skipped and still succeeds.
- A pre-commit hook that atd didn't write is kept in a file beside the new one,
  and the output names that file.

### `atd update`

Changes one atom (`--file`) or all that match (`--filter status=DRAFT,…`), and
creates the atom when the file doesn't exist.

- `--set key=value` sets a field. `--intent`, `--logic`, `--interface` and
  `--expectation` replace a section, `-` reading it from standard input.
- `--set` takes several fields separated by commas. A comma inside brackets
  belongs to the value, so `tags=[a, b]` is kept whole.
- `--replace`/`--with` pairs or an `--edit` script replace exact passages.
  Each must be found exactly once. If one isn't, nothing is written, the
  closest text is shown, and the status is 1.
- The id gets its type as prefix if it has none, the file is renamed to match
  the id, and the title follows `human_name`.
- **Refuses:** an unknown status; an empty section; a section text holding a
  reserved heading; any change to a STABLE BUSINESS atom without `--force`,
  because a person must agree to it first.

**Renaming** (`--set id=<new>`) changes every place that names the atom:
parents, dependents and `superseded_by` in other atoms, every tag that
`atd links` can read whatever the file's language, tests included, and
`[[id]]` mentions in the project's Markdown [Not built].

- Afterwards `atd links --problems` lists no tag with the old id.
- It never writes in a file git ignores, or outside the project.
- It works out every change before writing. When another atom already has the
  new id, or a changed file would not read back with the same tags, it refuses
  and writes nothing.
- The atom's old file is removed last. If a write fails, it goes on, names the
  files it couldn't change and ends with status 1. After that, or after an
  interruption, the same command run again finishes the job, if neither the old
  file nor the new one changed in between. Otherwise it is refused, names both
  files and writes nothing.
- It ends with the number of files changed.

Today it uses a fixed list of extensions, skips Go test files, writes in
ignored directories, and reports success in all cases. About 5,070 of 22,150
tags in seven projects are out of its reach. **Renaming to an id that is taken
replaces the other atom's file without a word.**

### `atd links add` and `atd links move`

`links add <id> <file>[:<name or line>] [--test]` writes one tag in the file's
own comment syntax, directly above the declaration.

- It reads the result back before writing and says where the tag landed. A tag
  already there is reported, not repeated.
- **Refuses** with status 1, writing nothing: an atom that doesn't exist (it
  suggests the closest); an atom type not linkable from there (it says what to
  link instead); a file with several declarations and none named (it lists
  them); a `@spec-link` in a test file.
- `atd update --spec-link <id> <file>:<declaration>` does the same.

`links move` lists file-wide tags with the declaration each could move to.
`--write` moves only those with a single candidate. `--atom <id> --to
<declaration>` moves one where the caller says. atd never guesses, and no
model takes part in placing a tag.

These messages are the only place where placement rules are taught. Agents'
prompts don't carry them, so a refusal always says what to do instead.

### `atd weave`

Fills each atom's `dependents` from the others' `parents`, and removes
CONTRACT and VISION from parents. A dependent it can't verify is kept and
named. It changes only frontmatter. Workspaces: section 8.

## 7. Checking and reading

### `atd check`: what did this change touch?

One scope at a time; two are an error.

| Scope | Covers |
|---|---|
| none | The working tree against the last commit, new files included |
| `--since <base>` | The same, plus every commit since the branch left `<base>` |
| `--staged` | What is staged |
| `--file`, `--atom`, `--full` | One file, one atom, the whole project |
| git diff arguments | That diff |

An atom is in scope when its own file changed, when a changed line belongs to
a declaration tagged with it, or when the change removed a link to it.
`--whole-files` takes every tag of a changed file.

The report says what was compared and how many files it held, then gives one
line per atom: implementation links, test links, and a status (OK, NO_IMPL,
NO_TESTS, DEPRECATED, or N/A for types that aren't linked from code). It then
lists the declarations touched with the atoms to re-read, the links removed,
the tag problems this change adds, and how many older ones the files had.
`--untagged` lists changed declarations with no tag; `--out` writes a file.

- Missing implementations or tests are information. `--strict` makes them
  status 2.
- A wrong tag added by the change is status 2, always. Here and in the hook, an
  old wrong tag beside deleted lines isn't added by the change, but a tag that
  the deletion leaves without its declaration is.
- An unknown base or atom, or a scope that needs git outside a repository, is
  status 1.
- An empty scope is status 3, or 2 if the change added a wrong tag.

### `atd links`: where are the tags?

- No argument: totals. With paths: each declaration and its tags
  (`--untagged` for those without). `--atom <id>`: every place it is linked.
  `--json` for programs.
- `--problems` lists every wrong tag, status 2 if any: **unknown-atom**,
  **file-wide**, **type-not-linkable**, **placement-unknown**.
- `--staged` lists only what the staged change adds, status 2 if any. It never
  blocks on placement-unknown.

### `atd lint`: are the atoms well formed?

Status 1 on any error:

- a missing or invalid field, or a missing section;
- an atom file whose `id` isn't its file name, or two files with one id
  [Not built: one hides the other without a word];
- a parent, dependent or successor that doesn't exist; a succession that loops
  or ends on a retired atom;
- CONTRACT or VISION used as a parent; more than one of either; none when the
  project has BUSINESS atoms;
- a reference outside the atom set (a URL, a document, a wiki link): an atom
  must make sense alone;
- an IMPLEMENTATION atom with code but no test;
- a tag naming no atom.

Warnings, which don't change the status: links to retired atoms, and counts of
file-wide, wrongly typed, unreadable and unchecked tags.

An atom is retired in two commits: DEPRECATED with `superseded_by` first,
removed once nothing links to it. Retired atoms are left out of search, and
are counted apart in totals.

### The pre-commit hook

Blocks a commit that adds a wrong tag, adds an ARCHITECTURE or IMPLEMENTATION
atom without a parent, or removes an atom's last parent. An older orphan is
only a warning. In atd's own repository it also runs the quick check on its
atoms. No model, no network.

### Looking things up

| Command | Answers | Notes |
|---|---|---|
| `query -s <text> [-f <field>] [-P]` | Atoms whose field contains the text, ignoring case, as JSON or paths | Fields: id, name, status, layer, type, tags. No match prints `null`, status 0; an id that doesn't exist is status 1 with a suggestion |
| `trace <id>` | Ancestry, dependents, code and test files, health and warnings, as JSON | Depth 10 unless configured |
| `crawl [--gaps]` | The whole graph, or the STABLE atoms no code carries | JSON |
| `stats` | Totals by type, status and layer, coverage ratios, orphans | JSON |
| `search --grep <text>` | Files holding the literal text | `-P` for paths only |
| `config list` | The configuration in force | JSON |

`query` on a field it doesn't know fails with status 1 and lists the fields it
knows. The starting atom `init` writes recommends no such query.

In the health summary of `trace`, `ancestry_complete` is true when every ancestor
is DRAFT, REVIEW or STABLE. It is false when one is DEPRECATED, has a status that
doesn't exist, or is named as a parent and doesn't exist itself [Not built: any that
isn't STABLE makes it false, and a missing one is skipped]. A parent in a listed
project that isn't on the machine is not checked and doesn't count. The atom's own
status doesn't either, and an atom without parents gives true. Whether the ancestors
reach the BUSINESS layer is another field, `has_business_origin`.

The same project always gives the same counts: `stats`, `check --full`,
`lint` and `query` agree [Not built]. There is one default list of the types
that may be without code; the code has two that differ [Not built].

## 8. Workspaces

A workspace is a set of projects that may name each other's atoms, each with
its own docs, usually its own repository. `workspace init --name`,
`workspace add --name --path` and `workspace list` manage it.

**What an ID means** [Not built]:

- A file belongs to the nearest project above it, registered or with its own
  `.atd`.
- **A plain ID, in a tag or in an atom, is the atom of that file's own
  project.** It never falls through to another. If only another project has it,
  it is an unknown atom and the message gives the `[[project:id]]` to write.
- **`[[project:id]]` is that project's atom,** whether or not others use the
  same id.
- **The workspace root is a project too,** and holds the files no other project
  does. `[[shared:id]]` and `[[parent:id]]` name its atoms. If the workspace
  lists it under another name, that name works as well, for the same atoms.
- **An ID in a tag or an atom is the exact one.** With a redundant type prefix
  (`rule_mechanic_foo` for `mechanic_foo`) it is an unknown atom, and the
  message gives the right ID. An ID typed as the atom to look at or to link
  (`trace`, `check --atom`, `links --atom`, `links add`) may carry that prefix;
  `links add` writes the right ID.
- `[[project:id]]` is **not checked** when there is no workspace, or when the
  project is listed but its directory isn't on this machine. It is counted,
  isn't an error, and doesn't fail the hook. A name the workspace doesn't list
  is an error.

**An unregistered project under a workspace file gets the results it gets
alone** [Not built]: it has its own `.atd`, but the workspace doesn't list it. A
git worktree beside its repository is a common case. Its `[[project:id]]`
references are checked against the registered projects. Nobody can name it: in a
worktree of infinite_flow, `[[infinite_flow:x]]` is the registered checkout's
atom.

So registering a project changes no result of the others, except that their
cross-project references are now checked. Two projects can share any number of
ids. A project's `check` counts the tags of its own files.
`stats --workspace` and `crawl --workspace` add the projects up, each atom
once and each project read with its own settings.

Today a plain ID, and even `[[project:id]]`, goes to the first registered
project that has it. Two projects that share ids can't be registered together:
infinite_flow and its library share 303, and the library's implemented atoms
fall from 214 to 0. Atoms of an unregistered root are counted twice. An
unregistered project loses its tags: on a copy of app-project, implemented atoms
fall from 95 to 0 and 921 tags become unknown. A redundant prefix is accepted
in tags of a registered project, and unknown without a suggestion elsewhere;
`lint` accepts it in an atom's links everywhere; and `links add` writes it as
typed. A tag naming a listed project that isn't on the machine is an unknown
atom, and fails the hook.

**What is written where** [Not built]. A command run in one project writes only
in that project. A rename lists the references other projects hold, with their
files, and `weave` fills only its own atoms; `--workspace` asks for all the
registered ones.

`weave` reads the parents of the other registered projects to fill its own
`dependents`, with entries such as `[[app:y]]`. A dependent from a project it
can't read, because it is absent or unregistered, or because the weave runs in
an unregistered project, is kept and named. It leaves a parent as written: a
plain one that only another project has is an error `lint` reports, with the
spelling to use.

Today a rename doesn't mention the others, and `weave` writes in every
registered project and turns such a plain parent into `[[project:id]]`.

## 9. Commands that use a model

The only ones. They call an Ollama server configured in `.atd`, send it the
text of atoms and source files, and nothing else leaves the machine.

- **`index [--mode code|docs|all]`** computes embeddings of code or atoms into
  a database in the user's cache directory. Unchanged files are skipped.
- **`search --query <text>`** finds the nearest passages in that index
  (`--limit`, `--scope`). Without an index it says to run `atd index`.
- **`map --file <file>`** suggests which atoms a file relates to, or with
  `--atom` judges one, or with `--new` drafts an atom. It only prints. Ids it
  suggests are checked against real atoms, and it writes no tag: placing one
  stays with `links add` and its caller.
- **`config model`** shows which servers and models answer.

When no model answers, each of the first three fails with status 1, names the
missing model, and writes nothing. Only a model given the task `embed` in `.atd`
makes embeddings: not one with the task `*`, nor `fallback_model`. Without one,
`index`, `search --query` and the search of `map --file` fail with status 1 and
name the setting to add; the `.atd` stays valid, and every other command works
[Not built: a general model stands in without a word]. If only the embedding of a search
fails, it falls back to a literal search and says so. When `index` can't index
some of the files, it keeps what it had of those, indexes the others, names the
files left and ends with status 1; the same command run again finishes. A
passage the model refuses for its length is cut in two, as often as needed, and
indexed in parts, so its file isn't left out for it.

No core command depends on them. The code that serves them sits above the
engine.

## 10. The VS Code extension

A reading aid that calls the CLI. It starts in a folder holding `.atd` or
`.atd.workspace`.

- **In code:** tags are links to their atom; hovering a `@spec-link` shows the
  atom's intent and health.
- **On an atom:** implementation and test percentages and a rename action above
  the file; a side tree of parents and dependents; a graph of its
  neighbourhood, opened automatically unless `atd.autoShowGraph` is off.
- **Commands:** full graph, rename an atom, switch project.

It holds no rule of its own: what an ID means and what a rename changes come
from the CLI [Not built: it works out an atom's file from the ID itself, and
looks for a plain ID in the project last selected, not in the open file's].

Known bugs, fixed in the first version:

1. It reads only the first part of the CLI's output, so a long answer is cut
   and fails to parse. It must read it to the end, and must not discard it
   because something was printed as a warning.
2. Rename starts `weave` without waiting for the update. It must wait, stop if
   the update fails and show why, then open the file under the id the CLI
   reports.

## 11. What atd is not

- **Not a judge of meaning.** It says which atoms to re-read, not whether they
  are true.
- **Not a server, and not a screen for writing atoms.** Agents use the CLI.
- **Not a placer of tags.** The caller decides what a tag is about.
- **Not a test runner, a build tool or an issue tracker.**
- **Not multi-user.**

**Removed in the first version:** the web UI; heatmap and roadmap; the MCP
server; the agent skills shipped in the repository; the Python evaluation
harness; the two broken shell scripts; the commands `audit`, `fix`, `compare`,
`congruence`, `reconcile`, `assemble` and `continue`; `check --semantic`,
`trace --summary` and `config bloating-factor` (it served `audit`); the
hand-over to an "IDE agent".

## 12. The first version

Its goal is the tool described above, with every [Not built] mark gone. This
is its scope; the build plan sets the chunks.

**Before anything is removed.** Users outside this repository must stop
depending on it: OpenCode's configuration no longer starts the server, and the
team's atd reference and its four atd skills no longer name dropped commands.

**In, removals, in this order** (each frees the next; all are built):

1. The web UI.
2. Heatmap and roadmap.
3. The MCP server.
4. The model commands other than those of section 9, with the model code moved
   out of the engine.
5. The shipped skills, the harness and the broken scripts, any time, and with
   them the install script, which copied the skills.

**In, fixes:**

1. One rule for which atoms count (section 4), and one default list of types
   allowed without code. Run it on every project first: tags naming an atom
   outside the docs path will appear as problems. With it, one rule for which
   source files count: those git doesn't ignore, less any other project's
   (section 4).
2. Renaming reaches every tag, never replaces another atom, and can be run again
   to finish (section 6).
3. What an ID means in a workspace, redundant prefixes, the root project and
   absent projects included; the same results for an unregistered project as
   alone; each project's own settings (section 3); and what is written where, by
   `weave` too (section 8).
4. The extension's two bugs, each with a test, and the CLI deciding which file
   an ID means (section 10). It has no test today beyond "the file exists".
5. Four small faults that hide a mistake: an invalid `.atd` (section 3), an
   existing hook replaced and a list cut at its comma (section 6), and an
   unknown field in `query` (section 7). The starting atom of `init` stops
   recommending such a query.
6. `map` fails and writes nothing when no model answers (section 9).
7. Settings and atom fields that served removed parts are accepted and do
   nothing (section 3).
8. `lint` refuses an atom file whose id isn't its name, and two files with one
   id (section 7).
9. `ancestry_complete`, in `trace`, is false only when an ancestor is retired, has
   a status that doesn't exist, or is missing (section 7).

**In, structure and updates:**

1. One Go module instead of two, so that one command tests everything.
2. Go 1.27.5. Version 1.25.0 no longer gets fixes, and 1.26 stops getting them
   when 1.28 is out, expected in February 2027.
3. Then the Go modules that remain after the removals, and SQLite through
   `mattn/go-sqlite3` v1.14.55. It stays because the search index needs it,
   and so does the C compiler to build atd.
4. The extension's development packages.
5. Size limits in the gate: functions 200 lines, nesting 5 levels,
   files 600 lines. The functions and files already over are on a list that may
   only shrink ([coding-rules.md](coding-rules.md)).
6. One workspace loader instead of two. The fixes to which files count and to
   what an ID means are made there, once.

**Out:**

- Any change to the formats. Any new command.
- Moving the 303 atoms infinite_flow and its library share: those projects'
  own question.
- Clearing old file-wide tags in the projects.
- Converting upsilon's plain cross-project tags. About 277 will show as unknown
  atoms, with the correction, when that project wakes.
- One package for all check rules, a GDScript reader: later.

**Weaknesses found and not in scope:**

- `workspace init` overwrites an existing workspace file.
- `links --staged` reads the file on disk, not its staged version.
- `index` keeps the passages of deleted files, `search --grep` reads ignored
  files, and `crawl --src` does nothing.
- `init` writes the owner's own model server address into every new `.atd`.
- The index doesn't record which model made it. After a change of embedding
  model, unchanged files keep the old model's vectors and search ranks them
  wrongly without a word; deleting the index and running `atd index` again
  corrects it.

### Definition of done

1. No [Not built] mark is left in this document.
2. `make -C atd verify`, the race tests, the coverage floors and the check of
   atd on itself pass, from one module.
3. On every active project, `lint`, `stats`, `check --full` and
   `links --problems` give the same results as before, except where section 4
   explains the difference. No project uses a redundant prefix today.
4. A tag in a tracked file under `rebuild/`, or in one a `!` line of `.gitignore`
   brings back, is read; a file ignored by a nested `.gitignore` is not.
5. After renaming an atom tagged in Go, Go tests, GDScript and TypeScript,
   `links --problems` shows nothing new, an ignored directory is untouched, and
   a rename to a taken id is refused with both atoms intact. A rename stopped
   halfway, then run again, leaves the same files as one that wasn't.
6. With infinite_flow and its library registered together, in either order,
   each gives the results it gives alone.
7. `[[b:x]]` finds b's atom when project a has an `x` too, and a plain `x` that
   only b has is reported with `[[b:x]]` as the correction.
8. A project gives the same results alone, registered, and unregistered under a
   workspace file, where a wrong `[[b:x]]` is also reported.
9. A project with an `.atd` inside another, unregistered, changes none of the
   outer one's results, and a rename in the outer one leaves its files alone.
10. With b listed but absent, `[[b:x]]` is counted as not checked and the hook
    passes. With c not listed, `[[c:x]]` is reported.
11. `[[shared:x]]`, `[[parent:x]]` and the root's own name give the same atom.
12. `lint` fails on an atom file whose id isn't its name, and on two files with
    one id.
13. Outside a git repository, `stats`, `lint` and `links` give today's results,
    apart from the rule for atoms.
14. `rule_mechanic_foo` in a tag or a parent is reported with `mechanic_foo` as
    the correction, in a workspace or not; `trace rule_mechanic_foo` answers.
15. In that workspace, a rename and a `weave` run in one project change no file of
    the other, and the rename lists what the other still holds. With
    `--workspace`, both projects are updated. A dependent from an absent project
    survives a `weave`.
16. With `--workspace`, `stats` is the sum of the projects, each with its own
    docs path.
17. With a broken `.atd`, commands fail and name it. After `init`, a hook that was
    already there is still on disk. `query -f parents` fails and lists the valid
    fields. `--set 'tags=[a, b]'` writes `[a, b]`.
18. The gate fails on a function, nesting or file over the limits that isn't on
    the list, and on a listed one that grew.
19. With no model reachable, every command of sections 6 to 8 works, and those of
    section 9 fail with status 1 and leave no file.
20. The extension reads a trace larger than one chunk of output, and its rename
    leaves `dependents` correct. A plain ID opens the atom of the open file's own
    project, whichever project is selected.
21. No OpenCode or Claude Code agent of the team calls a removed command.

## 13. Constraints on the build

- About 1,400 atoms and 20,000 tags in real projects pin the core's behaviour.
  It is changed in place, not rewritten.
- Most at risk: the rename, which writes across a project's source; the one
  rule for atoms, which every command reads; and workspace lookup, which
  single-project lookup also goes through.
- The structure itself is the architect's: `architecture.md` as it stands, and
  `design.md`, approved, for the first version.
