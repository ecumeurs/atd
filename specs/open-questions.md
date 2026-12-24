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
  *It would join* [chunk 21](build-plan.md), wave 5, in its second half, with O15, since
  both print from the same place. Every wrong key is named, where Go's JSON reader
  reports only the first. The comparison then shows that line on the one project.
  *Cost:* the line comes back at each command there until the key is corrected.
  *On a yes, the spec's section 3 gets:* "A key whose value has the wrong type is passed
  over and its default applies; one line on stderr names the key, the file and the type
  expected."
  *If refused instead:* that project's `.atd` is corrected before I2.
  *If neither:* a known weakness. *Blocks:* nothing in wave 4; to be answered before
  wave 5's preflight.

- **O15: does a project that can't be read stop the others of its workspace?** As chunk
  14 left it, yes: `stats`, `lint`, `links`, `query`, `crawl`, `trace`, `check`, `weave`
  and the commit hook fail in every project, `--workspace` or not. The installed atd
  doesn't do this. Three causes were tried:
  - a broken `.atd` in a registered project;
  - a broken `.atd` at the workspace's root, even when no entry lists the root;
  - a registered project whose files git can't list, such as one with a damaged index,
    as soon as a reference has to be looked for there.

  It goes against [section 8](master-spec.md#8-workspaces), where registering a project
  changes no result of the others; section 3 doesn't say whose `.atd` stops a command.
  *Recommendation:* no, whatever the reason. Seen from another project, it is treated as
  one that isn't on this machine: references to it are counted as not checked,
  dependents from it are kept and named, `map` searches without it, and one line on
  stderr names the project and the error. Commands run in it or on it (`-p`), and those
  with `--workspace`, whose sums would be false without it, still stop with status 1.
  *Cost:* while it can't be read, a wrong reference to that project passes the hook.
  `lint` and `links --problems` report it once the project is repaired.
  *It would be* the second half of [chunk 21](build-plan.md), wave 5, before chunk 16.
  *On a yes, the spec's section 8 gets:* "is **not checked** when there is no workspace,
  or when the project is listed but its directory isn't on this machine or can't be
  read".
  *If yes instead:* no reference goes unchecked, but one bad file blocks every commit
  in all the projects, and section 8 has to say so. *Blocks:* I2; to be answered before
  wave 5's preflight.

- **O17: what is the extension's "Show Full System Graph"?** It opens the graph of the
  open atom's neighbourhood, from `atd trace`, the same as the one that opens by itself.
  Its title, the README, `specification_vscode_atd_linker` (which says `atd crawl`) and
  the list of commands in [section 10](master-spec.md#10-the-vs-code-extension) promise
  the whole project's graph, which the extension doesn't draw.
  *Recommendation:* keep what it does and correct the words: the title becomes "ATD: Show
  Atom Graph", in [chunk 19](build-plan.md), with the README, the atom and section 10.
  *Cost:* no picture of the whole project; the command changes name in the palette, not
  its identifier. *If the whole graph is wanted instead:* a new view fed by `atd crawl`,
  hard to read at several hundred atoms, and a chunk of its own. *If neither:* a known
  weakness. *Blocks:* nothing; to be answered before wave 5's preflight.

Settled questions are in the [decisions log](decisions.md).
