# atd specs

Status: current, 2026-12-22

| Document | Purpose |
|---|---|
| [master-spec.md](master-spec.md) | What atd does, what is decided but not built, and the first version's scope |
| [personas.md](personas.md) | Who it is for and what they need |
| [coding-rules.md](coding-rules.md) | The rules the code follows and what checks them |
| [open-questions.md](open-questions.md) | What waits for the owner |
| [decisions.md](decisions.md) | What was decided, and where it is now stated |
| [architecture.md](architecture.md) | The structure as it stands (the architect's) |
| [growth.md](growth.md) | The rules the structure grows by (the architect's, signed by the owner) |
| [design.md](design.md) | The first version's structural design (the architect's, approved by the owner) |
| [build-plan.md](build-plan.md) | The first version's chunks, waves and gates: a draft awaiting the owner's approval |
| [catch.md](catch.md) | The inventory, assessment and decision table this spec was written from |


## Where things stand

- The owner approved the spec and the first version's design, and signed the
  growth rules, on 2026-12-22. The first version isn't built.
- Kept: the core commands, the hook, workspaces, `map`, `index`, search and the
  VS Code extension. The formats are frozen.
- Going: the web UI, the MCP server, the other model commands, heatmap, roadmap
  and the shipped skills.
- Decided and not built: one rule for which atoms count, renames that reach
  every tag, plain IDs in a workspace, writing only in the current project, four
  small faults, size limits in the gate, one Go module.
- Added to the approved spec the same day: an unregistered project gets the
  results it gets alone and doesn't count in the one around it; a redundant type
  prefix makes an ID unknown; a reference to an absent project isn't checked;
  `lint` refuses an id that isn't its file's name; one workspace loader.
- Open questions: none. The intent records are written. Next: the build plan's
  approval.
