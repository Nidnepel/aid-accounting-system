# Aid Accounting System MVP Testing Strategy

## Purpose

This document defines the verification baseline for MVP implementation chats. It
translates the approved requirements, technical baseline, and tasks into
evidence expectations.

**Source of truth status**: approved testing strategy baseline

## Global Verification Rules

- Test-first is mandatory for:
  - role boundaries and headquarters scoping
  - stock-affecting business rules
  - discrepancy behavior
  - threshold breach logic
  - replenishment failure semantics
- Integration checks are mandatory for:
  - protected shipment-photo access
  - VK discrepancy notification
  - VK low-stock alert
  - VK replenishment request success/failure behavior
- A slice is not complete without:
  - automated evidence where expected
  - at least one slice-level smoke scenario
  - synchronized documentation updates

## Verification By Slice

### S0

- Required evidence:
  - tests for login gating, role boundaries, and headquarters scoping
  - smoke scenario for central and regional route access
- Main risk:
  - role leakage across route families or headquarters
- Implemented evidence:
  - `internal/access/service_test.go` covers credential verification, anonymous redirect, central-route allow, forbidden cross-role access, and cross-headquarters `404`
  - `internal/web/auth_test.go` covers `GET/POST /login`, `POST /logout`, protected-route redirect, and role-aware middleware behavior
  - `internal/web/landing_test.go` covers role-specific landing screens and absence of cross-role navigation links
  - `tests/smoke/s0_role_routing_test.go` covers the slice smoke path for anonymous, central-admin, and regional-admin routing
  - fresh verification command set: `go test ./tests/smoke -run TestS0RoleRoutingSmoke -v` and `go test ./...`

### S1

- Required evidence:
  - tests for intake write path
  - tests for movement-entry write
  - tests for derived central stock
  - smoke scenario for intake -> stock refresh
- Main risk:
  - stock truth drifting away from the movement ledger
- Implemented evidence:
  - `internal/logistics/intake_service_test.go` covers intake success, input validation, and movement-entry creation from intake registration
  - `internal/inventory/stock_service_test.go` covers derived central stock reads from ledger rows and headquarters validation
  - `tests/smoke/s1_central_intake_test.go` covers login -> intake confirmation -> stock refresh in the central route family
  - `tests/smoke/s1-central-intake.md` records the manual smoke path and expected outcome
  - fresh verification command set: `go test ./tests/smoke -run TestS1CentralIntakeSmoke -v`, `go test ./tests/smoke`, and `go test ./...`

### S1*

- Required evidence:
  - DB-facing tests for role/headquarters invariants
  - DB-facing tests for central-intake ownership and scope invariants
  - DB-facing tests for explicit line-level ledger linkage
  - DB-facing tests for append-only movement ledger enforcement
  - regression proof that `S0` and `S1` still work after schema hardening
- Main risk:
  - later slices inheriting a weak schema that allows orphaned or mutable stock truth
- Implemented evidence:
  - `internal/platform/schema_invariants_test.go` covers invalid role/headquarters assignments, invalid intake scope, explicit source-line FK rules, zero-quantity rejection, append-only ledger enforcement, immutable category units, and duplicate intake-line support
  - `internal/access/service_test.go`, `internal/web/auth_test.go`, and `internal/web/landing_test.go` remain green after the hardening migration
  - `internal/logistics/intake_service_test.go` and `internal/inventory/stock_service_test.go` remain green against the hardened intake and stock contracts
  - `tests/smoke/s0_role_routing_test.go` and `tests/smoke/s1_central_intake_test.go` remain green after schema hardening
  - fresh verification command set: `go test ./internal/access ./internal/logistics ./internal/inventory ./internal/web ./internal/platform`, `go test ./tests/smoke -run TestS0RoleRoutingSmoke -v`, `go test ./tests/smoke -run TestS1CentralIntakeSmoke -v`, and `go test ./...`

### S2

- Required evidence:
  - tests for shipment stock deduction and pending status
  - access check for authorized photo open
  - smoke scenario for shipment creation with optional photos
- Main risk:
  - photo access leaking outside the approved boundary

### S3

- Required evidence:
  - tests for one-step reception
  - tests for actual-received stock increase
  - tests for missing-quantity treatment
  - integration check for VK discrepancy notification
  - smoke scenario for reception with and without discrepancy
- Main risk:
  - incorrect discrepancy semantics or implicit partial reception

### S4

- Required evidence:
  - tests for distribution stock decrease
  - tests for threshold evaluation
  - integration check for low-stock alert routing
  - smoke scenario for distribution -> threshold breach
- Main risk:
  - low-stock routing to the wrong admin or breaking stock rules

### S5

- Required evidence:
  - integration checks for replenishment success and failure
  - smoke scenario for retryable failure
- Main risk:
  - request shown as accepted when VK send failed

### S6

- Required evidence:
  - smoke scenario for creating categories/headquarters and using them later
- Main risk:
  - reference-data UI widening permissions incorrectly

## Batch 1 Verification Focus

Batch 1 must leave behind strong evidence for the two most important MVP risks:

- access boundaries
- ledger-based stock truth

Minimum Batch 1 evidence package:

- S0 package tests
- S0 smoke scenario
- S1 package tests
- S1 smoke scenario
- updated acceptance checklist
- updated handoff docs

Current status after `T019F`:

- S0 evidence is complete and recorded in repo tests plus `tests/smoke/`
- S1 evidence is complete and records the first verified stock-affecting slice
- S1* evidence is complete and records DB-enforced stock truth plus schema-level invariants
- Batch 1 foundation is now verified for access boundaries, ledger-based stock truth, and the hardened schema gate required before `S2`

## Evidence Recording

Implementation chats should record verification evidence in:

- package tests next to the touched code
- `tests/smoke/` for slice-level scenarios
- [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md)
  for delivery state

## Stop Conditions

Implementation chat must stop and escalate if:

- verification requires architecture or data-model changes
- a slice cannot satisfy its independent validation target without reopening the
  plan
- stock behavior and approved ledger model diverge
- route-level role boundaries cannot be enforced within the approved auth model
