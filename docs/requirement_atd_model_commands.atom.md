---
id: requirement_atd_model_commands
status: DRAFT
human_name: Commands That Use A Model
priority: 4
parents:
  - [[requirement_atd_traceability]]
dependents:
  - [[service_atd_map]]
type: REQUIREMENT
layer: BUSINESS
version: 1.0
---

# Commands That Use A Model

## INTENT
Offer a model's help to suggest and find atoms, apart from everything else the tool does.

## THE RULE / LOGIC
- Three commands use a model: `map` suggests which atoms a file relates to, judges one, or drafts one; `index` computes embeddings of code and atoms; `search --query` finds the nearest passages in that index.
- They call an Ollama server configured in `.atd` and send it the text of atoms and source files. Nothing else leaves the machine.
- A suggestion changes nothing: `map` only prints, checks the ids it suggests against real atoms, and places no tag.
- When the embedding of a search fails, the search falls back to a literal one and says so.
- When no model answers, each command fails with status 1, names the missing model and writes nothing.
- When only some files of an `index` run cannot be indexed, the complete ones are kept, the others are named and the status is 1.

## TECHNICAL INTERFACE
`atd map`, `atd index`, `atd search --query`, `atd config model`.

## EXPECTATION
- With no model reachable, `map`, `index` and `search --query` exit 1 and leave no file.
