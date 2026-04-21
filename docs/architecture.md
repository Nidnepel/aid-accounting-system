# Aid Accounting System MVP Architecture

## Purpose

This document describes the current high-level architecture of the delivered
MVP and the main engineering constraints that shape the system.

## Architecture Summary

- architecture style: modular monolith
- backend language: Go
- web delivery: server-rendered HTML in the same application
- deployment shape: one application on one server
- transactional storage: PostgreSQL
- stock model: append-only movement ledger with derived balances
- photo storage: protected local file storage
- notification channel: VK

## Architecture Drivers

- keep the MVP simple to deploy and operate
- preserve stock correctness across intake, shipment, reception, and
  distribution
- keep role and headquarters boundaries explicit
- avoid unnecessary infrastructure around media, integrations, and deployment
- retain traceability for every stock-affecting operation

## System Context

- central and regional administrators use one web application
- the Go application renders HTML pages and handles all business logic
- PostgreSQL stores operational data and account bindings
- shipment photos are stored on the local filesystem and served only through
  authorized application handlers
- outbound operational notifications are sent through VK

## Major Components

- **Access and Accounts**: local authentication, sessions, role checks,
  headquarters scoping, and account management
- **Reference Data**: headquarters, categories, and thresholds
- **Inventory**: movement ledger and derived stock views
- **Logistics**: intake, shipment creation, and shipment reception
- **Distribution**: regional stock decrease and threshold-triggered shortage
  visibility
- **Messaging**: discrepancy alerts, low-stock alerts, and replenishment
  requests
- **Media**: shipment-photo metadata and protected file access
- **Platform**: configuration, database, sessions, routing, and runtime host

## Delivered Functional Surface

The current release includes:

- login/logout and role-aware workspaces
- central intake and central stock visibility
- shipment creation with optional protected shipment photos
- regional shipment reception with discrepancy handling
- regional distribution and low-stock visibility
- VK-based discrepancy, low-stock, and replenishment messaging
- central reference-data management
- central administrator account management

The architecture intentionally excludes:

- persisted replenishment documents
- a separate frontend application
- public media serving for shipment photos
- inbound VK auto-binding flows
- analytics or reporting subsystems beyond operational views

## Data And Flow Shape

1. Intake increases central stock and records movement history.
2. Shipment creation decreases central stock and creates a pending shipment.
3. Shipment reception increases regional stock by actual received quantities.
4. Missing quantity during discrepancy does not return to stock.
5. Distribution decreases regional stock and records movement history.
6. Threshold breach is visible in the UI and can trigger a VK alert.
7. Replenishment request is sent through VK and remains non-persistent.
8. Current balances are always derived from the movement ledger.

## Responsibility Boundaries

- central-admin operations stay within central stock, intake, shipment,
  reference-data management, and account management
- regional-admin operations stay within one assigned regional headquarters
- VK is an outbound integration boundary, not an inventory source of truth
- `vk_peer_id` recipient bindings are stored in PostgreSQL on administrator
  accounts
- photo storage is an infrastructure concern attached to shipment records

## Persisted Data Highlights

Core persisted entities:

- `headquarters`
- `user_account`
- `category`
- `intake` and `intake_line`
- `shipment`, `shipment_line`, and `shipment_photo`
- `shipment_reception` and `shipment_reception_line`
- `distribution` and `distribution_line`
- `low_stock_threshold`
- `movement_entry`

The schema intentionally does not contain a persisted replenishment entity in
the current MVP.

## Deployment Shape

- one Go application instance
- one PostgreSQL database
- one protected local photo-storage location
- one VK transport configuration plus per-user recipient bindings

## Operational Documentation

- operator and demo entrypoints are described in
  [README.md](/Users/dalependin/GolandProjects/aid-accounting-system/README.md)
- manual smoke notes live under
  [tests/smoke/](/Users/dalependin/GolandProjects/aid-accounting-system/tests/smoke)
- architecture diagrams are indexed in
  [docs/diagrams.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams.md)

## Related Decisions

- `ADR-001`: modular monolith
- `ADR-002`: server-rendered UI
- `ADR-003`: protected local photo storage
- `ADR-004`: movement ledger as stock source of truth
- `ADR-005`: line-level ledger traceability
- `ADR-006`: VK recipient binding through `user_account.vk_peer_id`
- `ADR-007`: explicit composition root and focused testing style

## Related Artifacts

- [docs/requirements.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/requirements.md)
- [docs/technical-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/technical-baseline.md)
- [docs/architecture-style.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/architecture-style.md)
- [docs/diagrams.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams.md)
- [docs/adr](/Users/dalependin/GolandProjects/aid-accounting-system/docs/adr)
