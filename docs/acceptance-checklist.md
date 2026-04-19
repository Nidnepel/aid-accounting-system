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

- [ ] Shipment creation decreases central stock correctly
- [ ] Pending shipment is visible for later reception
- [ ] Shipment can have zero, one, or multiple photos
- [ ] Photos are accessible only through authorized on-demand access
- [x] `S2` starts only after the `S1*` schema-hardening gate is green
- [x] `S2` starts only after the pre-S2 Batch 1 reconciliation gate is green
- [ ] Demo command and seed data for `S2` are recorded
- [ ] Delivered S2 user-facing UI copy is Russian
- [ ] Self-review completion is recorded
- [ ] Docs sync is recorded
- [ ] Manual verification path is recorded

### S3 - Regional reception and discrepancy handling

- [ ] Regional admin receives shipment in one final action
- [ ] Regional stock increases by actual received quantity
- [ ] Missing quantity is not returned to any stock balance
- [ ] Discrepancy triggers VK notification to central admin
- [ ] Self-review completion is recorded
- [ ] Docs sync is recorded
- [ ] Manual verification path is recorded

### S4 - Regional distribution and low-stock alert

- [ ] Distribution decreases regional stock correctly
- [ ] Threshold is configurable for the administered headquarters only
- [ ] Low-stock breach becomes visible in the UI
- [ ] Low-stock alert reaches the responsible headquarters admin only
- [ ] Self-review completion is recorded
- [ ] Docs sync is recorded
- [ ] Manual verification path is recorded

### S5 - Replenishment request and VK failure handling

- [ ] Replenishment request is sent through VK
- [ ] Replenishment request is not persisted as an inventory record
- [ ] VK failure is visible to the user
- [ ] Failed request is retryable and not treated as success
- [ ] Self-review completion is recorded
- [ ] Docs sync is recorded
- [ ] Manual verification path is recorded

### S6 - Reference-data management screens

- [ ] Central admin can manage categories through UI
- [ ] Central admin can manage headquarters through UI
- [ ] Downstream operational flows can use created reference data
- [ ] Self-review completion is recorded
- [ ] Docs sync is recorded
- [ ] Manual verification path is recorded
