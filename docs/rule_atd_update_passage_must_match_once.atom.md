---
id: rule_atd_update_passage_must_match_once
status: DRAFT
human_name: A Passage Must Match Exactly Once
layer: ARCHITECTURE
priority: 5
tags: [atd, cli, update, edit]
parents:
  - [[module_atd_cli]]
dependents: []
type: RULE
version: 1.0
---

# A Passage Must Match Exactly Once

## INTENT
Make a passage replacement either do exactly what was asked or do nothing and explain, so that a near-miss never edits the wrong place.

## THE RULE / LOGIC
- Each passage to replace must occur exactly once in the atom's body (unless every occurrence was asked for).
- When any passage of the call is missing, occurs more than once, is empty, equals its replacement, or overlaps another passage, nothing is written — not even the passages that did match — and the command exits with status 1.
- For a missing passage the message shows the closest text of the atom with its line numbers: the lines that hold the same words when only spacing or line breaks differ; otherwise the lines most similar to the passage, with the column where they start to differ; or the frontmatter line when the text is there.
- For a passage that occurs several times the message lists the line of each occurrence.
- When a `--set` given in the same call is refused, the passages are not replaced either.

## TECHNICAL INTERFACE
- **Function:** `atom.ApplyEdits` returns an error and no content.
- **Exit status:** 1.
- **Code Tag:** `@spec-link [[rule_atd_update_passage_must_match_once]]`

## EXPECTATION
- Asking to replace `a 401` in an atom that has it on two lines exits 1, lists both lines, and leaves the file byte for byte unchanged.
- Asking to replace `Expired sesions get a 402.` when the atom says `Expired sessions get a 401.` exits 1 and shows that line with its number.
