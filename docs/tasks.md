# Aid Accounting System MVP Tasks

## Purpose

This document is the project-level tasks and implementation handoff artifact for
the approved MVP. It gives the full dependency-ordered decomposition for the
entire MVP, while providing implementation-ready hardening for the nearest
delivery batch.

This file works together with:

- [specs/001-aid-logistics-mvp/tasks.md](/Users/dalependin/GolandProjects/aid-accounting-system/specs/001-aid-logistics-mvp/tasks.md)
  for Spec Kit-compatible execution ordering
- [docs/technical-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/technical-baseline.md)
  for fixed technical constraints
- [docs/ui-ux-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/ui-ux-baseline.md)
  for cross-slice user-facing interaction rules
- [specs/001-aid-logistics-mvp/plan.md](/Users/dalependin/GolandProjects/aid-accounting-system/specs/001-aid-logistics-mvp/plan.md)
  for slice order and delivery rationale

**Source of truth status**: approved project-level task and handoff artifact  
**Spec Kit execution mirror**: `specs/001-aid-logistics-mvp/tasks.md`

## Task Decomposition Inputs

### Approved Slices

- `S0`: Access shell and role boundaries
- `S1`: Central intake and central stock
- `S2`: Shipment creation and shipment photos
- `S3`: Regional reception and discrepancy handling
- `S4`: Regional distribution and low-stock alerts
- `S5`: Replenishment request and VK failure handling
- `S6`: Reference-data management screens
- `S7`: Admin-account management screens
- `S8`: VK peer auto-binding for admin accounts

### Slice Order and Dependencies

- Primary order: `S0 -> S1 -> S2 -> S3 -> S4 -> S5 -> S6 -> S7 -> S8`
- Remaining administrative slices after core logistics: `S6`, `S7`, `S8`
- Foundational work must complete before any slice implementation
- `S1` must complete before `S2`
- `S2` must complete before `S3`
- `S3` should complete before `S4` to keep regional stock flow realistic
- `S5` depends on the regional workflow context and is safest after `S4`

### Technical Baseline Constraints

- Go modular monolith only
- server-rendered HTML-first admin UI only
- `net/http` + `http.ServeMux`
- `html/template`
- `database/sql` + `pgx/v5` stdlib driver
- SQL-first migrations via `goose`
- cookie-backed server sessions with `scs/v2`
- PostgreSQL as the only transactional store
- movement ledger as stock source of truth
- protected local shipment-photo storage only
- VK as outbound integration boundary for logistics plus one narrow inbound
  callback for `S8` account binding only
- replenishment request remains transient and non-persisted

### TDD-Critical Areas

- role boundaries and headquarters scoping
- intake movement write and derived central stock
- shipment stock deduction
- reception discrepancy rules
- distribution stock decrease and non-negative enforcement
- low-stock threshold breach logic
- replenishment failure must not be treated as success
- admin-account creation/edit/deactivation invariants
- inactive-account authentication rejection and last-active-central-admin guard
- VK auto-bind token lifecycle, no-overwrite behavior, and private-dialog-only callback rules

### Documentation Obligations

- Update [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md)
  when a slice changes verification scope or evidence requirements
- Update [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md)
  when a slice reaches a testable acceptance milestone
- Update operator-facing docs when a slice changes setup, workflow, or runtime
  expectations
- Update `README.md` when a slice changes the canonical local demo workflow,
  available `make demo-*` entrypoints, or demo accounts/fixtures
- Update `tests/smoke/*.md` for the slice so it includes the demo command,
  accounts, and manual browser steps
- Update diagrams when the data model, runtime flow, or operator workflow
  changes materially
- Do not treat implementation as complete without verification evidence and doc
  sync
- Do not treat a delivered user-facing slice as complete without a runnable
  local demo path from a clean demo state

## Delivery Batches

### Batch 1

- Includes: `Setup`, `Foundational`, `S0`, `S1`
- Why chosen:
  - gives the earliest safe implementation start
  - fixes project bootstrap before domain growth
  - establishes auth, routing, logging, DB wiring, and first stock behavior
- Enables:
  - immediate implementation chat for access shell
  - immediate implementation chat for central intake and central stock
  - evidence-driven validation of the two most foundational risk areas:
    role boundaries and stock truth
- Risk reduced:
  - backend/frontend drift before first value
  - inconsistent auth/session patterns
  - accidental divergence on stock truth

### Batch 2

- Includes: `S2`, `S3`
- Why chosen:
  - closes shipment creation and regional reception as one logistics corridor
- Enables:
  - pending shipment flow
  - protected photo flow
  - discrepancy semantics and first VK notification path
- Risk reduced:
  - rework in shipment/reception boundaries
  - accidental introduction of partial reception or wrong discrepancy logic

### Pre-Batch 2 Reconciliation Hardening

- Includes: `S0 reconciliation`, `S1 reconciliation`, `Batch 1 UI localization`, `Batch 1 authenticated navigation-shell UX hardening`
- Why chosen:
  - manual verification of Batch 1 exposed issues that should not be carried
    into shipment work
  - it keeps the next shipment chat focused on shipment logic instead of mixing
    it with unresolved Batch 1 UX and scope gaps
- Enables:
  - visible logout path in the delivered UI
  - intake behavior aligned with the approved multi-line document model
  - Russian-only copy baseline before more UI is added
  - consistent path back to the headquarters workspace from delivered
    operational screens
- Risk reduced:
  - S2 starting on top of a partially reconciled Batch 1
  - further deepening of English UI copy in later slices
  - shipment work being blocked by reopened intake behavior debates
  - more screens inheriting a weak authenticated navigation shell

### Batch 3

- Includes: `H1`, `S4`, `S5`
- Why chosen:
  - hardens the code-architecture and testing baseline before future
    user-facing slices deepen the current structure
  - completes shortage detection and replenishment coordination after stock
    movement is already proven and the structural hardening gate is closed
- Enables:
  - explicit composition root and startup wiring
  - shared infra extraction before distribution and alert growth
  - regional operational completeness
  - alerting and explicit VK failure behavior
- Risk reduced:
  - delaying structural cleanup until too much code accumulates
  - architectural drift between future implementation chats
  - mixing notification semantics into core stock rules too early

### Batch 4

- Includes: `S6`, `S7`
- Why chosen:
  - it closes the remaining administrative self-service gap only after the core
    logistics chain is already proven
- Enables:
  - full operational self-service for reference data
  - full operational self-service for ongoing admin-account onboarding and
    maintenance after the first bootstrap account exists
- Risk reduced:
  - continued dependence on manual preload and direct database edits for normal
    day-to-day administration

### Batch 5

- Includes: `S8`
- Why chosen:
  - it closes the remaining manual VK-binding gap only after the central-admin
    account-management surface from `S7` exists
- Enables:
  - one-time VK auto-binding without manual numeric `peer_id` lookup
  - safer operational onboarding for admins who need routed VK messaging
- Risk reduced:
  - ad hoc manual `peer_id` collection during onboarding
  - accidental bind overwrite caused by late inbound VK events

## Minimum Artifact Package For Any Implementation Chat

Read before starting any slice:

- [AGENTS.md](/Users/dalependin/GolandProjects/aid-accounting-system/AGENTS.md)
- [docs/requirements.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/requirements.md)
- [docs/architecture.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/architecture.md)
- [docs/technical-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/technical-baseline.md)
- [docs/ui-ux-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/ui-ux-baseline.md)
- [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md)
- [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md)
- [specs/001-aid-logistics-mvp/plan.md](/Users/dalependin/GolandProjects/aid-accounting-system/specs/001-aid-logistics-mvp/plan.md)
- [specs/001-aid-logistics-mvp/tasks.md](/Users/dalependin/GolandProjects/aid-accounting-system/specs/001-aid-logistics-mvp/tasks.md)
- `README.md`
- relevant ADRs and diagrams for the slice

Implementation chats inherit project policy from this package. It should be
enough to reference these artifacts instead of repeating the full policy prompt.

When a new slice directly consumes an already delivered user-facing workflow,
the implementation chat must also read the latest delivered smoke/manual note
for that upstream slice. For `S3`, that includes
`tests/smoke/s2-shipment-creation.md`.

Each delivered user-facing slice must also leave behind:

- one canonical local demo command through `Makefile`
- hard-reset demo seed data for the slice
- a manual verification note in `tests/smoke/`
- updated README and acceptance/testing references if the local demo path changed
- UX/UI behavior aligned with `docs/ui-ux-baseline.md`

Implementation chats MUST NOT re-decide:

- stack and routing
- session model
- repo structure
- stock source of truth
- role visibility rules
- photo storage model
- replenishment persistence model

Implementation chats MUST escalate back to planning/spec flow if they need to:

- change route families or UI model away from HTML-first
- introduce a separate frontend app
- replace PostgreSQL or the movement ledger
- persist replenishment requests
- introduce partial reception
- change role-to-headquarters rules

## Current Delivery State

- `T001-T019F` are complete and already reflected in code, tests, smoke docs,
  and Batch 1 handoff artifacts.
- `T019G-T019L` are complete and close the full pre-`S2` Batch 1 reconciliation
  gate.
- `T020-T024` are complete and close Slice `S2` with shipment creation,
  protected shipment-photo handling, and the recorded local demo/manual
  package.
- `T025-T029` are complete and close Slice `S3` with regional reception,
  discrepancy handling, VK recipient routing through `user_account.vk_peer_id`,
  and the recorded local demo/manual package.
- `T029A` is complete and records the approved architecture-style and
  testing-style artifacts plus the pre-`S4` hardening gate in the canonical
  project documents.
- `T029E` is complete and records the `mockery` workflow plus `make test-cover`
  / `make mocks` command entrypoints for the hardening phase.
- `T030-T035` are complete and close `S4` with regional stock visibility,
  distribution, threshold management, low-stock UI visibility, VK alert
  routing, and the recorded demo/manual evidence package on top of the
  post-`H1` code baseline.
- `T036-T038` are now closed with transient replenishment messaging,
  visible failure/retry behavior, and the required `S5` demo/manual evidence
  package.
- The remaining approved frontier is now `S6` reference-data UI, `S7`
  admin-account management UI, `S8` VK peer auto-binding, and the final
  project-closeout tasks.
- The next implementation execution point is `T039`.

## Phase 1: Setup

### T001

- [x] T001 Create the approved root project skeleton in `cmd/server/`, `internal/`, `web/`, `db/migrations/`, `storage/uploads/shipments/`, and `tests/smoke/`
Type: backend
Detail level: implementation-ready
Depends on: none
Inputs / required context: technical baseline sections 2 and 3
Expected touched areas: `cmd/server/`, `internal/`, `web/`, `db/`, `storage/`, `tests/smoke/`
Expected outcome: repository shape matches the approved technical baseline and future slice tasks have stable target directories
Verification: directory structure matches `docs/technical-baseline.md`
Updates artifacts: none required beyond task completion trace
Done condition: all approved top-level implementation directories exist and match baseline naming

