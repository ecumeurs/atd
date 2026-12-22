---
id: service_atd_update_passages
status: DRAFT
human_name: ATD Update: Replace Passages
layer: ARCHITECTURE
tags: [atd, cli, update, edit]
type: SERVICE
version: 1.0
priority: 5
parents:
  - [[module_atd_cli]]
dependents: []
---

# ATD Update: Replace Passages

## INTENT
Change part of an atom's text — a sentence, a clause, a list item — in one call, without rewriting the section it is in.

## THE RULE / LOGIC
- `atd update -f <atom> --replace <old> --with <new>` replaces the exact passage `<old>` of the atom's body with `<new>`. The pair may be repeated; the first `--replace` goes with the first `--with`.
- `atd update -f <atom> --edit <script>` (or `--edit -` for standard input) reads the passages from a script of blocks: a line `@@@ old`, the exact text, a line `@@@ new`, the replacement. `@@@ old all` replaces every occurrence. The text between markers is taken literally: quotes, backticks, `$`, backslashes, line breaks and lines starting with `##` are not interpreted. The line break before the next marker is not part of the text.
- Passages are looked for in the body only; frontmatter is changed with `--set`, which may be given in the same call.
- All passages are checked against the atom before anything is replaced. Every byte outside the replaced passages stays as it was, including line endings and trailing spaces.
- The output confirms the atom's id and file and shows, for each passage, the line, the section, and the lines before and after.
- A replacement that would add a line starting with one of the four section headings, or remove one, is refused: the result would have a duplicated or missing section. A new level-two heading that is not one of the four is written as given, with a note that the tool reads it as the start of another section.
- The guard on `STABLE` atoms of the business layer applies: such an atom is changed only with `--force`.
- Passage replacement is not combined with `--intent`, `--logic`, `--interface` or `--expectation` in one call, and works on one existing atom named with `--file`.

## TECHNICAL INTERFACE
- **Command:** `atd update -f <atom> (--replace <old> --with <new>)... [--edit <file|->] [--set key=value]... [--force]`
- **Functions:** `atom.ParseEditScript`, `atom.ApplyEdits`, `atom.EditFile`.
- **Code Tag:** `@spec-link [[service_atd_update_passages]]`

## EXPECTATION
- Replacing `15 minutes` with `30 minutes` in an atom changes those bytes only; a byte comparison of the rest of the file shows no difference.
- A script with two blocks changes two passages in one call and prints both changes.
- Replacement text holding `"`, a backtick, `$HOME` and a line `### Notes` arrives in the atom exactly as written.
