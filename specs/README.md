# atd specs

Status: draft v1

| Document | Purpose |
|---|---|
| [master-spec.md](master-spec.md) | What atd does, what is decided but not built, and the first version's scope |
| [personas.md](personas.md) | Who it is for and what they need |
| [coding-rules.md](coding-rules.md) | The rules the code follows and what checks them |
| [open-questions.md](open-questions.md) | What waits for the owner |
| [decisions.md](decisions.md) | What was decided, and where it is now stated |
| [catch.md](catch.md) | The inventory, assessment and decision table this spec was written from |

`architecture.md` and `growth.md` are the architect's, and come next.

## Where things stand

- The spec is written and waits for the owner's approval. No code has changed.
- Kept: the core commands, the hook, workspaces, `map`, `index`, search and the
  VS Code extension. The formats are frozen.
- Going: the web UI, the MCP server, the other model commands, heatmap, roadmap
  and the shipped skills.
- Decided and not built: one rule for which atoms count, renames that reach
  every tag, plain IDs in a workspace, one Go module.
- Open: O4 (writing across projects), O5 (four small faults), O6 (size limits).