### T002

- [x] T002 Create baseline runtime scaffolding in `.env.example`, `Dockerfile`, `compose.yml`, and `Makefile`
Type: backend
Detail level: implementation-ready
Depends on: T001
Inputs / required context: technical baseline sections 2, 3, and 6
Expected touched areas: `.env.example`, `Dockerfile`, `compose.yml`, `Makefile`
Expected outcome: local development and one-server deployment scaffolding align with the approved stack and config model
Verification: file set covers Go app, PostgreSQL, storage root, and required environment variables from the technical baseline
Updates artifacts: none required beyond task completion trace
Done condition: runtime scaffolding exists and maps to the fixed environment/config conventions

### T003

- [x] T003 Establish application bootstrap and config-loading shell in `cmd/server/` and `internal/platform/`
Type: backend
Detail level: implementation-ready
Depends on: T001, T002
Inputs / required context: technical baseline sections 2, 3, and 6
Expected touched areas: `cmd/server/`, `internal/platform/`
Expected outcome: there is a single startup path for config, logging, DB, router, sessions, and storage wiring
Verification: bootstrap structure clearly separates entrypoint concerns from domain modules
Updates artifacts: none required beyond task completion trace
Done condition: future slices can plug into one approved startup path instead of creating their own wiring

## Phase 2: Foundational

### T004

- [x] T004 Add base migrations for `user_account`, `headquarters`, and `category` in `db/migrations/`
Type: backend
Detail level: implementation-ready
Depends on: T001, T002
Inputs / required context: requirements, technical baseline section 5
Expected touched areas: `db/migrations/`
Expected outcome: the minimum persisted reference and access model exists for Batch 1 slices
Verification: migration set covers local accounts, headquarters, and categories only, without reopening product scope
Updates artifacts: none required beyond task completion trace
Done condition: foundational tables required by access and intake flows are present in migrations

### T005

- [x] T005 [P] Establish shared database wiring and migration-runner integration in `internal/platform/` and `cmd/server/`
Type: backend
Detail level: implementation-ready
Depends on: T002, T003, T004
Inputs / required context: technical baseline sections 2 and 3
Expected touched areas: `internal/platform/`, `cmd/server/`
Expected outcome: all future slices use one database access and migration entry path
Verification: wiring clearly reflects `database/sql`, `pgx/v5`, and `goose` decisions
Updates artifacts: none required beyond task completion trace
Done condition: DB connection and migrations are part of the approved application bootstrap path

### T006

- [x] T006 [P] Establish structured request logging, request ID, and `GET /healthz` in `internal/platform/` and `internal/web/`
Type: backend
Detail level: implementation-ready
Depends on: T003
Inputs / required context: technical baseline sections 4 and 6
Expected touched areas: `internal/platform/`, `internal/web/`
Expected outcome: request logging and minimum operational visibility are in place before user-facing slices begin
Verification: logging and health endpoint cover the minimum fields fixed in the technical baseline
Updates artifacts: none required beyond task completion trace
Done condition: request path instrumentation and health route exist and follow baseline conventions

### T007

- [x] T007 Establish shared web layout, static asset shell, and route mount skeleton in `internal/web/`, `web/templates/`, and `web/static/`
Type: frontend
Detail level: implementation-ready
Depends on: T001, T003, T006
Inputs / required context: architecture, technical baseline sections 2, 3, and 4
Expected touched areas: `internal/web/`, `web/templates/`, `web/static/`
Expected outcome: central and regional pages can be added into one consistent HTML-first app shell
Verification: shell reflects server-rendered desktop-first baseline and avoids SPA-specific assumptions
Updates artifacts: none required beyond task completion trace
Done condition: route skeleton and shared layout exist for future central and regional pages

## Slice Block

### Slice ID: S0
Slice name: Access shell and role boundaries
Goal: Give both roles a safe entry into the system with explicit scoping
Scenario covered: Central admin and regional admin sign in and land in their allowed workspace only
Relevant architecture context: access module, local accounts, session middleware, route-family separation, HTML-first login flow
Constraints: no external auth, no JWT-first browser flow, regional admin bound to one headquarters, central and regional route families remain separate
Batch: Batch 1
Independent validation target: a regional admin cannot access central routes or another headquarters context; a central admin can authenticate and reach central workspace
Task list:

#### T008

- [x] T008 Write failing access and scoping tests in `internal/access/*_test.go` and `tests/smoke/`
Type: verification
Detail level: implementation-ready
Depends on: T004, T005, T006, T007
Inputs / required context: requirements actor rules, technical baseline sections 4, 5, 6, and 7
Expected touched areas: `internal/access/*_test.go`, `tests/smoke/`
Expected outcome: failing tests define login, role gating, headquarters scoping, and forbidden-route behavior before implementation
Verification: tests fail for missing auth/session and missing role protection before implementation work starts
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md)
Done condition: failing tests cover central route access, regional route access, forbidden access, and headquarters scoping

#### T009

- [x] T009 Implement account lookup, password verification, and session-backed auth service in `internal/access/`
Type: backend
Detail level: implementation-ready
Depends on: T004, T005, T008
Inputs / required context: technical baseline sections 2, 5, 6, and 7
Expected touched areas: `internal/access/`
Expected outcome: local account authentication uses PostgreSQL-backed users and server-side sessions only
Verification: T008 coverage starts passing for successful authentication and failed credential paths
Updates artifacts: none required beyond task completion trace
Done condition: auth service matches the approved local-account and cookie-session baseline

#### T010

- [x] T010 Implement login, logout, and auth middleware in `internal/web/` and `internal/access/`
Type: backend
Detail level: implementation-ready
Depends on: T007, T009
Inputs / required context: technical baseline sections 2, 4, 6, and 7
Expected touched areas: `internal/web/`, `internal/access/`, `web/templates/`
Expected outcome: the app exposes `GET/POST /login`, `POST /logout`, and guarded route families
Verification: T008 coverage passes for anonymous redirect, authenticated access, and forbidden-route behavior
Updates artifacts: none required beyond task completion trace
Done condition: approved auth boundaries are enforced by middleware instead of page-level convention only

#### T011

- [x] T011 Implement central and regional landing screens, navigation shell, and role-aware workspace entry in `internal/web/central/`, `internal/web/regional/`, and `web/templates/`
Type: frontend
Detail level: implementation-ready
Depends on: T007, T010
Inputs / required context: requirements interface rules, architecture, technical baseline sections 3, 4, and 7
Expected touched areas: `internal/web/central/`, `internal/web/regional/`, `web/templates/`
Expected outcome: each role lands in the correct workspace and sees only the correct navigation context
Verification: T008 coverage and manual smoke checks confirm correct landing pages and missing cross-role navigation
Updates artifacts: none required beyond task completion trace
Done condition: UI shell for both roles exists and respects approved visibility rules

#### T012

- [x] T012 Verify Slice S0 through package tests and a role-routing smoke scenario in `internal/access/*_test.go` and `tests/smoke/`
Type: verification
Detail level: implementation-ready
Depends on: T009, T010, T011
Inputs / required context: S0 independent validation target, testing strategy
Expected touched areas: `internal/access/*_test.go`, `tests/smoke/`
Expected outcome: Batch 1 has evidence that access shell and role boundaries are working before stock flows begin
Verification: passing automated tests plus one smoke scenario covering both roles and forbidden access
Updates artifacts: [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md)
Done condition: Slice S0 has explicit evidence for auth, role separation, and headquarters scoping

#### T013

- [x] T013 Update Batch 1 docs for login, roles, and implementation evidence in `docs/testing-strategy.md` and `docs/acceptance-checklist.md`
Type: docs
Detail level: implementation-ready
Depends on: T012
Inputs / required context: actual verification evidence from S0
Expected touched areas: `docs/testing-strategy.md`, `docs/acceptance-checklist.md`
Expected outcome: future implementation chats can see exactly what has already been verified in Batch 1
Verification: docs reflect S0 behavior, evidence, and remaining risks
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md), [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md)
Done condition: S0 verification and acceptance notes are persisted in repo artifacts

### Slice ID: S1
Slice name: Central intake and central stock
Goal: Deliver the first stock-affecting business flow with visible result
Scenario covered: Central admin registers intake and sees central stock update through ledger-derived balance
Relevant architecture context: movement ledger as stock truth, central-only stock visibility, HTML form submission, central route family
Constraints: no donor fields, no expiration, no editable stock counters, confirmation before finalization
Batch: Batch 1
Independent validation target: central intake creates movement history and updates central stock view without exposing regional stock
Task list:

#### T014

- [x] T014 [US1] Write failing tests for intake registration, movement-entry write, and derived central stock in `internal/logistics/*_test.go` and `internal/inventory/*_test.go`
Type: verification
Detail level: implementation-ready
Depends on: T005, T007, T012
Inputs / required context: requirements business rules, technical baseline sections 5, 6, and 7
Expected touched areas: `internal/logistics/*_test.go`, `internal/inventory/*_test.go`
Expected outcome: failing tests define central intake behavior before persistence and UI implementation
Verification: tests fail for missing intake write path, missing movement entries, and missing stock derivation
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md)
Done condition: failing tests cover intake success, category/unit usage, and resulting stock visibility

#### T015

- [x] T015 [US1] Add `intake`, `intake_line`, and `movement_entry` migrations in `db/migrations/`
Type: backend
Detail level: implementation-ready
Depends on: T004, T014
Inputs / required context: technical baseline section 5, ADR-004
Expected touched areas: `db/migrations/`
Expected outcome: Batch 1 persistence supports intake documents and append-only stock movement records
Verification: migration set matches the approved persisted objects and excludes out-of-scope data
Updates artifacts: none required beyond task completion trace
Done condition: schema support exists for intake records and movement-ledger entries

#### T016

- [x] T016 [US1] Implement intake write path and central stock query in `internal/logistics/` and `internal/inventory/`
Type: backend
Detail level: implementation-ready
Depends on: T014, T015
Inputs / required context: technical baseline sections 5, 6, and 7
Expected touched areas: `internal/logistics/`, `internal/inventory/`
Expected outcome: intake registration writes business document plus movement entries and central stock is derived from the ledger
Verification: T014 coverage passes for write-path and stock-derivation behavior
Updates artifacts: none required beyond task completion trace
Done condition: central intake behavior matches the approved stock source-of-truth model

#### T017

- [x] T017 [US1] Implement central stock page, intake form, and confirmation/validation UX in `internal/web/central/` and `web/templates/central/`
Type: frontend
Detail level: implementation-ready
Depends on: T011, T016
Inputs / required context: requirements interface rules, technical baseline sections 4 and 7
Expected touched areas: `internal/web/central/`, `web/templates/central/`
Expected outcome: central admin can open a stock view, submit intake, confirm the action, and receive validation feedback
Verification: manual smoke plus T014-backed behavior checks confirm the central flow is reachable and correct
Updates artifacts: none required beyond task completion trace
Done condition: UI supports the complete central intake -> central stock scenario without external tools

#### T018

