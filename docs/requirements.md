# Aid Accounting System MVP Requirements

## Purpose

This document is the repo-friendly requirements snapshot for the approved MVP.
It summarizes the agreed product scope from the baseline, the approved feature
spec, and clarification outcomes. The detailed Spec Kit source remains
[`specs/001-aid-logistics-mvp/spec.md`](/Users/dalependin/GolandProjects/aid-accounting-system/specs/001-aid-logistics-mvp/spec.md).

**Source of truth status**: approved requirements summary  
**Primary detailed source**: `specs/001-aid-logistics-mvp/spec.md`

## Scope Summary

The MVP covers humanitarian-aid logistics between the central headquarters and
regional headquarters:

- intake to the central headquarters
- stock tracking per headquarters
- shipment creation from center to region
- shipment reception in region with discrepancy recording
- regional distribution
- low-stock alerting
- replenishment request messaging through VK
- admin-account management through central-admin UI after initial bootstrap
- `vk_peer_id` auto-binding through the VK bot after account creation

## Actors

- **Central admin**: manages central intake, central stock, shipments,
  category/headquarters reference data, admin accounts, and receives
  discrepancy/replenishment notifications.
- **Regional admin**: is bound to exactly one regional headquarters and manages
  shipment reception, discrepancy capture, regional distribution, replenishment
  requests, and threshold configuration for the administered headquarters.

## Core User Flows

1. Central admin registers aid intake to the central headquarters.
   One intake should support one or more category lines within the same
   confirmed operation.
2. Central admin creates a shipment from central stock to a regional
   headquarters and may attach zero or more shipment photos.
3. Regional admin receives the shipment in one final action, either confirming
   or recording discrepancy; any discrepancy notifies all `central_admin`
   users of the origin central headquarters through VK using configured
   `vk_peer_id` bindings.
4. Regional admin records distribution from regional stock.
5. Admin configures low-stock thresholds for the administered headquarters.
6. System notifies the responsible headquarters admin through VK on low stock
   using configured `vk_peer_id` bindings.
7. Regional admin sends a replenishment request through the interface; the
   request is delivered to active `central_admin` recipients of the central
   headquarters through configured `vk_peer_id` bindings without becoming a
   stored inventory entity.
8. Central admin creates and updates categories and headquarters through the
   interface instead of relying only on manual preloading.
9. Central admin creates and maintains admin accounts through the interface
   after the first bootstrap account already exists.
10. Central admin can generate a one-time VK bind command for an account
    without `vk_peer_id`, and the target user later binds the correct private
    VK dialog by sending that command to the bot.

## Business Rules

- Inventory is tracked separately for each headquarters.
- One intake document may contain one or more intake lines.
- Unit of measure is defined at the category level.
- Low-stock threshold is defined per category within a specific headquarters.
- Shipment reception updates regional stock by actual received quantity.
- During shipment reception, each actual quantity must be an integer in the
  range from `0` to the shipped quantity for that line.
- Distribution is recorded as a regional stock-decreasing operational document
  tied to the acting regional headquarters and exact distribution lines.
- Distribution must be rejected if any requested quantity would reduce the
  derived regional stock below zero.
- Low-stock state is derived from current stock versus configured threshold and
  remains a visibility concern in the UI even when outbound VK delivery cannot
  be completed.
- Missing quantity during discrepancy does not return to any stock balance and
  remains only as discrepancy outcome.
- Admin accounts may have an optional `vk_peer_id` binding used for outbound VK
  routing.
- Admin accounts without `vk_peer_id` may use a one-time VK auto-binding flow
  initiated by a central admin after account creation.
- VK auto-binding is allowed only from a private bot dialog, uses one-time
  opaque tokens with a 72-hour lifetime, and stores only a token hash rather
  than the plaintext token.
- VK auto-binding never overwrites an already configured `vk_peer_id`; if the
  field is already set manually or by an earlier bind, the late callback must
  remain non-successful.
- Regenerating a VK bind command invalidates the prior unfinished command for
  that account.
- Discrepancy and low-stock notifications resolve recipients from in-scope
  admin accounts with configured `vk_peer_id`; missing bindings do not roll
  back already committed stock changes.
- Replenishment requests are transient operational messages composed from one
  or more category-and-quantity lines, do not change stock directly, and are
  not stored as database entities.
- The first `central_admin` account may be provisioned manually in the database
  before UI-based account management exists.
- Admin account lifecycle in MVP uses soft-disable through `is_active`; the UI
  does not hard-delete `user_account` records.
- A new `regional_admin` must be created with exactly one regional
  headquarters assignment; a new `central_admin` must bind to the central
  headquarters.
