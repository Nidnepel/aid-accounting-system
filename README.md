# aid-accounting-system

This repository is set up for a strict `Spec-Driven Development` workflow in
`Codex`, with `Spec Kit` as the planning backbone and `superpowers` practices
applied during implementation.

## Working Model

- Use one chat for `requirements + SDD + architecture`.
- Use one chat for `backend` implementation.
- Use one chat for `frontend` implementation.
- Use one chat for `documentation / release hardening` when needed.

`Spec Kit` is the source of truth for approved requirements and tasks.
`superpowers` is used explicitly for `TDD`, `systematic debugging`, and
`verification before completion`.

## Inherited Project Policy

Implementation chats inherit project policy from:

- [AGENTS.md](/Users/dalependin/GolandProjects/aid-accounting-system/AGENTS.md)
- [docs/technical-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/technical-baseline.md)
- [docs/architecture-style.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/architecture-style.md)
- [docs/ui-ux-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/ui-ux-baseline.md)
- [docs/testing-style.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-style.md)
- [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md)
- [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md)
- [docs/tasks.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/tasks.md)

That means a new implementation chat should reference these artifacts instead of
re-requesting the full policy prompt.

## Quality Workflow

Canonical command entrypoints:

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
- `make mocks`

Always-required checks after a completed slice or major logical part:

- formatting
- package-level tests for touched areas
- `make lint`
- `go vet ./...`
- `go build ./cmd/server`
- relevant smoke test or documented manual smoke check
- final `go test ./...`

Conditional checks:

- extra startup + `GET /healthz` check after config/bootstrap/migration changes
- extra VK integration check for VK-related changes
- extra authorized-access check for photo/storage changes

Primary lint tool:

- `golangci-lint` with repository config in `.golangci.yml`

Current note:

- `make lint`, `make verify`, and `make verify-slice` bootstrap the pinned
  repository version of `golangci-lint` into `./bin`
- linting is a mandatory quality gate for every implementation task

## Self-Review Rule

Completion order for implementation chats:

1. implementation
2. verification
3. self-review
4. fixes after self-review
5. rerun checks
6. docs sync

Self-review is mandatory and must cover architecture compliance, task
alignment, unrelated changes, readability, validation/error handling, required
docs updates, and the presence of a manual verification path.

## Spec Kit Flow

Run the planning flow in the requirements chat:

```text
constitution -> specify -> clarify -> plan -> tasks
```

Do not start implementation until that flow produces approved project artifacts.

## Quick Start

1. Open a new chat for requirements and architecture.
2. Paste the project brief or draft requirements.
3. Ask Codex to extract goals, actors, user flows, business rules, NFRs,
   corner cases, and unknowns.
4. Ask Codex to drive the `Spec Kit` flow and draft `AGENTS.md` rules.
5. Once spec, plan, and tasks are approved, open separate execution chats.

## Prompt Templates

See [docs/codex-workflow.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/codex-workflow.md)
for ready-to-paste prompts and execution rules.

## Baseline

The current merged project baseline from the draft technical specification and
overview article is captured in
[docs/consolidated-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/consolidated-baseline.md).
Use it as the starting point for the next `requirements + SDD + architecture`
chat.

## Implementation Status

Current implemented scope on the current merged baseline:

- `S0`: login/logout, session-backed role boundaries, central/regional landing shells
- `S1`: central intake registration, movement-ledger write path, derived central stock page, intake confirmation flow
- `S1*`: schema hardening for DB-enforced role/headquarters invariants, explicit ledger line linkage, immutable category units, and append-only movement history
- `S2`: central shipment creation, pending shipment detail/list pages, immediate ledger-based stock deduction, optional shipment-photo attachment, and protected `/photos/{photoID}` access
- `S3`: regional shipment reception with one final confirmation step, regional stock increase by actual received quantity, discrepancy result states, persisted `shipment_reception` records, and post-commit VK discrepancy notification routing through `user_account.vk_peer_id`
- `S4`: regional stock page, distribution flow with explicit confirmation, threshold management scoped to the administered headquarters, visible low-stock state, and post-commit low-stock VK alert routing that does not roll back committed stock changes on delivery failure
- `S5`: `/regional/replenishment` with readable multi-line category/quantity composition, explicit transient VK-only semantics, no stock mutation or persisted replenishment entity, and visible success/non-success + retry states through central-admin `vk_peer_id` routing
- `S6`: `/central/reference/categories` and `/central/reference/headquarters` with Russian list/create/edit UX, immutable `unit_of_measure` / headquarters kind visibility, and downstream usability in intake and shipment flows without manual preload