- [x] T018 [US1] Verify Slice S1 with package tests and a central intake smoke scenario in `internal/logistics/*_test.go`, `internal/inventory/*_test.go`, and `tests/smoke/`
Type: verification
Detail level: implementation-ready
Depends on: T016, T017
Inputs / required context: S1 independent validation target, testing strategy
Expected touched areas: `internal/logistics/*_test.go`, `internal/inventory/*_test.go`, `tests/smoke/`
Expected outcome: Batch 1 has explicit evidence that the first stock-affecting slice works end to end
Verification: passing tests plus smoke scenario for intake -> stock update
Updates artifacts: [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md)
Done condition: Slice S1 is independently demonstrable and verified

#### T019

- [x] T019 [US1] Update Batch 1 docs for intake, stock truth, and verification evidence in `docs/testing-strategy.md`, `docs/acceptance-checklist.md`, and `README.md`
Type: docs
Detail level: implementation-ready
Depends on: T018
Inputs / required context: actual verification evidence from S1
Expected touched areas: `docs/testing-strategy.md`, `docs/acceptance-checklist.md`, `README.md`
Expected outcome: the first implementation batch leaves behind durable handoff artifacts for later slice chats
Verification: docs reflect ledger-based stock truth, intake behavior, and current verification coverage
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md), [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md), `README.md`
Done condition: Batch 1 implementation state is understandable without relying on chat memory

### Slice ID: S1*
Slice name: Schema hardening and stock-truth enforcement
Goal: Harden the approved schema so ledger truth, role scoping, and document traceability are enforced structurally before shipment work begins
Scenario covered: The database rejects invalid role/headquarters assignments, invalid central-intake ownership, mutable ledger history, and weak ledger-to-document linkage
Relevant architecture context: append-only movement ledger, derived stock balances, central-only intake, per-headquarters stock, history-preserving writes
Constraints: no new product features, no editable stock counters, no polymorphic `reference_type/reference_id`, duplicate same-category document lines remain allowed
Batch: Batch 1
Independent validation target: schema-level tests prove append-only ledger enforcement, strong line-level traceability, immutable category units, and preserved `S0`/`S1` behavior
Task list:

#### T019A

- [x] T019A [US1*] Update approved planning artifacts to insert Slice `S1*`, document line-level ledger traceability, and record the hardened schema decisions in docs and diagrams
Type: docs
Detail level: implementation-ready
Depends on: T019
Inputs / required context: schema review findings, technical baseline sections 5, 6, and 7, ADR-004
Expected touched areas: `docs/tasks.md`, `specs/001-aid-logistics-mvp/tasks.md`, `docs/technical-baseline.md`, `docs/architecture.md`, `docs/diagrams/`
Expected outcome: approved artifacts explicitly require DB-enforced append-only ledger truth, explicit line-level FKs, immutable category units, integer quantities, and duplicate same-category lines within one document
Verification: docs consistently describe `S1*` as a gating slice before `S2`
Updates artifacts: [docs/technical-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/technical-baseline.md), [docs/architecture.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/architecture.md), diagrams, and a new ADR
Done condition: future implementation chats no longer need to infer the hardened schema model from review notes alone

#### T019B

- [x] T019B [US1*] Write failing DB-facing tests for schema invariants, append-only ledger enforcement, and retained duplicate-line support
Type: verification
Detail level: implementation-ready
Depends on: T019A
Inputs / required context: hardened schema decisions from `S1*`
Expected touched areas: DB-facing test files under `internal/` and `tests/`
Expected outcome: tests fail before schema hardening begins and define the required database invariants precisely
Verification: tests fail for invalid role/headquarters assignments, invalid central-intake ownership, mutable ledger rows, weak source linkage, zero quantity delta, and category unit mutation
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md)
Done condition: failing tests prove the current schema is insufficient and define the exact hardened target

#### T019C

- [x] T019C [US1*] Add schema-hardening migrations for strong ledger line FKs, append-only enforcement, immutable category units, and role/headquarters invariants
Type: backend
Detail level: implementation-ready
Depends on: T019B
Inputs / required context: T019B failing tests, technical baseline sections 5, 6, and 7
Expected touched areas: `db/migrations/`
Expected outcome: the database structurally enforces approved stock-truth and scoping invariants instead of relying on application code alone
Verification: T019B coverage passes at the schema level and existing S0/S1 schema expectations remain intact
Updates artifacts: none required beyond task completion trace
Done condition: weak polymorphic ledger references are removed and the approved hardened schema exists in migrations

#### T019D

- [x] T019D [US1*] Adapt access, logistics, and inventory code to the hardened schema without changing user-visible `S0`/`S1` behavior
Type: backend
Detail level: implementation-ready
Depends on: T019C
Inputs / required context: hardened migrations and existing S0/S1 behavior
Expected touched areas: `internal/access/`, `internal/logistics/`, `internal/inventory/`, and any shared platform wiring affected by schema contracts
Expected outcome: intake writes business documents first, then writes ledger rows linked to exact source lines, while auth and stock screens behave as before
Verification: package tests cover the updated write path and stock derivation against the hardened schema contract
Updates artifacts: none required beyond task completion trace
Done condition: production code matches the new schema without widening scope or changing visible S0/S1 behavior

#### T019E

- [x] T019E [US1*] Re-verify `S0` and `S1` after schema hardening with package tests, smoke scenarios, and full-suite verification
Type: verification
Detail level: implementation-ready
Depends on: T019D
Inputs / required context: passing schema and application behavior from `S1*`
Expected touched areas: `internal/access/*_test.go`, `internal/logistics/*_test.go`, `internal/inventory/*_test.go`, `tests/smoke/`
Expected outcome: the corrective slice proves it did not break earlier accepted behavior
Verification: targeted package tests, `S0` smoke, `S1` smoke, and final `go test ./...`
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md)
Done condition: fresh evidence shows `S0` and `S1` remain correct under the hardened schema

#### T019F

- [x] T019F [US1*] Record `S1*` verification evidence and make it the gating dependency before `S2`
Type: docs
Detail level: implementation-ready
Depends on: T019E
Inputs / required context: actual verification evidence from `S1*`
Expected touched areas: `docs/testing-strategy.md`, `docs/acceptance-checklist.md`, `README.md`
Expected outcome: the repository explicitly records that `S2` is blocked until `S1*` is green
Verification: docs reflect the hardened schema model, verification evidence, and the updated handoff gate for `T020`
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md), [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md), `README.md`
Done condition: Batch 2 entry conditions are documented and no later slice is expected to work from the old weak schema

### Slice ID: S1R
Slice name: Batch 1 reconciliation hardening
Goal: Close manual Batch 1 findings so shipment work starts from a reconciled UI and artifact baseline
Scenario covered: Authenticated users can log out visibly, return from operational screens to the headquarters workspace, one intake can contain multiple lines, and delivered Batch 1 UI copy is Russian
Relevant architecture context: existing S0/S1/S1* code only; no new product scope; same HTML-first monolith
Constraints: do not reopen architecture, do not weaken ledger rules, do not defer Russian UI policy for already delivered screens
Batch: Pre-Batch 2 hardening
Independent validation target: Batch 1 manual demo flow is repeatable with visible logout, clear return to workspace, coherent placement of workspace-home/logout controls, multi-line intake, Russian UI copy, updated smoke notes, and reopened acceptance items closed again
Task list:

#### T019G

- [x] T019G [US0/US1] Add a visible logout entry point to authenticated Batch 1 screens and align S0 manual verification with the real UI path
Type: frontend
Detail level: implementation-ready
Depends on: T019F
Inputs / required context: S0 smoke docs, acceptance findings, Russian-only UI policy
Expected touched areas: `internal/web/`, `internal/web/central/`, `internal/web/regional/`, `web/templates/`
Expected outcome: users can log out through an explicit UI control instead of relying on a hidden route
Verification: logout is reachable in manual demo flow and remains protected by the existing POST-only route behavior
Updates artifacts: `tests/smoke/s0-role-routing.md`, [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md), [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md)
Done condition: Batch 1 authenticated screens expose a visible logout control and S0 manual verification no longer depends on route guessing

#### T019H

- [x] T019H [US1] Expand the central intake flow so one intake supports one or more lines while preserving confirmation and ledger traceability
Type: backend
Detail level: implementation-ready
Depends on: T019G
Inputs / required context: approved intake/intake_line model, S1 manual finding, technical baseline sections 5 and 6
Expected touched areas: `internal/logistics/`, `internal/inventory/`, `internal/web/central/`, `web/templates/central/`, related tests
Expected outcome: the implemented S1 flow matches the approved multi-line intake document model instead of a permanently single-line form
Verification: failing tests first for multi-line intake, plus demo/manual proof that one confirmed intake can register multiple category lines
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md), [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md), `tests/smoke/s1-central-intake.md`
Done condition: one intake can submit and confirm multiple lines without weakening ledger-based stock truth

#### T019I

- [x] T019I [US0/US1] Localize delivered Batch 1 web UI copy to Russian and apply the approved stock-table presentation adjustments while touching the same screens
Type: frontend
Detail level: implementation-ready
Depends on: T019H
Inputs / required context: Russian-only UI policy, manual finding on stock-table order
Expected touched areas: `web/templates/`, `internal/web/`, `internal/web/central/`, `internal/web/regional/`, `web/static/`
Expected outcome: delivered login, workspace, stock, and intake screens present Russian user-facing copy consistently
Verification: manual Batch 1 demo paths no longer expose English labels/headings/messages; stock table order follows the approved UI wording decision
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md), [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md), `README.md`, `tests/smoke/*.md`
Done condition: current Batch 1 UI copy is Russian and manual verification wording matches the UI

#### T019J

- [x] T019J [US0/US1] Re-verify reconciled Batch 1 behavior, close reopened acceptance items, and then unlock `S2`
Type: verification
Detail level: implementation-ready
Depends on: T019I
Inputs / required context: reconciled S0/S1 implementation plus updated smoke notes
Expected touched areas: related package tests, `tests/smoke/`, [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md), [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md), `README.md`
Expected outcome: the repository records the first Batch 1 reconciliation pass after the original manual findings and makes any remaining pre-`S2` UX gaps explicit
Verification: targeted package tests, `S0` smoke, `S1` smoke, final `go test ./...`, and updated manual demo notes
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md), [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md), `README.md`, [specs/001-aid-logistics-mvp/tasks.md](/Users/dalependin/GolandProjects/aid-accounting-system/specs/001-aid-logistics-mvp/tasks.md)
Done condition: the first Batch 1 reconciliation pass is recorded and any further pre-`S2` UX findings are explicit in the handoff artifacts

#### T019K

