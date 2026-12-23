---
id: vision_atd
human_name: "ATD Project Vision"
description: "The project-wide philosophical scope of ATD: what the system is for and where its boundaries lie. Read whenever a BUSINESS-layer atom is added or updated."
type: VISION
version: 2.0
status: STABLE
priority: CORE
tags: [atd, governance, vision]
parents: []
dependents: []
layer: BUSINESS
---

# ATD Project Vision

## INTENT
To state, once and unambiguously, what atd (Atomic Traceable Documentation) exists to do, so that every proposed BUSINESS-layer atom can be checked against a single scope boundary.

## THE RULE / LOGIC
atd is a command-line tool that keeps a project's declared intent next to its code and tells whether the two still match. It is run mostly by coding agents, for one owner.

In scope:
- Atoms, small files that each state one rule, need or decision, and tags that tie declarations and tests to them.
- Deterministic, offline tooling that writes, checks and reads atoms and tags and says which atoms a change touches.
- A few commands that use a model to suggest and find atoms, which no other command depends on.
- Workspaces of related projects that name each other's atoms.
- A VS Code extension as a reading aid over the command line.

Out of scope (scope-creep guard):
- Judging meaning: atd says which atoms to read again, not whether they are true.
- A server, or a screen for writing atoms: agents use the command line.
- Placing tags: the caller decides what a tag is about.
- Running tests, building, tracking issues, or managing projects.
- Accounts, permissions or several users.
- Hosting atoms that describe another project atd is used to document. Those belong in that project's own atoms, referenced across projects as `[[project:atom_id]]`.
- Any feature that makes a model the source of truth for what a system should do.

## TECHNICAL INTERFACE (The Bridge)
- **Governance role:** This VISION atom MUST be read whenever a BUSINESS-layer atom is added or updated, to confirm the change stays within the project's intended purview — read for governance, never referenced as an atom's `parents:` ancestor. VISION governs scope (is this still within purview?); CONTRACT governs the currently-guaranteed surface (does this break what's already promised?) — the two are separate axes and a change can trip either independently.
- **Uniqueness:** Exactly one VISION atom per project (enforced by `atd lint`).
- **Override:** Widening scope REQUIRES updating this atom in the same change.

## EXPECTATION (For Testing)
`atd lint` reports exactly one VISION atom for the project. Any BUSINESS-layer addition whose intent falls under an "out of scope" clause above should be rejected or should carry a corresponding update to this atom's scope statement.
