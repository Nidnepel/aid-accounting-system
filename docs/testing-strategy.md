# Aid Accounting System MVP Testing Strategy

## Purpose

This document defines the verification baseline for MVP implementation chats. It
translates the approved requirements, technical baseline, and tasks into
evidence expectations.

For user-facing slices, it works together with
[docs/ui-ux-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/ui-ux-baseline.md),
which defines what the interface must make observable to the user.

For unit-test structure, generated mocks, and coverage non-regression rules, it
also works together with
[docs/testing-style.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-style.md).

**Source of truth status**: approved testing strategy baseline

## Global Verification Rules

- Test-first is mandatory for:
  - role boundaries and headquarters scoping
  - stock-affecting business rules
  - discrepancy behavior
  - threshold breach logic
  - replenishment failure semantics
  - account lifecycle rules that affect authentication or recipient routing
- Integration checks are mandatory for:
  - protected shipment-photo access
  - VK discrepancy notification
  - VK low-stock alert
  - VK replenishment request success/failure behavior
  - persisted VK recipient-binding resolution where the slice depends on routed delivery
- A slice is not complete without:
  - automated evidence where expected
  - at least one slice-level smoke scenario
  - synchronized documentation updates
  - completed self-review with follow-up fixes if needed
- New or refactored interaction-heavy unit tests should follow
  `docs/testing-style.md` and prefer generated mocks from `mockery`.
- Hardening/refactor phases must record before/after coverage evidence and must
  not lose existing scenario coverage in the touched areas.

For any user-facing slice, verification must also confirm:

- navigation clarity and an explicit way to continue or go back where relevant
- visible primary action and understandable secondary actions
- confirmation behavior before stock-affecting commits
- structural consistency of multi-row, multi-attribute entity presentation
  across input, confirmation, list, and detail views where those views exist
- validation feedback in Russian
- success/error/empty states in Russian
- manual smoke wording that matches the delivered UI

## Canonical Quality Workflow

### Always-Required Checks After Implementation

- `make fmt`
- package-level tests for touched areas
- `make lint`
- `make vet`
- `make build`
- relevant smoke test or a documented manual smoke check
- `make test`
- `make test-cover`
- `make lint` is mandatory and bootstraps the pinned repository version of
  `golangci-lint` automatically

### Conditional Checks

- After config/bootstrap/migration changes:
  - startup verification
  - `GET /healthz` check
- After VK-related changes:
  - explicit integration check for success/failure behavior
- After photo/storage changes:
  - explicit authorized-access check
  - explicit confirmation that files are not exposed from `web/static/`

### Preferred Command Entry Points

- `make fmt`
- `make fmt-check`
- `make lint`
- `make vet`
- `make build`
- `make test`
- `make test-cover`
- `make test-smoke`
- `make verify`
- `make verify-slice PACKAGES="..." [SMOKE="..."]`

## Mandatory Self-Review Flow

Completion order for any implementation chat:

1. implementation
2. verification
3. self-review
4. fixes after self-review
5. rerun relevant checks
6. docs sync

Self-review must cover:

- architecture and technical-baseline compliance
- alignment with approved requirements and tasks
- absence of unrelated edits
- naming, readability, and maintainability
- validation, errors, and regression risk
- required docs and checklist updates
- whether manual verification is possible

Final completion notes must include:

- what was implemented
- what was verified
- what self-review found
- what was fixed after self-review
- which artifacts were updated
- what limitations remain

## Interactive Verification Package

Each delivered user-facing slice must also leave behind a runnable manual-check
package:

- one canonical local demo command through `Makefile`
- hard-reset local demo state for the selected slice
- seeded demo accounts and minimum fixture data
- a short slice-specific manual note under `tests/smoke/`
- expected visible results for the manual path

Project standard:

- `README.md` keeps the global local-demo commands and operator entrypoints
- `tests/smoke/*.md` keeps the slice-specific manual steps
- the local demo path should be runnable from a clean local environment in a
  few minutes

## Verification By Slice

### S0

