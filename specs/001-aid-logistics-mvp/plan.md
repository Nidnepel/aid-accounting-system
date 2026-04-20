# Implementation Plan: Aid Logistics MVP

**Branch**: `001-aid-logistics-mvp` | **Date**: 2026-04-18 | **Spec**: [spec.md](/Users/dalependin/GolandProjects/aid-accounting-system/specs/001-aid-logistics-mvp/spec.md)
**Input**: Feature specification from `/specs/001-aid-logistics-mvp/spec.md`

## Summary

Deliver the approved logistics MVP in the smallest possible end-to-end slices on
top of the chosen architecture: Go modular monolith, server-rendered desktop-
first web UI, one-server deployment, PostgreSQL for operational data, and
protected local file storage for shipment photos.

## Technical Context

**Language/Version**: Go for backend and server-rendered web delivery  
**Primary Dependencies**: server-rendered web UI, PostgreSQL, VK integration,
protected local file storage  
**Storage**: PostgreSQL for operational data, protected local file storage for
shipment photos  
**Testing**: backend business rules verified test-first; integration checks for
VK and photo access; slice-level smoke checks  
**Target Platform**: one server hosting one Go application  
**Project Type**: internal admin web application  
**Performance Goals**: support day-to-day admin operations within agreed MVP
flows  
**Constraints**: 3-day deadline, desktop-first, no overengineering, no
low-level design at plan phase  
**Scale/Scope**: two admin roles, central headquarters plus multiple regional
headquarters, focused MVP logistics scope

## Constitution Check

- Approved source chain is respected: baseline -> spec -> clarify -> architecture
- Plan is organized around vertical slices, not horizontal subsystems
- Delivery is simplicity-first and MVP-scoped
- No requirement introduces hidden architecture expansion or speculative scope
- Plan keeps verification and documentation coupled to each slice

## Project Structure

### Documentation (this feature)

```text
specs/001-aid-logistics-mvp/
├── spec.md
└── plan.md
```

### Source Code (planned high-level shape)

```text
single Go application
single server-rendered web UI
single PostgreSQL database
single protected local photo storage area
```

**Structure Decision**: keep one deployable Go application with internal
modules aligned to business responsibilities, not separate services or a
separate SPA frontend.

## Delivery Strategy

- Deliver in small, testable, end-to-end slices.
- Front-load slices that create operational value earliest and de-risk stock
  behavior.
- Keep reference-data management screens late and cuttable.
- Treat VK and photo handling as bounded integration edges, not standalone
  workstreams.

## Must Have / Should Have / Cut

### Must Have

- access shell and role boundaries
- central intake and central stock visibility
- shipment creation
- shipment photo attachment and on-demand opening
- regional reception
- discrepancy handling
- VK discrepancy notification
- regional distribution
- threshold configuration for an admin's own headquarters
- low-stock alert in UI and VK
- replenishment request with failure-visible retry behavior

### Should Have

- category management screen
- headquarters management screen
- admin-account management screen

### Cut First If Needed

- reference-data and account-management screens
- richer list polish and convenience filters
- any photo previewing beyond explicit open-on-demand

## Vertical Slice Overview

- `S0`: Access shell and role boundaries
- `S1`: Central intake and central stock
- `S1*`: Schema hardening and stock-truth enforcement
- `S1R`: Batch 1 reconciliation hardening for visible logout, workspace-return navigation, multi-line intake, and Russian UI copy
- `S2`: Shipment creation and shipment photos
- `S3`: Regional reception and discrepancy handling
- `H1`: Architecture and test-style hardening before future slices
- `S4`: Regional distribution and low-stock alerts
- `S5`: Replenishment request and VK failure handling
- `S6`: Reference-data management screens
- `S7`: Admin-account management screens
- `S8`: VK peer auto-binding for admin accounts

## Detailed Slice Plan

### Slice S0

- **Goal**: establish usable login, role boundaries, and headquarters scoping
- **User value**: both roles can safely enter the system and see only their
  allowed workspace
- **Scenario covered**: central admin and regional admin log in and land in
  their role-specific work area
- **Backend work**: local accounts, role checks, regional-headquarters scoping,
  baseline reference-data availability assumptions
- **Frontend work**: login screen, role-aware landing screens, nav shell, empty
  states
- **Integration work**: none
- **Verification approach**: test-first for role and headquarters boundaries;
  smoke check for login and role routing
- **Documentation impact**: update startup/login instructions and role behavior
- **Risks / simplifications**: no self-service password reset, no account
  management UI in the initial access slice
