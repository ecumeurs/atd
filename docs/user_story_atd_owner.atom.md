---
id: user_story_atd_owner
status: DRAFT
type: USER_STORY
layer: BUSINESS
version: 1.0
parents:
  - [[requirement_atd_traceability]]
dependents: []
priority: 4
human_name: Trusting The Result
---

# Trusting The Result

## INTENT
As the owner, who seldom opens the code, I want to rely on what the tool and the agents report.

## THE RULE / LOGIC
- A green result means what it says: the same project gives the same counts in every command. (Not built: today commands count different sets of atoms.)
- Every atom and tag already written stays valid as the tool changes.
- A family of related projects grows without their atoms being confused. (Not built.)
- When I read code in the editor, I see what intent a tag names.
- The tool carries little: few dependencies to update and nothing unused.

## TECHNICAL INTERFACE
Agents' reports, `atd stats`, `atd lint`, `atd check`, the VS Code extension.

## EXPECTATION
- `stats`, `check --full`, `lint` and `query` agree on the atoms of one project.
- A project whose atoms and tags were valid stays valid after an upgrade, except where the rule for which atoms count differs.