Current verification evidence:

- `go test ./internal/access ./internal/logistics ./internal/distribution ./internal/inventory ./internal/messaging ./internal/reference ./internal/web ./internal/platform ./internal/demo ./tests/smoke`
- `go test ./tests/smoke -run TestS0RoleRoutingSmoke -v`
- `go test ./tests/smoke -run TestS1CentralIntakeSmoke -v`
- `go test ./tests/smoke -run TestS2ShipmentCreationSmoke -v`
- `go test ./tests/smoke -run TestS3ShipmentReceptionSmoke -v`
- `go test ./tests/smoke -run TestS4RegionalDistributionAndAlertsSmoke -v`
- `go test ./tests/smoke -run TestS5ReplenishmentRequestSmoke -v`
- `go test ./tests/smoke -run TestS6ReferenceDataManagementSmoke -v`
- `go test ./tests/smoke -run TestS7AdminAccountManagementSmoke -v`
- `make demo-smoke DEMO_SLICE=s6`
- `make demo-smoke DEMO_SLICE=s7`
- `make fmt-check`
- `make lint`
- `go vet ./...`
- `go build ./cmd/server`
- startup + `GET /healthz`
- `make test-smoke`
- `make test-cover`
- `go test ./tests/smoke`
- `go test ./...`

Current delivered state on the merged MVP baseline:

- `S7` is implemented on top of the delivered `S6` reference-data baseline without widening into self-service recovery, mutable role/headquarters reassignment, or hard delete
- central-admin-only `/central/accounts` now covers list, create, edit, password replace, manual `vk_peer_id` set/replace/clear as the current approved MVP path, and soft-disable behavior
- inactive accounts are rejected by auth, existing active-only `vk_peer_id` recipient routing remains compatible, and the UI blocks disabling the last active central administrator
- final cross-slice closeout synchronizes the verification matrix, acceptance evidence, and project-level handoff for delivered `S0-S7`
- no further approved implementation task remains inside the current MVP scope after `T043`

Important deferred-scope defaults after MVP closeout:

- the initial `central_admin` bootstrap account remains manual-in-DB
- `S7` does not introduce hard delete, self-service password recovery, mutable role reassignment, or mutable headquarters reassignment for existing accounts
- `S7` manual `vk_peer_id` set/replace/clear remains the current approved MVP path for VK recipient binding
- automatic `vk_peer_id` detection or bot-driven auto-binding is deferred beyond the current MVP closeout and does not belong to the delivered `S0-S7` frontier

## Local Demo Workflow

The repository now provides a canonical local demo path for delivered slices.
For the currently delivered slices, the supported entrypoints are:

- `make demo-s0`
- `make demo-s1`
- `make demo-s2`
- `make demo-s3`
- `make demo-s4`
- `make demo-s5`
- `make demo-s6`
- `make demo-s7`
- `make demo-info DEMO_SLICE=s0`
- `make demo-info DEMO_SLICE=s1`
- `make demo-info DEMO_SLICE=s2`
- `make demo-info DEMO_SLICE=s3`
- `make demo-info DEMO_SLICE=s4`
- `make demo-info DEMO_SLICE=s5`
- `make demo-info DEMO_SLICE=s6`
- `make demo-info DEMO_SLICE=s7`
- `make demo-smoke DEMO_SLICE=s0`
- `make demo-smoke DEMO_SLICE=s1`
- `make demo-smoke DEMO_SLICE=s2`
- `make demo-smoke DEMO_SLICE=s3`
- `make demo-smoke DEMO_SLICE=s4`
- `make demo-smoke DEMO_SLICE=s5`
- `make demo-smoke DEMO_SLICE=s6`
- `make demo-smoke DEMO_SLICE=s7`

What `make demo-sX` does:

1. starts local PostgreSQL with `docker compose up -d db`
   and waits for the database health check
2. performs a hard reset of the local demo database schema
3. runs migrations
4. seeds known demo data for the selected slice
5. prints the demo accounts and manual-check note path
6. starts the Go web application locally

Important safety rule:

- the destructive demo reset is allowed only for local demo DSNs such as
  `localhost`, `127.0.0.1`, or the local Compose hostname `db`

Canonical local demo defaults:

- app URL: `http://localhost:8080`
- demo central login: `central_admin_demo`
- demo central password: `central-demo-pass`
- demo regional login: `regional_admin_demo`
- demo regional password: `regional-demo-pass`

Slice-specific demo coverage:

| Slice | Command | What you can check manually | Manual note |
|---|---|---|---|
| `S0` | `make demo-s0` | login, logout, central/regional route boundaries | [tests/smoke/s0-role-routing.md](/Users/dalependin/GolandProjects/aid-accounting-system/tests/smoke/s0-role-routing.md) |
| `S1` | `make demo-s1` | central intake, confirmation UX, stock refresh | [tests/smoke/s1-central-intake.md](/Users/dalependin/GolandProjects/aid-accounting-system/tests/smoke/s1-central-intake.md) |
| `S2` | `make demo-s2` | shipment creation, pending shipment detail/list, protected photo open | [tests/smoke/s2-shipment-creation.md](/Users/dalependin/GolandProjects/aid-accounting-system/tests/smoke/s2-shipment-creation.md) |
| `S3` | `make demo-s3` | regional pending shipments, final reception confirmation, exact/discrepancy result states | [tests/smoke/s3-shipment-reception.md](/Users/dalependin/GolandProjects/aid-accounting-system/tests/smoke/s3-shipment-reception.md) |
| `S4` | `make demo-s4` | regional stock page, threshold setup, distribution confirmation, visible low-stock state, non-blocking alert warning | [tests/smoke/s4-regional-distribution-and-alerts.md](/Users/dalependin/GolandProjects/aid-accounting-system/tests/smoke/s4-regional-distribution-and-alerts.md) |
| `S5` | `make demo-s5` | replenishment form, transient VK-only semantics, success/non-success states, retry, proof of no stock change | [tests/smoke/s5-replenishment-request.md](/Users/dalependin/GolandProjects/aid-accounting-system/tests/smoke/s5-replenishment-request.md) |
| `S6` | `make demo-s6` | category/headquarters reference-data management, immutable fields, and downstream usage in intake plus shipment creation | [tests/smoke/s6-reference-data-management.md](/Users/dalependin/GolandProjects/aid-accounting-system/tests/smoke/s6-reference-data-management.md) |
| `S7` | `make demo-s7` | central-admin account list, create/edit admin flows, password replace, manual `vk_peer_id` set/replace/clear, soft-disable and login denied | [tests/smoke/s7-admin-account-management.md](/Users/dalependin/GolandProjects/aid-accounting-system/tests/smoke/s7-admin-account-management.md) |

Current demo data by slice:

- `S0`: one central headquarters, one regional headquarters, one central demo admin, one regional demo admin
- `S1`: everything from `S0`, plus demo categories `Rice (kg)` and `Water (bottle)` for manual intake registration
- `S2`: everything from `S1`, plus seeded central stock `Rice=40` and `Water=20` for manual shipment creation
- `S3`: everything from `S2`, plus two pending inbound shipments for the regional demo admin and a persisted test `vk_peer_id` on the central demo admin for discrepancy-recipient routing
- `S4`: everything from `S2`, plus seeded regional stock `Rice=9` and `Water=5` created through a received-shipment path, with threshold setup left for manual verification and optional `DEMO_VK_PEER_ID` binding on the regional demo admin for low-stock alert checks
- `S5`: everything from `S4`, plus the replenishment form on `/regional/replenishment`; optional `DEMO_VK_PEER_ID` binds `central_admin_demo` for real delivery checks, and the regional stock stays unchanged by replenishment submission
- `S6`: everything from `S0`, with categories intentionally left empty so the central admin creates them through `/central/reference/categories`, while the seeded central headquarters stays in place and a new regional headquarters is created through `/central/reference/headquarters` before downstream intake and shipment checks
- `S7`: everything from `S0`, with the seeded central and regional demo accounts used as the baseline for `/central/accounts`; one regional headquarters already exists, so the central admin can immediately create additional central/regional admins through UI and then verify edit, soft-disable, and login-denied behavior

Important current schema rules that still shape the demo:

- `central_admin` must belong to the central headquarters, and `regional_admin` must belong to a regional headquarters
- category `unit_of_measure` is immutable; changing units requires creating a new category
- movement-ledger rows are append-only and linked to exact source lines in the database

Canonical operator pattern for later slices:

- `README.md` keeps the global run and demo commands
- `tests/smoke/*.md` keeps slice-specific manual steps and expected results
- all user-facing UI text and manual verification wording should stay in Russian
