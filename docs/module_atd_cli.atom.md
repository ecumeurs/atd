---
id: module_atd_cli
human_name: "ATD CLI Tool"
type: MODULE
version: 1.0
status: DRAFT
priority: 5
tags: [atd, cli, unified]
parents:
  - [[domain_atd_philosophy]]
dependents:
  - [[mechanic_atd_assemble]]
  - [[mechanic_atd_congruence]]
  - [[mechanic_atd_continue]]
  - [[mechanic_atd_recon]]
  - [[mechanic_atd_reconcile]]
  - [[mechanic_atd_weave]]
  - [[module_atd_exploration]]
  - [[rule_atd_check_empty_scope_is_not_a_pass]]
  - [[rule_atd_check_strict_is_opt_in]]
  - [[rule_atd_new_link_problems_fail]]
  - [[rule_atd_paths_any_spelling]]
  - [[rule_atd_removed_links_are_in_scope]]
  - [[rule_atd_update_passage_must_match_once]]
  - [[service_atd_audit]]
  - [[service_atd_check]]
  - [[service_atd_crawl]]
  - [[service_atd_discover]]
  - [[service_atd_index]]
  - [[service_atd_init]]
  - [[service_atd_links]]
  - [[service_atd_links_add]]
  - [[service_atd_links_move]]
  - [[service_atd_lint]]
  - [[service_atd_query]]
  - [[service_atd_roadmap]]
  - [[service_atd_serve]]
  - [[service_atd_stats]]
  - [[service_atd_trace]]
  - [[service_atd_update]]
  - [[service_atd_update_passages]]
  - [[service_atd_verify]]
  - [[specification_atd_check_scope]]
  - [[specification_atd_config]]
  - [[specification_atd_test_links]]
layer: ARCHITECTURE
---

# ATD CLI Tool

## INTENT
To provide a single unified command-line binary (`atd`) aggregating all ATD management operations in one cobra-based CLI that reads its configuration from the `.atd` file at project root.

## THE RULE / LOGIC
The `atd` binary is the sole entry point for all ATD operations. The commands and the engine they call are one Go module. It discovers the `.atd` config file by walking up from the current working directory, resolves all paths relative to it, and routes LLM requests through the tiered provider chain. Every subcommand follows a consistent pattern: load config → validate flags → execute logic → output result (stdout, file, or pipeline_output for IDE Agent fallback).

## TECHNICAL INTERFACE (The Bridge)
- **Module:** `atd/go.mod`
- **Binary:** `atd/cmd/atd/main.go`
- **Config:** `.atd` file at project root
- **Code Tag:** `@spec-link [[module_atd_cli]]`