- Required evidence:
  - tests for login gating, role boundaries, and headquarters scoping
  - smoke scenario for central and regional route access
  - manual proof that logout is reachable through a visible UI action
  - manual proof that delivered operational screens provide an explicit return
    path to the correct headquarters workspace
  - proof that workspace-home navigation and logout placement are consistent
    across delivered authenticated screens
  - proof that delivered S0 user-facing UI copy is Russian
- Main risk:
  - role leakage across route families or headquarters
- Implemented evidence:
  - `internal/access/service_test.go` covers credential verification, anonymous redirect, central-route allow, forbidden cross-role access, and cross-headquarters `404`
  - `internal/web/auth_test.go` covers `GET/POST /login`, `POST /logout`, protected-route redirect, role-aware middleware behavior, and the POST-only logout action in the shared authenticated shell
  - `internal/web/landing_test.go` covers role-specific landing screens, absence of cross-role navigation links, and the current-workspace label in the authenticated shell
  - `tests/smoke/s0_role_routing_test.go` covers the slice smoke path for anonymous, central-admin, and regional-admin routing plus the visible logout path in the shared shell
  - `tests/smoke/s0-role-routing.md` now records the canonical `make demo-s0` path, demo accounts, and browser steps for manual verification
  - fresh verification command set: `go test ./tests/smoke -run TestS0RoleRoutingSmoke -v` and `go test ./...`

### S1

- Required evidence:
  - tests for intake write path
  - tests for movement-entry write
  - tests for derived central stock
  - smoke scenario for intake -> stock refresh
  - proof that one confirmed intake can contain multiple lines
  - proof that the stock page and intake flow provide a clear return path to
    the central workspace
  - proof that delivered S1 user-facing UI copy is Russian
- Main risk:
  - stock truth drifting away from the movement ledger
- Implemented evidence:
  - `internal/logistics/intake_service_test.go` covers intake success, input validation, and movement-entry creation from intake registration
  - `internal/inventory/stock_service_test.go` covers derived central stock reads from ledger rows and headquarters validation
  - `internal/web/intake_test.go` covers the workspace-return shell action on stock/intake/confirm screens and preserves entered form context after validation failure
  - `tests/smoke/s1_central_intake_test.go` covers login -> intake confirmation -> stock refresh in the central route family, including the workspace-return link and page-level primary actions
  - `tests/smoke/s1-central-intake.md` records the canonical `make demo-s1` path, demo accounts, categories, and expected outcome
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
  - `make demo-s2` and a Russian manual note under `tests/smoke/`
  - proof that delivered S2 user-facing UI copy is Russian
- Main risk:
  - photo access leaking outside the approved boundary
- Implemented evidence:
  - `internal/logistics/shipment_service_test.go` covers multi-line shipment creation, pending status persistence, negative ledger write shape, and insufficient-stock rejection before the document is saved
  - `internal/inventory/stock_service_test.go` covers derived central stock after a shipment-linked negative ledger row
  - `internal/media/service_test.go` covers shipment-photo file persistence plus reopened authorized file access through stored metadata
  - `internal/web/shipment_test.go` covers the Russian central-admin shipment flow, confirmation step, insufficient-stock feedback, pending shipment detail, and authorized photo open
  - `internal/platform/schema_invariants_test.go` remains green after the `S2` migration and now validates shipment-line-backed ledger linkage against the hardened schema
  - `tests/smoke/s2_shipment_creation_test.go` covers create shipment -> pending shipment visible -> stock decreased -> authorized photo open
  - `tests/smoke/s2-shipment-creation.md` records the canonical `make demo-s2` path, seeded central stock, and browser verification steps in Russian
  - fresh verification command set: `go test ./internal/logistics ./internal/inventory ./internal/media ./internal/web ./internal/platform ./tests/smoke`, `go test ./tests/smoke -run TestS2ShipmentCreationSmoke -v`, `make lint`, `go vet ./...`, `go build ./cmd/server`, startup with `GET /healthz`, and `go test ./...`

### S3