- [x] T019K [US0/US1] Harden the authenticated Batch 1 navigation shell so stock and intake screens provide a clear path back to the headquarters workspace and the logout control sits in a consistent, visually coherent place
Type: frontend
Detail level: implementation-ready
Depends on: T019J
Inputs / required context: manual findings on missing back-navigation and awkward logout placement, Russian-only UI policy, approved Batch 1 route families
Expected touched areas: `internal/web/`, `internal/web/central/`, `internal/web/regional/`, `web/templates/`, `web/static/`, related web tests
Expected outcome: delivered Batch 1 operational screens no longer strand the user away from the workspace and the shared authenticated shell feels consistent enough to reuse for later slices
Verification: manual demo proves that stock and intake screens expose an explicit way back to the role workspace and that logout remains obvious without looking misplaced
Updates artifacts: `tests/smoke/s0-role-routing.md`, `tests/smoke/s1-central-intake.md`, [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md), [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md)
Done condition: Batch 1 authenticated navigation shell exposes workspace-return actions on delivered operational screens and a consistent placement for logout

#### T019L

- [x] T019L [US0/US1] Re-verify the hardened Batch 1 navigation shell, close the remaining pre-`S2` acceptance items, and then unlock `S2`
Type: verification
Detail level: implementation-ready
Depends on: T019K
Inputs / required context: hardened Batch 1 templates/navigation, updated smoke notes, pre-S2 acceptance gate
Expected touched areas: related web tests, `tests/smoke/`, [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md), [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md), `README.md`
Expected outcome: the repository records Batch 1 UX reconciliation as green and makes `S2` the next unambiguous start point
Verification: targeted web/package checks, `S0` smoke, `S1` smoke, final relevant verification commands, and updated manual demo notes
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md), [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md), `README.md`, [specs/001-aid-logistics-mvp/tasks.md](/Users/dalependin/GolandProjects/aid-accounting-system/specs/001-aid-logistics-mvp/tasks.md)
Done condition: all pre-`S2` Batch 1 UX findings are closed in evidence and `S2` is the next clean start point

### Slice ID: S2
Slice name: Shipment creation and shipment photos
Goal: Allow the center to dispatch aid and attach optional shipment photos
Scenario covered: Central admin creates a pending shipment with zero or more photos and central stock decreases accordingly
Relevant architecture context: central route family, movement ledger, protected local photo storage, authorized `/photos/...` access
Constraints: no public photo URLs, no previews by default, no image-processing subsystem
Batch: Batch 2
Independent validation target: shipment creation decreases central stock, creates a pending shipment, and attached photos are accessible only through authorized on-demand access
Task list:

#### T020

- [x] T020 [US1] Write or extend failing tests for shipment stock deduction and pending-shipment visibility in `internal/logistics/*_test.go` and `internal/inventory/*_test.go`
Type: verification
Detail level: implementation-ready
Depends on: T019L
Inputs / required context: S2 slice plan, technical baseline sections 4, 5, and 7
Expected touched areas: `internal/logistics/*_test.go`, `internal/inventory/*_test.go`
Expected outcome: shipment behavior is defined test-first before implementation
Verification: tests fail before shipment implementation begins
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md)
Done condition: failing tests define shipment stock effects, pending-shipment visibility, and the stock-out movement shape expected after `S1*`

#### T021

- [x] T021 [US1] Add `shipment`, `shipment_line`, and `shipment_photo` persistence support in `db/migrations/`, `internal/logistics/`, and `internal/media/`
Type: backend
Detail level: implementation-ready
Depends on: T020
Inputs / required context: technical baseline sections 3, 5, and 7
Expected touched areas: `db/migrations/`, `internal/logistics/`, `internal/media/`
Expected outcome: persistence supports shipment documents, lines, and photo metadata
Verification: migrations and repositories align with the approved persisted objects, preserve the hardened ledger model, and do not introduce public-media assumptions
Updates artifacts: [docs/diagrams/domain-model.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/domain-model.mmd) if the approved shipment object graph needs diagram-level sync
Done condition: shipment and photo persistence layer exists within approved module boundaries and is ready for the web flow without reopening data-model decisions

#### T022

- [x] T022 [US1] Implement shipment creation flow and pending-shipment pages in `internal/web/central/`, `web/templates/central/`, and `internal/logistics/`
Type: frontend
Detail level: implementation-ready
Depends on: T021
Inputs / required context: requirements, technical baseline sections 4 and 7, `docs/ui-ux-baseline.md`
Expected touched areas: `internal/web/central/`, `web/templates/central/`, `internal/logistics/`
Expected outcome: central admin can create shipments from available central stock, see them pending reception, stay inside the approved Russian-language HTML flow, and understand where to act next
Verification: flow matches approved stock-deduction and pending-shipment rules, keeps confirmation behavior explicit, uses Russian user-facing UI copy, and provides clear navigation plus visible success/empty states
Updates artifacts: `README.md` if the local demo workflow changes for the first shipment slice
Done condition: central shipment flow exists end to end without leaving the approved route family or the Russian-only UI policy

#### T023

- [x] T023 [US1] Implement protected shipment photo upload and on-demand photo access in `internal/media/`, `internal/web/`, and `storage/uploads/shipments/`
Type: integration
Detail level: implementation-ready
Depends on: T021, T022
Inputs / required context: ADR-003, technical baseline sections 2, 4, and 7
Expected touched areas: `internal/media/`, `internal/web/`, `storage/uploads/shipments/`
Expected outcome: shipment photos can be attached and opened only through authorized app handlers
Verification: access checks prove photos are not publicly exposed, are not shown by default, and remain readable only through authorized on-demand access
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md), `tests/smoke/` if photo access changes the manual path
Done condition: photo handling matches approved storage and access rules and is ready for slice-level smoke/demo verification

#### T024

- [x] T024 [US1] Verify Slice S2 and update shipment/photo docs in `tests/smoke/`, `docs/testing-strategy.md`, and `docs/acceptance-checklist.md`
Type: docs
Detail level: implementation-ready
Depends on: T023
Inputs / required context: S2 independent validation target
Expected touched areas: `tests/smoke/`, `docs/testing-strategy.md`, `docs/acceptance-checklist.md`
Expected outcome: shipment creation and photo behavior are validated and recorded for future chats with a real local demo/manual package, including UX/UI evidence
Verification: smoke scenario covers create shipment -> pending shipment -> authorized photo open, plus `make demo-s2`, Russian manual note expectations, and observable navigation/confirmation/state behavior are recorded
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md), [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md), `README.md`, `tests/smoke/`
Done condition: Slice S2 has stable verification, Russian manual demo notes, and documentation coverage

### Slice ID: S3
Slice name: Regional reception and discrepancy handling
Goal: Finalize inbound shipments in the region and capture discrepancy behavior correctly
Scenario covered: Regional admin receives a shipment in one action, actual quantity drives stock, and discrepancy notifies central admin
Relevant architecture context: regional route family, one-step reception, post-`S2` pending shipment model, movement ledger, VK discrepancy notification, persisted `vk_peer_id` routing, and no partial reception
Constraints: no partial reception, no shortage return to central stock, no reconciliation workflow, no regional shipment-photo viewer, `actual_quantity` must stay in the integer range `0..shipped_quantity`, and committed reception is not rolled back by a later VK failure
Batch: Batch 2
Independent validation target: regional reception finalizes once, updates stock by actual quantity, leaves missing quantity only as discrepancy outcome, and triggers VK discrepancy notification
Required artifacts to read before implementation: [AGENTS.md](/Users/dalependin/GolandProjects/aid-accounting-system/AGENTS.md), [docs/technical-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/technical-baseline.md), [docs/ui-ux-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/ui-ux-baseline.md), [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md), [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md), [specs/001-aid-logistics-mvp/spec.md](/Users/dalependin/GolandProjects/aid-accounting-system/specs/001-aid-logistics-mvp/spec.md), `README.md`, and `tests/smoke/s2-shipment-creation.md`
What is fixed and must not be re-decided locally: shipment stock decreases at creation time, shipment status changes from `pending` to `received` only once, discrepancy notifies all `central_admin` users of the origin headquarters, recipients are resolved through stored `user_account.vk_peer_id` values rather than nicknames or a global peer id, over-receipt is rejected, regional photo access is excluded from MVP, and VK send failure after a committed reception is operationally non-blocking
Task list:

#### T025

- [x] T025 [US2] Write failing tests for regional reception scope, one-time finalization, actual-quantity validation, and discrepancy stock rules in `internal/logistics/*_test.go`, `internal/inventory/*_test.go`, and any required scope tests under `internal/web/*_test.go`
Type: verification
Detail level: implementation-ready
Depends on: T024
Inputs / required context: post-`S2` shipment model, [docs/technical-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/technical-baseline.md), FR-009..FR-013, FR-032, FR-033, UIR-007, UIR-012..UIR-014, and the rule that `actual_quantity` stays within `0..shipped_quantity`
Expected touched areas: `internal/logistics/*_test.go`, `internal/inventory/*_test.go`, and scope/route-related tests if needed in `internal/web/*_test.go`
Expected outcome: failing tests define receive-once behavior, destination-headquarters-only access, actual-received stock increase, shortage staying out of all stock balances, over-receipt rejection, and shipment status transition to `received`
Verification: tests fail before reception implementation begins
Updates artifacts: none required beyond task completion trace
Done condition: domain behavior for reception and discrepancy is fully locked test-first and leaves no local ambiguity for implementation

#### T026

- [x] T026 [US2] Add reception aggregate persistence and status-transition support on top of the post-`S2` shipment model in `db/migrations/`, `internal/logistics/`, and any needed schema-invariant tests
Type: backend
Detail level: implementation-ready
Depends on: T025
Inputs / required context: existing `shipment`, `shipment_line`, `movement_entry`, planned `shipment_reception` aggregate, and already-present `shipment_reception_line` / ledger hooks
Expected touched areas: `db/migrations/`, `internal/logistics/`, and maybe `internal/platform/schema_invariants_test.go`
Expected outcome: one `shipment_reception` per shipment, one reception line per shipped line, actual quantities persisted, shipment marked `received`, and regional stock movement entries able to reference reception lines
Verification: persistence shape aligns with the one-final-reception rule, does not invent a second stock-truth path, and keeps reception inside approved module boundaries
Updates artifacts: [docs/diagrams/domain-model.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/domain-model.mmd) only if a diagram-level sync becomes necessary
Done condition: the reception aggregate can be implemented without local data-model invention or reopening shipment semantics

#### T027

- [x] T027 [US2] Implement `/regional/shipments` list and `/regional/shipments/{shipmentID}/receive` flow with confirmation, Russian UX, and discrepancy result states in `internal/web/regional/`, `web/templates/regional/`, `internal/logistics/`, and `internal/inventory/`
Type: frontend
Detail level: implementation-ready
Depends on: T026
Inputs / required context: requirements, technical baseline sections 4 and 7, [docs/ui-ux-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/ui-ux-baseline.md), regional route family, no regional photo access, and explicit confirmation before final receive
Expected touched areas: `internal/web/regional/`, `web/templates/regional/`, `internal/logistics/`, `internal/inventory/`
Expected outcome: regional admin sees a pending-shipment list for the assigned headquarters only, gets a meaningful empty state when nothing is awaiting reception, can compare expected vs actual values in a readable table, and can complete one final reception action without ambiguity
Verification: UI and domain behavior stay within approved discrepancy and scoping rules, keep confirmation explicit, provide clear navigation back to the regional workspace, show Russian validation text for impossible inputs, distinguish exact-receipt vs discrepancy success states, and do not expose a hidden regional shipment-photo viewer
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md) if the manual path changes while implementing the flow
Done condition: the regional reception UX works end to end for the assigned headquarters only and does not leak scope or interaction decisions to the implementation chat

