# Open questions

Status: draft v1

Only what the owner alone can settle, most costly to change first. Settled
questions move to the [decisions log](decisions.md).

- **O4: may a command run in one project write in the files of another?**
  In a workspace, renaming an atom leaves the tags of other projects naming the
  old id, and says nothing. `weave` does the opposite and writes in every
  registered project. They are usually separate repositories.
  *Recommendation:* no, unless `--workspace` is given. A rename lists what the
  other projects still hold; `weave` fills its own project only.
  *If yes instead:* nothing is ever left behind, but work in infinite_flow
  leaves uncommitted changes in the library, and a rename there edits code that
  another agent may be working on.
  *Blocks:* the workspace part of the first version only. Stated as proposed in
  [master spec, section 8](master-spec.md#8-workspaces).

- **O5: do four small faults enter the first version?** An `.atd` with a JSON
  error is ignored and the defaults apply; `init` replaces an existing
  pre-commit hook; `query` on an unknown field answers as if nothing matched;
  `--set 'tags=[a, b]'` cuts the value at the comma.
  *Recommendation:* yes, all four: each hides a mistake from an agent, and each
  is a small change. The first three become refusals; the hook is kept beside
  the new one.
  *If no:* they stay listed as known weaknesses. *Blocks:* nothing.

- **O6: do your usual size limits apply to atd?** Functions 200 lines, nesting
  5 levels, files 600 lines.
  *Recommendation:* yes, checked by the gate, with today's three long functions
  and three long files as a list that may only shrink.
  *If no:* [coding-rules.md](coding-rules.md) keeps only what the code does
  today. *Blocks:* the first chunk of the build plan, which builds the checks.