- Required evidence:
  - `T025` must run test-first and define receive-once behavior, headquarters scope, `actual_quantity` validation, over-receipt rejection, and missing-quantity treatment before implementation starts
  - package tests for logistics reception rules and shipment status transition
  - package tests for regional stock increase by actual received quantity
  - web tests for scope, validation, confirmation, and observable result states where relevant
  - integration checks for VK discrepancy notification success, partial-recipient resolution, and non-blocking failure behavior
  - smoke scenario for exact receipt, receipt with discrepancy, repeated-receive rejection, and empty pending-shipments state after seeded shipments are finalized
  - canonical local demo evidence through `make demo-s3`
  - Russian manual verification note in `tests/smoke/s3-shipment-reception.md`
  - final verification command set: `make lint`, `go vet ./...`, `go build ./cmd/server`, and `go test ./...`
- Main risk:
  - incorrect discrepancy semantics or implicit partial reception
- Implemented evidence:
  - `internal/logistics/reception_service_test.go` covers headquarters scope, one-time finalization, exact/discrepancy receive paths, full line coverage, over-receipt rejection, and non-blocking notifier failure after committed reception
  - `internal/inventory/stock_service_test.go` covers regional stock growth by `actual_quantity` and confirms that missing quantity does not return to central stock
  - `internal/web/regional_shipment_test.go` covers the Russian pending-shipment empty state, expected-vs-actual receive table, confirmation copy, and user-facing validation feedback
  - `internal/messaging/discrepancy_test.go` covers full delivery, partial-recipient coverage, and no-reachable-recipient behavior through persisted `vk_peer_id` bindings
  - `internal/platform/vk_test.go` covers the outbound VK transport call shape for `messages.send`
  - `tests/smoke/s3_shipment_reception_test.go` covers exact receipt, discrepancy receipt, and repeated-receive rejection through the regional HTML flow
  - `tests/smoke/s3-shipment-reception.md` records the canonical `make demo-s3` manual path in Russian
  - fresh verification command set: `go test ./internal/logistics ./internal/inventory ./internal/messaging ./internal/platform ./internal/web ./internal/access`, `go test ./tests/smoke -run TestS3ShipmentReceptionSmoke -v`, `make lint`, `go vet ./...`, `go build ./cmd/server`, startup with `GET /healthz`, and `go test ./...`

### H1

- Required evidence:
  - explicit architecture-style and testing-style artifacts
  - baseline and final coverage evidence through `make test-cover`
  - regression proof that `S0-S3` tests and smoke scenarios remain green
  - proof that shared SQL transaction infrastructure moved out of
    `internal/logistics/`
  - proof that touched packages now follow the approved consumer-owned
    interface and focused-file rules
  - proof that `mockery` is wired through `.mockery.yaml` and `make mocks`
- Main risk:
  - structural cleanup silently breaking already delivered behavior
- Required command set:
  - `make fmt-check`
  - `make lint`
  - `make vet`
  - `make build`
  - `make test`
  - `make test-smoke`
  - `make test-cover`
  - startup with `GET /healthz`
- Implemented evidence:
  - `internal/platform/wiring_test.go` covers successful runtime-graph assembly for the explicit composition root and startup wiring
  - `internal/platform/sqltx/sqltx_test.go` covers transaction commit/rollback behavior plus context-aware SQL helper usage outside `internal/logistics/`
  - `go test ./internal/platform ./internal/platform/sqltx ./internal/logistics ./internal/web` stayed green after the focused-file and consumer-owned-interface cleanup
  - `make fmt-check`, `make lint`, `make vet`, `make build`, `make test`, `make test-smoke`, and `make test-cover` all passed after the refactor
  - startup through `make demo-db-up` and `make demo-run` returned healthy `GET /healthz`
  - touched-package coverage improved versus baseline: `internal/logistics` `34.2% -> 37.4%`, `internal/platform` `13.9% -> 36.7%`, `internal/web` stayed `67.9%`

### S4

- Required evidence:
  - `T030` marked and executed as test-first for distribution scope,
    line-linked stock decrease, and non-negative enforcement
  - service-level tests for distribution rules and threshold evaluation
  - interaction-focused checks for low-stock recipient resolution and VK send
    behavior through configured `vk_peer_id` bindings
  - smoke/manual scenario for `regional stock -> distribution -> threshold
    breach`
  - `make demo-s4`
  - `tests/smoke/s4-regional-distribution-and-alerts.md`
  - `S4` starts only after the `H1` architecture/test-style hardening gate is green