#### T028

- [x] T028 [US2] Implement the discrepancy-notification adapter for all `central_admin` users of the origin headquarters using persisted `user_account.vk_peer_id` bindings in `db/migrations/`, `internal/access/`, `internal/messaging/`, `internal/platform/`, and any required orchestration code under `internal/logistics/`
Type: integration
Detail level: implementation-ready
Depends on: T027
Inputs / required context: technical baseline sections 2, 4, and 7, discrepancy exists when at least one line has `actual_quantity < shipped_quantity`, recipients are all `central_admin` users of the origin central headquarters with configured `vk_peer_id`, and committed reception must remain successful even if VK send fails afterward
Expected touched areas: `db/migrations/`, `internal/access/`, `internal/messaging/`, `internal/platform/`, and any required discrepancy orchestration under `internal/logistics/`
Expected outcome: discrepancy triggers outbound notification after reception commit, recipient resolution uses persisted `vk_peer_id` bindings, missing bindings are skipped and logged operationally, inventory truth stays in the ledger, and VK failure does not roll back stock
Verification: success, partial-recipient, and no-reachable-recipient paths are covered and notification behavior remains isolated from stock truth
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md)
Done condition: discrepancy notification behavior is wired according to the approved VK boundary and leaves no ambiguity about persisted recipient bindings or VK-failure semantics

#### T029

- [x] T029 [US2] Verify Slice `S3`, add `make demo-s3`, and record manual discrepancy evidence plus docs sync in `tests/smoke/`, [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md), [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md), `README.md`, and demo seed/catalog artifacts if needed
Type: docs
Detail level: implementation-ready
Depends on: T028
Inputs / required context: S3 independent validation target, UX/UI baseline, and testing/acceptance policy
Expected touched areas: `tests/smoke/`, [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md), [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md), `README.md`, and demo seed/catalog docs if needed
Expected outcome: `S3` has a canonical `make demo-s3` command, seeded pending shipments for both exact receipt and discrepancy receipt, a Russian manual runbook, and synchronized artifacts for the next chat
Verification: smoke/demo coverage includes pending shipments visible, exact receipt, discrepancy receipt, repeated-receive rejection, empty pending-shipments state after seeded shipments are finalized, and the final quality-gate command set
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md), [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md), `README.md`, and `tests/smoke/`
Done condition: Slice `S3` has durable automated/manual evidence, docs sync, self-review traceability, and a stable handoff package for future chats

### Slice ID: H1
Slice name: Architecture and test-style hardening
Goal: Fix the project-wide code-architecture and unit-test conventions before future slices deepen the current structure
Scenario covered: The repository gains explicit architecture-style and testing-style artifacts, a clearer composition-root target, shared SQL transaction infrastructure moves toward `internal/platform/`, touched packages are prepared for consumer-owned interfaces and smaller files, and the hardening phase leaves `S0-S3` behavior intact
Relevant architecture context: modular monolith, HTML-first UI, manual DI through `internal/platform/`, selective ports/adapters, and no overengineering
Constraints: no product-scope expansion, no full clean-architecture rewrite, no mass package reorganization, no lowering of coverage, no loss of already implemented test scenarios
Batch: Pre-S4 hardening
Independent validation target: the codebase is ready for structural refactoring without local re-planning and the next implementation chat can harden code structure while proving zero regression across `S0-S3`
Task list:

#### T029A

- [x] T029A [H1] Approve the architecture-style and testing-style baseline, add the supporting ADR/diagram, and synchronize the project-level handoff artifacts before code refactoring begins
Type: docs
Detail level: implementation-ready
Depends on: T029
Inputs / required context: approved H1 phase plan, [docs/architecture.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/architecture.md), [docs/technical-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/technical-baseline.md), [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md), [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md), [docs/plan.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/plan.md), and `README.md`
Expected touched areas: `AGENTS.md`, `docs/architecture.md`, `docs/architecture-style.md`, `docs/testing-style.md`, `docs/technical-baseline.md`, `docs/testing-strategy.md`, `docs/acceptance-checklist.md`, `docs/domain-glossary.md`, `docs/plan.md`, `specs/001-aid-logistics-mvp/plan.md`, `docs/tasks.md`, `specs/001-aid-logistics-mvp/tasks.md`, `docs/diagrams.md`, `docs/diagrams/code-architecture.mmd`, `docs/adr/`, and `README.md`
Expected outcome: the repository has a canonical written source for manual DI, consumer-owned interfaces, small focused files, anti-overengineering rules, and the pre-`S4` hardening gate
Verification: artifact chain consistently points future chats to the new architecture/testing-style documents and updates the next execution point away from `T030`
Updates artifacts: all H1 planning and handoff artifacts named above
Done condition: future implementation chats no longer need to invent code-structure rules or test-style rules locally

#### T029B

- [x] T029B [H1] Refactor startup assembly into an explicit composition root and runtime wiring in `internal/platform/` while keeping `cmd/server/main.go` thin
Type: backend
Detail level: implementation-ready
Depends on: T029A
Inputs / required context: [docs/architecture-style.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/architecture-style.md), [docs/technical-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/technical-baseline.md), and current startup wiring in `internal/platform/app.go`
Expected touched areas: `cmd/server/main.go`, `internal/platform/app.go`, `internal/platform/container.go`, `internal/platform/wiring.go`, and related `internal/platform/*_test.go`
Expected outcome: the runtime host remains stable but dependency assembly becomes explicit, focused, and easier to extend for future slices
Verification: startup wiring still assembles the current `S0-S3` graph correctly and remains compatible with `GET /healthz`, demo startup, and existing smoke paths
Updates artifacts: [docs/architecture-style.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/architecture-style.md) and [docs/diagrams/code-architecture.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/code-architecture.mmd) only if implementation reveals a needed sync
Done condition: startup composition is explicit in `internal/platform/` and business modules are no longer assembled through one long inline graph in `app.go`

#### T029C

- [x] T029C [H1] Move shared SQL transaction infrastructure out of `internal/logistics/` into `internal/platform/` without changing behavior
Type: backend
Detail level: implementation-ready
Depends on: T029B
Inputs / required context: approved rule that shared SQL transaction helpers belong to infrastructure, not one domain package
Expected touched areas: `internal/logistics/repository.go`, `internal/platform/sqltx/`, and any touched callers/tests that currently rely on the embedded logistics-only SQL transaction helper
Expected outcome: `SQLTransactor` and related SQL transaction helpers live under the `internal/platform/` infrastructure subtree and can be reused by future modules without domain leakage
Verification: current logistics flows still pass and no stock-affecting path changes behavior
Updates artifacts: [docs/technical-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/technical-baseline.md) only if implementation reveals a wording mismatch
Done condition: shared SQL transaction infra no longer lives inside `internal/logistics/`

#### T029D

- [x] T029D [H1] Apply targeted consumer-owned interface cleanup and small-file splitting in the touched web/logistics packages without changing delivered `S0-S3` behavior
Type: backend
Detail level: implementation-ready
Depends on: T029C
Inputs / required context: [docs/architecture-style.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/architecture-style.md) and the approved touched-package list for H1
Expected touched areas: `internal/web/central/`, `internal/web/regional/`, `internal/logistics/shipment.go`, `internal/logistics/reception.go`, and any nearby new `deps.go` / `types.go` / `viewmodel.go` files needed to reduce mixed-responsibility files
Expected outcome: dependency interfaces move closer to the usage site, DTO-like structs split away from heavy workflow files where helpful, and file boundaries become easier to read without mass churn
Verification: touched packages preserve existing test scenarios and do not introduce user-facing behavior changes
Updates artifacts: [docs/architecture-style.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/architecture-style.md) only if implementation uncovers a mismatch with the approved style wording
Done condition: the touched H1 packages follow consumer-owned-interface and focused-file conventions closely enough that future slices can continue the style consistently

#### T029E

- [x] T029E [H1] Fix the canonical testing-style and mock-generation workflow through `.mockery.yaml`, `make mocks`, `make test-cover`, and the related documentation baseline
Type: docs
Detail level: implementation-ready
Depends on: T029A
Inputs / required context: approved testing-style rules and the local `mockery` baseline
Expected touched areas: `.mockery.yaml`, `Makefile`, [docs/testing-style.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-style.md), [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md), `README.md`, and `AGENTS.md`
Expected outcome: future implementation chats have one canonical way to generate interaction mocks and one canonical command for coverage evidence
Verification: repository artifacts consistently describe `mockery` as the approved generator for new/refactored interaction-heavy tests and advertise `make mocks` / `make test-cover`
Updates artifacts: `.mockery.yaml`, `Makefile`, [docs/testing-style.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-style.md), [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md), `README.md`, and `AGENTS.md`
Done condition: testing-style policy and tooling entrypoints are stable before code refactoring starts

#### T029F

- [x] T029F [H1] Run full regression, record before/after coverage evidence, synchronize acceptance state, and only then unlock `T030`
Type: verification
Detail level: implementation-ready
Depends on: T029B, T029C, T029D, T029E
Inputs / required context: delivered H1 code changes plus the approved no-regression and no-coverage-loss rules
Expected touched areas: `docs/testing-strategy.md`, `docs/acceptance-checklist.md`, `docs/tasks.md`, `specs/001-aid-logistics-mvp/tasks.md`, `README.md`, and any H1 manual evidence notes if needed
Expected outcome: the repository records that `S0-S3` still work, coverage did not regress for the touched areas, and `S4` can finally become the next clean execution point
Verification: `make fmt-check`, `make lint`, `make vet`, `make build`, `make test`, `make test-smoke`, `make test-cover`, regression review for `S0-S3`, and coverage comparison evidence
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md), [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md), `README.md`, [docs/tasks.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/tasks.md), and [specs/001-aid-logistics-mvp/tasks.md](/Users/dalependin/GolandProjects/aid-accounting-system/specs/001-aid-logistics-mvp/tasks.md)
Done condition: H1 is formally closed with zero-regression evidence and the next execution point becomes `T030`

