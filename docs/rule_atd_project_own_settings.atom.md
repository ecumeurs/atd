---
id: rule_atd_project_own_settings
status: DRAFT
parents:
  - [[module_atd_projects]]
type: RULE
layer: ARCHITECTURE
human_name: Each Project Its Own Settings
dependents: []
version: 1.0
priority: 5
---

# Each Project Its Own Settings

## INTENT
Read each project with its own settings, so that one project's configuration never changes another's results.

## THE RULE / LOGIC
A project's settings are its own `.atd`, or the file its workspace entry names, over the defaults, never over another project's. A project the workspace lists needs no `.atd`: it gets the defaults and the docs path of its entry.

(Not built: `stats --workspace` and `crawl --workspace --gaps` judge every project's orphans by the current project's settings.)

## TECHNICAL INTERFACE
`.atd`, the `docs_path` of a workspace entry.

## EXPECTATION
- A key one project sets and another does not has its default value when the second is read, whichever project the command started in.
