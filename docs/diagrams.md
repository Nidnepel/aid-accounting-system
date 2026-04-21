# Diagram Inventory

## Purpose

This index lists the text-first diagram sources that describe the delivered MVP
architecture, data model, and operational flows.

## Overview Diagrams

- [docs/diagrams/context.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/context.mmd)
- [docs/diagrams/containers.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/containers.mmd)
- [docs/diagrams/code-architecture.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/code-architecture.mmd)
- [docs/diagrams/use-cases.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/use-cases.mmd)
- [docs/diagrams/role-headquarters-scope.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/role-headquarters-scope.mmd)

## Data Diagrams

- [docs/diagrams/domain-model.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/domain-model.mmd)
- [docs/diagrams/database-schema.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/database-schema.mmd)
- [docs/diagrams/inventory-flow.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/inventory-flow.mmd)

## Sequence Diagrams

- [docs/diagrams/login-sequence.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/login-sequence.mmd)
- [docs/diagrams/intake-sequence.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/intake-sequence.mmd)
- [docs/diagrams/shipment-sequence.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/shipment-sequence.mmd)
- [docs/diagrams/reception-sequence.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/reception-sequence.mmd)
- [docs/diagrams/distribution-sequence.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/distribution-sequence.mmd)
- [docs/diagrams/replenishment-sequence.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/replenishment-sequence.mmd)
- [docs/diagrams/account-management-sequence.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/account-management-sequence.mmd)

## Current Alignment

- the diagram set reflects the delivered `S0-S7` scope
- the persisted model includes accounts, headquarters, categories, intake,
  shipments, receptions, distributions, thresholds, shipment photos, and the
  movement ledger
- replenishment remains explicitly non-persistent in the current MVP
- the account-management sequence reflects manual `vk_peer_id`
  set/replace/clear and soft-disable behavior
