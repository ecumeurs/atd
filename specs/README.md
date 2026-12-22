# atd specs

Status: current, 2026-12-22

| Document | Purpose |
|---|---|
| [master-spec.md](master-spec.md) | What atd does, what is decided but not built, and the first version's scope |
| [personas.md](personas.md) | Who it is for and what they need |
| [coding-rules.md](coding-rules.md) | The rules the code follows and what checks them |
| [open-questions.md](open-questions.md) | What waits for the owner |
| [decisions.md](decisions.md) | What was decided, and where it is now stated |
| [design.md](design.md) | The first version's structural design: a draft awaiting the owner's approval |
| [catch.md](catch.md) | The inventory, assessment and decision table this spec was written from |

[architecture.md](architecture.md) and [growth.md](growth.md) are the
architect's: the structure as it stands, and the rules it grows by.

## Where things stand

- The owner approved the spec on 2026-12-22. The first version isn't built.
- Kept: the core commands, the hook, workspaces, `map`, `index`, search and the
  VS Code extension. The formats are frozen.
- Going: the web UI, the MCP server, the other model commands, heatmap, roadmap
  and the shipped skills.
- Decided and not built: one rule for which atoms count, renames that reach
  every tag, plain IDs in a workspace, writing only in the current project, four
  small faults, size limits in the gate, one Go module.
- Added to the approved spec the same day: an unregistered project gets the
  results it gets alone, and a redundant type prefix makes an ID unknown.
- Open: O7 (an unregistered project inside another) and O8 (one workspace
  loader now or later).
