# Tasks: Aid Logistics MVP

**Input**: Design documents from `/specs/001-aid-logistics-mvp/`  
**Prerequisites**: `spec.md`, `plan.md`, [docs/technical-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/technical-baseline.md)

**Tests**: Tests are explicitly required for stock rules, role boundaries, discrepancy behavior, threshold logic, and replenishment failure semantics.

**Organization**: Tasks are ordered for execution and grouped by setup/foundational work plus user-story-aligned slices.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel when prerequisites are satisfied
- **[Story]**: User story traceability label from `spec.md`
- Use [docs/tasks.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/tasks.md) for implementation-ready Batch 1 context and richer handoff detail

## Phase 1: Setup

**Purpose**: Establish the approved project structure and runtime scaffolding

- [ ] T001 Create the approved root project skeleton in `cmd/server/`, `internal/`, `web/`, `db/migrations/`, `storage/uploads/shipments/`, and `tests/smoke/`
- [ ] T002 Create baseline runtime scaffolding in `.env.example`, `Dockerfile`, `compose.yml`, and `Makefile`
- [ ] T003 Establish application bootstrap and config-loading shell in `cmd/server/` and `internal/platform/`

---

## Phase 2: Foundational

**Purpose**: Blocking prerequisites for all slices

- [ ] T004 Add base migrations for `user_account`, `headquarters`, and `category` in `db/migrations/`
- [ ] T005 [P] Establish shared database wiring and migration-runner integration in `internal/platform/` and `cmd/server/`
- [ ] T006 [P] Establish structured request logging, request ID, and `GET /healthz` in `internal/platform/` and `internal/web/`
- [ ] T007 Establish shared web layout, static asset shell, and route mount skeleton in `internal/web/`, `web/templates/`, and `web/static/`
- [ ] T008 Write failing access and scoping tests in `internal/access/*_test.go` and `tests/smoke/`
- [ ] T009 Implement account lookup, password verification, and session-backed auth service in `internal/access/`
- [ ] T010 Implement login, logout, and auth middleware in `internal/web/` and `internal/access/`
- [ ] T011 Implement central and regional landing screens, navigation shell, and role-aware workspace entry in `internal/web/central/`, `internal/web/regional/`, and `web/templates/`
- [ ] T012 Verify Slice S0 through package tests and a role-routing smoke scenario in `internal/access/*_test.go` and `tests/smoke/`
- [ ] T013 Update Batch 1 docs for login, roles, and implementation evidence in `docs/testing-strategy.md` and `docs/acceptance-checklist.md`

**Checkpoint**: Access shell, routing shell, runtime shell, and core project structure are ready

---

## Phase 3: User Story 1 - Register Intake and Dispatch Shipments (Priority: P1) 🎯 MVP

**Goal**: Deliver central intake, central stock visibility, shipment creation, and shipment photo behavior

**Independent Test**: Central admin can register intake, see central stock update, create a pending shipment, and attach authorized on-demand shipment photos

### Batch 1 - Slice S1

- [ ] T014 [US1] Write failing tests for intake registration, movement-entry write, and derived central stock in `internal/logistics/*_test.go` and `internal/inventory/*_test.go`
- [ ] T015 [US1] Add `intake`, `intake_line`, and `movement_entry` migrations in `db/migrations/`
- [ ] T016 [US1] Implement intake write path and central stock query in `internal/logistics/` and `internal/inventory/`
- [ ] T017 [US1] Implement central stock page, intake form, and confirmation/validation UX in `internal/web/central/` and `web/templates/central/`
- [ ] T018 [US1] Verify Slice S1 with package tests and a central intake smoke scenario in `internal/logistics/*_test.go`, `internal/inventory/*_test.go`, and `tests/smoke/`
- [ ] T019 [US1] Update Batch 1 docs for intake, stock truth, and verification evidence in `docs/testing-strategy.md`, `docs/acceptance-checklist.md`, and `README.md`

### Batch 1 - Slice S1*

