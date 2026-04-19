# Diagram Inventory

## Purpose

Text-first diagram sources for architecture, domain, and flow explanations.

## Files

- [docs/diagrams/context.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/context.mmd)
- [docs/diagrams/containers.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/containers.mmd)
- [docs/diagrams/domain-model.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/domain-model.mmd)
- [docs/diagrams/shipment-sequence.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/shipment-sequence.mmd)
- [docs/diagrams/inventory-flow.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/inventory-flow.mmd)

## Source of Truth Status

These diagram sources are approved high-level inputs for later rendered
diagrams, thesis figures, architecture descriptions, and defense materials.

Current implementation alignment:

- `domain-model.mmd` now reflects the concrete persisted `S0` / `S1` / `S1*`
  model already present in migrations:
  `headquarters`, `user_account`, `category`, `intake`, `intake_line`, and the
  hardened `movement_entry` with explicit source-line linkage
- `domain-model.mmd` now also keeps approved next-slice entities for `S2/S3`:
  `shipment`, `shipment_line`, `shipment_photo`, `shipment_reception`, and
  `shipment_reception_line`; these are architectural placeholders for handoff,
  not proof that `S2+` features are already implemented
- `inventory-flow.mmd` reflects the approved append-only ledger and derived
  balance model; the currently implemented path is central intake ->
  `movement_entry` -> central stock
- `containers.mmd` should be read together with `README.md` when reviewing the
  local runtime and demo workflow because Batch 1 now includes a canonical
  `make demo-sX` path
- Batch 2 should start only after the pre-S2 Batch 1 reconciliation hardening
  gate is green, even though the diagram layer already contains the approved
  shipment and reception placeholders
