---
id: mechanic_webui_health_stats
status: DEPRECATED
human_name: WebUI Health Stats Mechanic
type: MECHANIC
layer: IMPLEMENTATION
priority: 3
parents:
  - [[api_webui_health_stats]]
tags: webui,mechanic,stats
dependents: []
version: 1.0
---

# WebUI Health Stats Mechanic

## INTENT
Compute and assemble project documentation health metrics.

## THE RULE / LOGIC
Compute total atoms, coverage metrics and orphan counts directly from the memory map. Atoms whose `status` is `DEPRECATED` are counted only in a separate `Deprecated` figure and skipped for every other count.

## TECHNICAL INTERFACE

## EXPECTATION
Calculations accurately reflect state of the loaded documentation map.