- [ ] T019A [US1*] Update approved planning artifacts to insert Slice `S1*`, record DB-enforced stock-truth decisions, and update diagrams plus ADR coverage
- [ ] T019B [US1*] Write failing DB-facing tests for schema invariants, append-only ledger enforcement, and duplicate-line support
- [ ] T019C [US1*] Add schema-hardening migrations for strong ledger line FKs, immutable category units, append-only enforcement, and role/headquarters invariants
- [ ] T019D [US1*] Adapt access, logistics, and inventory code to the hardened schema without changing visible `S0`/`S1` behavior
- [ ] T019E [US1*] Re-verify `S0` and `S1` with package tests, smoke checks, and final `go test ./...`
- [ ] T019F [US1*] Record `S1*` verification evidence and gate `S2` on the hardened schema

### Batch 2 - Slice S2

- [ ] T020 [US1] Write or extend failing tests for shipment stock deduction and pending-shipment visibility in `internal/logistics/*_test.go` and `internal/inventory/*_test.go` after `S1*` is green
- [ ] T021 [US1] Add `shipment`, `shipment_line`, and `shipment_photo` persistence support in `db/migrations/`, `internal/logistics/`, and `internal/media/`
- [ ] T022 [US1] Implement shipment creation flow and pending-shipment pages in `internal/web/central/`, `web/templates/central/`, and `internal/logistics/`
- [ ] T023 [US1] Implement protected shipment photo upload and on-demand photo access in `internal/media/`, `internal/web/`, and `storage/uploads/shipments/`
- [ ] T024 [US1] Verify Slice S2 and update shipment/photo docs in `tests/smoke/`, `docs/testing-strategy.md`, and `docs/acceptance-checklist.md`

**Checkpoint**: User Story 1 supports central intake and dispatch flow end to end

---

## Phase 4: User Story 2 - Receive Shipments and Record Regional Distribution (Priority: P2)

**Goal**: Deliver reception, discrepancy handling, and regional distribution

**Independent Test**: Regional admin can receive a shipment in one action, discrepancy updates stock by actual quantity, and distribution decreases regional stock correctly

### Slice S3

- [ ] T025 [US2] Write or extend failing tests for single-step reception and discrepancy stock rules in `internal/logistics/*_test.go` and `internal/inventory/*_test.go`
- [ ] T026 [US2] Add reception persistence support in `db/migrations/` and `internal/logistics/`
- [ ] T027 [US2] Implement regional reception flow in `internal/web/regional/`, `web/templates/regional/`, `internal/logistics/`, and `internal/inventory/`
- [ ] T028 [US2] Implement VK discrepancy notification in `internal/messaging/` and `internal/platform/`
- [ ] T029 [US2] Verify Slice S3 and update discrepancy docs in `tests/smoke/`, `docs/testing-strategy.md`, and `docs/acceptance-checklist.md`

### Slice S4 - Distribution Subset

- [ ] T030 [US2] Write or extend failing tests for distribution stock decrease and non-negative enforcement in `internal/distribution/*_test.go` and `internal/inventory/*_test.go`
- [ ] T031 [US2] Add distribution persistence support in `db/migrations/` and `internal/distribution/`
- [ ] T032 [US2] Implement regional distribution flow in `internal/web/regional/`, `web/templates/regional/`, and `internal/distribution/`

**Checkpoint**: User Story 2 supports regional receipt and issue flows without reopening discrepancy rules

---

## Phase 5: User Story 3 - Monitor Stock and Request Replenishment (Priority: P3)

**Goal**: Deliver threshold-driven low-stock alerts and replenishment requests

**Independent Test**: Threshold breach is visible and sends the correct VK alert, and replenishment request either succeeds through VK or fails visibly with retry

### Slice S4 - Alert Subset

- [ ] T033 [US3] Add threshold persistence support and implement threshold evaluation/UI in `db/migrations/`, `internal/reference/`, `internal/inventory/`, and `internal/web/regional/`
- [ ] T034 [US3] Implement low-stock indication and VK alert trigger in `internal/messaging/`, `internal/web/regional/`, and `internal/web/central/`
- [ ] T035 [US3] Verify Slice S4 and update distribution/alert docs in `tests/smoke/`, `docs/testing-strategy.md`, and `docs/acceptance-checklist.md`