- Main risk:
  - low-stock routing to the wrong admin or breaking stock rules
- Testing-style notes:
  - table-driven tests remain the default for distribution and threshold logic
  - `mockery` is expected for interaction-heavy alert orchestration when
    recipient lookup and transport calls need explicit expectation checks
  - focused handler tests may keep simple stubs when they stay clearer than
    generated mocks
- Required command set:
  - `make fmt-check`
  - `make lint`
  - `make vet`
  - `make build`
  - `make test`
  - `make test-smoke`
  - `make test-cover`
  - startup with `GET /healthz` because `S4` includes migrations plus startup
    wiring touches
- Implemented evidence:
  - `internal/distribution/service_test.go` covers regional scope, exact line-linked stock decrease, rejection of zero/negative quantities, insufficient-stock rejection, low-stock threshold trigger, and non-blocking notifier failure after a committed distribution
  - `internal/inventory/stock_service_test.go` covers distribution-linked stock decrease and derived low-stock visibility from thresholds
  - `internal/web/regional_distribution_test.go` covers `/regional/stock`, `/regional/distributions/new`, explicit confirmation, Russian validation feedback, success banner rendering, and non-rollback warning redirect semantics
  - `internal/web/regional_threshold_test.go` covers `/regional/thresholds`, Russian validation, visible scope wording, and low-stock UI state
  - `internal/messaging/low_stock_test.go` covers recipient resolution for responsible regional admins, missing-binding behavior, and partial-delivery reporting through persisted `vk_peer_id` bindings
  - `internal/platform/schema_invariants_test.go` covers regional-only distribution persistence and regional-only `low_stock_threshold` invariants
  - `tests/smoke/s4_regional_distribution_and_alerts_test.go` covers stock page visibility, threshold save, distribution confirmation, visible low-stock state, and impossible-distribution rejection through the regional HTML flow
  - `tests/smoke/s4-regional-distribution-and-alerts.md` records the canonical `make demo-s4` manual path in Russian
  - fresh verification command set: `go test ./internal/distribution ./internal/inventory ./internal/messaging ./internal/reference ./internal/web ./internal/platform ./internal/demo ./tests/smoke`, `go test ./tests/smoke -run TestS4RegionalDistributionAndAlertsSmoke -v`, `make demo-smoke DEMO_SLICE=s4`, `make lint`, `make vet`, `make build`, startup with `GET /healthz`, and `go test ./...`

### S5

- Required evidence:
  - `T036` marked and executed as test-first for transient send semantics,
    recipient resolution, and visible non-success outcomes
  - service/integration checks for replenishment success,
    missing-target-binding failure, and VK-delivery failure
  - interaction-focused tests around central-recipient lookup and VK transport
    behavior
  - smoke/manual scenario for `replenishment success -> failure -> retry`
  - `make demo-s5`
  - `tests/smoke/s5-replenishment-request.md`
- Main risk:
  - request shown as accepted when VK send failed
- Testing-style notes:
  - table-driven tests remain the default for transient request validation and
    send-result mapping
  - `mockery` is expected when central-recipient lookup and VK transport
    interactions need explicit expectation checks
  - focused handler tests may keep simple stubs when they remain clearer than
    generated mocks
- Required command set:
  - `make fmt-check`
  - `make lint`
  - `make vet`
  - `make build`
  - `make test`
  - `make test-smoke`
  - `make test-cover`
  - startup with `GET /healthz` if handler wiring changes as part of `S5`