- **Done condition**: both roles can access only their allowed working area
- **Dependencies**: none

### Slice S1

- **Goal**: record intake to the central headquarters and show central stock
- **User value**: central admin gets the first real accounting flow with visible
  result
- **Scenario covered**: intake registration updates central stock and movement
  history
- **Backend work**: intake registration, stock increase logic, movement history
- **Frontend work**: intake form, central stock view, confirmation and error
  states
- **Integration work**: none
- **Verification approach**: test-first for stock increase and movement history;
  smoke check for intake -> stock refresh
- **Documentation impact**: describe intake and central stock behavior
- **Risks / simplifications**: only central stock visibility is in scope
- **Done condition**: central intake updates stock and history correctly
- **Dependencies**: S0

### Slice S1*

- **Goal**: harden the schema so stock truth, role scoping, and line-level traceability are enforced structurally
- **User value**: shipment work starts from a safe persisted model instead of a weak transitional ledger shape
- **Scenario covered**: `S0` and `S1` remain green after schema hardening while the ledger becomes append-only and explicit-line-linked
- **Backend work**: line-level ledger FKs, immutable category units, role/headquarters DB guards, append-only enforcement
- **Frontend work**: preserve existing visible behavior
- **Integration work**: none
- **Verification approach**: DB-facing tests plus regression proof that `S0` and `S1` remain green
- **Documentation impact**: update diagrams, technical baseline, and the gate before shipment work
- **Risks / simplifications**: this is hardening only, not new product scope
- **Done condition**: later slices no longer depend on weak polymorphic ledger references
- **Dependencies**: S1

### Slice S1R

- **Goal**: reconcile manual Batch 1 findings before shipment work begins
- **User value**: the already delivered Batch 1 flows become usable and coherent enough that `S2` can build on them safely
- **Scenario covered**: authenticated users can return from operational screens to the headquarters workspace, log out through a clearly placed control, one intake can contain multiple lines, and delivered Batch 1 UI copy is Russian
- **Backend work**: intake flow expansion where needed to match the approved multi-line document model
- **Frontend work**: visible logout control, consistent workspace-home/logout placement, Russian UI localization, stock-table presentation adjustment
- **Integration work**: none
- **Verification approach**: re-run `S0` and `S1` package tests and smoke checks against the reconciled manual path
- **Documentation impact**: update smoke notes, testing strategy, acceptance checklist, and handoff gate before `S2`
- **Risks / simplifications**: do not mix shipment work into this slice
- **Done condition**: `S2` becomes the next clean execution point with no unresolved Batch 1 UX contradictions
- **Dependencies**: S1*

### Slice S2

- **Goal**: create shipments from central stock and support shipment photos
- **User value**: center can dispatch aid to regions through the system
- **Scenario covered**: shipment creation decreases central stock and creates a
  pending shipment with optional photos
- **Backend work**: shipment creation, central stock decrease, pending shipment
  lifecycle, photo association, protected file-access rules
- **Frontend work**: shipment form with multiple lines, optional photo attach,
  pending shipment list/detail, on-demand photo open
- **Integration work**: protected local photo storage
- **Verification approach**: test-first for shipment stock logic; access checks
  for photo open behavior; smoke check for create shipment flow
- **Documentation impact**: document shipment and photo behavior
- **Risks / simplifications**: no previews, no image processing, no gallery
- **Done condition**: shipment can be created from central stock and optional
  photos can be attached and opened on demand
- **Dependencies**: S1R

### Slice S3

- **Goal**: complete shipment reception and discrepancy handling in the region
- **User value**: regional admin can finalize receipt and center is informed of
  problems
- **Scenario covered**: regional admin accepts or records discrepancy, stock is
  updated by actual quantity, discrepancy is sent to VK
- **Backend work**: reception finalization, actual-vs-shipped stock rules,
  missing-quantity discrepancy rule, regional stock increase, movement history
- **Frontend work**: reception screen, expected vs actual outcome entry, final
  confirmation, discrepancy feedback
- **Integration work**: VK discrepancy notification
- **Verification approach**: test-first for discrepancy and stock rules;
  integration check for VK trigger; smoke check for shipment -> reception path
- **Documentation impact**: document reception and discrepancy semantics
- **Risks / simplifications**: no partial reception, no reconciliation workflow
- **Done condition**: regional reception works in one action and discrepancy
  behavior matches approved rules
- **Dependencies**: S2

### Slice H1

- **Goal**: harden code architecture and test conventions before the next
  user-facing slices
