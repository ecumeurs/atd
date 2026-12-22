# Running note for the three fixes

Written as the work went. It covers what the brief asked a note to cover:
choices the brief did not settle, what was tried and dropped, what is weak or
untested, and where numbers and outside code came from.

Nothing was pushed. Nothing was installed over the machine's `atd`; the build
used throughout is a private copy (`~/work/atd_fable/bin/atd`), with a copy of
the starting point beside it (`bin/atd-base`) for comparisons.

Gate at the end: `make -C atd verify` passes (both modules, tripwire clean) and
`make -C atd dogfood` passes after a deliberate baseline update (see "Lint").

## What exists now

| Part | Command | State |
|---|---|---|
| 1 | tags are read per declaration everywhere (`check`, `trace`, `lint`, …) | done |
| 1 | `atd links [paths]`, `--atom`, `--problems`, `--untagged`, `--json` | done |
| 1 | `atd links add <id> <file>:<decl>`; `atd update --spec-link <id> <file>` (both spellings) | done |
| 1 | `atd lint` fails on a tag naming no atom; counts misplaced tags as warnings | done |
| 1 | `atd links --staged` + pre-commit hook | done |
| 1 | `atd links move` | done, but deliberately moves very little (see the measurement) |
| 2 | `atd check --since <base>`, `--staged`, `--strict`, exit statuses 0/1/2/3 | done |
| 3 | `atd update --replace/--with`, `--edit <script\|->` | done |

`ATD.md` §1.8 is the user-facing description. The atoms for all of it are in
`docs/` (`specification_atd_link_placement`, `specification_atd_check_scope`,
`service_atd_links*`, `service_atd_update_passages`, and nine `rule_atd_*`).

## Who a changed meaning or exit status could surprise

This is the list the brief asked for. Each is a deliberate change.

1. **Plain `atd check` on a clean tree exits 3, not 0.** It used to print "No
   atoms found" and exit 0. Any script that runs bare `atd check` and treats
   non-zero as failure will now fail when there is nothing to check. In the
   replay of the 26 recorded sync commits, the old plain `atd check` reported 0
   atoms and exit 0 every single time (the tree is clean right after a commit),
   which is the false pass the brief describes.
2. **`atd check` over a change exits 2 when the change adds a bad tag**
   (file-wide, unknown atom, or a requirement-level atom linked from code). This
   is on by default, not behind `--strict`. In the replay every one of the 26
   batches exits 2 under `--since`, because every batch added file-wide tags.
   Projects that still write file-wide tags will see exit 2 until they stop.
   I chose default-on because the brief's end state is "caught without a person
   looking"; if that is too abrupt, the one place to change is
   `res.Exit = ExitFindings` in `pkg/coverage/coverage.go`.
3. **Scope is per declaration, not per file.** An atom is in scope when a
   changed line falls inside the declaration carrying its tag. The old check
   took every tag of a changed file. `--whole-files` gives the old reading. A
   file-wide tag still covers its whole file, so projects made of file-wide tags
   see little difference.
4. **`N/A` is a new status.** REQUIREMENT / USER_STORY / VISION / CONTRACT atoms
   show `N/A` instead of `NO_IMPL`/`NO_TESTS`. Anything parsing the status
   column must accept it. The golden file `testdata/golden/check_full.txt`
   changed for this reason only.
