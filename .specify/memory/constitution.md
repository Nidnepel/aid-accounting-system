<!--
Sync Impact Report
Version change: 1.0.0 -> 1.1.0
Modified principles:
- I. Spec First, Then Code -> I. Source Of Truth Before Change
- II. Test-First For Critical Logic -> II. Phase-Gated Delivery
- III. Small Vertical Slices -> III. MVP Scope Discipline
- IV. No Unapproved Scope Drift -> IV. Vertical Slices With Verification
- V. Documentation Ships With Behavior -> V. Simplicity, Explicitness, And No Silent Assumptions
Added sections:
- None
Removed sections:
- None
Templates requiring updates:
- ✅ reviewed, no changes required: .specify/templates/plan-template.md
- ✅ reviewed, no changes required: .specify/templates/spec-template.md
- ✅ reviewed, no changes required: .specify/templates/tasks-template.md
- ✅ reviewed, no changes required: README.md
Follow-up TODOs:
- None
-->

# Aid Accounting System Constitution

## Core Principles

### I. Source Of Truth Before Change
Every project decision MUST follow this priority order: explicit user
clarifications in the current planning chat, approved baseline artifacts,
agreed MVP constraints, and then Spec Kit workflow rules. If a rule, behavior,
or scope boundary is not confirmed by those sources, it MUST NOT be treated as
approved. Unconfirmed interpretations MUST be labeled as `assumption`,
`open question`, or `deferred decision` instead of being silently adopted.

### II. Phase-Gated Delivery
Work MUST proceed through the Spec Kit chain
`constitution -> specification -> clarification -> plan -> tasks` before
implementation begins. A phase is considered complete only after its outcome is
stabilized in chat with a short contradiction and completeness check.
Implementation details such as API contracts, schema design, package structure,
pseudocode, or infrastructure choices MUST NOT be introduced before
requirements and clarification are complete. Architecture discussion is limited
to high-level interfaces, domain boundaries, major data concepts, and
integration shape.

### III. MVP Scope Discipline
The product MUST remain a deadline-oriented MVP centered on logistics between
the central headquarters and regional headquarters. Future ideas such as
partial shipment reception, corrective inventory operations, or additional role
types MUST be excluded from MVP scope unless explicitly re-approved. Frontend
technology choices MUST remain open until the architecture phase. Administrative
UI for lower-priority reference data may be deferred if core logistic flows
remain deliverable without it.

### IV. Vertical Slices With Verification
After architecture is approved, delivery MUST be decomposed into small vertical
slices with clear user-facing behavior. Each planned slice MUST declare expected
behavior, touched areas, verification approach, completion criteria, and
documentation impact before implementation starts. Backend business logic and
bug fixes MUST follow test-first discipline, and completion claims require
evidence such as tests, build output, smoke checks, or explicit manual
verification notes.

### V. Simplicity, Explicitness, And No Silent Assumptions
The default engineering bias MUST be simplicity first, surgical scope, and no
overengineering. Complexity requires explicit justification in planning
artifacts instead of being introduced preemptively. When a product ambiguity is
not blocking the current phase, it SHOULD be recorded as a `deferred decision`
rather than expanded into unnecessary design. If behavior can be safely handled
through a simpler product rule, confirmation step, or procedural guardrail in
MVP, that MUST be preferred over adding correction-heavy domain mechanisms.

## Project Constraints

- Backend technology for MVP is `Go`.
- The system scope is logistics between the central headquarters and regional
  headquarters, not a generic warehouse platform.
- Inventory is tracked separately per headquarters.
- Unit of measure is defined at the category level.
- Low-stock threshold is defined per category within a specific headquarters.
- Expiration dates are fully excluded from MVP.
- `donor` and `recipient` data are excluded from MVP storage.
- Notifications are sent through `VK`.
- Replenishment requests are transient MVP events and are not stored as
  persisted database entities.
- Photos are supported only for shipments in MVP, are optional, and a shipment
  may contain multiple photos.
- Regional admins are scoped to exactly one regional headquarters.
- Shipment reception in MVP is a single final action, not a phased workflow.
- Category and headquarters reference data are intended to be managed by the
  central admin, but their UI can be deferred to a late MVP stage if deadlines
  require it.
- Accidental-operation correction flows are out of scope for MVP; prevention
  through explicit confirmation is preferred instead.

## Workflow And Quality Gates

- Requirements, specification, clarification, and architecture are handled in a
  dedicated planning chat before execution chats begin.
- Backend, frontend, and documentation execution occur in separate chats that
  consume approved planning artifacts and must not reopen product decisions
  unless blocked.
- Each planning phase ends with a self-check for contradictions, missing scope,
  and premature design.
- Only blocking questions may interrupt progress; non-blocking uncertainty is
  documented and deferred.
- When blocking questions are necessary, they MUST be limited to the most
  architecture-relevant items first.
- If implementation reveals a change to public contracts, persistence shape, or
  architectural boundaries, the work MUST pause and return to the planning
  flow.
- After two failed implementation attempts, the team MUST switch to root-cause
  analysis before further changes.

## Governance

This constitution defines project-level engineering policy for the repository.
`AGENTS.md` provides day-to-day operating rules, while Spec Kit artifacts remain
the execution source of truth for approved work. Every spec, plan, and task
review MUST include a constitution compliance check. Amendments MUST be
documented in the planning chat, reflected in the relevant Spec Kit artifacts,
and versioned using semantic versioning: MAJOR for breaking governance changes,
MINOR for new or materially expanded principles, and PATCH for clarifications
that do not change working expectations.

**Version**: 1.1.0 | **Ratified**: 2026-04-18 | **Last Amended**: 2026-04-18