### Slice ID: S4
Slice name: Regional distribution and low-stock alerts
Goal: Complete regional consumption flow and shortage detection
Scenario covered: Regional admin sees current regional stock, records distribution from the assigned headquarters, configures thresholds for that headquarters, and observes low-stock state plus correct alert routing when a breach occurs
Relevant architecture context: post-`H1` thin handlers, `internal/distribution/` for stock-decreasing workflow, `internal/inventory/` for regional stock and derived low-stock state, `internal/reference/` for thresholds, `internal/messaging/` for outbound alert routing, movement ledger as stock truth, and the approved regional route family
Constraints: no analytics dashboard, no global alert center, no widening of central stock visibility, no recipient identity collection, no rollback of committed distribution because alert delivery failed, no overengineering beyond the approved post-`H1` style
Batch: Batch 3
Independent validation target: regional stock is visible for the assigned headquarters only, distribution changes stock correctly with confirmation and non-negative enforcement, threshold breach becomes visible in the regional stock context, and low-stock alerts reach only the approved recipients
Escalation conditions: stop and return to planning/spec flow if `S4` implementation would require a new route family, central-admin threshold screens inside `S4`, direct editable stock counters, a persisted alert/outbox entity, or rollback of committed distribution because a later alert send failed
Task list:

#### T030

- [x] T030 [US2] Write or extend failing tests for distribution stock decrease and non-negative enforcement in `internal/distribution/*_test.go` and `internal/inventory/*_test.go`
Type: verification
Detail level: implementation-ready
Depends on: T029F
Inputs / required context: [docs/requirements.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/requirements.md) distribution and stock rules, `FR-014`, `FR-018`, `FR-037`, `UIR-008`, `UIR-012`, `UIR-013`, the approved line-linked ledger model, and the post-`H1` testing-style baseline
Expected touched areas: `internal/distribution/*_test.go`, `internal/inventory/*_test.go`, and any focused test helpers needed for regional-stock fixtures
Expected outcome: failing tests lock the approved domain behavior for:
  - distribution scoped to the acting regional headquarters only
  - one stock-decreasing distribution document yielding one or more exact line-linked ledger entries
  - rejection of zero/negative quantities and insufficient stock
  - no recipient identity persistence inside the distribution flow
Verification: tests fail before distribution implementation begins and make non-negative stock enforcement explicit rather than inferred
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md)
Done condition: failing tests define valid and invalid distribution outcomes clearly enough that later code cannot invent stock or scope semantics locally

#### T031

- [x] T031 [US2] Add distribution persistence support in `db/migrations/` and `internal/distribution/`
Type: backend
Detail level: implementation-ready
Depends on: T030
Inputs / required context: technical baseline sections 4, 5, and 7; existing `movement_entry.distribution_line_id` linkage; placeholder `distribution_line` schema from the hardened baseline; and post-`H1` composition rules
Expected touched areas: `db/migrations/`, `internal/distribution/`, and any schema-invariant or DB-facing tests needed to prove the aggregate shape
Expected outcome:
  - a `distribution` document table exists for the regional stock-decreasing operation
  - the existing placeholder `distribution_line` table is evolved into the real line table linked to `distribution`
  - persistence shape supports exact line linkage from `movement_entry` to `distribution_line`
  - one distribution can contain one or more category lines without reopening stock truth
Verification: schema and persistence align with the approved line-based ledger model and do not require local reinvention of the distribution aggregate
Updates artifacts: [docs/diagrams/domain-model.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/domain-model.mmd) if implementation reveals a needed sync
Done condition: approved distribution objects can be implemented without re-deciding persistence shape or breaking the existing hardened FK model

#### T032

- [x] T032 [US2] Implement `/regional/stock` and `/regional/distributions/new` with stock visibility, confirmation, Russian UX, and no recipient-identity capture in `internal/web/regional/`, `web/templates/regional/`, `internal/distribution/`, and `internal/inventory/`
Type: frontend
Detail level: implementation-ready
Depends on: T031
Inputs / required context: [docs/ui-ux-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/ui-ux-baseline.md), `UIR-003`, `UIR-008`, `UIR-012`, `UIR-013`, `UIR-023`, `UIR-025`, `UIR-027`, and the approved regional route family
Expected touched areas: `internal/web/regional/`, `web/templates/regional/`, `internal/distribution/`, `internal/inventory/`, `internal/web/routes.go`, and related regional web tests
Expected outcome:
  - regional admin can open `/regional/stock` and see only the assigned headquarters stock
  - `/regional/distributions/new` uses current regional stock context rather than a blind form
  - distribution collects only category and quantity composition data required by MVP
  - explicit confirmation step exists before the stock-decreasing commit
  - successful distribution returns the user to a useful regional stock context with clear success or low-stock warning feedback
  - empty, validation, and business-conflict states are understandable in Russian
Verification: flow stays within approved role and stock constraints, omits recipient identity, and exposes understandable confirmation, validation, success, warning, and empty states with a clear path back to the regional workspace
Updates artifacts: [docs/ui-ux-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/ui-ux-baseline.md) only if implementation reveals a mismatch with the approved S4 UX rules
Done condition: regional stock visibility and distribution flow are present end to end for the administered headquarters without inventing new navigation or widening scope

#### T033

- [x] T033 [US3] Add threshold persistence support and implement threshold evaluation/UI in `db/migrations/`, `internal/reference/`, `internal/inventory/`, and `internal/web/regional/`
Type: backend
Detail level: implementation-ready
Depends on: T031
Inputs / required context: threshold rules from [docs/requirements.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/requirements.md), `FR-019`, `FR-020`, `UIR-011`, `UIR-015`, `UIR-028`, the approved route `/regional/thresholds`, and the post-`H1` service/interface placement rules
Expected touched areas: `db/migrations/`, `internal/reference/`, `internal/inventory/`, `internal/web/regional/`, `web/templates/regional/`, and related unit/web tests
Expected outcome:
  - `low_stock_threshold` persistence exists per headquarters and category
  - threshold evaluation is derived from regional stock vs threshold, not stored as mutable stock state
  - regional admin can set/update thresholds only for the administered headquarters
  - the threshold UI shows current threshold values and headquarters scope clearly
Verification: threshold logic stays per headquarters and category only, the UI does not leak or allow another headquarters scope, and low-stock state can be derived without a separate analytics subsystem
Updates artifacts: [docs/diagrams/domain-model.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/domain-model.mmd) and [docs/ui-ux-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/ui-ux-baseline.md) only if implementation reveals a wording mismatch
Done condition: threshold management and evaluation follow the approved model closely enough that alert trigger logic can build on top without local reinterpretation

#### T034

- [x] T034 [US3] Implement low-stock indication and VK alert trigger for the affected regional headquarters through persisted `user_account.vk_peer_id` bindings in `internal/access/`, `internal/messaging/`, `internal/distribution/`, `internal/inventory/`, `internal/web/regional/`, and `internal/platform/`
Type: integration
Detail level: implementation-ready
Depends on: T032, T033
Inputs / required context: clarified low-stock recipient rule, `FR-020`, `FR-035`, `UIR-015`, `UIR-029`, the persisted `vk_peer_id` binding model, and the approved non-rollback semantics for already committed stock-affecting operations
Expected touched areas: `internal/access/`, `internal/messaging/`, `internal/distribution/`, `internal/inventory/`, `internal/web/regional/`, `internal/platform/`, and interaction-focused tests around recipient resolution plus transport failure
Expected outcome:
  - low-stock state becomes visible in the regional stock context after a threshold breach
  - alert recipients are resolved only from the admins responsible for the affected regional headquarters that have configured `vk_peer_id` bindings
  - missing bindings or VK send failure are observable operationally and do not roll back the already committed distribution result
  - no central-stock visibility or global alert-center behavior is introduced
Verification: alert path proves correct recipient logic, missing-binding handling, and VK-failure behavior without widening stock visibility or conflating alert delivery with stock truth
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md)
Done condition: low-stock behavior matches approved recipient and visibility rules and stays inside the post-`H1` messaging/integration boundaries

#### T035

- [x] T035 [US3] Verify Slice S4, add `make demo-s4`, and update distribution/alert smoke, acceptance, and handoff docs in `tests/smoke/`, `docs/testing-strategy.md`, `docs/acceptance-checklist.md`, and `README.md`
Type: docs
Detail level: implementation-ready
Depends on: T034
Inputs / required context: S4 independent validation target, the S4 testing/UX baselines, and the post-`H1` no-regression expectations
Expected touched areas: `tests/smoke/`, [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md), [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md), `README.md`, and any demo seed/runbook docs needed for `make demo-s4`
Expected outcome:
  - `make demo-s4` exists
  - a Russian manual note for `S4` exists under `tests/smoke/`
  - docs record distribution success/failure, threshold configuration, low-stock visibility, and alert-routing evidence
  - the next chat can start from a stable S4 evidence package instead of reconstructing manual expectations
Verification: smoke/manual evidence covers regional stock page, successful distribution, insufficient-stock rejection, threshold save/update, visible threshold breach, and alert-routing proof through package/integration evidence
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md), [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md), `README.md`, and `tests/smoke/`
Done condition: Slice S4 has explicit verification evidence, demo/manual handoff, and doc sync strong enough that `S5` can build on top without reopening `S4`

### Slice ID: S5
Slice name: Replenishment request and VK failure handling
Goal: Close the coordination loop without creating a persisted replenishment entity
Scenario covered: Regional admin composes one or more replenishment lines on `/regional/replenishment`, sends a transient VK request to the approved central-admin recipients, and gets either an unmistakable success state or a visible non-successful retryable outcome without any stored document
Relevant architecture context: post-`H1` thin handlers, focused orchestration near `internal/messaging/`, `internal/access/` for recipient lookup, `internal/reference/` for category and central-scope lookup needs, the approved regional route family, synchronous VK transport, and the persisted `vk_peer_id` binding model
Constraints: no outbox, no queue, no persisted replenishment table, no stock mutation or reservation, no hidden retry worker, no silent success, no overengineering beyond the approved post-`H1` style
Batch: Batch 3
Independent validation target: replenishment request is either sent through VK or clearly shown as not sent with retry available
Escalation conditions: stop and return to planning/spec flow if `S5` implementation would require a persisted request/outbox entity, a background retry worker, stock reservation, a new route family, or any reopening of `S4` stock/threshold semantics
Task list:

#### T036

- [x] T036 [US3] Implement the test-first replenishment request send path using central-admin `user_account.vk_peer_id` bindings in `internal/access/`, `internal/messaging/`, `internal/reference/`, `internal/web/regional/`, and `web/templates/regional/`
Type: integration
Detail level: implementation-ready
Depends on: T035
Inputs / required context: `FR-021`, `FR-022`, `FR-024`, `FR-036`, `FR-038`, `UIR-003`, `UIR-009`, `UIR-010`, `UIR-030`, technical baseline sections 2, 4, 5, and 7, and the persisted `vk_peer_id` binding model
Expected touched areas: `internal/access/`, `internal/messaging/`, `internal/reference/`, `internal/web/regional/`, `web/templates/regional/`, `internal/platform/`, and related unit/integration/web tests
Expected outcome:
  - regional admin can compose one or more category-and-quantity lines using the approved category catalog
  - replenishment submission sends only a transient VK request and does not mutate stock or create a persisted inventory entity
  - central recipients are resolved only from active `central_admin` accounts of the central headquarters with configured `vk_peer_id` bindings
  - if no reachable target exists or delivery cannot be completed successfully, the result remains visibly non-successful and retryable
