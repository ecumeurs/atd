# atd: growth rules

Status: signed by the owner, 2026-12-22

The rules every part of atd follows, so that it grows by adding a part and not
by reopening the others. Every structural change is checked against them. They
hold whatever the current list of packages is; names are examples. Where the
code doesn't follow them yet is in
[architecture.md, section 7](architecture.md#7-where-the-code-differs-from-what-is-decided).

## What grows

| Direction | How sure |
|---|---|
| Another programming language | Certain: a project already uses one with no reader of its own |
| A project joining, or a workspace of several | Expected |
| A new check on atoms or tags | Likely |
| A new command | Possible, rare |
| Another program reading atd's output, as the editor extension does | Possible |

Not growing: users, load, the file formats, models.

## The rules

**1. Each question has one owner; everyone else asks it.** The questions are:
what a file's tags and declarations are; what an atom file says; which project
a file belongs to and which atom a reference means; which files and atoms make
up a project; what is wrong with a tag or an atom. No command, script or
outside program works out an answer again.
*Checked by:* review.

**2. Dependencies go one way.** Commands, then operations over the whole
project (what a change touches, a rename), then the project's graph, then the
readers (tags, atoms, projects). A part knows nothing of those above it. What
it has to tell them, it returns.
*Checked by:* the compiler for cycles; a test of the allowed imports for the
rest (**in place**).

**3. No model below the commands that need one.** The graph, the readers and
every check work with no model, no network and no database.
*Checked by:* the same test of allowed imports (**in place, with exceptions until
chunk 10b of the first version**).

**4. A project alone is a workspace of one.** An atom is identified by its
project and its ID, always. Only the owner of that question knows whether a
workspace file exists; no other part has a separate path for it. Each project
is read with its own settings. A project the workspace file doesn't list gets
the results it gets alone.
*Checked by:* a test that gives the same project alone, registered first,
registered last, and unregistered under a workspace, and expects the same
answers (**to add**).

**5. Reading never writes, and writing is planned first.** An operation that
writes works out every change, checks it, then writes, and names the files. It
writes only in files the project's own file list holds, and only in the current
project unless told otherwise.
*Checked by:* a test per writing command; review for a new one.

**6. A check returns findings; it doesn't print or exit.** A finding says what
is wrong, where, and what to do instead. The same finding comes out whichever
command asks. The command alone chooses the words around it and the status.
*Checked by:* review.

**7. The files are the only state.** Nothing atd stores elsewhere holds
information that can't be rebuilt from the project, and nothing is needed from
an earlier run.
*Checked by:* review.

**8. Outside programs run the command and read its JSON.** They run it from the
directory of the file they ask about, so that the project is found the same
way. They hold no rule of atd. Fields may be added to that JSON, never renamed
or removed.
*Checked by:* a stored example of each JSON answer a kept program reads (**to
add**); review for the rest.

## Joining

What a newcomer adds, and all that changes elsewhere.

| Newcomer | Adds | Also changes |
|---|---|---|
| A language | A reader, if its syntax is new, and its test files | One line in the language table. No other list of languages exists |
| A project | Its own `.atd` and docs | One entry in the workspace file. No other project's results, apart from references to it |
| A check | One rule that returns findings, and its tests | The list of rules. The commands that show findings are untouched |
| A command | One file | Nothing. A rule it needs goes to the owner of the question, not in the command |
| An outside reader | Its own code | Nothing, or a field added to a JSON answer |

A change that needs more than its row is a finding for the architect before it
is built.

## What does not fit

Reaching one of these reopens the structure, and goes to the owner first.

- **A change to the atom, tag or configuration formats.** Every project's files
  depend on them.
- **A process that stays up** or serves several projects at once. The
  configuration and the graph are made for one run.
- **A model's judgement inside a check.** Results would stop being repeatable.
- **Reading only what changed, to go faster.** Every command reads the whole
  project. That stays cheap at today's size, well under a second; a project
  many times larger would need stored state, against rule 7.
- **Rules that differ per project.** Settings may say where things are, not
  what is right.
