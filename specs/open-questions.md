# Open questions

Status: current, 2026-12-23

- **O9: may `atd_health_snapshot_schema` be corrected at wave 2's sync?** The atom
  is STABLE and outside the approved plan. It says "CUSTOMER" and
  `has_customer_origin`; `atd trace` prints `has_business_origin`, and the layer
  is BUSINESS. Recommended: yes, the atom follows the output, which doesn't
  change. For the owner; it blocks no chunk.

Settled questions are in the [decisions log](decisions.md).
