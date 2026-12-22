# Open questions

Status: current, 2026-12-22

Settled questions are in the [decisions log](decisions.md).

- **O7: do the files of an unregistered project count in a project around it?**
  D19 settles what it gets when atd runs inside it. It doesn't say what the
  outer project sees: today it reads those files as its own. Only atd has the
  case among the active projects: its test fixtures have their own `.atd`.
  *Recommendation:* no. A directory with its own `.atd` is another project, so
  each file has one project wherever atd runs.
  *If yes instead:* the same tag can be right from one directory and unknown
  from another. *Blocks:* the work on which project a file belongs to.

- **O8: does the single workspace loader enter the first version?** The
  approved [scope](master-spec.md#12-the-first-version) puts it off ("later").
  The signed growth rules want a single part to decide which project a file
  belongs to, and the two loaders each decide it today.
  *Recommendation:* yes: take it off the "Out" list. D19 and plain IDs in a
  workspace change that same code.
  *If no:* both loaders get the new rules, and the growth rule stays unmet
  until later. *Blocks:* the same work as O7.
