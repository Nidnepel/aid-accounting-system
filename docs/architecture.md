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

## Deferred Decisions

- exact session lifetime, timeout, and rotation settings
- exact VK transport and retry mechanics
- exact file format and size limits for photos
- backup policy for media
- post-MVP correction flows
- post-MVP partial reception

## Artifact Traceability

- **Requirements source**: [docs/requirements.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/requirements.md)
- **Spec Kit spec**: [specs/001-aid-logistics-mvp/spec.md](/Users/dalependin/GolandProjects/aid-accounting-system/specs/001-aid-logistics-mvp/spec.md)
- **Operational plan**: [specs/001-aid-logistics-mvp/plan.md](/Users/dalependin/GolandProjects/aid-accounting-system/specs/001-aid-logistics-mvp/plan.md)
- **Technical baseline**: [docs/technical-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/technical-baseline.md)
- **Architecture style**: [docs/architecture-style.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/architecture-style.md)
- **ADR index**: [docs/adr](/Users/dalependin/GolandProjects/aid-accounting-system/docs/adr)
- **Diagram index**: [docs/diagrams.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams.md)