Verification: failing tests are written first for recipient resolution, transient no-persistence semantics, and visible non-success outcomes before implementation is marked complete
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md) only if implementation reveals a mismatch with the approved evidence model
Done condition: the transient send path exists with approved routing and non-success semantics, without inventing persistence or stock side effects

#### T037

- [x] T037 [US3] Implement explicit failure and retry UX without persistence in `internal/web/regional/` and `internal/messaging/`
Type: frontend
Detail level: implementation-ready
Depends on: T036
Inputs / required context: [docs/ui-ux-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/ui-ux-baseline.md), `UIR-009`, `UIR-010`, `UIR-030`, the approved route `/regional/replenishment`, and the post-`H1` thin-handler rules
Expected touched areas: `internal/web/regional/`, `web/templates/regional/`, `internal/messaging/`, `internal/platform/`, and related regional web tests
Expected outcome:
  - `/regional/replenishment` has a clear path from the regional workspace
  - the form makes it explicit before send that the action creates a VK message only and does not create a stored document or change stock
  - success, missing-binding failure, and VK transport failure are understandable Russian states
  - retry is visible after failure and does not imply a persisted draft or previously stored request
  - empty, validation, and system-error states remain understandable in Russian
Verification: failure path never implies accepted success, retry behavior remains understandable, and the UX does not add an overengineered confirmation/persistence model that is outside approved scope
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md)
Done condition: replenishment UX matches the approved transient send, failure, and retry semantics end to end

#### T038

- [x] T038 [US3] Verify Slice S5, add `make demo-s5`, and update replenishment smoke, acceptance, and handoff docs in `tests/smoke/`, `docs/testing-strategy.md`, `docs/acceptance-checklist.md`, and `README.md`
Type: docs
Detail level: implementation-ready
Depends on: T037
Inputs / required context: S5 independent validation target, the S5 testing/UX baselines, and the post-`H1` no-regression expectations
Expected touched areas: `tests/smoke/`, [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md), [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md), `README.md`, and any demo seed/runbook docs needed for `make demo-s5`
Expected outcome:
  - `make demo-s5` exists
  - a Russian manual note for `S5` exists under `tests/smoke/`
  - docs record successful send, missing-binding failure, VK-transport failure, retry behavior, and the no-persistence/no-stock-change rule
  - the next chat can start from a stable S5 evidence package instead of reconstructing request semantics from scratch
Verification: smoke/manual evidence covers successful send, missing reachable target, VK failure, visible retry, and proof that no replenishment inventory entity or stock mutation was created
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md), [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md), `README.md`, and `tests/smoke/`
Done condition: Slice S5 has explicit verification evidence, demo/manual handoff, and doc sync strong enough that `S6` or polish work does not need to reopen `S5`

### Slice ID: S6
Slice name: Reference-data management screens
Goal: Remove manual preloading dependency for categories and headquarters
Scenario covered: Central admin creates or updates categories and headquarters in the UI for use in later flows
Relevant architecture context: central route family, reference-data module, immutable category-unit rule, single-central-headquarters invariant, and the post-`H1` thin-handler/focused-service baseline
Constraints: central admin only, threshold ownership rules stay unchanged, category unit is immutable after creation, headquarters kind is immutable after creation, this slice does not include admin-account management
Batch: Batch 4
Independent validation target: central admin can manage categories and headquarters through the UI and downstream flows use those records without manual preload
Task list:

#### T039

- [ ] T039 [US4] Implement category management flow in `internal/reference/`, `internal/web/central/`, and `web/templates/central/reference/`
Type: frontend
Detail level: implementation-ready
Depends on: T018
Inputs / required context: requirements `FR-005`, `FR-025`, `FR-030`, `UIR-016`, `UIR-031`, the category immutability constraint from the hardened schema, technical baseline sections 4, 5, and 7, and [docs/ui-ux-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/ui-ux-baseline.md)
Expected touched areas: `internal/reference/`, `internal/web/central/`, `web/templates/central/reference/`, and related central web tests
Expected outcome:
  - `GET /central/reference/categories` lists existing categories in a readable Russian table
  - `GET/POST /central/reference/categories/new` creates a category with name and unit of measure
  - `GET/POST /central/reference/categories/{categoryID}/edit` updates category name only while unit of measure stays visible but immutable
  - duplicate-name, missing-field, empty, success, and system-error states remain understandable in Russian
Verification: created categories become usable in at least one downstream intake or shipment flow, category unit immutability is preserved, and the UI does not imply delete or hidden unit-mutation support
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md) and [docs/ui-ux-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/ui-ux-baseline.md) only if implementation reveals a wording mismatch with the approved S6 behavior
Done condition: category management exists end to end within the approved central-admin boundary without weakening the immutable-unit rule

#### T040

- [ ] T040 [US4] Implement headquarters management flow in `internal/reference/`, `internal/web/central/`, and `web/templates/central/reference/`
Type: frontend
Detail level: implementation-ready
Depends on: T039
Inputs / required context: requirements `FR-026`, `FR-030`, `UIR-016`, `UIR-031`, technical baseline sections 4, 5, and 7, the single-central-headquarters invariant, and [docs/ui-ux-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/ui-ux-baseline.md)
Expected touched areas: `internal/reference/`, `internal/web/central/`, `web/templates/central/reference/`, and related central web tests
Expected outcome:
  - `GET /central/reference/headquarters` lists current headquarters with kind and code in a readable Russian table
  - `GET/POST /central/reference/headquarters/new` creates regional headquarters only
  - `GET/POST /central/reference/headquarters/{headquartersID}/edit` updates headquarters name/code while keeping kind visible and immutable
  - the UI does not offer a second central-headquarters creation path or headquarters-kind mutation
Verification: flow does not widen regional-admin permissions or alter threshold ownership rules, created regional headquarters become selectable in later shipment/account flows, and the UI exposes understandable empty, validation, and success states in Russian
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md) and [docs/ui-ux-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/ui-ux-baseline.md) only if implementation reveals a wording mismatch with the approved S6 behavior
Done condition: headquarters management exists within the approved central-admin boundary without introducing a second central headquarters or headquarters-kind mutation

#### T041

- [ ] T041 [US4] Verify Slice S6 and update reference-data docs in `tests/smoke/`, `docs/testing-strategy.md`, and `docs/acceptance-checklist.md`
Type: docs
Detail level: implementation-ready
Depends on: T040
Inputs / required context: S6 independent validation target, the approved S6 UX/testing baselines, and the post-`H1` no-regression expectations
Expected touched areas: `tests/smoke/`, [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md), [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md), `README.md`, and any demo seed/runbook docs needed for `make demo-s6`
Expected outcome:
  - `make demo-s6` exists
  - `tests/smoke/s6-reference-data-management.md` records the canonical Russian manual path
  - docs record category create/edit behavior, headquarters create/edit behavior, immutable fields, and downstream-usage evidence
Verification: smoke/manual evidence proves that a newly created category is usable in at least one downstream stock-affecting flow and that a newly created regional headquarters becomes usable in at least one downstream central-admin flow
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md), [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md), `README.md`, and `tests/smoke/`
Done condition: Slice S6 has explicit verification evidence, demo/manual handoff, and doc sync strong enough that later slices do not need to reconstruct S6 semantics

### Slice ID: S7
Slice name: Admin-account management screens
Goal: Remove direct database editing for ongoing admin-account onboarding and maintenance after the first bootstrap account exists
Scenario covered: Central admin lists accounts, creates central and regional admins, updates login/password/sets-replaces-clears `vk_peer_id`, and soft-disables old accounts without breaking auth or routing invariants
Relevant architecture context: access module, local-account auth, persisted `user_account` with `is_active` and `vk_peer_id`, the single-central-headquarters model, and the post-`H1` thin-handler/focused-service baseline
Constraints: central-admin-only, initial `central_admin` bootstrap remains manual-in-DB, no hard delete, no role or headquarters reassignment for existing accounts, no self-service password reset, and the last active `central_admin` cannot be disabled
Batch: Batch 4
Independent validation target: central admin can manage accounts through UI, new admins authenticate in the correct scope, inactive admins cannot authenticate, and existing VK-routing semantics remain compatible
Task list:

#### T041A

- [ ] T041A [US5] Write failing tests for account creation, immutable role/headquarters rules, inactive-auth rejection, and last-active-central-admin protection in `internal/access/*_test.go` and any required central web tests
Type: backend
Detail level: implementation-ready
Depends on: T041
Inputs / required context: requirements `FR-039` through `FR-045`, `UIR-031` through `UIR-034`, technical baseline sections 4, 5, and 7, and [docs/testing-style.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-style.md)
Expected touched areas: `internal/access/`, `internal/web/`, and related package tests
Expected outcome: failing tests define create/edit/deactivate behavior before implementation, including auth rejection for inactive accounts, manual `vk_peer_id` clear fallback, and the rule that the last active `central_admin` cannot be disabled
Verification: the failing tests cover both central-admin and regional-admin account creation, immutable role/headquarters assignment, password replacement expectations, manual `vk_peer_id` clear behavior, and inactive-account login denial
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md) only if implementation reveals a wording mismatch with the approved evidence model
Done condition: the S7 implementation starts from failing tests that lock the approved account-management invariants

#### T041B

- [ ] T041B [US5] Implement account-management service/repository support and inactive-auth enforcement in `internal/access/` and any required wiring under `internal/platform/`
Type: backend
Detail level: implementation-ready
Depends on: T041A
Inputs / required context: the existing `user_account` schema with `is_active` and `vk_peer_id`, requirements `FR-039` through `FR-045`, the approved no-hard-delete rule, and the post-`H1` architecture-style baseline
Expected touched areas: `internal/access/`, `internal/platform/`, and any required access-focused tests
Expected outcome:
  - central-admin account-management orchestration exists behind focused access services
  - inactive accounts are rejected during authentication
  - create/update behavior preserves immutable role/headquarters assignment for existing accounts
  - disabling the last active `central_admin` is rejected before commit
Verification: auth rejects inactive accounts, create/update logic preserves role/headquarters invariants, and existing `vk_peer_id`-based recipient-resolution behavior stays compatible with the current messaging flows
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md) only if implementation reveals a mismatch with the approved verification wording
Done condition: access-layer services support the approved account-management rules without introducing hard delete or self-service password-reset behavior

#### T041C

- [ ] T041C [US5] Implement `/central/accounts`, `/central/accounts/new/central`, `/central/accounts/new/regional`, and `/central/accounts/{accountID}/edit` in `internal/web/central/`, `web/templates/central/`, and any required access-facing orchestration files
Type: frontend
Detail level: implementation-ready
Depends on: T041B
Inputs / required context: [docs/ui-ux-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/ui-ux-baseline.md), `UIR-031` through `UIR-034`, the approved central-admin-only scope, and the post-`H1` thin-handler rules
Expected touched areas: `internal/web/central/`, `web/templates/central/`, `internal/access/`, and related central web tests
Expected outcome:
  - `/central/accounts` lists login, role, headquarters, optional `vk_peer_id`, and active state in a readable Russian table
  - central-admin creation uses a dedicated flow with the central headquarters fixed by policy
  - regional-admin creation uses a dedicated flow that requires exactly one regional headquarters selection
  - the edit flow allows login change, password replacement, `vk_peer_id` set/replace/clear, and `is_active` toggle while showing role and headquarters assignment as immutable
  - the UI exposes clear Russian success, validation, empty, and system-error states and does not imply hard delete or self-service password recovery
