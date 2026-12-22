---
id: rule_atd_model_code_above_engine
status: DRAFT
version: 1.0
priority: 5
parents:
  - [[rule_atd_core_needs_no_model]]
human_name: Model Code Sits Above The Engine
dependents: []
type: RULE
layer: ARCHITECTURE
---

# Model Code Sits Above The Engine

## INTENT
Keep the engine free of models, so that nothing that reads or checks a project can depend on one.

## THE RULE / LOGIC
(Not built: today the graph and the change check import the model client, and the graph also imports the search index.)

The tag, atom and project readers, the project graph, the change check and every other check import no model client, no prompt text, no similarity computation and no database. Model code sits above them, in the commands that need a model and in the indexer, which builds the search index and asks it.

## TECHNICAL INTERFACE
The allowed imports between packages, checked by a test in the gate.

## EXPECTATION
- A test of the allowed imports fails when a package below the model commands imports model or database code.
