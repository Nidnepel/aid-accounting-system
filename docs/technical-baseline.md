# Aid Accounting System MVP Technical Baseline

## Purpose

This document fixes the current technical baseline for the repository. It
describes the chosen stack, runtime structure, route families, data rules, and
operator-facing engineering constraints for the delivered MVP.

## Approved Stack

| Area | Decision |
|---|---|
| Language/runtime | `Go 1.25.x` |
| HTTP/router | standard library `net/http` with `http.ServeMux` |
| Rendering | standard library `html/template` |
| Database | PostgreSQL |
| DB access | `database/sql` with `pgx/v5` stdlib driver and handwritten SQL |
| Migrations | SQL-first migrations with `goose` |
| Auth/session | cookie-backed sessions with `scs/v2` |
| Styling | hand-authored CSS under `web/static/` |
| JS | minimal vanilla JavaScript only where needed |
| File upload | multipart handling inside the Go application |
| Photo storage | protected local filesystem storage |
| Messaging | VK outbound integration |
| Testing | Go `testing`, `httptest`, smoke tests, and manual notes |
| Local tooling | `go`, `make`, `docker compose`, `.env`-driven config |

## Repository Structure

```text
/
├── cmd/
│   ├── demo-seed/
│   └── server/
├── internal/
│   ├── access/
│   ├── demo/
│   ├── distribution/
│   ├── inventory/
│   ├── logistics/
│   ├── media/
│   ├── messaging/
│   ├── platform/
│   ├── reference/
│   └── web/
├── web/
│   ├── static/
│   └── templates/
├── db/migrations/
├── storage/uploads/shipments/
├── tests/smoke/
├── docs/
├── .env.example
├── Dockerfile
├── compose.yml
└── Makefile
```

## Directory Responsibilities

- `cmd/server/` - application startup
- `cmd/demo-seed/` - local demo reset and seed workflow
- `internal/access/` - authentication and administrator account logic
- `internal/reference/` - headquarters, categories, and thresholds
- `internal/inventory/` - movement ledger and stock derivation
- `internal/logistics/` - intake, shipment creation, and shipment reception
- `internal/distribution/` - regional distribution logic
- `internal/messaging/` - outbound notification and replenishment delivery
- `internal/media/` - shipment-photo storage and protected access
- `internal/platform/` - configuration, runtime wiring, database, sessions, and
  shared infrastructure
- `internal/web/` - HTTP handlers, middleware, and page models
- `web/templates/` - HTML templates
- `web/static/` - CSS and non-sensitive static assets
- `db/migrations/` - SQL migrations
- `storage/uploads/shipments/` - runtime photo files, never publicly exposed
- `tests/smoke/` - smoke tests and manual verification notes

## Code Structure Rules

- the repository is one deployable Go application
- HTTP handlers stay thin and defer business rules to focused services
- runtime wiring lives in one explicit composition root under `internal/platform/`
- dependency interfaces are owned by the consumer and placed near usage,
  preferably in `deps.go`
- small focused files are preferred over large mixed-responsibility files
- overengineering is explicitly discouraged

## Route Families

| Route group | Purpose |
|---|---|
| `/login`, `/logout` | authentication entry and exit |
| `/healthz` | operational health check |
| `/central/...` | central-admin pages and actions |
| `/regional/...` | regional-admin pages and actions |
| `/photos/{photoID}` | authorized shipment-photo retrieval |

Current route surface includes:

- `GET/POST /login`
- `POST /logout`
- `GET /healthz`
- `GET /central/stock`
- `GET/POST /central/intake`
- `GET /central/shipments`
- `GET /central/shipments/{shipmentID}`
- `GET/POST /central/shipments/new`
- `GET/POST /central/reference/categories`
- `GET/POST /central/reference/headquarters`
- `GET /central/accounts`
- `GET/POST /central/accounts/new/central`
- `GET/POST /central/accounts/new/regional`
- `GET/POST /central/accounts/{accountID}/edit`
- `GET /regional/stock`
- `GET /regional/shipments`
- `GET/POST /regional/shipments/{shipmentID}/receive`
- `GET/POST /regional/distributions/new`
- `GET/POST /regional/thresholds`
- `GET/POST /regional/replenishment`
- `GET /photos/{photoID}`

## Data And Integrity Rules

- role-to-headquarters assignment is enforced in persistence
- `central_admin` belongs to the central headquarters
- `regional_admin` belongs to exactly one regional headquarters
- current stock is derived from `movement_entry`
- `movement_entry` is append-only
- each ledger row links to the exact source document line
- category `unit_of_measure` is immutable
- quantities are integer-only in the current MVP
- replenishment requests are non-persistent
- shipment photos must never be exposed through `web/static/`

## Runtime And Local Operations

- `Makefile` is the canonical entrypoint for local checks and demo runs
- local PostgreSQL is expected through `docker compose`
- `.env.example` documents the runtime configuration shape
- `make demo-sX` commands are the canonical local demo path for slices `S0-S7`
- manual browser verification lives in `tests/smoke/*.md`

## Verification Baseline

The standard repository checks are:

- `make fmt`
- `make lint`
- `make vet`
- `make build`
- `make test`
- `make test-cover`
- `make test-smoke`
- `make verify`

Documentation-only changes should also pass:

- `git diff --check`

## Deferred Technical Decisions

- exact VK retry strategy and delivery guarantees
- exact session lifetime tuning
- exact file-size and file-type limits for shipment photos
- backup policy for uploaded media
- post-MVP correction flows

