---
id: module_atd_rename
status: DRAFT
parents:
  - [[user_story_atd_intent_keeper]]
human_name: Renaming An Atom
dependents: []
type: MODULE
layer: ARCHITECTURE
version: 1.0
priority: 5
---

# Renaming An Atom

## INTENT
Rename an atom so that nothing is left naming the old id and no atom is ever lost.

## THE RULE / LOGIC
(Not built: today `atd update` renames with a fixed list of extensions, skips Go test files, writes in ignored directories, reports success in every case and replaces an atom that already has the new id.)

Renaming is an operation of its own over a project, apart from the graph and from the writer of one atom file.

- **It reaches every reference:** tags in every language the tag reader reads, tests included; `parents`, `dependents` and `superseded_by` in other atoms; and `[[id]]` mentions in the project's Markdown.
- **Plan and check first.** Every change is worked out before any is made. A new id another atom has, or a changed file that would not read back with the same tags, refuses the rename and writes nothing.
- **Write in order:** references first, the atom under its new name next, the old file removed last and only if every other write succeeded. The new file appears whole and never over another. If a write fails, the rename goes on, names the files it could not change and ends with status 1.
- **The same command run again finishes the job.** A file already at the new name counts as the rename's own copy only if it holds, byte for byte, what this run would write; otherwise the rename is refused and both files are named. For that, the same command gives the same bytes, and the old file is not changed on the way.
- **It writes only in the project's own files:** nothing git ignores and nothing of another project. It lists the references other listed projects hold, with their files; with `--workspace` they are changed too.
- It ends with the number of files changed.

## TECHNICAL INTERFACE
`atd update --set id=<new>`; the `rename` package.

## EXPECTATION
- After renaming an atom tagged in Go, Go tests, GDScript and TypeScript, `links --problems` shows nothing new and an ignored directory is untouched.
- A rename to a taken id is refused with both atoms intact.
- A rename stopped halfway, then run again, leaves the same files as one that was not.
