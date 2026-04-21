# Aid Accounting System Architecture Style

## Purpose

This document defines the preferred code-structure style for the repository.
It complements the high-level architecture and the technical baseline.

## Core Position

The codebase stays:

- a modular monolith
- a server-rendered Go web application
- one process with PostgreSQL, protected local file storage, and VK integration

The approved style is:

- explicit composition root in `internal/platform/`
- manual dependency injection
- consumer-owned interfaces placed near usage
- small focused files with clear responsibility boundaries

## Non-Goals

This repository does not aim for:

- a full clean-architecture rewrite
- a DI framework or service locator
- a generic repository abstraction across the whole codebase
- additional layers added only for pattern purity

## Composition Root

`internal/platform/` is responsible for:

- loading configuration
- creating logger, database, session store, and external adapters
- wiring repositories, services, and handlers
- assembling the final HTTP handler and runtime host

It must not become a place for business rules or page-specific behavior.

## Consumer-Owned Interfaces

Approved default:

- define dependency interfaces in the consumer package
- prefer `deps.go` when several dependencies belong together
- keep interfaces narrow and behavior-oriented
- avoid shared global interface catalogs

## File Structure

Split files when one file starts mixing:

- dependency interfaces
- DTO-like structs
- orchestration logic
- SQL helpers
- validation helpers
- page-data/view-model structs

Recommended file roles:

- `deps.go` for interfaces
- `types.go` or `models.go` for DTO-like structs
- `service.go` or operation-specific files for orchestration
- `*_test.go` next to the touched package

## Adapter Boundaries

Inbound adapters:

- `internal/web/`
- `cmd/demo-seed/`

Outbound adapters:

- PostgreSQL repositories
- VK transport
- protected file storage
- shared SQL transaction infrastructure

Handlers should parse input, call services, and render responses. Business
rules belong in focused services, not in handlers or templates.

## Anti-Overengineering Rule

- do not introduce indirection without a concrete gain in readability, testing,
  or dependency direction
- if the simpler solution keeps boundaries clear, the simpler solution wins

## Related Artifacts

- [docs/architecture.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/architecture.md)
- [docs/technical-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/technical-baseline.md)
- [docs/testing-style.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-style.md)
