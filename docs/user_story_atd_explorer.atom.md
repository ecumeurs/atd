---
id: user_story_atd_explorer
status: DRAFT
layer: BUSINESS
dependents: []
type: USER_STORY
version: 1.0
priority: 4
parents:
  - [[requirement_atd_traceability]]
human_name: Finding The Governing Intent
---

# Finding The Governing Intent

## INTENT
As a coding agent with one question about a piece of code, I want to find the intent that governs it, so that I can act on it.

## THE RULE / LOGIC
- I go from a file, a word or an idea to the atoms that govern it.
- I see an atom's ancestry and the code that carries it.
- I change nothing while doing so.

## TECHNICAL INTERFACE
`atd links`, `atd query`, `atd search`, `atd trace`, `atd crawl`.

## EXPECTATION
- Given a tagged file, the atoms it carries are listed; given an atom id, its ancestry and code files are listed.
