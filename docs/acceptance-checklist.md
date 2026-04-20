# Aid Accounting System MVP Acceptance Checklist

## Purpose

This document tracks slice-level acceptance targets and evidence expectations
for the MVP.

**Source of truth status**: approved acceptance baseline, updated as slices are delivered

## Mandatory Closure Requirements For Any Slice

The slice must not be treated as complete until all of the following are true:

- quality-gate evidence is recorded
- relevant docs are updated
- self-review is completed
- fixes from self-review are applied or explicitly discussed
- interactive manual verification is possible where relevant
- demo command and seed data are available where the feature is user-facing
- diagrams are synchronized if the data model, flow, or runtime contract changed

Recommended evidence record for each delivered slice:

- commands that were run
- smoke test or manual smoke path
- demo command, accounts, and slice fixture state
- updated docs and checklists
- self-review findings and follow-up fixes

## Cross-Slice UX/UI Acceptance Baseline

For any delivered user-facing slice, acceptance should also confirm:

- the user can understand where they are and which headquarters context they
  are acting in
- the primary action is easy to find
- the user has a clear way to go back or continue where relevant
- stock-affecting actions show an explicit confirmation step before commit
- multi-row entities with several attributes are presented consistently across
  input, confirmation, list, and detail screens, with tabular presentation as
  the default where it improves readability
- validation feedback is understandable and written in Russian
- success, error, and empty states are visible and understandable in Russian
- manual smoke wording matches the delivered UI and visible actions

## Pre-S2 Reconciliation Gate

Before `S2` starts, the repository must close these reopened Batch 1 findings:

- [x] Authenticated Batch 1 screens expose a visible logout action
- [x] One intake supports one or more lines within the same confirmed operation
- [x] Delivered Batch 1 user-facing UI copy is Russian
- [x] Updated smoke notes describe the reconciled manual paths in Russian
- [x] Delivered Batch 1 operational screens provide a clear path back to the
  corresponding headquarters workspace
- [x] Delivered Batch 1 authenticated screens place workspace-home and logout
  controls in a consistent and visually coherent location

## Pre-S4 Architecture and Test-Style Hardening Gate

Before `S4` starts, the repository must close these hardening items:

- [x] Approved `docs/architecture-style.md` exists and is referenced from the canonical artifacts
- [x] Approved `docs/testing-style.md` exists and is referenced from the canonical artifacts
- [x] Anti-overengineering policy is explicitly fixed in project guidance
- [x] Composition root and startup wiring are explicit in `internal/platform/`
- [x] Shared SQL transaction infrastructure no longer lives in `internal/logistics/`
- [x] Consumer-owned interface placement is applied in the touched packages
- [x] `mockery` workflow is documented through `.mockery.yaml` and `make mocks`
- [x] Full regression for `S0-S3` is recorded
- [x] Coverage baseline vs final comparison is recorded and shows no regression for the touched areas
- [x] H1 task-state artifacts point to `T030` as the next execution point before `S4`
- [x] Remaining H1 blockers are cleared before `T030`

## Batch 1 Acceptance Gates

### S0 - Access shell and role boundaries

- [x] Central admin can authenticate and reach the central workspace
- [x] Regional admin can authenticate and reach only the assigned regional workspace
- [x] Anonymous user is redirected away from protected routes
- [x] Authenticated regional admin cannot access central routes
- [x] Authenticated regional admin cannot access another headquarters context
- [x] Verification evidence is recorded in tests and smoke scenario notes
- [x] Self-review completion is recorded
- [x] Docs sync is recorded
- [x] Manual verification path is recorded
- [x] A visible logout action is present in the authenticated UI
- [x] Delivered S0 user-facing UI copy is Russian
- [x] Delivered Batch 1 operational screens provide a clear path back to the
  correct headquarters workspace
- [x] Workspace-home navigation and logout placement are consistent across
  delivered authenticated screens

Evidence:

- `internal/access/service_test.go`
- `internal/web/auth_test.go`
- `internal/web/landing_test.go`
- `tests/smoke/s0-role-routing.md`
- `tests/smoke/s0_role_routing_test.go`
- `make demo-s0`
- fresh verification commands: `go test ./tests/smoke -run TestS0RoleRoutingSmoke -v` and `go test ./...`

### S1 - Central intake and central stock

- [x] Central admin can register intake by category and quantity
- [x] Intake creates movement-ledger entries
- [x] Central stock is derived correctly after intake
- [x] Central admin sees only central stock
- [x] Confirmation and validation behavior is present for intake flow
- [x] Verification evidence is recorded in tests and smoke scenario notes
- [x] Self-review completion is recorded
- [x] Docs sync is recorded
- [x] Manual verification path is recorded
- [x] One intake supports one or more lines within the same confirmed operation
- [x] Delivered S1 user-facing UI copy is Russian
- [x] The central stock page and intake flow provide a clear path back to the
  central workspace

