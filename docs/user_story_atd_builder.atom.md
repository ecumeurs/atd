---
id: user_story_atd_builder
status: DRAFT
type: USER_STORY
layer: BUSINESS
version: 1.0
priority: 4
parents:
  - [[requirement_atd_traceability]]
human_name: Tagging While Building
dependents: []
---

# Tagging While Building

## INTENT
As a coding agent writing code, I want to tag what I write correctly the first time, so that I can move on.

## THE RULE / LOGIC
- I put a tag where it belongs without having read any placement rule: the tool places it, and a refusal always says what to do instead.
- I learn that a tag is wrong before the commit, with the correction in the message.
- I am not stopped by faults that were there before my change.

The hook runs many times an hour, so it is fast and works with no network.

## TECHNICAL INTERFACE
`atd links add`, `atd links --staged`, the pre-commit hook.

## EXPECTATION
- A refused tag placement names what to do instead.
- A commit that adds no wrong tag is not blocked by wrong tags already in its files.
