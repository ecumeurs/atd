# Personas

Status: approved by the owner, 2026-12-22

Who atd is for. Taken from a month of recorded use and from the owner's own
words; nobody was interviewed.

| ID | Persona | Priority | Core want | Acts as | Served by |
|---|---|---|---|---|---|
| P1 | The intent keeper (a coding agent) | Primary | Keep atoms true to the code, and prove it | The one local user | CLI, hook |
| P2 | The builder (a coding agent) | Primary | Tag what it writes correctly the first time, and move on | The one local user | CLI, hook |
| P3 | The explorer (a coding agent) | Secondary | Find which intent governs a piece of code | The one local user | CLI, read only |
| P4 | The owner | Secondary | Trust what the agents report without reading atoms or code | The one local user | Agents' reports, sometimes the VS Code extension |

**Bias.** One person owns the tool, the projects that use it and the agents
that run it. Agents are treated as personas because they make nearly every
call, and because a message they misread costs the owner a wrong record.

**Access.** Everyone acts with the rights of the same local account, so there
is one kind of user and no access model.

## P1. The intent keeper

In the team this is `documentalist`: it writes atoms and checks them after
each coding task.

- **P1.G1** Know which atoms a change could have made false, without
  re-reading the project.
- **P1.G2** Correct one sentence of an atom without resending or damaging the
  rest.
- **P1.G3** Rename, retire or re-parent an atom and leave nothing pointing at
  the old one.
- **P1.G4** Tell "nothing is wrong" from "nothing was checked".

**Context.** A shell, no screen, a limited context: long output is a cost.
It works after the fact on code somebody else wrote, often in a project with
hundreds of atoms. It reads exit statuses and the last lines first.

## P2. The builder

- **P2.G1** Put a tag where it belongs without having read any placement rule.
- **P2.G2** Learn that a tag is wrong before the commit, with the correction
  in the message.
- **P2.G3** Not be stopped by faults that were there before its change.

**Context.** Mid-task, attention on the code, in any of a dozen languages. Its
instructions say nothing about placement, so the tool's messages must teach
it. It commits many times an hour, so the hook must be fast and work offline.

## P3. The explorer

- **P3.G1** Go from a file, a word or an idea to the atoms that govern it.
- **P3.G2** See an atom's ancestry and the code that carries it.

**Context.** One question, a few calls, then gone. It changes nothing.

## P4. The owner

- **P4.G1** Rely on a green result meaning what it says.
- **P4.G2** Keep every atom and tag already written valid as the tool changes.
- **P4.G3** Let a family of related projects grow without their atoms being
  confused.
- **P4.G4** See, when reading code in the editor, what intent a tag names.
- **P4.G5** Carry little: few dependencies to update, nothing unused.

**Context.** Works in a terminal with an agent and seldom opens the code.
Reads summaries, not tool output.

## Not for

- People without a coding agent who want a screen to write documentation in.
- Teams who need accounts, permissions or a shared server.
- Projects whose documentation isn't made of atoms.

## Tensions

- **P2.G3 against P4.G1.** Blocking on every old fault makes builders work
  around the hook; ignoring them hides rot. Settled: a change fails on what it
  adds; old problems are counted, and listed on request.
- **P4.G2 against everything new.** Formats are frozen, so a fix changes what
  the tool does with a file, never what the file may contain.

## Known gaps

- P4.G4 rests on "a good option, though little used lately". If the extension
  stays unused, this goal and the extension go together.
- P1 to P3 come from one team's agents. No other user of atd is known.
