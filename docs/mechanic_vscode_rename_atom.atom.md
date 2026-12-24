---
id: mechanic_vscode_rename_atom
status: DRAFT
layer: IMPLEMENTATION
priority: 3
parents:
  - [[service_vscode_linker_features]]
dependents: []
human_name: Rename An Atom From The Editor
version: 1.0
type: MECHANIC
---

# Rename An Atom From The Editor

## INTENT
Rename the open atom from the editor through the command line, so that the rename is complete before anything relies on it.

## THE RULE / LOGIC
(Not built: today `weave` starts without waiting for the update, a failed update goes unnoticed, and the file opened is the one named by the id typed.)

- Offered with an atom file open, as a command and as an action above the file.
- It asks for the new id, starting from the current one. An empty id, or one with spaces or parentheses, is refused. Cancelling, or keeping the same id, changes nothing.
- The rename is done by `atd update` on the open file; the extension renames nothing itself.
- It waits for the update to end. If the update fails, it shows why and stops: `weave` is not run and no file is opened.
- After a successful update it runs `atd weave`, then opens the renamed file under the id the command line reports, which can differ from the id typed.
- A warning on the error output is not a failure and does not discard the answer.

## TECHNICAL INTERFACE
The `atd.renameAtom` command of the VS Code extension; `atd update --set id=<new>`, then `atd weave`.

## EXPECTATION
- `weave` never starts before the update has ended with status 0.
- When the update fails, the reason is shown and nothing else is run or opened.
- When the command line reports another id than the one typed, the file opened is that of the reported id.
