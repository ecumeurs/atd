# atd, first version: wave log

What each wave found, ran and cost. The plan is [build-plan.md](build-plan.md).

## Differences accepted so far

What the comparison with fe265ae may show at a wave gate.

- None.

## Wave 1: guards

Started 2026-12-23, branch `v1-w1` in `~/work/atd-wt/v1-w1`, cut from
`project-catch` at e072051 (not from `main`: the spec tree isn't merged there yet).

- **Approval.** The owner approved the plan, the removal of the `atd serve`
  entry from OpenCode (done), the update of dev_team's `atd` reference and
  skills (just before I1), and Vision and Contract as STABLE with two corrections.
- **Preflight** (documentalist, 0eb60cc): chunks 1 to 5 PROCEED, no capture needed.
  `contract_atd` and `vision_atd` are STABLE. The Contract says
  `has_business_origin`, the field's real name.
- **Plan v4** (spec-writer, 70cfa4d): the preflight's corrections. No scope change.
- **To tell the owner at wave 4's gate:** chunk 15's sync removes a "(Not built)"
  mark from the STABLE Contract, with `--force`.
- **Chunk 1** merged (66d27a3). 523 test results before and after, same names and
  outcomes; `verify`, `dogfood` and the coverage floors pass. The CI job is now
  "verify (-race)"; no branch protection names the old one.
  - For chunk 5: `CLAUDE.md`, `AGENTS.md` and `atd_management_skill/CLAUDE.md`
    still describe two modules.
  - For chunk 12: 42 known vulnerabilities in versions already in use, mostly
    `x/crypto` 0.48.0 and `x/net` 0.51.0 (GO-2026-5026 is critical).
  - For the gate: `verify-race`; `.tech`; `compile_tools.sh` not run, since it
    installs over the PATH's atd.
- **Chunk 2** merged (260b6a8, then 2f8b5b3). No difference on the eight projects,
  HEAD against itself and against fe265ae. Planted changes (a count, a status, a
  written file, the hook's link check) each reported.
  - Run it from the root of the checkout under test, with the projects' paths:
    `python3 atd/scripts/compare.py --base <commit> <project>...`. 33 to 46 s, about
    2 min with a cold Go cache. Exit 0 same, 1 different, 2 could not compare.
  - It doesn't see: the order of the fields `update` adds, what the hook does with
    staged atoms (only its text), uncommitted work in the projects.
  - For the gate: the plants were run before the last two edits of the script; plant
    one again.