5. **Text in string literals is no longer a tag.** `"@spec-link [[x]]"` inside a
   string, or right after a quote or backtick, is a quotation. Counts can drop
   slightly in code that generates tags (atd's own tests did this).
6. **More files are scanned.** Several languages were never read before. Counts
   go up: arch_gm 583 → 586 atoms with implementation; retro-hamsters 85 → 88
   with implementation and 84 → 91 with tests.
7. **`atd lint` fails on a tag that names no atom.** It did not look at code
   tags for this before. Both fixtures have zero such tags and still pass. atd's
   own repo has nine, all in the web UI and the VS Code extension, which the
   brief puts out of scope; they are in the dogfood baseline now, not fixed.
8. **`atd update --spec-link`** refuses an id that does not exist, refuses a
   file with several declarations unless told which one, and writes above the
   declaration in the file's comment syntax instead of `//` on line 1. A caller
   relying on "always succeeds, always line 1" will get an error.
9. **`atd update --logic ""`** (any section flag with empty text) is an error,
   not a silent "Success". **Section text holding a line that starts with one of
   the four headings is refused** (CLI, the MCP `atd_update` tool and the web
   UI's save, which all go through `atom.Update`). It used to be written and
   open a stray section.
10. **Error output for `check`, `links`, `update` no longer prints cobra's usage
    block**, just the message.
11. **The pre-commit hook changed**, but only for projects that reinstall it
    (`atd init --upgrade`). Installed hooks are untouched. The new hook skips the
    link check when the `atd` on PATH has no `links --staged`.
12. **A change that deletes tagged code now has more atoms in scope**, and
    `--strict` fails when a deletion leaves an atom without implementation or
    tests. Before, such a change could show nothing at all.
13. **A tag in the comment that opens a file, directly above a named
    declaration, is now on that declaration** instead of file-wide. Neither
    fixture has such a tag; a project that has one sees it move from "file-wide"
    to "on a declaration" with no edit.
14. `coverage.GenerateReport` keeps its signature; its report text has a new
    header and footer. `atom.ApplySpecLink` and the two `UpdateOptions` fields
    behind it are gone (nothing else in the repo used them).

## Two gaps closed after review

**The first declaration of a file could not be tagged.** The header rule read
every comment that opens a file as file-wide, so in a file that starts with its
first function (no import, no package line) the tag above that function was
file-wide and `links add` refused its own output. The rule is now: the comment
that opens a file is placed only when it sits directly above a *named
declaration*. Above a blank line, a `package` line, an import or include, a
plain statement (`set -eu`, `defineOptions(...)`), or a `#define` without a
value (include guard, `_GNU_SOURCE`) it is still a header and file-wide. Effect
on the fixtures: no tag changes its reading in either (4,499 and 585 tags
compared before and after). The value-less `#define` exception exists because
without it two retro-hamsters headers attached to `#define _GNU_SOURCE`. What
this cannot tell apart: a licence or description comment glued, with no blank
line, to the first function of a file is read as that function's.

**`atd check --since` ignored removed links.** A deleted tag, tagged
declaration or file left no code to bring its atom into scope, so the atom that
had just lost its implementation or test was not shown. The check now reads
each changed file as it was at the start of the change and compares tag counts
per atom and kind; an atom linked less often than before is in scope, listed
under "Links removed by this change", and fails `--strict` if nothing is left.
Renaming a declaration, moving a tag within its file, or renaming the file
removes nothing. On arch_gm, `--since HEAD~30` (449 files) reports 221 removed
links and takes 0.67 s. Limits: for `atd check <git-diff-args>` forms other
than `A`, `A..B`, `A...B` and `--cached` the start commit cannot be told and the
report says removed links were not looked for; a link moved to another file
shows as removed from the first (the atom is then simply in scope with status
OK); the "after" side is always the working tree, as for the rest of the check.

## Readers for TS/JS, PHP and C/C++

Asked for after the first delivery: these are the languages atd is expected
to be used on most, so each got a reader of its own instead of the shared
brace reader. What changed, all in `pkg/links`:

- `lex.go`: JSX is lexed as markup; PHP markup outside `<?php ?>`, heredocs,
  `#` comments and attributes; C++ raw strings and digit separators.
- `cpp.go`: C and C++ declarations (classes with members named `Owner::m`,
  templates, operators, constructors with initialiser lists, access labels,
  stand-alone macros, test macros), and `#if/#else` groups whose branches do
  not balance: one branch is read, the rest blanked.
- `php.go`: classes, interfaces, traits, enums and their members
  (`Owner::method`, `Owner::CONST`, `Owner::$prop`), functions (also inside
  `if (!function_exists())`), `const`, `define`, Pest tests.
- `brace.go` (JS): overload signatures merge with the implementation;
  interface members; function members of object literals (`methods.save` in
  a Vue options component, `module.exports = {…}`).
- `links add` accepts `Grid::at`, `Grid.at` or `at`; a bare type name means
  the type, not its constructor.

Before this, on the probe files I wrote (now `pkg/links/testdata/lang`, 13
files, 149 tags): the `.jsx`, `.cpp` and both PHP class files were "brackets
do not balance" (every tag unknown), and the C++ header named a class `N`
and read no members. After: all 149 tags are read as the declaration written
next to them, checked by `TestLanguageFiles`. The expected names in those
files were generated from the reader's output and then compared by me, line
by line, with what I had written by hand before the reader existed; they
agree except where my hand-written note was a description rather than a
name. Three tags are expected to be weak and say so in the file: a tag above
`extern "C" {` is FILE-WIDE (the block is a namespace, not a declaration),
a tag on a function nested two objects deep in `module.exports` falls back
to `module.exports`, and a tag on a field of `typedef struct {…} ctx_t`
falls back to the typedef (members are read for named structs and classes,
not for a typedef'd one).

On the two fixtures the reading of every existing tag was compared before
and after (5,084 tags): **no tag is read differently** in either. That is
also the limit of the evidence: the fixtures hold TypeScript, Vue and C, and
no PHP or C++ at all, so PHP and C++ are tested only on files I wrote.

Who this could surprise:

- A tag inside a C++ class or PHP class body that sat above a member used to
  attach to the class (or to nothing); it now attaches to the member.
  `atd check` lists the member instead of the class.
- `FooTest.php`, `FooTest.cpp`, `FooTests.cs` and the like are now test
  files by name. A lone test in such a file may keep its link at the top.
- A `#define` whose name starts with an underscore (`_POSIX_C_SOURCE
  200809L`) is treated like a value-less one: a file header above it is not
  placed on it. One fixture header depended on this.
- `check --untagged` no longer lists data members (fields) as untagged.
- The test files spell their tags `@link-spec` / `@link-test` and the test
  rewrites them on load; written as real tags, this repository's own lint
  reported 149 unknown atoms.

## Choices the brief did not settle

**The header-comment rule.** A tag in the header comment at the top of a file is
file-wide even when no blank line separates it from `package x`, an import or
the first statement. Without this, shell and Vue headers attached to
`set -euo pipefail` or `defineOptions(...)`, which looks placed and is not.
(Narrowed after review, see above: directly above a named declaration it is
placed.)

**Files without declarations.** I took "the line or block it sits on" literally:
trailing comment → that line; comment above → the line below plus everything
indented deeper (and backslash continuations). A tag at the very top followed by
a blank line is file-wide. Weak spot: a tag at the top of a YAML file with *no*
blank line after it anchors to the first block, which may be an accident of
layout rather than intent.

**Vue.** `<script>`, `<template>` and `<style>` are declarations (kind
`sfc-block`), so a tag in an HTML comment above `<template>` is placed. Inside
`<script>` the TypeScript rules apply.

**Single-test exception is end-to-end only**, as the brief words it. A unit test
file with one test and a top tag is file-wide.

**What counts as end-to-end.** Path segments `e2e`, `end-to-end`, `playwright`,
`cypress`; names with `.e2e.` or `.cy.ts`; a test file importing Playwright or
Cypress; plus `e2e_paths` in `.atd` for anything else. The import rule was
first applied to any file and misfired on atd's own scanner source (it mentions
the import strings); it now applies to test files only. Found by running
`atd links add` on that file.

**Cross-project tags (`[[project:id]]`) with no workspace loaded** cannot be
checked. They are counted as "not checked" and shown as a warning; they are not
errors. With a workspace loaded they resolve as before.

**A bracket-less tag (`@spec-link word`)** is a link only if `word` is an atom.
Otherwise it is prose about the syntax and is ignored, not reported.

**Lint policy.** Unknown atom → error. File-wide / wrong type / unreadable →
one warning line each with a count. Making 2,255 existing file-wide tags in
arch_gm lint errors would break a project "as written today". The ratchet is
the change-level check and the hook, which look only at added lines.

**`placement-unknown` never blocks.** A tag in a file atd could not parse is
reported, but neither `check` nor the hook fails on it.

**The staged gate reads the working tree, not the index.** A file staged in one
state and edited further is judged in its edited state.

**Passage edits: reserved headings are refused, not escaped.** The brief asks
that lines starting with `##` survive. `### x`, `##x` and any `## Other` line
are written byte for byte. A line starting with `## INTENT`, `## THE RULE`,
`## LOGIC`, `## TECHNICAL INTERFACE` or `## EXPECTATION` cannot be written as
text, because the file format reads it as that section's heading wherever it
appears; atd refuses and says why. A `## Other` line is written but with a note,
because the existing parser treats any level-two heading as the end of the
section above it, and I did not change how 1,400 existing atoms are parsed.

**Passage edits match the body only.** A passage found only in the frontmatter
is refused with a pointer to `--set`.

**`--set` in the same call as passages**: both happen or neither; a refused
`--set` restores the file.

**Exit status of a failed passage edit is 1**, like every other `update` error.

## Tried and dropped

- **Moving tags by matching identifiers in the atom's text against the file's
  declarations.** Measured on the 20 labelled tags: it proposed 3 times and was
  wrong 3 times (atoms name the methods of an interface; the person tagged the
  type implementing it, or `New`/`Load`). Removed. This is the "wrong placement
  that looks right" the brief warns about.
- **Embeddings for placement.** Not attempted. They would have to work offline
  without a model, and the failure above suggests lexical closeness between an
  atom and a declaration is not what a person uses to place a tag.
- **A "Via" column in the check table** saying why each atom is in scope. It
  broke callers that read the status as the last column. The explanation is a
  separate section under the table instead.
- **Treating the first statement after a header comment as the tag's anchor.**
  Replaced by the header-comment rule above.
- **Counting `.md` files as changed "code"** in the check header. The header
  now says source, test, atom and other files separately.

## Measurement on the labelled tags

`fable/measure_labels.py` against `../fixtures/labels.json`, arch_gm at commit
dc30d7e, output in `fable/labels-result.txt`.

Reading: of the 20 tags, atd reads 19 as file-wide, which is what they are at
that commit, and 1 as already on its declaration (`ReadCatalogue`), matching
the label.

Moving (`atd links move`), as it is, good or bad:

| Outcome | Tags |
|---|---|
| moved to exactly the labelled declaration(s) | 2 |
| moved somewhere the label does not name | 0 |
| left alone, label names declarations | 16 |
| left alone, label names none | 1 |
| already on its declaration | 1 |

So: **2 of 19 file-wide tags moved (about 10%), none wrongly.** Across the whole
fixture at that commit it proposes 30 of 1,594. This does not solve the backlog
of file-wide tags; it only makes them visible and refuses to add to them. The
explicit form (`--atom … --to …`) does the mechanical edit once someone has
decided, and reads the result back before writing. The earlier attempt on
`origin/feat/atd-place` (76%, withdrawn) was not used; no code was taken from it.

Not measured: the brief's "about 6 in 30 tags are in the wrong file". Nothing
here detects a tag in the wrong file.

## Replay of the recorded sync commits (part 2)

`fable/replay.sh`, output in `fable/replay-result.txt`. For each of the 26
commits in `../fixtures/sync-commits.txt` it runs old plain `check`, new plain
`check`, and new `check --since <base>`.

**The base is a guess.** The file records no base, so the script uses the
previous commit whose subject says "post-task sync". Where the atom count is
close to the listed figure the guess is probably right (71dfc93f 358 = 358;
98869cf9 246 vs 247; 897466a4 117 vs 115; 47a014ae 163 vs 156); where it is far
off (9a4b805b 408 vs 182, 238 commits) the guess is wrong and the row says
nothing about atd.

Timing of `check --full` on arch_gm (644 atoms), five runs each on this
machine: about 0.13 s new, 0.12 s old. `lint` there: 0.27 s new, 0.23 s old
(it now reads the code as well). The new scan uses up to eight workers, so CPU
time is higher than wall time.

## Weak, unfinished, untested

- **Only Go is parsed by a real parser** (`go/parser`). TypeScript/JavaScript,
  PHP and C/C++ have hand-written readers (see "Readers for TS/JS, PHP and
  C/C++" above): good on the shapes in `pkg/links/testdata/lang`, but they are
  not grammars. What I know they do not do: C++ function-try-blocks, K&R
  parameter declarations, a macro that expands to a brace, declarations hidden
  in a dropped `#else` branch, PHP alternative-syntax blocks at top level
  (`if (...): ... endif;` holding functions), JS class members written with a
  computed name (`[Symbol.iterator]() {}`), decorators that span lines before
  a member. In each of these the tag falls back to the enclosing declaration,
  a block, or "unknown placement"; none was seen to name a wrong declaration,
  but I did not test them all. Python, shell, SQL, CSS, Rust, Java and Kotlin
  are still on the simpler readers.
- **`--untagged` is noisy** in projects built on file-wide tags: it counts every
  declaration a file-wide tag does not sit on (hundreds per batch in the replay).
- **`atd update --logic ""`** and the pairing of `--replace/--with` on the
  command line were checked by hand with the built binary; the unit tests cover
  the functions underneath, not cobra's flag handling.
- **`--set` cuts a value at its first comma** (`--set 'tags=[a, b]'` writes
  `tags: [a`). This is older behaviour of the flag (comma-separated list); it
  can be avoided with `--set '"tags=[a, b]"'`. I hit it, did not change it
  because existing callers may pass `--set a=1,b=2`, and it still reports
  Success. Worth a decision.
- **The live `documentalist-eval` scenarios were not run** (they need the
  installed atd, opencode and a model). `README.md` said `missing-link` fails
  because of the `--spec-link` placement defect; I reworded it to say the defect
  is fixed and the scenario has not been re-run.
- **MCP server, web UI, workspaces, model-backed commands**: not changed on
  purpose. The MCP `atd_check` tool goes through the same report code, so its
  text shows the new header and statuses; its schema has no `since`. Its tests
  pass; I did not exercise it by hand.
- `make -C atd verify-race` was run once at the end and passes.
- **`atd_management_skill/`** holds older copies of `ATD.md` and the skills; I
  updated the root `ATD.md` and `.agent/rules/ATD.md` only.
- **CLAUDE.md / AGENTS.md** still show `mcp__atd__…` examples and old figures.
  Their "no file-level tags" advice already agrees with the new rule, so I left
  them.

## Where things came from

- No outside code. The Go parser is the standard library's. Edit distance and
  the lexers are written here.
- The `@@@ old` / `@@@ new` script format is modelled on the `fedit` tool
  described in the owner's instructions, so an agent that knows one knows the
  other.
- Every number above comes from the two fixtures, `labels.json`,
  `sync-commits.txt`, or atd's own repo, through the scripts in `fable/` or the
  commands quoted.
