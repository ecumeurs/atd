---
id: rule_atd_core_needs_no_model
status: DRAFT
dependents:
  - [[rule_atd_model_code_above_engine]]
type: RULE
priority: 5
parents:
  - [[requirement_atd_traceability]]
human_name: The Core Needs No Model
layer: BUSINESS
version: 1.0
---

# The Core Needs No Model

## INTENT
Keep results repeatable and available offline: no answer about atoms or tags depends on a model.

## THE RULE / LOGIC
Every command that writes, checks or reads atoms and tags is deterministic and needs no model and no network. No model judgement is part of a check, and no model takes part in placing a tag. Only `map`, `index` and `search --query` use a model.

(Not built: today other commands, and two options of `check` and `trace`, also call a model.)

## TECHNICAL INTERFACE
Every command other than `map`, `index` and `search --query`.

## EXPECTATION
- With no model and no network reachable, `init`, `update`, `links`, `weave`, `check`, `lint`, `query`, `trace`, `crawl`, `stats` and `search --grep` work.
