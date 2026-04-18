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

- `domain-model.mmd` now reflects the concrete persisted S0/S1 model already present in migrations:
  `headquarters`, `user_account`, `category`, `intake`, `intake_line`, and `movement_entry`
- later-slice objects may still appear in other docs as planned concepts, but should not be read as implemented unless the corresponding slice is delivered
