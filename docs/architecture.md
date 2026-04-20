# Aid Accounting System MVP Architecture

## Purpose

This document captures the approved high-level architecture for the MVP. It is
the canonical architecture artifact for future implementation chats, technical
documentation, and thesis source material.

**Source of truth status**: approved architecture  
**Related operational plan**: `specs/001-aid-logistics-mvp/plan.md`  
**Technical handoff baseline**: [docs/technical-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/technical-baseline.md)
**Code-architecture style baseline**: [docs/architecture-style.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/architecture-style.md)

## Architecture Summary

- **Architecture style**: modular monolith
- **Code organization style**: manual DI through an explicit composition root,
  consumer-owned interfaces, and selective ports/adapters without
  overengineering
- **Backend**: Go
- **Frontend strategy**: server-rendered, desktop-first web UI inside the same
  application
- **Deployment**: one application on one server
- **Transactional storage**: PostgreSQL
- **Stock source of truth**: append-only movement ledger with derived balances
- **Photo storage**: protected local file storage on the same server
- **Notification channel**: VK

## Architecture Drivers

- Deliver a working MVP in 3 days.
- Keep the system simple enough to implement and verify without deep frontend
  specialization.
- Preserve correct stock behavior across intake, shipment, reception, and
  distribution.
- Keep role and headquarters boundaries explicit.
- Avoid overengineering around media, integrations, and deployment.

## System Context

- Central admin and regional admin use one web application.
- The Go application contains both business logic and HTML-based admin UI.
- The application persists operational state in PostgreSQL.
- Shipment photos are stored in protected server-local storage and are served
  only through the application after authorization checks.
- The application sends outbound operational messages to VK by resolving stored
  recipient `peer_id` values from scoped admin accounts.

## Major Components

- **Access and Roles**: login, session handling, role checks, headquarters
  scoping.
- **Reference Data**: headquarters, categories, units of measure, thresholds.
- **Inventory Ledger**: stock-affecting movement history and derived balances.
- **Logistics**: central intake, shipment creation, shipment reception,
  discrepancy handling.
- **Distribution**: regional issue of aid.
- **Operational Messaging**: low-stock alerts, discrepancy notifications,
  replenishment requests.
- **Media Handling**: shipment photo attach/open behavior with protected access.

## Implemented Use-Case Coverage

The currently implemented architectural surface covers delivered slices
`S0-S7`:

- shared access shell with scoped login/logout and role-aware workspaces
- central intake and derived central stock visibility
- central shipment creation with protected shipment-photo access
- regional shipment reception with discrepancy handling and VK notification
- regional stock visibility, distribution, threshold management, and low-stock
  alerting
- regional replenishment requests with explicit transient VK-only semantics
- central-admin reference-data management for categories and headquarters
- central-admin account management with manual `vk_peer_id`
  set/replace/clear, soft-disable, and immutable role/headquarters assignment

This architecture intentionally stops short of:

- persisted replenishment entities or outbox-style alert storage
- a separate analytics subsystem for stock thresholds
- inbound VK auto-binding or token-based account-binding flows
- client-heavy list experiences beyond server-rendered pages and simple query
  filters

## Code Architecture Style

- Startup wiring lives in one explicit composition root under
  `internal/platform/`.
- Inbound adapters such as `internal/web/` stay thin and should not accumulate
  business rules.
- Application/domain services depend on narrow interfaces owned by the
  consumer.
- External transports such as VK and protected file storage are infrastructure
  adapters, not domain truth.
- Small, focused files are preferred over large mixed-responsibility files.
- Overengineering is explicitly rejected; patterns are valid only when they
  simplify the actual dependency structure and maintenance burden of this
  repository.

## Responsibility Boundaries

- Central admin responsibilities stay in central intake, shipment creation,
  central stock, and reference management.
- Regional admin responsibilities stay within one assigned regional
  headquarters.
- VK is an outbound integration boundary, not a source of inventory truth.
- Recipient routing for VK is stored in PostgreSQL account bindings rather than
  in one global recipient environment variable.
- Photo storage is an infrastructure concern around shipment records, not a
  separate subsystem.

## High-Level Data and Flow Shape

1. Intake increases central stock and records movement history.
2. Shipment creation decreases central stock and creates a pending shipment.
3. Reception increases regional stock by actual received quantities.
4. Missing quantity during discrepancy returns to no stock and remains only as
   discrepancy outcome.
5. Distribution decreases regional stock and records movement history.
6. Threshold breach surfaces in UI and sends VK alert to the responsible admin.
7. Replenishment request is sent through VK and is not stored as inventory
   state.
8. Movement history is the stock source of truth; current balances are derived
   from ledger entries rather than edited counters.
9. Stock-affecting ledger rows are append-only and must point to the exact
   source document line through explicit foreign keys so traceability survives
   future shipment, reception, and distribution growth.

## Architectural Views

### Context And Container Views

- Context diagram: [docs/diagrams/context.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/context.mmd)
- Container diagram: [docs/diagrams/containers.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/containers.mmd)
- Code-architecture diagram: [docs/diagrams/code-architecture.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/code-architecture.mmd)