- Implemented evidence:
  - `internal/messaging/replenishment_test.go` covers transient multi-line send semantics, empty/invalid request rejection, missing-binding non-success, and VK delivery non-success
  - `internal/access/repository_test.go` covers recipient resolution to active `central_admin` users of the central headquarters while preserving configured `vk_peer_id` bindings
  - `internal/web/regional/parsing_test.go` covers one-or-more `category/quantity` lines and Russian validation for empty replenishment selection
  - `internal/web/regional_replenishment_test.go` covers `/regional/replenishment`, explicit transient copy, Russian empty/validation/error states, success redirect, missing-binding failure, VK failure, and retry-visible UX without confirmation-page overengineering
  - `internal/platform/wiring_test.go` remained green after injecting the replenishment send flow into the existing composition root
  - `tests/smoke/s5_replenishment_request_test.go` covers `success -> missing-binding failure -> VK failure -> retry` and proves that stock does not change when replenishment is sent
  - `tests/smoke/s5-replenishment-request.md` records the canonical `make demo-s5` manual path in Russian
  - fresh verification command set: `go test ./internal/access ./internal/messaging ./internal/web ./internal/web/regional ./internal/platform ./internal/demo ./tests/smoke`, `go test ./tests/smoke -run TestS5ReplenishmentRequestSmoke -v`, `make demo-smoke DEMO_SLICE=s5`, `make lint`, `make vet`, `make build`, startup with `GET /healthz`, and `go test ./...`

### S6

- Delivered evidence:
  - `internal/reference/category_service_test.go` covers trimmed required-field
    validation, duplicate-name rejection, create success, rename success, and
    immutable `unit_of_measure` preservation through name-only updates
  - `internal/reference/headquarters_service_test.go` covers trimmed
    required-field validation, duplicate-code rejection, regional-only create
    behavior, update success, and immutable headquarters kind preservation
  - `internal/web/reference_categories_test.go` covers Russian
    list/create/edit states, empty state, duplicate/validation/system errors,
    and proof that a newly created category becomes selectable in
    `/central/intake`
  - `internal/web/reference_headquarters_test.go` covers Russian
    list/create/edit states, empty/success/error flows, immutable kind
    visibility, and proof that a newly created regional headquarters becomes
    selectable in `/central/shipments/new`
  - `tests/smoke/s6_reference_data_management_test.go` covers
    `create category -> use in intake -> create regional HQ -> use in shipment`
    without manual preload or direct database edits
  - `tests/smoke/s6-reference-data-management.md` records the canonical
    `make demo-s6` manual path in Russian
- Main risk:
  - reference-data UI widening permissions incorrectly or weakening immutable
    reference constraints
- Testing-style notes:
  - table-driven tests remain the default for reference-data validation and
    update rules
  - simple local stubs/fakes are preferred in focused handler tests when they
    stay clearer than generated mocks
  - `mockery` is not required by default for small CRUD-like flows unless
    expectation-heavy outbound interactions appear during implementation
- Required command set:
  - `make fmt-check`
  - `make lint`
  - `make vet`
  - `make build`
  - `make test`
  - `make test-smoke`
  - `make test-cover`
  - startup with `GET /healthz` after wiring changes

### S7

- Required evidence:
  - `T041A` marked and executed as test-first for account creation, immutable
    role/headquarters rules, inactive-auth rejection, and
    last-active-central-admin protection
  - service-level tests for account create/edit/deactivate logic inside
    `internal/access/`
  - auth-focused checks proving inactive accounts cannot log in
  - explicit evidence that manual `vk_peer_id` set/replace/clear remains the
    current approved MVP path
  - smoke/manual scenario for `create account -> login works -> deactivate ->
    login denied`
  - automated smoke coverage in `tests/smoke/`, including a live
    PostgreSQL-backed regression that proves `create -> relogin -> list still
    shows both accounts` against real seeded `S7` data
  - `make demo-s7`
  - `tests/smoke/s7-admin-account-management.md`
- Main risk:
  - creating an account-management UI that weakens auth or outbound recipient
    routing semantics
- Testing-style notes:
  - table-driven tests remain the default for create/edit/deactivate behavior
  - `mockery` is expected only where interaction-heavy access orchestration
    needs explicit expectations, such as narrow auth/session boundaries or
    recipient-resolution collaborators
  - focused handler tests may keep simple stubs when they remain clearer than
    generated mocks
