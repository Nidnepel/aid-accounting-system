# Tasks: Aid Logistics MVP

**Input**: Design documents from `/specs/001-aid-logistics-mvp/`  
**Prerequisites**: `spec.md`, `plan.md`, [docs/technical-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/technical-baseline.md)

**Tests**: Tests are explicitly required for stock rules, role boundaries, discrepancy behavior, threshold logic, and replenishment failure semantics.

**Organization**: Tasks are ordered for execution and grouped by setup/foundational work plus user-story-aligned slices.

**Delivery rule**: Each delivered user-facing slice must also leave behind a
canonical `make demo-sX` path, seeded demo accounts/fixtures, and a
slice-specific manual verification note under `tests/smoke/`.

**UX/UI rule**: Any user-facing slice must also follow
[docs/ui-ux-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/ui-ux-baseline.md)
instead of inventing local navigation, state, or copy conventions.

**Current execution state**: `T001-T041D` are complete. Batch 1, the pre-`S2`
reconciliation gate, Slice `S2`, Slice `S3`, Slice `S4`, Slice `S5`, and
Slice `S6`, and Slice `S7` are closed. `T029A-T029F` remain the completed `H1` hardening gate
that unlocked the post-`H1` delivery baseline for `S4` and later slices.
The next execution point is `T041E`.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel when prerequisites are satisfied
- **[Story]**: User story traceability label from `spec.md`
- Use [docs/tasks.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/tasks.md) for implementation-ready Batch 1 context and richer handoff detail

## Phase 1: Setup

**Purpose**: Establish the approved project structure and runtime scaffolding

- [x] T001 Create the approved root project skeleton in `cmd/server/`, `internal/`, `web/`, `db/migrations/`, `storage/uploads/shipments/`, and `tests/smoke/`
- [x] T002 Create baseline runtime scaffolding in `.env.example`, `Dockerfile`, `compose.yml`, and `Makefile`
- [x] T003 Establish application bootstrap and config-loading shell in `cmd/server/` and `internal/platform/`

---

## Phase 2: Foundational

**Purpose**: Blocking prerequisites for all slices

- [x] T004 Add base migrations for `user_account`, `headquarters`, and `category` in `db/migrations/`
- [x] T005 [P] Establish shared database wiring and migration-runner integration in `internal/platform/` and `cmd/server/`
- [x] T006 [P] Establish structured request logging, request ID, and `GET /healthz` in `internal/platform/` and `internal/web/`
- [x] T007 Establish shared web layout, static asset shell, and route mount skeleton in `internal/web/`, `web/templates/`, and `web/static/`
- [x] T008 Write failing access and scoping tests in `internal/access/*_test.go` and `tests/smoke/`
- [x] T009 Implement account lookup, password verification, and session-backed auth service in `internal/access/`
- [x] T010 Implement login, logout, and auth middleware in `internal/web/` and `internal/access/`
- [x] T011 Implement central and regional landing screens, navigation shell, and role-aware workspace entry in `internal/web/central/`, `internal/web/regional/`, and `web/templates/`
- [x] T012 Verify Slice S0 through package tests and a role-routing smoke scenario in `internal/access/*_test.go` and `tests/smoke/`
- [x] T013 Update Batch 1 docs for login, roles, and implementation evidence in `docs/testing-strategy.md` and `docs/acceptance-checklist.md`

**Checkpoint**: Access shell, routing shell, runtime shell, and core project structure are ready

---

## Phase 3: User Story 1 - Register Intake and Dispatch Shipments (Priority: P1) 🎯 MVP

**Goal**: Deliver central intake, central stock visibility, shipment creation, and shipment photo behavior

**Independent Test**: Central admin can register intake, see central stock update, create a pending shipment, and attach authorized on-demand shipment photos

### Batch 1 - Slice S1

