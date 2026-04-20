# Aid Accounting System Domain Glossary

## Purpose

Canonical terminology for development, documentation, diagrams, and thesis
materials.

## Glossary Policy

If a technical term is used repeatedly across chats, docs, or implementation
notes, it should be defined here once and then used consistently.

For project-specific terms, define:

- what the term means in this project
- where it is used
- what should not be called by that term

## Terms

| Term | Meaning in this project | Used in | Do not use it for |
|---|---|---|---|
| `source of truth` | The main approved artifact or model that wins when interpretations conflict | `specs/*`, `docs/technical-baseline.md`, `docs/tasks.md` | Any convenient summary that is not authoritative for the topic |
| `handoff` | Transfer of enough approved context so the next implementation chat can start without re-planning | `docs/tasks.md`, implementation chat kickoff | A long chat recap with no durable repo artifact |
| `readiness gate` | A formal check that an artifact set or batch is ready for the next phase | planning and batch decisions | A vague feeling that the project is "probably ready" |
| `quality gate` | A required verification checkpoint such as build, tests, lint, smoke checks, docs sync, or self-review | `AGENTS.md`, `docs/testing-strategy.md` | Optional nice-to-have checks |
| `batch` | A near-term group of slices or tasks delivered as one execution wave | `docs/tasks.md`, `specs/001-aid-logistics-mvp/tasks.md` | The whole MVP at once |
| `vertical slice` | A small end-to-end feature crossing only the minimum necessary layers | `S0-S8`, plan and tasks artifacts | A purely backend-only or frontend-only horizontal chunk |
| `hardening` | Strengthening artifacts, rules, or handoff clarity without adding new product scope | planning and documentation phases | Normal feature implementation |
| `seed / bootstrap data` | Initial records needed so the app can start or be meaningfully checked | startup and local manual verification | Arbitrary demo records with no role in startup flow |
| `ledger` | The append-only movement journal that acts as stock truth | inventory model, architecture, technical baseline | Generic logs or any event history |
| `derived balance` | A current stock view calculated from ledger entries | inventory and stock views | A directly edited stock field |
| `transient` | Temporary data handled in flow but not stored as a persistent domain entity | replenishment request payload, session state | Any record that is simply low-priority |
| `smoke test` | A short proof that the main scenario works end to end | `tests/smoke/`, acceptance artifacts | A full regression suite |
| `acceptance gate` | The set of conditions that must be satisfied before a slice is considered accepted | `docs/acceptance-checklist.md` | A single passing unit test |
| `self-review` | Mandatory post-implementation self-check after verification and before completion | `AGENTS.md`, `docs/testing-strategy.md`, `docs/acceptance-checklist.md` | A quick glance at the diff with no checklist |
| `UI copy` | User-facing text in the web interface: labels, buttons, headings, messages, navigation, and empty states | templates, acceptance artifacts, manual smoke notes | Technical identifiers, route paths, or library names in code |
| `Russian-only UI` | The project rule that all user-facing web UI copy must be Russian | `AGENTS.md`, `docs/requirements.md`, `docs/technical-baseline.md`, smoke notes | A rule that forces Russian names for code symbols, files, commands, or libraries |
| `authenticated navigation shell` | The shared visible page frame for signed-in users that carries orientation, workspace navigation, and logout | templates, UX/UI baseline, acceptance checks | A hidden route structure with no visible navigation |
| `primary action` | The main action a page is intended to help the user complete next | forms, workspace cards, action sections, UX/UI baseline | Every link or button on a page equally emphasized |
| `secondary action` | A supporting or escape action that helps the user continue, go back, or cancel without competing with the primary action | forms, confirmation screens, UX/UI baseline | An unrelated low-level operator link |
| `success state` | The visible result shown after an operation completes correctly | templates, smoke notes, acceptance checks | A silent redirect with no user-facing feedback |
| `validation error state` | User-facing feedback explaining what input or rule failed and what to correct | forms, smoke notes, UX/UI baseline | A raw backend error or untranslated technical message |
| `system error state` | A user-facing failure state that makes clear the operation did not complete successfully | integration/UI flows, acceptance checks | A message that leaves success vs failure ambiguous |
| `empty state` | A visible explanatory state when the list, table, or workflow currently has no data to show | tables, list screens, smoke notes, UX/UI baseline | A blank page or empty table with no explanation |
| `composition root` | The single startup assembly point where concrete dependencies are created and wired together | `internal/platform/`, architecture-style docs, ADRs | A place where business rules should live |
| `manual DI` | Explicit dependency construction in code without a DI framework | startup wiring, architecture-style docs | A generic service locator or hidden global singleton graph |
| `consumer-owned interface` | A narrow interface declared by the consumer of a dependency, usually near the usage site | `deps.go`, handlers, services, testing style | A shared global interface file used by unrelated packages |
| `outbound adapter` | Infrastructure code that talks to an external system such as VK, filesystem, or SQL transaction wiring | `internal/platform/`, messaging, architecture docs | Business logic or user-facing handlers |
| `application service` | A focused workflow/orchestration unit that coordinates domain rules and dependencies for one use case | service packages, architecture-style docs | A giant catch-all manager with unrelated responsibilities |
| `overengineering` | Extra indirection, layers, or patterns that do not simplify the real problem in this repository | architecture-style docs, ADRs, review notes | Any non-trivial design choice automatically |
| `testing style` | The approved repository conventions for unit-test structure, mock generation, and coverage rules | `docs/testing-style.md`, AGENTS, implementation handoff | The slice-specific verification matrix in `docs/testing-strategy.md` |
| `mockery` | The approved mock generator for new or refactored interaction-based tests in this repository | `docs/testing-style.md`, `Makefile`, implementation hardening | A requirement to rewrite every existing stable test immediately |
| `Central headquarters` | The main operational headquarters where aid intake is registered and from which shipments are dispatched | requirements, architecture, UI copy | Any regional office |
| `Regional headquarters` | A receiving headquarters that keeps its own stock, receives shipments, and issues aid | requirements, architecture, UI copy | The central headquarters |
| `Administered headquarters` | The headquarters whose thresholds and operational data a given admin may manage | role rules, thresholds, UI copy | A headquarters outside the admin's scope |
| `Category` | A tracked aid type with a fixed unit of measure | reference data, logistics flows | A single shipment line or stock record |
| `Intake` | A stock-increasing operation recorded at the central headquarters | intake flow, ledger, acceptance checks | Any external donor process details |
| `Shipment` | A transfer from central headquarters to a regional headquarters | logistics flow, photos, reception | A local distribution operation |
| `Shipment reception` | The final regional confirmation of what was actually received for a shipment | regional flow, discrepancy handling | A multi-step or partial receipt workflow |
| `Discrepancy` | A mismatch between shipped and actually received quantities | reception, alerts, acceptance checks | General user error unrelated to shipment contents |
| `Missing quantity` | The part of a shipment not actually received; in MVP it does not return to any stock balance | reception rules, discrepancy semantics | A value that should be automatically re-added to central stock |
| `Distribution` | A stock-decreasing regional issue operation without recipient identity storage | regional flow, ledger | Shipment dispatch from the center |
| `Low-stock threshold` | A per-headquarters, per-category trigger level for shortage alerts | thresholds, alerts, acceptance checks | A global stock minimum for the whole system |
| `Threshold breach` | The condition where stock for one headquarters/category reaches or falls below the configured low-stock threshold | thresholds, low-stock alerts, S4 verification | A VK delivery failure or any generic stock change |
| `Low-stock alert` | A VK notification and UI signal sent to the admin responsible for the affected headquarters | alerts, VK integration | A dashboard-only warning with no routing rule |
| `Replenishment request` | A transient user-initiated VK message composed from one or more category lines; it does not change stock and is not stored as an inventory entity | regional flow, VK integration | A persisted inventory document |
| `VK recipient binding` | The optional persisted `vk_peer_id` stored on an admin account and used to resolve who receives outbound VK messages | access model, messaging, S3-S5 tasks | A nickname, screen name, or one global environment variable for all recipients |
| `VK auto-binding` | The admin-initiated `S8` flow where a one-time command sent to the bot in a private dialog binds the correct `vk_peer_id` to an existing account | account management, VK integration, `S8` artifacts | Public self-service registration or invite-link onboarding |
| `VK binding token` | A short-lived one-time opaque token whose hash is stored so the system can verify a pending VK auto-bind command without persisting the plaintext token | access model, `vk_peer_binding_token`, `S8` tasks | A reusable invite code or a permanent account secret |
| `Bootstrap central admin` | The very first `central_admin` account created manually in the database before UI-based account management exists | `S0`, `S7`, technical baseline, planning artifacts | The normal ongoing way to create every later admin account |
| `Soft-disable` | Setting `user_account.is_active = false` so an account remains in history but can no longer authenticate or receive routed VK notifications | access model, S7 account-management rules, technical baseline | Hard delete of an account row |
| `Admin account management` | Central-admin-only UI for listing, creating, updating, and soft-disabling `central_admin` and `regional_admin` accounts within approved immutable role/headquarters rules | `S7`, tasks, acceptance artifacts | Self-service user profile management, role migration, or hard-delete operations |
| `Movement history` | The traceable record of intake, shipment, reception, and distribution operations | inventory model, verification, thesis notes | A mutable current-balance table |
| `Shipment photo` | Optional photo evidence attached to a shipment and opened only on explicit request | media handling, security checks | Public gallery content or generic file storage |
