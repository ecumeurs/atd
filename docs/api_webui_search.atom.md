---
id: api_webui_search
status: DEPRECATED
tags: webui,api,search
layer: ARCHITECTURE
priority: 3
version: 1.0
dependents:
  - [[mechanic_webui_search_handler]]
human_name: WebUI Search API
type: API
parents:
  - [[api_webui_atd_router]]
---

# WebUI Search API

## INTENT
Allow frontend autocomplete and lookup queries.

## THE RULE / LOGIC
Endpoint searches loaded atoms by matching strings.

## TECHNICAL INTERFACE

## EXPECTATION
String segments match fields ignoring character casing.