- [x] T014 [US1] Write failing tests for intake registration, movement-entry write, and derived central stock in `internal/logistics/*_test.go` and `internal/inventory/*_test.go`
- [x] T015 [US1] Add `intake`, `intake_line`, and `movement_entry` migrations in `db/migrations/`
- [x] T016 [US1] Implement intake write path and central stock query in `internal/logistics/` and `internal/inventory/`
- [x] T017 [US1] Implement central stock page, intake form, and confirmation/validation UX in `internal/web/central/` and `web/templates/central/`
- [x] T018 [US1] Verify Slice S1 with package tests and a central intake smoke scenario in `internal/logistics/*_test.go`, `internal/inventory/*_test.go`, and `tests/smoke/`
- [x] T019 [US1] Update Batch 1 docs for intake, stock truth, and verification evidence in `docs/testing-strategy.md`, `docs/acceptance-checklist.md`, and `README.md`

### Batch 1 - Slice S1*

- [x] T019A [US1*] Update approved planning artifacts to insert Slice `S1*`, record DB-enforced stock-truth decisions, and update diagrams plus ADR coverage
- [x] T019B [US1*] Write failing DB-facing tests for schema invariants, append-only ledger enforcement, and duplicate-line support
- [x] T019C [US1*] Add schema-hardening migrations for strong ledger line FKs, immutable category units, append-only enforcement, and role/headquarters invariants
- [x] T019D [US1*] Adapt access, logistics, and inventory code to the hardened schema without changing visible `S0`/`S1` behavior
- [x] T019E [US1*] Re-verify `S0` and `S1` with package tests, smoke checks, and final `go test ./...`
- [x] T019F [US1*] Record `S1*` verification evidence and gate `S2` on the hardened schema

### Pre-Batch 2 Reconciliation Hardening

- [x] T019G [US0/US1] Add a visible logout entry point to authenticated Batch 1 screens and align S0 manual verification with the real UI path
- [x] T019H [US1] Expand the central intake flow so one intake supports one or more lines while preserving confirmation and ledger traceability
- [x] T019I [US0/US1] Localize delivered Batch 1 web UI copy to Russian and apply the approved stock-table presentation adjustments
- [x] T019J [US0/US1] Re-verify reconciled Batch 1 behavior, close reopened acceptance items, and then unlock `S2`
- [x] T019K [US0/US1] Harden the authenticated Batch 1 navigation shell so stock and intake screens provide a clear path back to the headquarters workspace and the logout control sits in a consistent, visually coherent place
- [x] T019L [US0/US1] Re-verify the hardened Batch 1 navigation shell, close the remaining pre-`S2` acceptance items, and then unlock `S2`

### Batch 2 - Slice S2

- [x] T020 [US1] Write or extend failing tests for shipment stock deduction and pending-shipment visibility in `internal/logistics/*_test.go` and `internal/inventory/*_test.go` after `S1*` and `T019L` are green
- [x] T021 [US1] Add `shipment`, `shipment_line`, and `shipment_photo` persistence support in `db/migrations/`, `internal/logistics/`, and `internal/media/`
- [x] T022 [US1] Implement shipment creation flow and pending-shipment pages in `internal/web/central/`, `web/templates/central/`, and `internal/logistics/`
- [x] T023 [US1] Implement protected shipment photo upload and on-demand photo access in `internal/media/`, `internal/web/`, and `storage/uploads/shipments/`
- [x] T024 [US1] Verify Slice S2 and update shipment/photo docs in `tests/smoke/`, `docs/testing-strategy.md`, and `docs/acceptance-checklist.md`

**Checkpoint**: User Story 1 supports central intake and dispatch flow end to end

---

## Phase 4: User Story 2 - Receive Shipments and Record Regional Distribution (Priority: P2)

**Goal**: Deliver reception, discrepancy handling, and regional distribution

**Independent Test**: Regional admin can receive a shipment in one action, discrepancy updates stock by actual quantity, and distribution decreases regional stock correctly

### Slice S3

- [x] T025 [US2] Write failing tests for regional reception scope, one-time finalization, actual-quantity validation, and discrepancy stock rules in `internal/logistics/*_test.go`, `internal/inventory/*_test.go`, and any required scope tests under `internal/web/*_test.go`
- [x] T026 [US2] Extend the post-S2 shipment model with one-final-reception persistence and status-transition support in `db/migrations/`, `internal/logistics/`, and any needed schema-invariant tests
- [x] T027 [US2] Implement `/regional/shipments` and `/regional/shipments/{shipmentID}/receive` with confirmation, Russian UX, explicit result states, and no regional shipment-photo viewer in `internal/web/regional/`, `web/templates/regional/`, `internal/logistics/`, and `internal/inventory/`
- [x] T028 [US2] Implement discrepancy notification for all `central_admin` users of the origin headquarters using persisted `user_account.vk_peer_id` bindings, including missing-binding handling and no rollback on VK failure, in `db/migrations/`, `internal/access/`, `internal/messaging/`, `internal/platform/`, and required orchestration code
- [x] T029 [US2] Verify Slice S3, add `make demo-s3`, and update smoke/manual discrepancy docs plus acceptance/testing artifacts in `tests/smoke/`, `docs/testing-strategy.md`, `docs/acceptance-checklist.md`, and `README.md`

