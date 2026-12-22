---
id: requirement_atd_traceability
status: DRAFT
priority: 4
parents:
  - [[domain_atd_philosophy]]
dependents:
  - [[requirement_atd_editor_reading_aid]]
  - [[requirement_atd_model_commands]]
  - [[requirement_atd_workspaces]]
  - [[rule_atd_atoms_are_those_under_docs_path]]
  - [[rule_atd_core_needs_no_model]]
  - [[rule_atd_formats_stay_valid]]
  - [[user_story_atd_builder]]
  - [[user_story_atd_explorer]]
  - [[user_story_atd_intent_keeper]]
  - [[user_story_atd_owner]]
type: REQUIREMENT
version: 1.0
human_name: Declared Intent Next To Code
layer: BUSINESS
---

# Declared Intent Next To Code

## INTENT
Keep a project's declared intent next to its code, and tell whether the two still match.

## THE RULE / LOGIC
- Intent is a set of atoms: small Markdown files that each state one rule, need or decision.
- A tag in a comment ties a declaration in the code to the atom it carries out, and a tag on a test ties the test to the atom it checks.
- atd writes and checks atoms and tags, and says which atoms a change touches. It does not judge whether an atom is still true: it says which ones to read again.
- It is a command-line tool, run mostly by coding agents for one owner under one local account. There are no roles, accounts or permissions.
- A change fails on what it adds. Problems that were already there are counted and listed on request, and do not block it.

## TECHNICAL INTERFACE
The `atd` command line and the git pre-commit hook it installs.

## EXPECTATION
- After a change to a tagged declaration, atd names the atom the declaration carries.
- A wrong tag added by a change fails the check and the hook; a wrong tag that was already there does not.
