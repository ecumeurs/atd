---
id: mechanic_vscode_switch_project
status: DRAFT
human_name: Switch The Active Project
type: MECHANIC
layer: IMPLEMENTATION
version: 1.0
priority: 3
parents:
  - [[service_vscode_atd_ui]]
dependents: []
---

# Switch The Active Project

## INTENT
Let a person reading a workspace in the editor choose which of its projects is the active one.

## THE RULE / LOGIC
- With a workspace file that lists projects, the command shows each project with its name and path and marks the active one. The one chosen becomes active.
- The first project listed is active at start. The status bar names the active project, and clicking it opens the same list.
- Cancelling the list changes nothing. Without a workspace file that lists projects, the command says there is nothing to switch.
- (Not built) The choice decides only what the graph and the tree show when no atom is open: a plain id is looked up in the open file's own project. Today it is looked up in the active project.

## TECHNICAL INTERFACE
The `atd.switchProject` command of the VS Code extension and its status bar item; reads `.atd.workspace`.

## EXPECTATION
- After choosing a project, the status bar names it and the list marks it as active.
- In a folder without a workspace file, the command changes nothing and says so.