### Slice H1 - Architecture and test-style hardening

- [x] T029A [H1] Approve `docs/architecture-style.md`, `docs/testing-style.md`, ADR-007, the code-architecture diagram, and synchronize project-level handoff artifacts before code refactoring begins
- [x] T029B [H1] Refactor startup assembly into an explicit composition root and runtime wiring in `internal/platform/` while keeping `cmd/server/main.go` thin
- [x] T029C [H1] Move shared SQL transaction infrastructure out of `internal/logistics/` into `internal/platform/` without changing delivered behavior
- [x] T029D [H1] Apply targeted consumer-owned interface cleanup and focused-file splitting in the touched web/logistics packages without changing delivered `S0-S3` behavior
- [x] T029E [H1] Fix the canonical testing-style and mock-generation workflow through `.mockery.yaml`, `make mocks`, `make test-cover`, and the related documentation baseline
- [x] T029F [H1] Run full regression, record before/after coverage evidence, synchronize acceptance state, and only then unlock `T030`

### Slice S4 - Distribution Subset

- [x] T030 [US2] Write or extend failing tests for regional distribution scope, exact line-linked stock decrease, and non-negative enforcement in `internal/distribution/*_test.go` and `internal/inventory/*_test.go` after `H1` is green
- [x] T031 [US2] Add distribution persistence support by creating the `distribution` document and evolving the existing placeholder `distribution_line` schema in `db/migrations/` and `internal/distribution/`
- [x] T032 [US2] Implement `/regional/stock` and `/regional/distributions/new` with stock visibility, confirmation, Russian UX, and no recipient-identity capture in `internal/web/regional/`, `web/templates/regional/`, `internal/distribution/`, and `internal/inventory/`

**Checkpoint**: User Story 2 supports regional receipt and issue flows without reopening discrepancy rules

---

## Phase 5: User Story 3 - Monitor Stock and Request Replenishment (Priority: P3)

**Goal**: Deliver threshold-driven low-stock alerts and replenishment requests

**Independent Test**: Threshold breach is visible and sends the correct VK alert, and replenishment request either succeeds through VK or fails visibly with retry

### Slice S4 - Alert Subset

- [x] T033 [US3] Add `low_stock_threshold` persistence plus threshold evaluation and `/regional/thresholds` UI scoped to the administered headquarters in `db/migrations/`, `internal/reference/`, `internal/inventory/`, `internal/web/regional/`, and `web/templates/regional/`
- [x] T034 [US3] Implement visible low-stock state and VK alert trigger for the affected regional headquarters through persisted `user_account.vk_peer_id` bindings, without rolling back committed distribution on missing binding or VK failure, in `internal/access/`, `internal/messaging/`, `internal/distribution/`, `internal/inventory/`, `internal/web/regional/`, and `internal/platform/`
- [x] T035 [US3] Verify Slice S4, add `make demo-s4`, and update smoke/manual distribution-alert docs plus acceptance/testing artifacts in `tests/smoke/`, `docs/testing-strategy.md`, `docs/acceptance-checklist.md`, and `README.md`

### Slice S5

- [x] T036 [US3] Implement the test-first replenishment send path for one or more category/quantity lines through active `central_admin` recipients of the central headquarters with configured `user_account.vk_peer_id` bindings in `internal/access/`, `internal/messaging/`, `internal/reference/`, `internal/web/regional/`, `web/templates/regional/`, and `internal/platform/`
- [x] T037 [US3] Implement explicit transient-send UX, visible failure states, and retry behavior for `/regional/replenishment` without persistence in `internal/web/regional/`, `web/templates/regional/`, and any required orchestration files
- [x] T038 [US3] Verify Slice S5, add `make demo-s5`, and update smoke/manual replenishment docs plus acceptance/testing artifacts in `tests/smoke/`, `docs/testing-strategy.md`, `docs/acceptance-checklist.md`, and `README.md`