Evidence:

- `internal/logistics/intake_service_test.go`
- `internal/inventory/stock_service_test.go`
- `internal/web/intake_test.go`
- `tests/smoke/s1-central-intake.md`
- `tests/smoke/s1_central_intake_test.go`
- `make demo-s1`
- fresh verification commands: `go test ./tests/smoke -run TestS1CentralIntakeSmoke -v`, `go test ./tests/smoke`, and `go test ./...`

### S1* - Schema hardening and stock-truth enforcement

- [x] Invalid `role/headquarters.kind` assignments are rejected by the database
- [x] Invalid central-intake headquarters and actor scope are rejected by the database
- [x] `movement_entry` requires explicit line-level source linkage
- [x] `movement_entry` is append-only and rejects zero `quantity_delta`
- [x] `category.unit_of_measure` is immutable reference truth
- [x] Duplicate same-category intake lines remain valid and derive stock correctly
- [x] `S0` and `S1` behavior stay green after schema hardening
- [x] Verification evidence is recorded in tests, smoke checks, and handoff docs
- [x] Self-review completion is recorded
- [x] Docs sync is recorded
- [x] Manual verification path is recorded

Evidence:

- `internal/platform/schema_invariants_test.go`
- `internal/access/service_test.go`
- `internal/web/auth_test.go`
- `internal/web/landing_test.go`
- `internal/logistics/intake_service_test.go`
- `internal/inventory/stock_service_test.go`
- `tests/smoke/s0_role_routing_test.go`
- `tests/smoke/s1_central_intake_test.go`
- `make demo-s0`
- `make demo-s1`
- fresh verification commands: `go test ./internal/access ./internal/logistics ./internal/inventory ./internal/web ./internal/platform`, `go test ./tests/smoke -run TestS0RoleRoutingSmoke -v`, `go test ./tests/smoke -run TestS1CentralIntakeSmoke -v`, and `go test ./...`

## Later Slice Acceptance Targets

### S2 - Shipment creation and shipment photos

- [x] Shipment creation decreases central stock correctly
- [x] Pending shipment is visible for later reception
- [x] Shipment can have zero, one, or multiple photos
- [x] Photos are accessible only through authorized on-demand access
- [x] `S2` starts only after the `S1*` schema-hardening gate is green
- [x] `S2` starts only after the pre-S2 Batch 1 reconciliation gate is green
- [x] Demo command and seed data for `S2` are recorded
- [x] Delivered S2 user-facing UI copy is Russian
- [x] Self-review completion is recorded
- [x] Docs sync is recorded
- [x] Manual verification path is recorded

Evidence:

- `internal/logistics/shipment_service_test.go`
- `internal/inventory/stock_service_test.go`
- `internal/media/service_test.go`
- `internal/web/shipment_test.go`
- `internal/platform/schema_invariants_test.go`
- `tests/smoke/s2_shipment_creation_test.go`
- `tests/smoke/s2-shipment-creation.md`
- `make demo-s2`
- fresh verification commands: `go test ./internal/logistics ./internal/inventory ./internal/media ./internal/web ./internal/platform ./tests/smoke`, `go test ./tests/smoke -run TestS2ShipmentCreationSmoke -v`, `make lint`, `go vet ./...`, `go build ./cmd/server`, startup + `GET /healthz`, and `go test ./...`

### S3 - Regional reception and discrepancy handling

- [x] Regional admin receives shipment in one final action
- [x] Pending shipment list is visible only for the assigned regional headquarters
- [x] Regional admin can open a receive flow from a pending shipment
- [x] Expected and actual quantities are shown in a readable table
- [x] Over-receipt is rejected with understandable Russian validation feedback
- [x] Final confirmation step exists before commit
- [x] Exact receipt produces a clear success state
- [x] Discrepancy receipt produces a clear discrepancy result state
- [x] Empty pending-shipments state is understandable after seeded shipments are finalized
- [x] Regional stock increases by actual received quantity
- [x] Missing quantity is not returned to any stock balance
- [x] Discrepancy triggers VK notification to all `central_admin` users of the origin headquarters through configured `vk_peer_id` bindings
- [x] Missing discrepancy-recipient bindings do not roll back a committed reception
- [x] Repeated receive attempt is blocked
- [x] Self-review completion is recorded
- [x] Docs sync is recorded
- [x] Manual verification path is recorded

### S4 - Regional distribution and low-stock alert

