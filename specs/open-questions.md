# Open questions

Status: current, 2026-12-24

- **O13: does the first version also stop the extension from trusting the text of
  atoms?** The hover and the graph page show text that comes from the repository as
  if the extension had written it. Both are older than this version, and neither is
  one of the two bugs of [section 10](master-spec.md#10-the-vs-code-extension).
  *Recommendation:* yes, both, in [chunk 19](build-plan.md), which already changes the
  hover; the extension is installed only after it (I2). The hover is no longer marked
  as trusted, shows the atom's text as plain text, and opens the file by an ordinary
  link. This is preferred to trusting one command only, which depends on the version
  of VS Code, and the extension accepts old ones. The graph page escapes everything it
  inserts, and lets only its own scripts run.
  *It would add to chunk 19:* the escaping in `extension/lib/graph-page.js`, which
  chunk 9 made, and which also takes over the loading and error pages still written in
  `extension.js`; its test, `extension/test/graph-page.test.js`; the hover's part in
  `extension.js`, tested in `extension/test/extension.test.js`. No other module. Two
  conditions, that text of an atom is shown and never acted on, and that the hover's
  link still opens the file (M2); one sentence in section 10.
  *If no:* both are listed as known weaknesses. *Blocks:* nothing in wave 4; to be
  answered before wave 5's preflight.

- **O14: what does atd do with a key of the wrong type in a valid `.atd`,** such as a
  list where `docs_path` expects text? [Section 3](master-spec.md#configuration)
  settles only a file that isn't valid JSON. Today the key is passed over in silence
  and its default applies, so a project can be read with another docs path than the
  one it meant. One real project has such a key, and refusing it stopped every
  command there.
  *Recommendation:* the commands keep working, with one warning line on stderr for
  each such key: the key, the file, the type expected. The exit status doesn't change.
  *It would join* [chunk 17](build-plan.md), wave 5, the smallest of that wave, and add
  `atd/config/config.go`, `atd/cmd/atd/cmd/root.go` and their tests to its files. Every
  wrong key is named, where Go's JSON reader reports only the first. The comparison
  then shows that line on the one project.
  *If refused instead:* that project's `.atd` is corrected before I2.
  *If neither:* a known weakness. *Blocks:* nothing in wave 4; to be answered before
  wave 5's preflight.

- **O15: does a broken `.atd` in one listed project stop the others?** As chunk 14 left
  it, yes: `stats`, `lint`, `trace`, `check --full`, `weave` and `links --staged`, so the
  commit hook, fail in every project of the workspace, `--workspace` or not. The
  installed atd doesn't do this. It goes against
  [section 8](master-spec.md#8-workspaces), where registering a project changes no
  result of the others; section 3 doesn't say whose `.atd` stops a command.
  *Recommendation:* no. Seen from another project, it is treated as one that isn't on
  this machine: references to it are counted as not checked, dependents from it are
  kept and named, and one line on stderr names the file and the error. Commands run in
  it or on it (`-p`), and those with `--workspace`, whose sums would be false without
  it, still stop with status 1.
  *It would join* [chunk 16](build-plan.md), wave 5, which already keeps the dependents
  of an unreadable project, and add `atd/pkg/workspace/reference.go`,
  `atd/pkg/workspace/project.go` and their tests to its files.
  *If yes instead:* no reference goes unchecked, but one bad file blocks every commit
  in all the projects. *Blocks:* I2; to be answered before wave 5's preflight.

Settled questions are in the [decisions log](decisions.md).
