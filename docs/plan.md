# Aid Accounting System MVP Plan

## Purpose

This file is the project-level entry point for the approved MVP delivery plan.
The canonical detailed operational plan for the current Spec Kit feature lives
in:

- [specs/001-aid-logistics-mvp/plan.md](/Users/dalependin/GolandProjects/aid-accounting-system/specs/001-aid-logistics-mvp/plan.md)

This split is intentional:

- `specs/.../plan.md` stays compatible with the Spec Kit workflow
- `docs/plan.md` acts as the stable project-level pointer for future chats,
  documentation work, and thesis material
- `docs/technical-baseline.md` fixes the technical implementation guardrails
  that slice chats must follow while executing this plan

## Approved Delivery Direction

- deliver the MVP in small vertical slices
- prioritize working end-to-end logistics over admin polish
- keep reference-data and account-management screens late and cuttable
- verify stock rules and role boundaries before UI polish
- treat VK and photo handling as controlled integration edges, not as separate
  delivery streams

## Planned Slice Order

1. Access shell and role boundaries
2. Central intake and central stock
3. Schema hardening and stock-truth enforcement
4. Batch 1 reconciliation and authenticated navigation-shell hardening
5. Shipment creation and shipment photos
6. Regional reception and discrepancy handling
7. Architecture and test-style hardening before future slices
8. Regional distribution and low-stock alerts
9. Replenishment request flow
10. Reference-data management screens
11. Admin-account management screens

## Current Finalization Position

- delivered scope currently runs through `S7`
- final closeout `T042-T043` is complete for the current approved MVP scope
- there is no further approved implementation execution point inside this MVP handoff
- automatic `vk_peer_id` detection or bot-driven auto-binding is deferred
  beyond the current MVP closeout
- the current approved MVP ends with manual `vk_peer_id` set/replace/clear in
  the account-management UI

## Related Artifacts

- Requirements: [docs/requirements.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/requirements.md)
- Architecture: [docs/architecture.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/architecture.md)
- Technical baseline: [docs/technical-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/technical-baseline.md)
- Tasks handoff: [docs/tasks.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/tasks.md)
- Detailed plan: [specs/001-aid-logistics-mvp/plan.md](/Users/dalependin/GolandProjects/aid-accounting-system/specs/001-aid-logistics-mvp/plan.md)