- **User value**: future slices build on a cleaner, more explicit technical
  structure without changing already delivered behavior
- **Scenario covered**: startup wiring becomes an explicit composition root,
  shared SQL transaction infrastructure moves out of `internal/logistics`,
  touched packages adopt consumer-owned interfaces and smaller focused files,
  and the repository gains a canonical `mockery`/coverage workflow
- **Backend work**: explicit runtime/container assembly, shared SQL transaction
  infra extraction, targeted file splitting in touched packages
- **Frontend work**: none beyond preserving already delivered behavior
- **Integration work**: none beyond keeping VK/storage/database adapters behind
  clearer boundaries
- **Verification approach**: full regression for `S0-S3`, coverage
  non-regression evidence, and startup/build validation
- **Documentation impact**: add architecture-style/testing-style artifacts,
  ADR, diagram, and rewrite the handoff/tasks for future slices
- **Risks / simplifications**: no full clean-architecture rewrite, no mass
  package reorganization, no forced rewrite of untouched stable tests
- **Done condition**: the repository has a stable code-architecture baseline
  and future implementation chats no longer invent dependency rules locally
- **Dependencies**: S3

### Slice S4

- **Goal**: support regional distribution and threshold-driven low-stock alerts
- **User value**: regional headquarters becomes operationally complete for
  issue and shortage detection
- **Scenario covered**: admin records distribution, stock decreases, threshold
  is configured for the administered headquarters, threshold breach becomes
  visible in the regional stock context, and the correct VK alert is sent
- **Backend work**: distribution aggregate and persistence, regional-stock read
  path for the assigned headquarters, threshold storage and evaluation per
  headquarters/category, and low-stock detection/orchestration
- **Frontend work**: `/regional/stock`, `/regional/distributions/new`, and
  `/regional/thresholds` with Russian confirmation, validation, success, and
  empty states
- **Integration work**: VK low-stock notification to the responsible
  headquarters admins with configured bindings only
- **Architecture-style expectations**: handlers stay thin, orchestration lives
  in focused services, consumer-owned interfaces stay near usage, and `S4`
  must not introduce new route families or overengineered layer trees
- **Verification approach**: test-first for distribution and threshold logic;
  interaction-focused checks for recipient resolution and VK send behavior;
  smoke check for stock view -> distribution -> threshold breach
- **Documentation impact**: document threshold configuration, low-stock
  visibility, and the manual demo/runbook evidence for `S4`
- **Risks / simplifications**: no alert center, no analytics dashboard, and no
  rollback of committed stock changes because alert delivery failed
- **Done condition**: distribution changes stock and threshold breach becomes
  visible and sends the correct alert without opening replenishment behavior
- **Dependencies**: H1

### Slice S5

- **Goal**: close the coordination loop with replenishment requests
- **User value**: region can request more aid directly through the system
- **Scenario covered**: regional admin composes one or more replenishment
  lines, sends a transient VK request to configured central-admin recipients,
  and sees an explicit success or visible non-success result with retry
- **Backend work**: transient request composition, central-recipient
  resolution, VK send behavior, and explicit non-success handling without
  persistence or stock mutation
- **Frontend work**: `/regional/replenishment`, Russian explanatory copy about
  transient send semantics, unmistakable success/failure states, and retry
- **Integration work**: VK replenishment request delivery through persisted
  `vk_peer_id` bindings for active `central_admin` recipients of the central
  headquarters
- **Architecture-style expectations**: handlers stay thin, orchestration lives
  in a focused service near the messaging boundary, and `S5` must not invent a
  persistence or queue layer
- **Verification approach**: test-first send semantics, interaction-focused
  checks for success/missing-binding/transport-failure behavior, and smoke
  check for retry behavior
- **Documentation impact**: describe non-persisted request semantics,
  user-facing retry behavior, and manual demo evidence
- **Risks / simplifications**: no outbox, no background retry worker, no
  hidden deduplication of repeated retry attempts
- **Done condition**: request is either delivered through VK or shown as not
  sent with retry available, without implying stored-document semantics
- **Dependencies**: S0, logically after S4

### Slice S6

- **Goal**: remove dependence on manual preloading for categories and
  headquarters
- **User value**: central admin can manage reference data through UI
- **Scenario covered**: central admin creates or updates categories and
  headquarters used by later flows
- **Backend work**: category and headquarters reference-data management with
  immutable category units after creation and a preserved single-central
  invariant
- **Frontend work**: category list/create/edit screens plus headquarters
  list/create/edit screens inside the central-admin workspace
