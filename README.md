# Aid Accounting System

`aid-accounting-system` is a Go-based MVP for humanitarian-aid logistics between
one central headquarters and multiple regional headquarters. The system covers
intake, stock tracking, shipments, shipment reception, regional distribution,
low-stock alerts, replenishment requests, and administrator account
management.

## Current MVP Scope

The delivered scope covers `S0-S7`:

- authentication, sessions, and role-scoped workspaces
- central intake and derived central stock
- shipment creation with optional protected shipment photos
- regional shipment reception with discrepancy handling
- regional distribution and low-stock visibility
- VK-based discrepancy, low-stock, and replenishment messaging
- central reference-data management for categories and headquarters
- central administrator account management with manual `vk_peer_id`
  set/replace/clear and soft-disable

Deferred beyond the current MVP:

- automatic `vk_peer_id` auto-binding
- public invite or self-service account claiming
- self-service password recovery
- hard delete of administrator accounts
- mutable role reassignment for existing accounts
- mutable headquarters reassignment for existing accounts
- partial shipment reception

## Technology

- Go 1.25.x
- `net/http` + `http.ServeMux`
- server-rendered HTML with `html/template`
- PostgreSQL
- SQL-first migrations through `goose`
- session-based authentication with `scs/v2`
- local protected file storage for shipment photos
- VK outbound messaging

## Repository Layout

Key directories:

- `cmd/server/` - application entrypoint
- `cmd/demo-seed/` - slice-aware local demo seeding
- `internal/` - application modules and runtime wiring
- `web/templates/` - HTML templates
- `web/static/` - CSS and static assets
- `db/migrations/` - SQL migrations
- `tests/smoke/` - smoke tests and manual verification notes
- `docs/` - project documentation, architecture, UX, testing, ADRs, and diagrams

## Local Run

Minimum local prerequisites:

- Go 1.25.x
- Docker and Docker Compose
- Make

Typical local workflow:

1. Start PostgreSQL:
   `docker compose up -d db`
2. Prepare local configuration:
   `cp .env.example .env`
3. Run the application:
   `make run`

Useful commands:

- `make fmt`
- `make lint`
- `make vet`
- `make build`
- `make test`
- `make test-cover`
- `make test-smoke`
- `make verify`

## Local Demo Workflow

The repository provides slice-aware demo entrypoints that reset the local demo
database, run migrations, seed known data, and start the application.

Supported commands:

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

What each `make demo-sX` command does:

1. starts local PostgreSQL through `docker compose`
2. resets the local demo schema
3. runs migrations
4. seeds slice-specific demo data
5. prints demo accounts and the related manual note
6. starts the web application

Safety rule:

- destructive demo reset is intended only for local demo databases on
  `localhost`, `127.0.0.1`, or the local Compose hostname `db`

Default demo access:

- application URL: `http://localhost:8080`
- central demo login: `central_admin_demo`
- central demo password: `central-demo-pass`
- regional demo login: `regional_admin_demo`
- regional demo password: `regional-demo-pass`

Slice-specific manual notes:

| Slice | Manual note |
|---|---|
| `S0` | [tests/smoke/s0-role-routing.md](/Users/dalependin/GolandProjects/aid-accounting-system/tests/smoke/s0-role-routing.md) |
| `S1` | [tests/smoke/s1-central-intake.md](/Users/dalependin/GolandProjects/aid-accounting-system/tests/smoke/s1-central-intake.md) |
| `S2` | [tests/smoke/s2-shipment-creation.md](/Users/dalependin/GolandProjects/aid-accounting-system/tests/smoke/s2-shipment-creation.md) |
| `S3` | [tests/smoke/s3-shipment-reception.md](/Users/dalependin/GolandProjects/aid-accounting-system/tests/smoke/s3-shipment-reception.md) |
| `S4` | [tests/smoke/s4-regional-distribution-and-alerts.md](/Users/dalependin/GolandProjects/aid-accounting-system/tests/smoke/s4-regional-distribution-and-alerts.md) |
| `S5` | [tests/smoke/s5-replenishment-request.md](/Users/dalependin/GolandProjects/aid-accounting-system/tests/smoke/s5-replenishment-request.md) |
| `S6` | [tests/smoke/s6-reference-data-management.md](/Users/dalependin/GolandProjects/aid-accounting-system/tests/smoke/s6-reference-data-management.md) |
| `S7` | [tests/smoke/s7-admin-account-management.md](/Users/dalependin/GolandProjects/aid-accounting-system/tests/smoke/s7-admin-account-management.md) |

Current demo data highlights:

- `S0`: one central headquarters, one regional headquarters, one central demo
  admin, and one regional demo admin
- `S1`: `S0` plus demo categories for manual intake
- `S2`: `S1` plus seeded central stock for shipment creation
- `S3`: `S2` plus pending inbound shipments and test `vk_peer_id` routing
- `S4`: `S2` plus seeded regional stock for distribution and threshold checks
- `S5`: `S4` plus replenishment form and optional real-delivery recipient setup
- `S6`: `S0` with empty categories so reference data is created through the UI
- `S7`: `S0` baseline accounts and headquarters for account-management checks

## Schema Rules That Matter Operationally

- `central_admin` accounts belong to the central headquarters
- `regional_admin` accounts belong to exactly one regional headquarters
- category `unit_of_measure` is immutable
- current stock is derived from the append-only movement ledger
- ledger rows are linked to exact source document lines
- shipment photos are never exposed as public static assets

## Documentation Map

- Product requirements:
  [docs/requirements.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/requirements.md)
- System architecture:
  [docs/architecture.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/architecture.md)
- Technical baseline:
  [docs/technical-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/technical-baseline.md)
- UI/UX baseline:
  [docs/ui-ux-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/ui-ux-baseline.md)
- Testing strategy:
  [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md)
- Acceptance checklist:
  [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md)
- Domain glossary:
  [docs/domain-glossary.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/domain-glossary.md)
- Diagram index:
  [docs/diagrams.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams.md)
- Architecture decisions:
  [docs/adr](/Users/dalependin/GolandProjects/aid-accounting-system/docs/adr)

## Verification Baseline

The canonical full verification entrypoint is:

- `make verify`

Documentation-only and release-cleanup changes should also pass:

- `git diff --check`