### Slice S5

- [ ] T036 [US3] Implement replenishment request send path in `internal/messaging/`, `internal/web/regional/`, and `web/templates/regional/`
- [ ] T037 [US3] Implement explicit failure and retry UX without persistence in `internal/web/regional/` and `internal/messaging/`
- [ ] T038 [US3] Verify Slice S5 and update replenishment docs in `tests/smoke/`, `docs/testing-strategy.md`, and `docs/acceptance-checklist.md`

**Checkpoint**: User Story 3 completes shortage awareness and coordination

---

## Phase 6: User Story 4 - Maintain Reference Data (Priority: P4)

**Goal**: Deliver optional central-admin UI for categories and headquarters

**Independent Test**: Central admin can manage categories and headquarters and downstream flows can use those records

- [ ] T039 [US4] Implement category management flow in `internal/reference/`, `internal/web/central/`, and `web/templates/central/reference/`
- [ ] T040 [US4] Implement headquarters management flow in `internal/reference/`, `internal/web/central/`, and `web/templates/central/reference/`
- [ ] T041 [US4] Verify Slice S6 and update reference-data docs in `tests/smoke/`, `docs/testing-strategy.md`, and `docs/acceptance-checklist.md`

**Checkpoint**: User Story 4 is delivered only if schedule allows

---

## Phase 7: Polish & Cross-Cutting Concerns

- [ ] T042 Finalize the cross-slice verification matrix and evidence register in `docs/testing-strategy.md` and `docs/acceptance-checklist.md`
- [ ] T043 Update project-level handoff references in `README.md`, `docs/plan.md`, and `docs/tasks.md` after the latest delivered slice

---

## Dependencies & Execution Order

### Phase Dependencies

- Setup must finish first
- Foundational must finish before story work
- User Story 1 starts after Foundational
- User Story 2 starts after User Story 1 shipment flow is in place
- User Story 3 starts after regional stock flow exists
- User Story 4 is late and cuttable

### Slice Dependencies

- `S0 -> S1 -> S2 -> S3 -> S4 -> S5`
- `S6` depends on the central-admin shell and may be deferred

### Batch Dependencies

- Batch 1: `T001-T019`
- Batch 2: `T020-T029`
- Batch 3: `T030-T038`
- Batch 4: `T039-T041`
- Final cross-cutting: `T042-T043`

### Finalization Rule

- `T042` runs after the latest delivered slice documentation task
- `T041` is part of that chain only if Slice `S6` is actually delivered

### TDD Ordering Rules

- TDD-critical tasks must write failing tests before implementation:
  - `T008`, `T014`, `T020`, `T025`, `T030`
- Verification tasks are explicit and cannot be skipped:
  - `T012`, `T018`, `T024`, `T029`, `T035`, `T038`, `T041`, `T042`
- Docs update is part of done condition for each delivered slice:
  - `T013`, `T019`, `T024`, `T029`, `T035`, `T038`, `T041`, `T043`

### Parallel Opportunities

- `T005` and `T006` can run in parallel after `T003`
- Batch 1 UI shell work may proceed after route skeletons are in place, but only after auth boundaries are fixed
- Later integration tasks can proceed after their slice backend and UI boundaries are in place

---

## Implementation Strategy

### MVP First

1. Complete `T001-T013`
2. Complete `T014-T019`
3. Stop and validate Batch 1 before moving to shipment work

### Incremental Delivery

1. Batch 1 proves access shell and first stock flow
2. Batch 2 proves shipment corridor and discrepancy semantics
3. Batch 3 proves shortage detection and replenishment behavior
4. Batch 4 is optional and cuttable

### Handoff Rule

Implementation chats should usually start from the next incomplete Batch 1 or
later task, but must always read:

- [docs/technical-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/technical-baseline.md)
- [docs/tasks.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/tasks.md)
- relevant slice section in this file

---

## Notes

- All task IDs are stable across `docs/tasks.md` and this file
- Batch 1 is the most implementation-ready by design
- Later slices are intentionally planning-ready, not over-elaborated
- No implementation chat may override the approved stack, data model, or slice order locally