- **Integration work**: none
- **Verification approach**: focused CRUD verification plus smoke check that
  core flows can use created reference data
- **Documentation impact**: update startup assumptions and admin reference-data
  instructions
- **Risks / simplifications**: no delete flow, no category-unit mutation, no
  headquarters-kind mutation, and no second central-headquarters creation flow
- **Done condition**: category and headquarters reference data can be managed
  through UI without reopening threshold ownership or account-management scope
- **Dependencies**: S0

### Slice S7

- **Goal**: remove dependence on direct database edits for ongoing admin-account
  onboarding and maintenance after the first bootstrap account exists
- **User value**: central admin can create, update, and soft-disable admin
  accounts without leaving the approved web interface
- **Scenario covered**: central admin creates new central/regional admins,
  updates password and sets/replaces/clears `vk_peer_id`, disables an old
  account, and the auth + routing rules continue to respect role,
  headquarters, and `is_active`
- **Backend work**: account-management service/repository support, auth checks
  for inactive accounts, and last-active-central-admin protection
- **Frontend work**: account list plus separate create/edit flows in the
  central-admin workspace with Russian validation and state messaging
- **Integration work**: no new external integration; reuse the existing
  `vk_peer_id` and auth model
- **Verification approach**: test-first account rule coverage plus smoke checks
  for create -> login -> disable -> login denied
- **Documentation impact**: update bootstrap/account-management guidance,
  acceptance evidence, and the operator handoff for the remaining project
- **Risks / simplifications**: initial `central_admin` bootstrap remains
  manual-in-DB, no self-service password recovery, no hard delete, and existing
  role/headquarters assignment remain immutable
- **Done condition**: ongoing admin-account management no longer requires direct
  database edits after the first bootstrap account exists
- **Dependencies**: S0, practically after S6 because regional-admin creation
  relies on the final headquarters reference-data UX

### Slice S8

- **Goal**: remove manual `peer_id` lookup from ongoing admin onboarding while
  preserving the approved admin-driven account lifecycle
- **User value**: central admin can safely bind the correct VK dialog to an
  account without asking the user for a numeric `peer_id`
- **Scenario covered**: central admin generates a one-time bind command for an
  account with empty `vk_peer_id`, the target user later sends it to the bot in
  a private dialog, and the system binds that dialog without overwriting an
  already configured value
- **Backend work**: one-time bind-token persistence, focused access-layer
  token lifecycle and consume rules, and invalidation on regeneration/manual
  `vk_peer_id` change/deactivation
- **Frontend work**: account-management pending/bound/expired states plus
  generate/regenerate command presentation with Russian instruction text and
  manual fallback clarity
- **Integration work**: one narrow inbound VK callback for account binding only;
  no invite-link registration, no public self-service registration, and no
  background worker
- **Verification approach**: test-first token lifecycle and callback coverage
  plus smoke/manual checks for `generate -> callback -> bound` and
  expiry/conflict behavior
- **Documentation impact**: update VK integration baseline, account-management
  UX/testing evidence, diagrams, and operator handoff for the new slice
- **Risks / simplifications**: private-dialog-only binding, one-time hashed
  token with 72-hour TTL, no overwrite of configured `vk_peer_id`, and no
  generalized identity or registration subsystem
- **Done condition**: operational admin onboarding no longer requires manual
  numeric `peer_id` lookup for the common case
- **Dependencies**: S7

## Dependencies and Implementation Order

- `S0 -> S1 -> S1* -> S1R -> S2 -> S3 -> S4 -> S5 -> S6 -> S7 -> S8`
- `S6`, `S7`, and `S8` remain late administrative slices after the core
  logistics chain is proven
- Within each slice:
  - backend rules first
  - frontend flow bound to approved behavior
  - integration wiring
  - verification
  - documentation update

## Delivery Risks and Simplifications

### Main Risks

- stock-rule drift across logistics steps
- role boundary leakage
- VK failure behavior causing false sense of success
- photo handling expanding beyond MVP
- time loss on low-value UI polish

### Simplifications

- server-rendered desktop-first UI
- one server
- no mobile optimization as an MVP target
- no correction workflows
- no partial reception
- no image previews or processing
- no background retry subsystem for VK

## Preparation for Tasks Phase

- Break `S0`, `S1`, `S2`, and `S3` first; they unlock the main logistics loop.
- Treat stock-affecting business rules as TDD-first task groups.
- Treat VK-dependent paths and photo-access behavior as integration-check
  groups.
- Attach documentation update tasks to each completed slice, not as a final
  cleanup batch.