**Checkpoint**: User Story 3 completes shortage awareness and coordination

---

## Phase 6: User Story 4 - Maintain Reference Data (Priority: P4)

**Goal**: Deliver central-admin UI for categories and headquarters without reopening threshold or account-management scope

**Independent Test**: Central admin can manage categories and headquarters and downstream flows can use those records

- [x] T039 [US4] Implement category management flow with category-name editing only, immutable unit visibility, Russian list/create/edit states, and downstream usability in `internal/reference/`, `internal/web/central/`, and `web/templates/central/reference/`
- [x] T040 [US4] Implement headquarters management flow with regional-headquarters creation only, immutable headquarters kind, Russian list/create/edit states, and downstream usability in `internal/reference/`, `internal/web/central/`, and `web/templates/central/reference/`
- [x] T041 [US4] Verify Slice S6, add `make demo-s6`, and update reference-data smoke/manual docs plus acceptance/testing artifacts in `tests/smoke/`, `docs/testing-strategy.md`, `docs/acceptance-checklist.md`, and `README.md`

**Checkpoint**: User Story 4 closes reference-data self-service without widening into account management

---

## Phase 7: User Story 5 - Manage Admin Accounts (Priority: P5)

**Goal**: Deliver central-admin UI for ongoing admin-account onboarding and maintenance after the initial bootstrap account already exists

**Independent Test**: Central admin can create central/regional admin accounts, new accounts authenticate in the correct scope, inactive accounts cannot authenticate, and the last active `central_admin` cannot be disabled

- [x] T041A [US5] Write failing tests for account creation, immutable role/headquarters rules, inactive-auth rejection, and last-active-central-admin protection in `internal/access/*_test.go` and any required central web tests
- [x] T041B [US5] Implement account-management service/repository support and inactive-auth enforcement in `internal/access/` and any required wiring under `internal/platform/`
- [x] T041C [US5] Implement `/central/accounts`, `/central/accounts/new/central`, `/central/accounts/new/regional`, and `/central/accounts/{accountID}/edit` with Russian list/create/edit UX in `internal/web/central/`, `web/templates/central/`, and required access-facing orchestration files
- [x] T041D [US5] Verify Slice S7, add `make demo-s7`, and update account-management smoke/manual docs plus acceptance/testing artifacts in `tests/smoke/`, `docs/testing-strategy.md`, `docs/acceptance-checklist.md`, and `README.md`

**Checkpoint**: User Story 5 closes ongoing admin-account operations without adding hard delete, self-service recovery, or mutable role/headquarters reassignment

---

## Phase 8: User Story 6 - Auto-Bind `vk_peer_id` Through VK Bot (Priority: P6)

**Goal**: Remove manual numeric `peer_id` lookup from ongoing admin onboarding without introducing invite-link registration or public self-service account claiming

**Independent Test**: Central admin can generate/regenerate a bind command for an account with empty `vk_peer_id`, a successful private VK callback binds the account, and expired/replayed/conflicting callbacks stay non-successful without overwriting configured `vk_peer_id`

- [ ] T041E [US6] Write failing tests for bind-token lifecycle, private-dialog-only callback rules, no-overwrite behavior, and invalidation on regenerate/manual change/deactivate in `internal/access/*_test.go`, `internal/web/*_test.go`, and any required platform callback tests
- [ ] T041F [US6] Implement persisted bind-token support, focused access-layer auto-bind orchestration, and the inbound VK callback wiring in `db/migrations/`, `internal/access/`, `internal/platform/`, and required web-level callback glue
- [ ] T041G [US6] Implement account-management VK auto-bind status plus generate/regenerate UX in `internal/web/central/`, `web/templates/central/`, and required access-facing orchestration files
- [ ] T041H [US6] Verify Slice S8, add `make demo-s8`, and update auto-bind smoke/manual docs plus acceptance/testing artifacts in `tests/smoke/`, `docs/testing-strategy.md`, `docs/acceptance-checklist.md`, and `README.md`

