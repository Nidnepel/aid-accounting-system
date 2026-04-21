# Aid Accounting System MVP Requirements

## Purpose

This document captures the current product requirements for the delivered MVP.
It describes the supported operational scope, business rules, user-facing
expectations, and deferred items.

## Product Scope

The MVP supports humanitarian-aid logistics between one central headquarters
and multiple regional headquarters:

- intake to the central headquarters
- stock tracking per headquarters
- shipment creation from central to regional headquarters
- regional shipment reception with discrepancy recording
- regional distribution
- low-stock monitoring and alerting
- replenishment requests through VK
- reference-data management for categories and headquarters
- administrator account management after the first bootstrap account exists

## Actors

### Central admin

- registers aid intake at the central headquarters
- views central-headquarters stock
- creates shipments to regional headquarters
- manages categories and headquarters
- manages administrator accounts
- receives discrepancy and replenishment notifications through configured
  `vk_peer_id` bindings

### Regional admin

- belongs to exactly one regional headquarters
- receives inbound shipments
- records discrepancies during reception
- records regional distribution
- configures low-stock thresholds for the administered headquarters
- sends replenishment requests
- receives low-stock alerts for the administered headquarters through a
  configured `vk_peer_id`

## Operational Scenarios

1. A central admin registers one intake document with one or more category
   lines, and the central stock increases accordingly.
2. A central admin creates a shipment from central stock to a regional
   headquarters, optionally attaching zero or more photos.
3. A regional admin receives a pending shipment in one final action, either
   confirming the shipment or recording discrepancy quantities.
4. A regional admin records a distribution from regional stock and the stock
   decreases only if the operation would not make the balance negative.
5. A regional admin or central admin reacts to shortage information through
   thresholds, low-stock alerts, and replenishment requests delivered through
   VK.
6. A central admin maintains categories, headquarters, and administrator
   accounts through the web interface instead of direct database edits.

## Business Rules

- Inventory is tracked separately for each headquarters.
- The MVP currently supports exactly one central headquarters and many regional
  headquarters.
- Current stock is derived from an append-only movement ledger, not stored as a
  directly editable balance.
- One intake or shipment document may contain one or more lines.
- Unit of measure is defined at the category level and stays immutable after
  category creation.
- Shipment creation immediately decreases central stock through ledger-linked
  entries and creates a pending shipment for later reception.
- Shipment reception increases regional stock by the actual received quantity.
- During shipment reception, each `actual_quantity` must be an integer in the
  range from `0` to the shipped quantity for that line.
- Shipment reception is a one-time final action in the MVP. Partial reception
  is out of scope.
- Missing quantity recorded during discrepancy does not return to any stock
  balance and remains only as discrepancy outcome.
- Distribution must be rejected if it would make the derived regional stock
  negative.
- Low-stock threshold is configured per `headquarters + category`.
- Low-stock alerting and discrepancy notification resolve recipients from
  active accounts with configured `vk_peer_id` bindings.
- Missing bindings or VK delivery failure must not roll back already committed
  stock changes.
- Replenishment requests are transient operational messages. They do not change
  stock and are not stored as inventory documents.
- The first `central_admin` account may be provisioned manually in the
  database before UI-based account management is used.
- Administrator accounts use soft-disable through `is_active`; hard delete is
  out of scope.
- Existing account role and headquarters assignment are immutable in the MVP
  UI. Replacing either requires a new account and optional deactivation of the
  old one.
- The system must prevent disabling the last active `central_admin`.
- Donor data, recipient data, and expiration dates are out of scope.
- Shipment photos are optional and supported only for shipments.

## User-Facing Requirements

- Central admin sees only central-headquarters stock.
- Regional admin sees and acts only within the assigned headquarters.
- Inventory-affecting actions require explicit confirmation before final
  commit.
- The web UI must provide understandable success, validation-error,
  system-error, and empty states in Russian.
- Authenticated screens must expose a visible logout action.
- Authenticated operational screens must provide a clear path back to the
  relevant workspace.
- Multi-row, multi-attribute operational entities should be presented as tables
  across input, confirmation, list, and detail views where that structure
  improves readability.
- Shipment photos must be opened only through explicit authorized access and
  are not shown as public assets.
- The replenishment-request screen must explain that the action sends a VK
  message only, does not reserve stock, and does not create a stored document.
- Existing account role and headquarters assignment must be visible as
  immutable in the account edit flow.
- All user-facing web UI copy must be in Russian.

## Non-Functional Requirements

- The MVP favors delivery simplicity and operational reliability over
  architectural flexibility.
- Core logistics flows must remain testable as small vertical slices.
- The system must preserve traceable movement history from intake through
  distribution.
- Desktop-first usage is the current target; mobile optimization is deferred.

## Key Edge Cases

- Shipment creation with insufficient central stock must be rejected.
- A regional admin must not receive shipments outside the assigned
  headquarters.
- Over-receipt during shipment reception must be rejected with understandable
  validation feedback.
- Distribution must not reduce stock below zero.
- Replenishment request submission must remain visibly unsuccessful when VK is
  unavailable or no reachable recipient binding exists.
- The last active `central_admin` must not be disabled.
- A new `regional_admin` must be created with exactly one regional
  headquarters assignment.
- A `central_admin` must belong to the central headquarters only.

## Deferred And Excluded Scope

- automatic `vk_peer_id` detection or bot-driven auto-binding
- invite-link registration or self-service account claiming
- self-service password recovery
- mutable role reassignment for an existing account
- mutable headquarters reassignment for an existing account
- hard delete for administrator accounts
- partial shipment reception
- donor and recipient data
- expiration-date handling

## Related Artifacts

- [README.md](/Users/dalependin/GolandProjects/aid-accounting-system/README.md)
- [docs/architecture.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/architecture.md)
- [docs/technical-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/technical-baseline.md)
- [docs/ui-ux-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/ui-ux-baseline.md)
- [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md)
- [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md)
