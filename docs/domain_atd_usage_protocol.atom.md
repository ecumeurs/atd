---
id: domain_atd_usage_protocol
human_name: "ATD Usage Protocol"
type: DOMAIN
version: 1.0
status: DRAFT
priority: 5
tags: [atd, process, lifecycle, workflow]
parents:
  - [[domain_atd_philosophy]]
  - [[domain_atd_structure]]
dependents:
  - [[specification_atd_atom_retirement]]
  - [[usage_atd_use_case_auditing]]
  - [[usage_atd_use_case_code_sync]]
  - [[usage_atd_use_case_cold_start]]
  - [[usage_atd_use_case_impact_analysis]]
layer: BUSINESS
---

# ATD Usage Protocol

## INTENT
To define the standard workflow for creating, linking, and verifying ATD atoms during the software development lifecycle.

## THE RULE / LOGIC
The ATD lifecycle operates in two distinct contexts:

### Cold Start (Bootstrapping)
Used once, when atd is brought to an existing codebase:
1. `init` → write the configuration, the docs directory and the commit hook.
2. Author atoms for the source files that matter most in the docs directory.
3. `weave` → Establish bidirectional parent/dependent links.
4. `links add` → Place tags on the declarations the atoms describe.
5. `lint` and `check --full` → Verify the atoms, the tags and the coverage.

### Day-to-Day Development Lifecycle
Once the ATD base is established, atoms and code co-evolve through five recurring stages:

1. **Plan**: Explore existing atoms. Create `DRAFT` atoms for ideas still being considered.
2. **Specify**: Create or update atoms (`REQUIREMENT`, `USECASE`, `SPECIFICATION`, `MODULE`, `SERVICE`). Link to parents. Run `weave`.
3. **Implement**: Write code and tag it. Update IMPLEMENTATION-layer atoms as code solidifies. Promote to `REVIEW`.
4. **Verify**: Run `check` on the change, `lint` on the atoms, `links --problems` on the tags.
5. **Evolve**: Run `trace` or `links --atom` for impact analysis before modifying atoms. Apply surgical edits via `update`. Promote to `STABLE`. Loop back to Plan.

## TECHNICAL INTERFACE
- **Core Workflow Tool:** `atd` CLI.
- **Agents:** run the CLI.

## EXPECTATION
- All core logic has a corresponding `@spec-link`.
- No orphan atoms exist in the `STABLE` state.
- Documentation updates trigger a verification loop.