**Checkpoint**: User Story 6 closes the remaining manual VK-binding gap without widening into invite-link registration, public self-service registration, or a generalized identity subsystem

---

## Phase 9: Polish & Cross-Cutting Concerns

- [ ] T042 Finalize the cross-slice verification matrix and evidence register for delivered `S0-S8` in `docs/testing-strategy.md` and `docs/acceptance-checklist.md`
- [ ] T043 Update project-level handoff references in `README.md`, `docs/plan.md`, `docs/tasks.md`, and `specs/001-aid-logistics-mvp/tasks.md` after the latest delivered slice

---

## Dependencies & Execution Order

### Phase Dependencies

- Setup must finish first
- Foundational must finish before story work
- User Story 1 starts after Foundational
- User Story 2 starts after User Story 1 shipment flow is in place
- User Story 3 starts after regional stock flow exists
- User Story 4 remains a late administrative slice after core logistics
- User Story 5 starts only after User Story 4 hardens headquarters reference-data management
- User Story 6 starts only after User Story 5 delivers the account-management surface

### Slice Dependencies

- `S0 -> S1 -> S2 -> S3 -> S4 -> S5`
- `S6` depends on the central-admin shell and existing `headquarters`/`category` reference entities
- `S7` depends on `S6` plus the existing local-account/auth baseline because regional-admin creation uses the delivered headquarters reference-data UX
- `S8` depends on `S7` because VK auto-binding is a follow-up on the delivered account-management surface

### Batch Dependencies

- Batch 1: `T001-T019F`
- Batch 1 reconciliation: `T019G-T019L`
- Batch 2: `T020-T029`
- Batch 3 hardening gate: `T029A-T029F`
- Batch 3 implementation: `T030-T038`
- Batch 4: `T039-T041D`
- Batch 5: `T041E-T041H`
- Final cross-cutting: `T042-T043`

### Finalization Rule

- `T042` runs after the latest delivered slice documentation task
- in the current approved roadmap, that means `T041H`

### TDD Ordering Rules

- TDD-critical tasks must write failing tests before implementation:
  - `T008`, `T014`, `T020`, `T025`, `T030`, `T041A`, `T041E`
- Verification tasks are explicit and cannot be skipped:
  - `T012`, `T018`, `T024`, `T029`, `T035`, `T038`, `T041`, `T041D`, `T041H`, `T042`
- Docs update is part of done condition for each delivered slice:
  - `T013`, `T019`, `T024`, `T029`, `T035`, `T038`, `T041`, `T041D`, `T041H`, `T043`
- Slice completion also requires:
  - updated demo command / seed path if the slice changes interactive behavior
  - updated manual verification note under `tests/smoke/`
  - updated README and diagrams when runtime flow or data/interaction model changes

### Parallel Opportunities

- `T005` and `T006` can run in parallel after `T003`
- Batch 1 UI shell work may proceed after route skeletons are in place, but only after auth boundaries are fixed
- Later integration tasks can proceed after their slice backend and UI boundaries are in place

---

## Implementation Strategy

### MVP First

1. Complete `T001-T013`
2. Complete `T014-T019F`
3. Complete `T019G-T019L`
4. Stop and validate Batch 1 reconciliation before moving to shipment work

### Incremental Delivery

1. Batch 1 proves access shell and first stock flow
2. Batch 2 proves shipment corridor and discrepancy semantics
3. Batch 3 proves shortage detection and replenishment behavior
4. Batch 4 proves remaining administrative self-service for reference data and admin accounts
5. Batch 5 proves safe VK auto-binding without widening account lifecycle scope

### Handoff Rule

Implementation chats should usually start from the next incomplete task in the
current gate. Right now that means `T041A`.

They must always read:

- [docs/technical-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/technical-baseline.md)
- [docs/tasks.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/tasks.md)
- relevant slice section in this file

---

## Notes

- All task IDs are stable across `docs/tasks.md` and this file
- Batch 1 is the most implementation-ready by design
- Later slices are intentionally planning-ready, not over-elaborated, but `H1`
  is now implementation-ready because it blocks `S4`
- No implementation chat may override the approved stack, data model, or slice order locally