- Existing admin role and headquarters assignment stay immutable in the MVP UI;
  replacing either requires a new account plus optional deactivation of the old
  one.
- Central admin may manually set, replace, or clear `vk_peer_id` in the account
  edit flow; that manual path remains the fallback even after auto-binding is
  introduced.
- Inactive admin accounts cannot authenticate and are excluded from outbound VK
  routing.
- The system must prevent disabling the last active `central_admin`.
- Donor and recipient data are excluded from MVP.
- Expiration dates are fully excluded from MVP.
- Shipment photos are optional and are only supported for shipments.
- History-preserving behavior is preferred; edit/delete based correction is not
  part of MVP.

## Interface-Level Requirements

- Central admin sees central-headquarters stock only.
- Regional admin sees and acts only within the assigned headquarters.
- Inventory-affecting actions require explicit confirmation before finalization.
- Regional stock visibility for `S4` must be available through the approved
  regional route family and stay scoped to the assigned headquarters only.
- The regional distribution flow must make the current stock context obvious,
  omit recipient-identity collection, and show what will be written before the
  final commit.
- Threshold screens must show which headquarters and categories the thresholds
  belong to and keep current threshold values readable in the UI.
- Category-management and headquarters-management screens remain separate from
  admin-account-management screens in the central route family.
- Admin-account-management screens must clearly show login, role,
  headquarters, optional `vk_peer_id`, and active/inactive state in Russian.
- Existing account role and headquarters assignment must be visible as
  immutable in the edit flow, while password replacement, `vk_peer_id`, and
  activation state remain editable.
- Account-management screens may also show VK auto-binding status and a
  one-time bind command, but must keep manual `vk_peer_id` edit/clear as the
  fallback path.
- If a VK bind command is shown, the UI must explain in Russian that it should
  be sent to the bot only in a private dialog, expires after 72 hours, and
  does not overwrite an already configured `vk_peer_id`.
- Authenticated workspaces must expose a visible logout action.
- Authenticated operational screens must provide a clear path back to the
  corresponding headquarters workspace.
- Authenticated navigation must place the workspace-home action and logout
  control in a consistent and visually coherent location.
- User-facing screens must provide understandable success, validation-error,
  system-error, and empty states in Russian where those states are relevant.
- Shipment photos are not shown by default and are opened only on explicit
  request, such as discrepancy investigation.
- Regional shipment reception does not expose shipment-photo viewing in MVP.
- Replenishment request failure in VK must be visible to the user and must not
  be treated as success.
- The replenishment-request screen must explain before send that the action
  creates only a VK message, does not reserve or change stock, and does not
  create a stored inventory document.
- A low-stock breach must remain visible in the relevant regional stock/work
  context even if no reachable `vk_peer_id` binding exists or VK delivery
  fails.
- All user-facing web UI copy must be in Russian, including labels, buttons,
  headings, navigation, validation text, confirmation text, and empty states.

## Non-Functional Requirements

- The MVP must favor delivery simplicity and reliability over architectural
  flexibility.
- Core logistics flows must be testable as small vertical slices.
- The system must preserve a traceable movement history from central intake to
  regional distribution.
- Desktop-first operation is the target; mobile optimization is deferred.

## Edge Cases

- Shipment cannot be created from insufficient central stock.
- Regional admin cannot receive a shipment outside the assigned headquarters.
- Distribution cannot reduce regional stock below valid levels.
- Low-stock alert triggers when stock reaches or falls below the configured
  threshold.
- Replenishment request is not considered sent if VK is unavailable or if no
  target central-admin `vk_peer_id` binding is configured.
- Central admin cannot disable the last active `central_admin` account.
- Regional admin account cannot be created without selecting exactly one
  regional headquarters.
- Central admin account cannot be created or edited against a non-central
  headquarters.
- VK auto-binding command is not accepted after expiration, after regeneration,
  or after a successful earlier use.
- VK auto-binding command is rejected when sent from a group chat instead of a
  private dialog with the bot.
- VK auto-binding must not overwrite `vk_peer_id` if the field was populated
  manually before the callback arrived.

## Artifact Traceability

- **Baseline source**: [docs/consolidated-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/consolidated-baseline.md)
- **Detailed approved spec**: [specs/001-aid-logistics-mvp/spec.md](/Users/dalependin/GolandProjects/aid-accounting-system/specs/001-aid-logistics-mvp/spec.md)
- **Architecture source**: [docs/architecture.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/architecture.md)
- **Delivery source**: [specs/001-aid-logistics-mvp/plan.md](/Users/dalependin/GolandProjects/aid-accounting-system/specs/001-aid-logistics-mvp/plan.md)
