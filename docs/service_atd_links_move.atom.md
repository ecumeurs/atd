---
id: service_atd_links_move
status: DRAFT
parents:
  - [[module_atd_cli]]
type: SERVICE
version: 1.0
priority: 5
tags: [atd, cli, links, move]
dependents: []
human_name: ATD Links Move
layer: ARCHITECTURE
---

# ATD Links Move

## INTENT
Move file-wide tags onto declarations where that needs no judgment, and say plainly where it does.

## THE RULE / LOGIC
- `atd links move [paths]` lists every file-wide tag with either the declaration it would move to or a `?` and the reason no target is proposed. It writes nothing.
- A target is proposed in one case only: the file has a single named declaration (for a `@test-link`, a single test). Which of several declarations an atom is about is a judgment; the command does not make it and never writes a guess.
- A file-wide tag naming a requirement-level atom outside an end-to-end test gets no target: it should be removed, not moved.
- `--write` applies the proposals that have a target.
- `atd links move <file> --atom <id> --to <declaration> [--to <declaration>...]` moves that atom's file-wide tag of the file onto the declarations the caller names.
- Each move removes the tag from the header comment and inserts it above each target. Before writing, the result is scanned again: the tag must be attached to every target and must no longer be file-wide, otherwise the file is left untouched.
- Deterministic: no model, no network.

## TECHNICAL INTERFACE
- **Command:** `atd links move [paths] [--write] [--json]`, `atd links move <file> --atom <id> --to <declaration>...`
- **Functions:** `links.Propose`, `links.Move`.
- **Code Tag:** `@spec-link [[service_atd_links_move]]`

## EXPECTATION
- In a file with one function and a tag in the header comment, `atd links move --write` leaves the tag directly above the function and nowhere else.
- In a file with three declarations the tag stays where it is and is listed with `?`.