- [x] `S4` starts only after the `H1` hardening gate is green
- [x] Regional admin can open `/regional/stock` and see stock only for the assigned headquarters
- [x] Distribution decreases regional stock correctly
- [x] Distribution flow shows current stock context and does not collect recipient identity
- [x] Distribution flow has an explicit confirmation step before commit
- [x] Insufficient or impossible distribution is rejected with understandable Russian feedback and does not change stock
- [x] Threshold is configurable for the administered headquarters only
- [x] Threshold UI shows current threshold values and headquarters scope clearly
- [x] Low-stock breach becomes visible in the UI
- [x] Low-stock state remains visible in the regional stock context even if outbound VK delivery cannot be completed
- [x] Low-stock alert reaches only the responsible headquarters admins with configured `vk_peer_id` bindings
- [x] Missing binding or VK transport failure does not roll back an already committed distribution result
- [x] Self-review completion is recorded
- [x] Docs sync is recorded
- [x] Manual verification path is recorded

### S5 - Replenishment request and VK failure handling

- [x] Regional admin can open `/regional/replenishment` from the regional workspace
- [x] Replenishment request is sent through VK
- [x] Replenishment form supports one or more category-and-quantity lines and explains that the action creates a VK message only
- [x] Replenishment request is not persisted as an inventory record
- [x] Replenishment request does not change or reserve stock
- [x] Replenishment request is not treated as sent if no target central-admin `vk_peer_id` binding exists
- [x] VK failure is visible to the user
- [x] Success and non-success states are unmistakably different in Russian
- [x] Failed request is retryable and not treated as success
- [x] Retry does not imply a persisted draft or previously stored request document
- [x] Self-review completion is recorded
- [x] Docs sync is recorded
- [x] Manual verification path is recorded

### S6 - Reference-data management screens

- [x] Central admin can manage categories through UI
- [x] Central admin can manage headquarters through UI
- [x] Category create/edit flow shows `unit_of_measure` clearly and does not permit unit mutation after creation
- [x] Headquarters create/edit flow shows kind clearly and does not permit kind mutation after creation
- [x] UI does not offer account-management behavior on reference-data screens
- [x] Downstream operational flows can use created reference data
- [x] Self-review completion is recorded
- [x] Docs sync is recorded
- [x] Manual verification path is recorded

### S7 - Admin-account management screens

- [x] Central admin can open the account list and see login, role, headquarters, optional `vk_peer_id`, and active state
- [x] Central admin can create an additional `central_admin` bound to the central headquarters
- [x] Central admin can create a `regional_admin` bound to exactly one regional headquarters
- [x] Central admin can update login, replace password, set/replace/clear `vk_peer_id`, and toggle `is_active`
- [x] Existing role and headquarters assignment remain immutable in the edit flow
- [x] Inactive accounts cannot authenticate
- [x] The UI prevents disabling the last active `central_admin`
- [x] Hard delete is not offered
- [x] Self-review completion is recorded
- [x] Docs sync is recorded
- [x] Manual verification path is recorded

### Final Cross-Cutting Closeout

- [x] `T042` consolidates verification evidence for delivered `S0-S7`
- [x] `T043` synchronizes README, task-state artifacts, and project handoff references with the actual delivered frontier
- [x] Deferred items remain explicit instead of silently disappearing from the final handoff
- [x] Every delivered slice keeps a named canonical demo command and smoke/manual note in the final handoff
- [x] Final project-level docs no longer point to a stale "next execution point" inside the approved MVP scope

Cross-slice evidence register:

| Slice | Demo command | Smoke/manual note |
|---|---|---|
| `S0` | `make demo-s0` | `tests/smoke/s0-role-routing.md` |
| `S1` | `make demo-s1` | `tests/smoke/s1-central-intake.md` |
| `S2` | `make demo-s2` | `tests/smoke/s2-shipment-creation.md` |
| `S3` | `make demo-s3` | `tests/smoke/s3-shipment-reception.md` |
| `S4` | `make demo-s4` | `tests/smoke/s4-regional-distribution-and-alerts.md` |
| `S5` | `make demo-s5` | `tests/smoke/s5-replenishment-request.md` |
| `S6` | `make demo-s6` | `tests/smoke/s6-reference-data-management.md` |
| `S7` | `make demo-s7` | `tests/smoke/s7-admin-account-management.md` |

Explicit deferred items retained in the final handoff:

- automatic `vk_peer_id` detection or bot-driven auto-binding remains deferred
  beyond the current MVP closeout
- the first bootstrap `central_admin` account remains manual-in-DB
- hard delete, self-service password recovery, mutable role reassignment, and
  mutable headquarters reassignment remain outside the delivered MVP scope
