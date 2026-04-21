# Aid Accounting System Domain Glossary

## Purpose

Canonical project terminology for documentation, diagrams, and UI-related
engineering work.

## Terms

| Term | Meaning in this project |
|---|---|
| `Central headquarters` | The main headquarters where aid intake is registered and from which shipments are dispatched |
| `Regional headquarters` | A receiving headquarters that keeps its own stock, receives shipments, and issues aid |
| `Administered headquarters` | The headquarters whose stock, thresholds, and related operations a given administrator may manage |
| `Category` | A tracked aid type with a fixed unit of measure |
| `Intake` | A stock-increasing operation recorded at the central headquarters |
| `Shipment` | A transfer from the central headquarters to a regional headquarters |
| `Shipment reception` | The final regional confirmation of what was actually received for a shipment |
| `Discrepancy` | A mismatch between shipped and actually received quantities |
| `Missing quantity` | The part of a shipment that was not received and does not return to stock in the current MVP |
| `Distribution` | A stock-decreasing regional issue operation without recipient identity storage |
| `Ledger` | The append-only movement journal that acts as the stock source of truth |
| `Derived balance` | Current stock calculated from movement entries rather than edited directly |
| `Low-stock threshold` | A per-headquarters, per-category trigger level for shortage alerts |
| `Threshold breach` | The condition where stock reaches or falls below the configured threshold |
| `Low-stock alert` | A VK notification and visible UI state for a threshold breach |
| `Replenishment request` | A transient VK message composed from one or more category-and-quantity lines; it does not persist as an inventory entity |
| `VK recipient binding` | The optional persisted `vk_peer_id` on an administrator account used for outbound VK routing |
| `Bootstrap central admin` | The first `central_admin` account created directly in the database before UI-based account management is used |
| `Soft-disable` | Setting `user_account.is_active = false` so an account remains in history but cannot authenticate or receive routed notifications |
| `Administrator account management` | Central-admin-only UI for listing, creating, updating, and soft-disabling administrator accounts |
| `Shipment photo` | Optional photo evidence attached to a shipment and opened only through explicit authorized access |
| `Authenticated navigation shell` | The shared visible page frame for signed-in users with workspace navigation and logout |
| `Primary action` | The main action a page is intended to help the user complete |
| `Validation error state` | User-facing feedback that explains what input or rule failed and what to correct |
| `System error state` | A user-facing failure state that makes clear the operation did not complete successfully |
| `Empty state` | A visible explanatory state when a list, table, or workflow has no data to show |