### Database View

The current persisted schema is best read through two complementary diagrams:

- conceptual domain model:
  [docs/diagrams/domain-model.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/domain-model.mmd)
- implementation-oriented database schema:
  [docs/diagrams/database-schema.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/database-schema.mmd)

Together they show:

- role and headquarters scoping in persisted data
- one central headquarters with many regional headquarters in the current MVP
- business-document tables for intake, shipment, reception, and distribution
- threshold persistence per `headquarters + category`
- append-only `movement_entry` linkage to exact source lines
- admin-account persistence with soft-disable and optional outbound
  `vk_peer_id` binding
- why replenishment remains outside the persisted schema as a transient VK-only
  workflow rather than a stored inventory document

### Sequence Views For Implemented Flows

- login and workspace scoping:
  [docs/diagrams/login-sequence.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/login-sequence.mmd)
- central intake:
  [docs/diagrams/intake-sequence.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/intake-sequence.mmd)
- central shipment creation plus regional receipt:
  [docs/diagrams/shipment-sequence.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/shipment-sequence.mmd)
- regional reception and discrepancy notification:
  [docs/diagrams/reception-sequence.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/reception-sequence.mmd)
- regional distribution and low-stock alert:
  [docs/diagrams/distribution-sequence.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/distribution-sequence.mmd)
- regional replenishment request and visible VK failure semantics:
  [docs/diagrams/replenishment-sequence.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/replenishment-sequence.mmd)
- central-admin account creation, edit, and deactivation flow:
  [docs/diagrams/account-management-sequence.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/account-management-sequence.mmd)

### Use-Case View

- delivered actor/use-case coverage:
  [docs/diagrams/use-cases.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/use-cases.mmd)
- focused role/headquarters cardinality and scope view:
  [docs/diagrams/role-headquarters-scope.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/role-headquarters-scope.mmd)

This view is intentionally actor-oriented rather than package-oriented, so it
is easier to reuse in thesis text, architecture reviews, and future slice
handoffs.

## Data Integrity Principles

- Role-to-headquarters assignment is enforced in persistence, not only in route
  middleware.
- Category unit of measure is immutable reference truth; unit changes require a
  new category rather than a rewrite of history.
- Integer quantities are the only supported quantity model in MVP.
- Duplicate same-category lines within one business document are allowed, so
  line-level ledger linkage is required for unambiguous traceability.

## Deployment Shape

- one Go application instance
- one PostgreSQL database
- one protected local photo storage location
- one VK transport configuration plus recipient bindings in PostgreSQL

## Operational Verification and Handoff

- `Makefile` is the canonical operator entrypoint for local verification, not a
  loose collection of shell commands.
- User-facing slices should leave behind a runnable local demo path such as
  `make demo-s1`.
- `README.md` should explain the global local-demo workflow and available demo
  entrypoints.
- `tests/smoke/*.md` should explain how to check the delivered slice manually in
  the running application.
- When the data model or runtime flow changes, diagrams must be updated in the
  same work cycle so later implementation chats inherit the real boundaries.

## Approved Architectural Decisions

- `ADR-001`: use a Go modular monolith for the MVP
- `ADR-002`: use a server-rendered desktop-first web UI instead of React SPA
- `ADR-003`: use protected local file storage for shipment photos
- `ADR-004`: use the movement ledger as the primary stock source of truth
- `ADR-006`: resolve VK recipients through per-user `vk_peer_id` bindings
- `ADR-007`: harden code architecture and testing style through manual DI,
  consumer-owned interfaces, and `mockery`-based interaction mocks

## Risks

- Stock rule drift across multiple logistics operations
- Role or headquarters access leakage
- VK failure modes influencing perceived operation success
- Photo handling accidentally growing into a larger subsystem
- Late addition of richer browser-side behavior creating frontend complexity
- Late introduction of search-heavy stock tables without a consistent
  server-rendered filtering convention

## Deferred Decisions

- exact session lifetime, timeout, and rotation settings
- exact VK transport and retry mechanics
- exact file format and size limits for photos
- backup policy for media
- post-MVP correction flows
- post-MVP partial reception
- post-MVP category-name full-text search for larger stock and document tables

## Artifact Traceability

- **Requirements source**: [docs/requirements.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/requirements.md)
- **Spec Kit spec**: [specs/001-aid-logistics-mvp/spec.md](/Users/dalependin/GolandProjects/aid-accounting-system/specs/001-aid-logistics-mvp/spec.md)
- **Operational plan**: [specs/001-aid-logistics-mvp/plan.md](/Users/dalependin/GolandProjects/aid-accounting-system/specs/001-aid-logistics-mvp/plan.md)
- **Technical baseline**: [docs/technical-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/technical-baseline.md)
- **Architecture style**: [docs/architecture-style.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/architecture-style.md)
- **ADR index**: [docs/adr](/Users/dalependin/GolandProjects/aid-accounting-system/docs/adr)
- **Diagram index**: [docs/diagrams.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams.md)
