# atd specs

Status: current, 2026-12-24

| Document | Purpose |
|---|---|
| [master-spec.md](master-spec.md) | What atd does, what is decided but not built, and the first version's scope |
| [personas.md](personas.md) | Who it is for and what they need |
| [coding-rules.md](coding-rules.md) | Superseded: the coding rules are in [`CLAUDE.md`](../CLAUDE.md) |
| [open-questions.md](open-questions.md) | What waits for the owner |
| [decisions.md](decisions.md) | What was decided, and where it is now stated |
| [architecture.md](architecture.md) | The structure as it stands (the architect's) |
| [growth.md](growth.md) | The rules the structure grows by (the architect's, signed by the owner) |
| [design.md](design.md) | The first version's structural design (the architect's, approved by the owner) |
| [build-plan.md](build-plan.md) | The first version's chunks, waves and gates, approved by the owner |
| [wave-log.md](wave-log.md) | What each wave found, ran and cost (the wave driver's) |
| [catch.md](catch.md) | The inventory, assessment and decision table this spec was written from |


## Where things stand

- The owner approved the spec and the first version's design, and signed the
  growth rules, on 2026-12-22, and the build plan on 2026-12-23. Wave 1 is built:
  one Go module, and the size and import limits in the gate. Wave 2 is built: the
  web UI, heatmap, roadmap, the MCP server and the shipped skills are gone, with
  the evaluation harness and two broken scripts. Wave 3 is built: only `index`,
  `search --query`, `map` and `config model` use a model, above the engine, and they
  fail plainly; small faults are fixed; Go and its modules are up to date. Wave 4 is
  built: one rule for projects, files and atoms, a plain ID that means the file's own
  project's atom, and the extension's two bugs fixed. Next is wave 5.
- Kept: the core commands, the hook, workspaces, `map`, `index`, search and the
  VS Code extension. The formats are frozen.
- Decided and not built: renames that reach every tag; `weave` across projects and
  sums over a workspace; the extension asking atd what an ID means; and what the
  review of wave 4 found left in `check` and `map`.
- Added to the approved spec the same day: an unregistered project gets the
  results it gets alone and doesn't count in the one around it; a redundant type
  prefix makes an ID unknown; a reference to an absent project isn't checked;
  `lint` refuses an id that isn't its file's name; one workspace loader.
- Waiting for the owner, before wave 5: O13, O14, O15 and O17 in the
  [open questions](open-questions.md), and the approval of chunk 21, which the plan
  didn't have.