Verification: create/edit/deactivate UX remains understandable in Russian, the UI blocks disabling the last active `central_admin`, and immutable fields are clearly shown rather than silently ignored
Updates artifacts: [docs/ui-ux-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/ui-ux-baseline.md) only if implementation reveals a mismatch with the approved S7 UX rules
Done condition: account-management UX exists end to end within the approved central-admin boundary and makes the bootstrap-vs-ongoing-management distinction operationally clear

#### T041D

- [ ] T041D [US5] Verify Slice S7, add `make demo-s7`, and update account-management smoke, acceptance, and handoff docs in `tests/smoke/`, `docs/testing-strategy.md`, `docs/acceptance-checklist.md`, and `README.md`
Type: docs
Detail level: implementation-ready
Depends on: T041C
Inputs / required context: S7 independent validation target, the approved S7 testing/UX baselines, and the post-`H1` no-regression expectations
Expected touched areas: `tests/smoke/`, [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md), [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md), `README.md`, and any demo seed/runbook docs needed for `make demo-s7`
Expected outcome:
  - `make demo-s7` exists
  - `tests/smoke/s7-admin-account-management.md` records the canonical Russian manual path
  - docs record create-central, create-regional, password replace, `vk_peer_id` set/clear fallback, deactivate/login-denied behavior, and last-active-central-admin protection
Verification: smoke/manual evidence covers `create -> login works -> deactivate -> login denied`, shows that immutable fields stay immutable in the edit UI, records manual `vk_peer_id` clear as fallback behavior, and records that account rows are soft-disabled rather than hard-deleted
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md), [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md), `README.md`, and `tests/smoke/`
Done condition: Slice S7 has explicit verification evidence, demo/manual handoff, and doc sync strong enough that final closeout does not need to reopen account-management semantics

### Slice ID: S8
Slice name: VK peer auto-binding for admin accounts
Goal: Remove manual numeric `peer_id` lookup from ongoing admin onboarding without introducing invite-link registration or self-service account claiming
Scenario covered: Central admin generates a one-time VK bind command for an account with empty `vk_peer_id`, the target user later sends it to the bot in a private dialog, and the correct dialog `peer_id` is bound without silent overwrite
Relevant architecture context: focused access-layer orchestration, narrow persisted bind-token model, one inbound VK callback outside the central/regional route families, and the post-`H1` thin-handler/focused-service baseline
Constraints: depends on `S7`, private-dialog-only binding, one-time hashed token with 72-hour TTL, no overwrite of configured `vk_peer_id`, no invite-link registration flow, no public self-service registration, no self-service password reset, and no background worker
Batch: Batch 5
Independent validation target: central admin can generate/regenerate a bind command, the UI shows pending/bound/expired states clearly, successful private VK callback binds the account, and expired/replayed/conflicting callbacks remain non-successful without overwriting existing `vk_peer_id`
Task list:

#### T041E

- [ ] T041E [US6] Write failing tests for VK bind-token lifecycle, private-dialog-only callback rules, no-overwrite behavior, and invalidation on regenerate/manual change/deactivate in `internal/access/*_test.go`, `internal/web/*_test.go`, and any required platform callback tests
Type: backend
Detail level: implementation-ready
Depends on: T041D
Inputs / required context: requirements `FR-046` through `FR-050`, `UIR-035` through `UIR-038`, the approved no-invite/no-self-service scope, technical baseline sections 4, 5, 6, and 7, and [docs/testing-style.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-style.md)
Expected touched areas: `internal/access/`, `internal/web/`, `internal/platform/`, and related package tests
Expected outcome: failing tests lock one-time token generation, 72-hour expiry, private-chat-only accept rules, replay rejection, regenerate invalidation, manual-set/manual-clear conflict handling, deactivate invalidation, and the rule that auto-bind never overwrites configured `vk_peer_id`
Verification: the failing tests cover `generate -> consume`, expired token, replayed token, regenerated token, non-private chat rejection, pre-existing `vk_peer_id` conflict, and late callback after manual change or deactivation
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md) only if implementation reveals a mismatch with the approved evidence model
Done condition: the S8 implementation starts from failing tests that lock the approved auto-binding security and lifecycle rules

#### T041F

- [ ] T041F [US6] Implement persisted bind-token support, focused access-layer auto-bind orchestration, and the inbound VK callback wiring in `db/migrations/`, `internal/access/`, `internal/platform/`, and any required web-level callback glue
Type: backend
Detail level: implementation-ready
Depends on: T041E
Inputs / required context: the approved `vk_peer_binding_token` model, requirements `FR-046` through `FR-050`, the narrow inbound VK callback boundary, and the post-`H1` architecture-style baseline
Expected touched areas: `db/migrations/`, `internal/access/`, `internal/platform/`, `internal/web/`, and access/platform tests
Expected outcome:
  - a narrow persisted bind-token model exists with token hash, target account, creator, expiry, use, and invalidation timestamps
  - focused access services generate/regenerate tokens, consume valid callbacks, and invalidate pending tokens on regenerate/manual `vk_peer_id` change/deactivate
  - one thin inbound VK callback path delegates immediately to access-layer verification logic
  - callback handling accepts only the approved private `/bind <token>` flow and never overwrites configured `vk_peer_id`
Verification: service and callback tests prove successful bind, generic non-success on invalid/expired/replayed/non-private/conflicting callbacks, and no overwrite of preconfigured bindings
Updates artifacts: [docs/technical-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/technical-baseline.md), [docs/diagrams/domain-model.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/domain-model.mmd), and [docs/diagrams/database-schema.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/database-schema.mmd) if implementation confirms the approved model
Done condition: the runtime can safely process the approved VK auto-bind path without adding a queue, outbox, background worker, or generalized registration subsystem

#### T041G

- [ ] T041G [US6] Implement account-management VK auto-bind status and generate/regenerate UX in `internal/web/central/`, `web/templates/central/`, and required access-facing orchestration files
Type: frontend
Detail level: implementation-ready
Depends on: T041F
Inputs / required context: [docs/ui-ux-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/ui-ux-baseline.md), `UIR-035` through `UIR-038`, the approved S7 account-management surface, and the post-`H1` thin-handler rules
Expected touched areas: `internal/web/central/`, `web/templates/central/`, `internal/access/`, and related central web tests
Expected outcome:
  - account create success and account edit flows can generate or regenerate a one-time VK bind command when `vk_peer_id` is empty
  - account list and edit screens show readable Russian VK binding states, including not set, pending until visible expiry, bound, expired command, and unavailable because `vk_peer_id` is already configured
  - the UI presents ready-to-forward command text plus explicit Russian instruction that it must be sent to the bot in a private dialog within 72 hours
  - manual `vk_peer_id` set/replace/clear remains visibly available and the UI makes it explicit that auto-bind will not overwrite an existing configured value
Verification: Russian create/edit UX remains understandable, pending/bound/expired/conflict states are observable, regenerate invalidates the prior command visibly, and manual fallback stays clear
Updates artifacts: [docs/ui-ux-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/ui-ux-baseline.md) only if implementation reveals a mismatch with the approved S8 UX rules
Done condition: account-management UX supports the approved auto-bind flow without introducing a generic identity-management UI or hiding the manual fallback path

#### T041H

- [ ] T041H [US6] Verify Slice S8, add `make demo-s8`, and update auto-bind smoke, acceptance, testing, and handoff docs in `tests/smoke/`, `docs/testing-strategy.md`, `docs/acceptance-checklist.md`, and `README.md`
Type: docs
Detail level: implementation-ready
Depends on: T041G
Inputs / required context: S8 independent validation target, the approved S8 security/UX/testing baselines, and the post-`H1` no-regression expectations
Expected touched areas: `tests/smoke/`, [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md), [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md), `README.md`, and any demo seed/runbook docs needed for `make demo-s8`
Expected outcome:
  - `make demo-s8` exists
  - `tests/smoke/s8-vk-peer-auto-binding.md` records the canonical Russian manual path
  - docs record successful bind, expired token, replay rejection, non-private chat rejection, manual-conflict no-overwrite behavior, and manual `vk_peer_id` fallback
Verification: smoke/manual evidence covers `create account -> generate command -> simulated callback -> bound`, plus expired/replayed/conflicting callback outcomes that remain visibly non-successful and non-destructive
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md), [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md), `README.md`, and `tests/smoke/`
Done condition: Slice S8 has explicit verification evidence, demo/manual handoff, and doc sync strong enough that final closeout does not need to reopen the VK binding model

## Final Cross-Cutting Tasks

### T042

- [ ] T042 Finalize the cross-slice verification matrix and evidence register in `docs/testing-strategy.md` and `docs/acceptance-checklist.md`
Type: docs
Detail level: implementation-ready
Depends on: T041H
Inputs / required context: delivered-slice evidence for `S0-S8`, all slice smoke notes, and the final project acceptance frontier
Expected touched areas: `docs/testing-strategy.md`, `docs/acceptance-checklist.md`
Expected outcome: verification and acceptance evidence are consolidated after the delivered slices, including demo commands, smoke-note paths, and unresolved deferred items
Verification: every delivered slice has explicit evidence, every canonical demo path is named, and unresolved risks or deferred items are recorded instead of being silently dropped
Updates artifacts: [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md), [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md)
Done condition: project-level verification artifacts are synchronized with actual delivered scope

### T043

- [ ] T043 Update project-level handoff references in `README.md`, `docs/plan.md`, and `docs/tasks.md` after the latest delivered slice
Type: docs
Detail level: implementation-ready
Depends on: T042
Inputs / required context: delivered-slice scope and evidence after `T042`, final project frontier, and all canonical smoke/demo paths
Expected touched areas: `README.md`, `docs/plan.md`, `docs/tasks.md`, and [specs/001-aid-logistics-mvp/tasks.md](/Users/dalependin/GolandProjects/aid-accounting-system/specs/001-aid-logistics-mvp/tasks.md) if the implementation frontier wording must stay mirrored
Expected outcome: future chats can see the final delivered frontier, remaining deferreds, and canonical operator/demo references without reconstructing them from commits or chat history
Verification: project-level docs point to the current delivered state, no stale "next execution point" remains after project closeout, and cross-file references are mutually consistent
Updates artifacts: `README.md`, [docs/plan.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/plan.md), [docs/tasks.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/tasks.md)
Done condition: repo-level handoff docs reflect the current frontier of completed slices after the approved `S6`, `S7`, and `S8` administrative slices are either delivered or explicitly deferred by an updated plan
