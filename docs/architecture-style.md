# Aid Accounting System Architecture Style

## Purpose

This document fixes the approved code-architecture style for the MVP codebase.
It complements the high-level system architecture in
[docs/architecture.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/architecture.md)
and the execution constraints in
[docs/technical-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/technical-baseline.md).

**Source of truth status**: approved architecture-style baseline

## Core Position

The project remains:

- a modular monolith
- an HTML-first server-rendered web application
- one Go process with PostgreSQL, local file storage, and VK integration

The approved code style is:

- manual dependency injection through an explicit composition root
- dependency inversion through consumer-owned interfaces
- selective use of ports/adapters where they reduce accidental complexity
- small, focused files with clear responsibilities

## Non-Goals

This style does **not** approve:

- a full clean-architecture rewrite
- a framework-based DI container
- a mass move to `internal/usecase/<one action per folder>`
- a generic repository abstraction for the whole codebase
- pattern usage only because it looks impressive in documentation

## Anti-Overengineering Policy

The repository explicitly forbids architecture inflation for its own sake.

- Do not introduce an abstraction only because it matches a named pattern.
- Do not increase indirection only to make the code look more "enterprise".
- Do not split code into extra packages or layers unless that split improves
  dependency direction, readability, testing, or change isolation.
- If a simpler solution keeps boundaries clear, the simpler solution wins.

Known design-pattern catalogs may be used as references, but a pattern is never
the goal by itself.

## Composition Root

The application must have one explicit composition root in `internal/platform/`.

The composition root is responsible for:

- loading config
- creating logger, DB, clock/time source, and external transports
- assembling repositories, services, and handler dependencies
- wiring the final HTTP handler and runtime host

It is **not** responsible for:

- holding business rules
- formatting user-facing messages
- implementing workflow decisions that belong to application/domain services

## Consumer-Owned Interfaces

Dependency interfaces are declared by the consumer, not by the provider.

Approved default:

- place dependency interfaces next to the consumer
- prefer a nearby `deps.go` when several dependencies belong to one consumer
- keep interfaces narrow and behavior-oriented
- avoid central "interfaces zoo" files shared by the whole project

This applies especially to:

- handlers depending on services
- application services depending on repositories or outbound transports
- orchestration code depending on cross-module collaborators

## File Structure Style

The repository prefers small, focused files.

Use file splitting when a file starts mixing several concerns such as:

- dependency interfaces
- DTO / command / result types
- orchestration code
- SQL helpers
- validation helpers
- view models or page-data structs

Recommended file roles:

- `deps.go` for dependency interfaces
- `types.go` or `models.go` for DTO-like structs
- `service.go` or workflow-specific files for orchestration logic
- `*_test.go` next to the touched package code

The goal is not "more files". The goal is lower cognitive load.

## Application and Adapter Boundaries

### Inbound adapters

- `internal/web/` and `cmd/demo-seed/` are inbound adapters
- handlers parse requests, call services, and render responses
- handlers must not accumulate business rules that belong in services

### Application / domain services

- workflow and invariant logic belongs in focused services
- services depend on narrow interfaces rather than concrete transports or
  framework details
- if a workflow crosses modules or touches an external transport, orchestration
  should not live in the handler

### Outbound adapters

- PostgreSQL repositories
- VK transport
- protected file storage
- shared SQL transaction infrastructure

Outbound adapters are implementation details behind service-owned or
consumer-owned interfaces.

## Selective Pattern Usage

The project allows selective use of known architecture and design techniques
only where they make the code simpler to reason about.

Typical valid uses in this repository:

- adapter-like wrappers around VK or filesystem APIs
- facade-like startup/runtime assembly in `internal/platform/`
- narrow factories inside the composition root when object construction becomes
  repetitive

Invalid uses:

- adding a new layer just to be able to name it after a pattern
- wrapping already simple code with extra indirection without a concrete gain
- inventing abstractions for dependencies that are not meaningfully substituted

## Applying The Style To Remaining Slices

For future and remaining slices such as `S4`, `S5`, `S6`, and `S7`, the approved default
is:

- keep HTTP handlers thin and let them coordinate request parsing, service
  calls, and rendering only
- place distribution, threshold-evaluation, and alert-trigger orchestration in
  focused services rather than scattering it across handlers or startup wiring
- declare consumer-owned interfaces close to the workflow that needs them,
  especially for recipient lookup, stock reads, threshold lookup, and outbound
  messaging
- keep infrastructure details such as VK transport, SQL transaction helpers,
  and persistence adapters behind narrow service-facing boundaries

For `S4` specifically, this means:

- distribution write rules should live in `internal/distribution/`, not in
  `internal/web/regional/`
- threshold evaluation and low-stock alert trigger should not be encoded as
  template conditionals or handler-local branching
- recipient-resolution policy should stay behind narrow interfaces and must not
  leak `database/sql` or transport details into handlers
- implementation should reuse the current route family and composition-root
  assembly rather than introducing a new package taxonomy or extra framework
  layer

For `S5` specifically, this means:

- replenishment-request composition and send/result orchestration should live
  in a focused service near the messaging boundary, not in
  `internal/web/regional/`
- category lookup, central-recipient lookup, and VK delivery should be reached
  through narrow consumer-owned interfaces near the workflow that uses them
- because the flow is transient, implementation should not introduce a new
  persistence-oriented replenishment aggregate, queue, or outbox if a focused
  service plus existing adapters is sufficient

For `S6` specifically, this means:

- category/headquarters rules should stay in focused `internal/reference/`
  services or repositories rather than drifting into handlers or templates
- implementation should not introduce a generic CRUD framework, shared admin
  backoffice engine, or cross-module repository abstraction just to support two
  reference screens
- immutable unit/kind behavior should be enforced in focused workflow logic and
  reflected by handlers/templates, not silently ignored in the view layer

For `S7` specifically, this means:

- account-management orchestration should stay inside focused `internal/access/`
  services, not inside `internal/web/central/` handlers
- last-active-central-admin protection and inactive-auth rejection belong to
  services and auth boundaries, not to template-only checks
- consumer-owned interfaces should stay close to account-management workflows
  if session/auth or recipient-resolution collaborators need to be abstracted
- implementation must not introduce a generic identity-management subsystem,
  role-mutation engine, or reusable admin CRUD framework that exceeds approved
  MVP scope

For `S8` specifically, this means:

- VK bind-token lifecycle and bind verification logic should stay inside
  focused `internal/access/` services, not inside callback handlers or
  `internal/platform/`
- the inbound VK callback should remain a thin top-level HTTP entrypoint that
  parses provider payloads, verifies callback authenticity, and delegates
  immediately to access-layer logic
- the persisted model should stay narrow: one bind-token record is enough; do
  not introduce a generalized registration aggregate, background worker, queue,
  or outbox for this MVP flow
- manual `vk_peer_id` set/replace/clear in `S7` remains the fallback path and
  must be accommodated rather than replaced by the auto-bind flow

## Current Hardening Direction

Before `S4`, the repository is expected to harden these areas:

- explicit composition root and startup wiring in `internal/platform/`
- shared SQL transaction infrastructure moved out of `internal/logistics/`
- consumer-owned interfaces and focused file splitting in touched packages
- stable testing style with generated mocks through `mockery`

## Related Artifacts

- [docs/architecture.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/architecture.md)
- [docs/technical-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/technical-baseline.md)
- [docs/testing-style.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-style.md)
- [docs/diagrams/code-architecture.mmd](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams/code-architecture.mmd)
- [docs/adr/ADR-007-architecture-style-and-testing-style.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/adr/ADR-007-architecture-style-and-testing-style.md)
