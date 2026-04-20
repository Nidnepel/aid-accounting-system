# Diagram Inventory

## Purpose

Text-first diagram sources for architecture, domain, and flow explanations.

## Files

- [docs/diagrams/context.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/context.mmd)
- [docs/diagrams/containers.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/containers.mmd)
- [docs/diagrams/domain-model.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/domain-model.mmd)
- [docs/diagrams/database-schema.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/database-schema.mmd)
- [docs/diagrams/use-cases.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/use-cases.mmd)
- [docs/diagrams/login-sequence.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/login-sequence.mmd)
- [docs/diagrams/intake-sequence.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/intake-sequence.mmd)
- [docs/diagrams/shipment-sequence.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/shipment-sequence.mmd)
- [docs/diagrams/reception-sequence.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/reception-sequence.mmd)
- [docs/diagrams/distribution-sequence.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/distribution-sequence.mmd)
- [docs/diagrams/replenishment-sequence.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/replenishment-sequence.mmd)
- [docs/diagrams/account-management-sequence.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/account-management-sequence.mmd)
- [docs/diagrams/role-headquarters-scope.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/role-headquarters-scope.mmd)
- [docs/diagrams/inventory-flow.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/inventory-flow.mmd)
- [docs/diagrams/code-architecture.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/code-architecture.mmd)

## Source of Truth Status

These diagram sources are approved high-level inputs for later rendered
diagrams, thesis figures, architecture descriptions, and defense materials.

Current implementation alignment:

- `domain-model.mmd` now reflects the concrete persisted `S0` / `S1` / `S1*`
  model already present in migrations:
  `headquarters`, `user_account`, `category`, `intake`, `intake_line`, and the
  hardened `movement_entry` with explicit source-line linkage
- `domain-model.mmd` and `database-schema.mmd` now reflect the implemented
  persisted `S0-S4` surface:
  `shipment`, `shipment_line`, `shipment_photo`, `shipment_reception`,
  `shipment_reception_line`, `distribution`, `distribution_line`, and
  `low_stock_threshold`
- `domain-model.mmd` and `database-schema.mmd` intentionally stop at the
  delivered `S0-S7` persisted scope and no longer imply a near-term
  `vk_peer_binding_token` entity, because bot-driven `vk_peer_id`
  auto-binding is deferred beyond the current MVP finalization pass
- `inventory-flow.mmd` reflects the approved append-only ledger and derived
  balance model across the now-implemented intake, shipment, reception, and
  distribution paths, and now makes the transient/non-persistent replenishment
  path explicit
- `containers.mmd` should be read together with `README.md` when reviewing the
  local runtime and demo workflow because Batch 1 now includes a canonical
  `make demo-sX` path
- `code-architecture.mmd` is the canonical diagram for the pre-S4 hardening
  direction: explicit composition root, inbound adapters, application/domain
  services, and outbound adapters
- the sequence-diagram set now covers implemented operational flows more
  granularly:
  access/login, intake, shipment corridor, reception/discrepancy, and
  distribution/low-stock alert, replenishment send semantics, and central-admin
  account-management create/edit/deactivate behavior
- `domain-model.mmd` continues to separate persisted stock-affecting truth from
  the transient replenishment message so the no-persistence rule stays visible
- `use-cases.mmd` gives the actor/use-case overview for delivered `S0-S7`,
  including the central-admin reference-data and account-management surfaces,
  which is useful for thesis and architecture-review material
- `role-headquarters-scope.mmd` is the focused reference for current MVP
  cardinality and scoping rules: one central headquarters, many regional
  headquarters, and one account bound to exactly one headquarters
- `S6` and `S7` did not require schema expansion beyond the already delivered
  `user_account`, `headquarters`, and `category` model, so
  `domain-model.mmd` and `database-schema.mmd` remain current without new
  entities or relations