- Required command set:
  - `make fmt-check`
  - `make lint`
  - `make vet`
  - `make build`
  - `make test`
  - `make test-smoke`
  - `make test-cover`
  - startup with `GET /healthz` if auth wiring, migrations, or bootstrap setup
    changes during implementation
- Implemented evidence:
  - `internal/access/service_test.go` covers central-admin and regional-admin
    account creation rules, inactive-auth rejection, immutable
    role/headquarters assignment, manual `vk_peer_id` clear behavior, and
    last-active-central-admin protection
  - `internal/web/account_management_test.go` covers the Russian
    `/central/accounts` list/create/edit flows, immutable-field visibility,
    validation states, and the blocked disable-last-central-admin path
  - `tests/smoke/s7_admin_account_management_test.go` covers the fast HTML
    smoke path for create/edit/deactivate behavior on seeded `S7` data
  - `tests/smoke/s7_admin_account_management_live_test.go` covers the
    PostgreSQL-backed regression for `create -> relogin -> list still shows
    both accounts`
  - `tests/smoke/s7-admin-account-management.md` records the canonical
    `make demo-s7` manual path in Russian
  - fresh verification command set: `go test ./internal/access ./internal/web ./internal/demo ./tests/smoke`, `go test ./tests/smoke -run TestS7AdminAccountManagementSmoke -v`, `make demo-smoke DEMO_SLICE=s7`, `make lint`, `make vet`, `make build`, and `go test ./...`

## Final Cross-Slice Closeout

- Required evidence:
  - consolidated verification matrix for delivered `S0-S7`
  - explicit demo-command and smoke-note references for every delivered
    user-facing slice
  - updated unresolved-risks/deferred-items register
  - synchronized project-level handoff docs after the latest delivered slice
- Main risk:
  - final repo handoff drifting away from the actually delivered slices or
    their evidence package

### Consolidated Verification Matrix

| Slice | Core automated evidence | Canonical demo + smoke/manual path |
|---|---|---|
| `S0` | `internal/access/service_test.go`, `internal/web/auth_test.go`, `internal/web/landing_test.go`, `tests/smoke/s0_role_routing_test.go` | `make demo-s0`; `tests/smoke/s0-role-routing.md` |
| `S1` | `internal/logistics/intake_service_test.go`, `internal/inventory/stock_service_test.go`, `internal/web/intake_test.go`, `tests/smoke/s1_central_intake_test.go` | `make demo-s1`; `tests/smoke/s1-central-intake.md` |
| `S1*` | `internal/platform/schema_invariants_test.go` plus the preserved `S0` and `S1` automated evidence | `make demo-s0`; `make demo-s1`; `tests/smoke/s0-role-routing.md`; `tests/smoke/s1-central-intake.md` |
| `S2` | `internal/logistics/shipment_service_test.go`, `internal/inventory/stock_service_test.go`, `internal/media/service_test.go`, `internal/web/shipment_test.go`, `tests/smoke/s2_shipment_creation_test.go` | `make demo-s2`; `tests/smoke/s2-shipment-creation.md` |
| `S3` | `internal/logistics/reception_service_test.go`, `internal/inventory/stock_service_test.go`, `internal/messaging/discrepancy_test.go`, `internal/web/regional_shipment_test.go`, `tests/smoke/s3_shipment_reception_test.go` | `make demo-s3`; `tests/smoke/s3-shipment-reception.md` |
| `S4` | `internal/distribution/service_test.go`, `internal/inventory/stock_service_test.go`, `internal/messaging/low_stock_test.go`, `internal/web/regional_distribution_test.go`, `internal/web/regional_threshold_test.go`, `tests/smoke/s4_regional_distribution_and_alerts_test.go` | `make demo-s4`; `tests/smoke/s4-regional-distribution-and-alerts.md` |
| `S5` | `internal/messaging/replenishment_test.go`, `internal/access/repository_test.go`, `internal/web/regional/parsing_test.go`, `internal/web/regional_replenishment_test.go`, `tests/smoke/s5_replenishment_request_test.go` | `make demo-s5`; `tests/smoke/s5-replenishment-request.md` |
| `S6` | `internal/reference/category_service_test.go`, `internal/reference/headquarters_service_test.go`, `internal/web/reference_categories_test.go`, `internal/web/reference_headquarters_test.go`, `tests/smoke/s6_reference_data_management_test.go` | `make demo-s6`; `tests/smoke/s6-reference-data-management.md` |
| `S7` | `internal/access/service_test.go`, `internal/web/account_management_test.go`, `tests/smoke/s7_admin_account_management_test.go`, `tests/smoke/s7_admin_account_management_live_test.go` | `make demo-s7`; `tests/smoke/s7-admin-account-management.md` |

