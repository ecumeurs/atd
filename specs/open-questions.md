# Open questions

Status: current, 2026-12-24

- **O9: may `atd_health_snapshot_schema` be corrected at wave 2's sync?** The atom
  is STABLE and outside the approved plan. It says "CUSTOMER" and
  `has_customer_origin`; `atd trace` prints `has_business_origin`, and the layer
  is BUSINESS. Recommended: yes, the atom follows the output, which doesn't
  change. For the owner; it blocks no chunk.

- **O10: may a general model stand in for the embedding model?** Today, when no
  model has the task `embed`, `index`, `search --query` and `map` take any model
  with the task `*`, then `fallback_model`. `service_atd_index` says the opposite:
  Nomic or a failure. A general model gives poor matches, and nothing says so.
  Recommended: no. Only a model given the task `embed` counts, whatever its name;
  otherwise the command fails with status 1 and says which setting to add. The cost:
  a project whose `.atd` names no such model must add one word. The code is in
  `atd/config/config.go`, which chunk 14 changes. For the owner; it blocks no chunk.

Settled questions are in the [decisions log](decisions.md).
