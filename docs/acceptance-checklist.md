# Aid Accounting System MVP Acceptance Checklist

## Purpose

This document tracks slice-level acceptance targets and evidence expectations
for the MVP.

**Source of truth status**: approved acceptance baseline, updated as slices are delivered

## Batch 1 Acceptance Gates

### S0 - Access shell and role boundaries

- [x] Central admin can authenticate and reach the central workspace
- [x] Regional admin can authenticate and reach only the assigned regional workspace
- [x] Anonymous user is redirected away from protected routes
- [x] Authenticated regional admin cannot access central routes
- [x] Authenticated regional admin cannot access another headquarters context
- [x] Verification evidence is recorded in tests and smoke scenario notes

Evidence:

- `internal/access/service_test.go`
- `internal/web/auth_test.go`
- `internal/web/landing_test.go`
- `tests/smoke/s0-role-routing.md`
- `tests/smoke/s0_role_routing_test.go`
- fresh verification commands: `go test ./tests/smoke -run TestS0RoleRoutingSmoke -v` and `go test ./...`

### S1 - Central intake and central stock

- [x] Central admin can register intake by category and quantity
- [x] Intake creates movement-ledger entries
- [x] Central stock is derived correctly after intake
- [x] Central admin sees only central stock
- [x] Confirmation and validation behavior is present for intake flow
- [x] Verification evidence is recorded in tests and smoke scenario notes

Evidence:

- `internal/logistics/intake_service_test.go`
- `internal/inventory/stock_service_test.go`
- `tests/smoke/s1-central-intake.md`
- `tests/smoke/s1_central_intake_test.go`
- fresh verification commands: `go test ./tests/smoke -run TestS1CentralIntakeSmoke -v`, `go test ./tests/smoke`, and `go test ./...`

## Later Slice Acceptance Targets

### S2 - Shipment creation and shipment photos

- [ ] Shipment creation decreases central stock correctly
- [ ] Pending shipment is visible for later reception
- [ ] Shipment can have zero, one, or multiple photos
- [ ] Photos are accessible only through authorized on-demand access

### S3 - Regional reception and discrepancy handling

- [ ] Regional admin receives shipment in one final action
- [ ] Regional stock increases by actual received quantity
- [ ] Missing quantity is not returned to any stock balance
- [ ] Discrepancy triggers VK notification to central admin

### S4 - Regional distribution and low-stock alert

- [ ] Distribution decreases regional stock correctly
- [ ] Threshold is configurable for the administered headquarters only
- [ ] Low-stock breach becomes visible in the UI
- [ ] Low-stock alert reaches the responsible headquarters admin only

### S5 - Replenishment request and VK failure handling

- [ ] Replenishment request is sent through VK
- [ ] Replenishment request is not persisted as an inventory record
- [ ] VK failure is visible to the user
- [ ] Failed request is retryable and not treated as success

### S6 - Reference-data management screens

- [ ] Central admin can manage categories through UI
- [ ] Central admin can manage headquarters through UI
- [ ] Downstream operational flows can use created reference data
