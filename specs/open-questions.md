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

Settled questions are in the [decisions log](decisions.md).
