# Decisions

Status: current, 2026-12-22

The owner's rulings of the catch, with their evidence, are in
[catch.md](catch.md#the-owners-decisions). D1 to D9 point to where the spec
now states them. D10 to D14 were settled from the evidence while writing the
spec, and put to the owner, who didn't object when approving it.

- **D1 (2026-12-22): the atom, tag and `.atd` formats are frozen.** Now in:
  [master spec, section 3](master-spec.md#3-the-formats-frozen).
- **D2 (2026-12-22): the core commands and the hook are kept, and changed in
  place.** Rejected: a rewrite, which would have to reproduce behaviour that
  1,400 atoms and 20,000 tags already pin. Now in:
  [sections 6 and 7](master-spec.md#6-writing-atoms-and-tags).
- **D3 (2026-12-22): the atoms that count are those under the docs path, in
  every command.** Now in: [section 4](master-spec.md#4-which-atoms-and-files-count).
- **D4 (2026-12-22): a rename reaches every tag.** Now in:
  [section 6](master-spec.md#6-writing-atoms-and-tags).
- **D5 (2026-12-22): workspaces are kept, and a plain ID means the atom of the
  file's own project.** Another project's atom is `[[project:id]]`. Now in:
  [section 8](master-spec.md#8-workspaces).
- **D6 (2026-12-22): of the commands that use a model, only `map`, `index` and
  search stay.** Now in: [section 9](master-spec.md#9-commands-that-use-a-model).
- **D7 (2026-12-22): the web UI, the MCP server, heatmap, roadmap, the shipped
  skills, the harness and the broken scripts go.** The terminal and an agent
  replaced the web UI; every agent that handles atoms can use the CLI. The
  server goes only after OpenCode stops starting it. Now in:
  [section 11](master-spec.md#11-what-atd-is-not).
- **D8 (2026-12-22): the VS Code extension stays,** with its two bugs fixed.
  Now in: [section 10](master-spec.md#10-the-vs-code-extension).
- **D9 (2026-12-22): one Go module.** Now in:
  [section 12](master-spec.md#12-the-first-version).
- **D10 (2026-12-22): `check --semantic`, `trace --summary` and
  `config bloating-factor` go too.** The owner's table doesn't name them. The
  first two are model calls inside the engine, which the accepted
  recommendation drops with "the rest"; the third only served `audit`. Now in:
  [section 11](master-spec.md#11-what-atd-is-not).
- **D11 (2026-12-22): a rename to an id that is taken is refused.** Tried on a
  scratch project: today it replaces the other atom's file and reports success.
  Now in: [section 6](master-spec.md#6-writing-atoms-and-tags).
- **D12 (2026-12-22): with no model, `map` fails and writes nothing.** It
  follows from dropping the hand-over to an IDE agent. Now in:
  [section 9](master-spec.md#9-commands-that-use-a-model).
- **D13 (2026-12-22): Go 1.27.5, not 1.26.12.** Go supports its two latest
  versions, so 1.26 would need another move within about two months. Now in:
  [section 12](master-spec.md#12-the-first-version).
- **D14 (2026-12-22): the coding rules live in the spec tree for now.** Their
  place is `CLAUDE.md`, but that file is another project's guide and is not
  rewritten in this step. Now in: [coding-rules.md](coding-rules.md).
- **D15 (2026-12-22): the owner approved the spec,** with the recommended answer
  to each of the three open questions, which are D16 to D18. Now in:
  [master spec](master-spec.md).
- **D16 (2026-12-22): a command run in one project writes only there;
  `--workspace` asks for all.** Otherwise work in one repository would leave
  uncommitted changes in another. Closes O4. Now in:
  [section 8](master-spec.md#8-workspaces).
- **D17 (2026-12-22): four small faults enter the first version.** An invalid
  `.atd`, a replaced hook, `query` on an unknown field, a list cut at its comma:
  each hides a mistake from an agent. Closes O5. Now in:
  [section 12](master-spec.md#12-the-first-version).
- **D18 (2026-12-22): the owner's usual size limits apply, checked by the
  gate.** What is over today is on a list that may only shrink. Closes O6. Now
  in: [coding-rules.md](coding-rules.md#size-limits-not-built).
- **D19 (2026-12-22): an unregistered project under a workspace file gets the
  results it gets alone.** Its `[[project:id]]` references are checked against
  the registered projects. Now in: [section 8](master-spec.md#8-workspaces).
- **D20 (2026-12-22): a redundant type prefix makes an ID unknown in tags and
  atom links.** The message gives the right ID. IDs typed on the command line
  stay lenient. Now in: [section 8](master-spec.md#8-workspaces).
- **D21 (2026-12-22): the owner signed the growth rules.** They bind the
  structure, not the behaviour. Now in: [growth.md](growth.md).
- **D22 (2026-12-22): the single workspace loader enters the first version.**
  The new rules would otherwise be written twice. Closes O8. Now in:
  [section 12](master-spec.md#12-the-first-version).
- **D23 (2026-12-22): a directory with its own `.atd` is another project, and
  its files don't count in the one around it.** Closes O7. Now in:
  [section 4](master-spec.md#4-which-atoms-and-files-count).
- **D24 (2026-12-22): a reference to a registered project that isn't on this
  machine is not checked.** Otherwise a machine with one of two repositories
  fails its hook on correct tags. Now in: [section 8](master-spec.md#8-workspaces).
- **D25 (2026-12-22): `lint` refuses an atom file whose id isn't its name, and
  two files with one id.** Now in:
  [section 7](master-spec.md#7-checking-and-reading).
- **D26 (2026-12-22): the rename is a package of its own.** Rejected: inside the
  graph's package, which would then write across the source. Now in:
  [design.md, section 3](design.md#3-the-rename).
- **D27 (2026-12-22): the owner approved the first version's design.** What it
  settles for users (settings per project, the root as a project, `weave`, a
  rename that can be run again, no git) is now in: [master spec](master-spec.md),
  sections 3, 4, 6 and 8.
- **D29 (2026-12-24): `index` says when it failed, and this enters wave 3, as
  chunk 20.** Its binary is installed after the wave, and it would report success
  on an index with holes. Settled in the owner's stead, where the spec was silent:
  when only some files fail, the others are kept, those left are named and the
  status is 1. Rejected: undoing the whole run, which loses good work. Now in:
  [section 9](master-spec.md#9-commands-that-use-a-model).
- **D31 (2026-12-24, owner): `atd_health_snapshot_schema` says
  `has_business_origin`,** the field `atd trace` prints; the output doesn't
  change. Closes O9. Now in: the atom.
- **D32 (2026-12-24, owner): the Contract stays at 2.0,** although wave 2 retired
  STABLE surface atoms, for which `specification_atd_atom_retirement` asks for a
  major version. None of its guarantees concerned the removed parts, and it went
  to 2.0 for this version already.
- **D33 (2026-12-24, owner): only a model given the task `embed` makes
  embeddings.** A general model gives poor matches without a word. Closes O10. Now
  in: [section 9](master-spec.md#9-commands-that-use-a-model), built by chunk 14.
- **D34 (2026-12-24, owner): help is printed whatever the `.atd` holds,** by bare
  `config` and `workspace` too; every command that runs still fails on a broken
  one. The owner agreed to this and to D29 as they had been settled. Now in:
  [section 3](master-spec.md#configuration), built by chunk 14.
- **D35 (2026-12-24, owner): in `trace`, `ancestry_complete` means that no ancestor
  is retired.** The owner's words: "ancestry is all atom stable (first) and
  draft(second) (not anything archived/retired i don't remember the name)." Read as:
  retired is DEPRECATED; STABLE is the best case and DRAFT is accepted, an order of
  preference and not a second field; REVIEW, which the owner didn't name, lies
  between the two and is accepted. Now in:
  [section 7](master-spec.md#looking-things-up), built by chunk 15.
- **D36 (2026-12-24, owner): a parent that doesn't exist makes the ancestry
  incomplete,** except one in a project that isn't on the machine, which is not
  checked. The owner also confirmed D35 as read: one boolean, which need not tell
  "all STABLE" from "some DRAFT", and REVIEW accepted. Closes O11. Now in:
  [section 7](master-spec.md#looking-things-up), built by chunk 15.
- **D37 (2026-12-24, owner): the rest of `atd_health_snapshot_schema` (STABLE) is
  corrected to what `trace` prints;** the output doesn't change. Closes O12. Now in:
  [chunk 15](build-plan.md), Revisions.
- **D38 (2026-12-24): an `.atd.workspace` that isn't valid JSON stops the commands of
  every project below it.** Settled in the owner's stead, from the rule already set for
  `.atd`: ignoring it would leave wrong `[[project:id]]` tags unreported. Now in:
  [section 3](master-spec.md#configuration), built by chunk 14.