### Final Evidence Register

The final closeout evidence package for the delivered MVP now consists of:

- the slice-by-slice automated evidence listed above
- the canonical demo entrypoints `make demo-s0` through `make demo-s7`
- the slice-specific smoke/manual notes under `tests/smoke/`
- the repo-wide closeout command set:
  - `make fmt-check`
  - `make lint`
  - `make vet`
  - `make build`
  - `make test`
  - `make test-smoke`
  - `make test-cover`
- a final artifact-consistency sweep across `README.md`,
  `docs/plan.md`, `docs/tasks.md`,
  `specs/001-aid-logistics-mvp/tasks.md`,
  `docs/testing-strategy.md`, and
  `docs/acceptance-checklist.md`

### Deferred Items And Residual Risks Register

- automatic `vk_peer_id` detection or bot-driven auto-binding remains deferred
  beyond the current MVP closeout and is not part of the delivered `S0-S7`
  evidence package
- the first bootstrap `central_admin` account still remains manual-in-DB and is
  not replaced by a self-service or invite-link flow in the approved MVP
- hard delete, self-service password recovery, mutable role reassignment, and
  mutable headquarters reassignment for existing accounts remain outside the
  delivered MVP scope
- persisted replenishment documents, partial shipment reception, and correction
  workflows remain deferred so the delivered verification matrix continues to
  reflect the approved history-preserving model only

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
- Post-Batch1 hardening also records a canonical manual demo path through `make demo-s0` and `make demo-s1`

## Pre-S2 Reconciliation Gate

Batch 1 reconciliation for `S2` is now closed with the authenticated
navigation-shell follow-up in place:

- `S0` exposes a visible logout action in the authenticated UI
- delivered Batch 1 operational screens expose a clear path back to the role
  workspace
- delivered Batch 1 authenticated screens place workspace-home and logout
  controls consistently
- `S1` supports one intake with one or more lines in the same confirmed operation
- delivered Batch 1 UI copy and related manual verification wording are Russian

Recorded evidence for the closed gate:

- updated `S0` smoke note for the shared shell with current-workspace context and visible `Выйти`
- updated `S1` smoke note for multi-line intake, workspace-return navigation, and shell/primary-action clarity
- targeted verification in `internal/web/auth_test.go`, `internal/web/landing_test.go`, `internal/web/intake_test.go`, `internal/logistics/intake_service_test.go`, `tests/smoke/s0_role_routing_test.go`, and `tests/smoke/s1_central_intake_test.go`
- fresh gate verification commands: `go test ./internal/web ./tests/smoke`, `make lint`, `go vet ./...`, `go build ./cmd/server`, `go test ./tests/smoke -run TestS0RoleRoutingSmoke -v`, `go test ./tests/smoke -run TestS1CentralIntakeSmoke -v`, and `go test ./...`
- updated acceptance checklist showing the reopened Batch 1 items are closed again

## Evidence Recording

Implementation chats should record verification evidence in:

- package tests next to the touched code
- `tests/smoke/` for slice-level scenarios
- [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md)
  for delivery state
- manual smoke-check notes when no automated smoke exists yet
- manual-check package details: demo command, demo accounts, and expected browser path
- final completion summary after self-review and rerun checks

## Stop Conditions

Implementation chat must stop and escalate if:

- verification requires architecture or data-model changes
- a slice cannot satisfy its independent validation target without reopening the
  plan
- stock behavior and approved ledger model diverge
- route-level role boundaries cannot be enforced within the approved auth model
