# Aid Accounting System MVP Technical Baseline

## 1. Purpose and Source of Truth

This document is the canonical technical handoff artifact for MVP
implementation chats. It aggregates the approved product requirements,
architecture, plan, ADRs, and diagram decisions into one explicit technical
baseline so future chats do not re-open stack, project structure, API shape, or
data-model choices.

This document fixes the following for the MVP:

- approved stack and tooling
- repository and file structure baseline
- HTML-first route and handler conventions
- high-level persisted and derived data model
- project-wide implementation conventions
- slice-specific handoff constraints

For user-facing interaction behavior, it works together with
[docs/ui-ux-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/ui-ux-baseline.md),
which is the canonical source for cross-slice UX/UI expectations.

For code-structure and unit-test conventions, it also works together with:

- [docs/architecture-style.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/architecture-style.md)
- [docs/testing-style.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-style.md)

Implementation chats MUST NOT override the following locally:

- architecture style: modular monolith
- frontend direction: server-rendered desktop-first web UI
- deployment shape: one application on one server
- transactional storage: PostgreSQL
- stock source of truth: movement ledger, not editable counters
- photo storage: protected local file storage
- replenishment request model: transient VK message, not persisted inventory
  entity

Approved upstream sources:

- [docs/consolidated-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/consolidated-baseline.md)
- [docs/requirements.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/requirements.md)
- [docs/architecture.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/architecture.md)
- [docs/architecture-style.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/architecture-style.md)
- [docs/testing-style.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-style.md)
- [specs/001-aid-logistics-mvp/spec.md](/Users/dalependin/GolandProjects/aid-accounting-system/specs/001-aid-logistics-mvp/spec.md)
- [specs/001-aid-logistics-mvp/plan.md](/Users/dalependin/GolandProjects/aid-accounting-system/specs/001-aid-logistics-mvp/plan.md)
- [docs/adr](/Users/dalependin/GolandProjects/aid-accounting-system/docs/adr)
- [docs/diagrams.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams.md)

Decision status legend used below:

- `confirmed`: fixed for MVP and not to be re-decided in implementation chats
- `assumption`: accepted working assumption until contradicted by approved docs
- `open question`: unresolved and blocking
- `deferred decision`: intentionally left for later because it does not block
  safe MVP implementation handoff

## 2. Approved Stack and Tools

| Area | Decision | Status | Why this is fixed now |
|---|---|---|---|
| Backend language/runtime | `Go 1.25.x` baseline, with local environment verified on `go1.25.3` | `confirmed` | Locks the standard library surface and avoids slice chats choosing different Go generations |
| HTTP/router | Standard library `net/http` with `http.ServeMux` | `confirmed` | Minimizes dependencies and keeps routing behavior predictable for a server-rendered admin UI |
| Template/rendering | Standard library `html/template` | `confirmed` | Matches the approved HTML-first UI direction and keeps rendering fully inside the Go app |
| Frontend UI model | Server-rendered HTML pages with Post/Redirect/Get after successful mutations | `confirmed` | Prevents slice chats from drifting into SPA or ad hoc AJAX-heavy flows |
| Client-side scripting | Minimal vanilla JavaScript only for progressive enhancement; no SPA framework, no HTMX, no JS build pipeline | `confirmed` | Keeps frontend risk low and aligned with the approved desktop-first delivery strategy |
| Styling | Hand-authored CSS files under `web/static/`; no CSS framework or bundler | `confirmed` | Avoids tooling drift and keeps UI implementation simple for MVP |
| UI copy language | All user-facing web UI copy is Russian; technical identifiers may remain English in code and tooling | `confirmed` | Prevents future slice chats from deepening mixed-language UI behavior |
| Database | PostgreSQL as the only transactional data store | `confirmed` | Already approved architecturally and required for a shared movement ledger |
| DB access | `database/sql` with `pgx/v5` stdlib driver and hand-written SQL | `confirmed` | Avoids ORM and code-generation drift while staying simple and explicit |
| Migration approach | SQL-first migrations managed with `goose` | `confirmed` | Gives one migration workflow for all future chats instead of tool-by-tool divergence |
| Auth model | Local user accounts stored in PostgreSQL with role, headquarters assignment, activation state, and optional `vk_peer_id` routing binding | `confirmed` | Prevents future chats from introducing external auth, ambiguous account lifecycle rules, or inconsistent user models |
| Session approach | Cookie-backed authenticated sessions using `scs/v2`; MVP session store may be in-memory because deployment is single-instance | `confirmed` | Fixes session direction now and avoids JWT vs server-session divergence |
| Password handling | Passwords stored only as secure hashes; plain-text credentials are forbidden beyond one-time bootstrap/seeding | `confirmed` | Ensures consistent minimum security expectations across chats |
| File upload | Standard multipart form upload handled inside the Go app | `confirmed` | Aligns with HTML-first forms and avoids separate media upload APIs |
| Photo storage | Protected local filesystem rooted under a non-public app data directory | `confirmed` | Already approved in ADR-003 and required for safe on-demand access |
| Photo serving | Binary file access only through authorized application handlers; never via a public static directory | `confirmed` | Prevents access-model drift and accidental exposure |
| VK integration boundary | One outbound adapter inside the monolith for logistics messaging plus one narrow inbound callback for `S8` account VK binding; recipient routing still comes from persisted `vk_peer_id` bindings | `confirmed` | Keeps VK outside the domain truth boundary while allowing the approved minimal auto-binding flow without inventing a broader registration subsystem |
| Replenishment delivery | Synchronous send on user action; request is not persisted and must fail visibly if VK send fails | `confirmed` | Prevents slice chats from inventing queues, outbox flows, or persisted request entities |
| Testing tools | Go `testing`, `httptest`, table-driven tests, and slice-level smoke checks | `confirmed` | Standardizes verification without adding test-framework drift |
| Local development tools | `go`, `make`, `docker compose`, `.env`-driven config | `confirmed` | Matches available local tooling and keeps bootstrap instructions uniform |
| Container/deployment tooling | One app `Dockerfile` plus `docker compose` for local/dev and single-host deployment shape | `confirmed` | Keeps deployment simple and consistent with one-server MVP |

### Tooling Notes

- `psql` is not currently available in the observed local environment. This does
  not block the baseline because PostgreSQL access for local development is
  expected through Docker Compose.
- `goose`, `sqlc`, `migrate`, and `air` are not currently installed. This
  baseline intentionally chooses a minimal toolchain that only requires `go`,
  `make`, and `docker compose` to get started.
- `golangci-lint` is adopted as the project-wide lint entrypoint and is
  configured in `.golangci.yml`. The repository bootstraps a pinned version
  into `./bin` through `make lint`, `make verify`, and `make verify-slice`, so
  linting stays reproducible and mandatory across implementation chats.

## 3. Repo and File Structure

### 3.1 Repository Shape

- `confirmed` This repository is a single-application repository, not a
  multi-service monorepo.
- `confirmed` The MVP uses one Go module at the repository root.
- `confirmed` Future implementation chats must not split the project into
  separate backend and frontend applications.

### 3.2 Planned Root Structure

```text
/
├── cmd/
│   ├── demo-seed/
│   └── server/
├── internal/
│   ├── access/
│   ├── demo/
│   ├── reference/
│   ├── inventory/
│   ├── logistics/
│   ├── distribution/
│   ├── messaging/
│   ├── media/
│   ├── web/
│   └── platform/
├── web/
│   ├── templates/
│   └── static/
├── db/
│   └── migrations/
├── storage/
│   └── uploads/
│       └── shipments/
├── tests/
│   └── smoke/
├── docs/
├── specs/
├── .env.example
├── Dockerfile
├── compose.yml
└── Makefile
```

### 3.3 Directory Responsibilities

| Path | Responsibility | Status |
|---|---|---|
| `cmd/demo-seed/` | Local demo reset and seed command for slice-level manual verification | `confirmed` |
| `cmd/server/` | Application entrypoint and startup wiring | `confirmed` |
| `internal/access/` | Local auth, admin-account management rules, role checks, and session-aware access rules | `confirmed` |
| `internal/demo/` | Local demo package metadata, seed helpers, and manual-check runbook output | `confirmed` |
| `internal/reference/` | Headquarters, categories, thresholds | `confirmed` |
| `internal/inventory/` | Movement ledger and derived stock balance logic | `confirmed` |
| `internal/logistics/` | Central intake, shipment creation, reception, discrepancy behavior | `confirmed` |
| `internal/distribution/` | Regional issue of aid | `confirmed` |
| `internal/messaging/` | Outbound operational notifications and replenishment send flow | `confirmed` |
| `internal/media/` | Shipment photo metadata and protected file access logic | `confirmed` |
| `internal/web/` | HTTP handlers, middleware, view models, form binding | `confirmed` |
| `internal/platform/` | Composition root, runtime host, and shared infrastructure adapters such as DB, config, session store, VK, filesystem storage, and SQL transaction wiring | `confirmed` |
| `web/templates/` | HTML templates and shared layout fragments | `confirmed` |
| `web/static/` | CSS, minimal JS, and non-sensitive static assets | `confirmed` |
| `db/migrations/` | SQL migrations managed by `goose` | `confirmed` |
| `storage/uploads/shipments/` | Runtime shipment photos; gitignored and never public | `confirmed` |
| `tests/smoke/` | End-to-end slice smoke checks and manual verification aids | `confirmed` |
| `docs/` | Canonical project docs and thesis-supporting artifacts | `confirmed` |

### 3.4 Layout Rules

- `confirmed` Package-local tests should live next to Go code where practical.
- `confirmed` Cross-slice smoke checks may live under `tests/smoke/`.
- `confirmed` Uploaded files MUST NOT be stored under `web/static/`.
- `confirmed` Templates and assets stay under `web/`, not under `internal/`.
- `confirmed` Environment examples live in `.env.example`, not only in README.
- `confirmed` New slice implementation chats should extend existing top-level
  directories rather than invent new root-level folders.
- `confirmed` Consumer-owned dependency interfaces should be declared near the
  usage site, preferably in a nearby `deps.go`.
- `confirmed` Generated interaction mocks should live in a sibling `mocks/`
  directory next to the consumer package.
- `confirmed` Shared SQL transaction infrastructure belongs to
  `internal/platform/`, not to one domain package.

## 4. High-Level API Baseline

### 4.1 API Style

- `confirmed` The MVP is `HTML-first`, not `JSON-first`.
- `confirmed` User-facing routes primarily render HTML pages and process HTML
  form submissions.
- `confirmed` JSON is limited to operational endpoints such as health checks,
  not to a separate public frontend API.
- `confirmed` Successful POST requests follow `Post/Redirect/Get`.
- `confirmed` Authenticated user-facing pages must expose a visible logout
  action and must not rely on a hidden route alone.
- `confirmed` Authenticated operational pages must expose a clear route back to
  the corresponding role workspace.
- `confirmed` Workspace-home navigation and logout must live in a consistent,
  visually coherent authenticated shell rather than drifting between screens.

### 4.2 Route Groups

| Route group | Scope | Rendering mode | Status |
|---|---|---|---|
| `/login`, `/logout` | Public auth entry and authenticated logout | HTML form + redirect | `confirmed` |
| `/healthz` | Operational health check | Plain text or JSON | `confirmed` |
| `/central/...` | Central admin pages and form actions | HTML-first | `confirmed` |
| `/regional/...` | Regional admin pages and form actions | HTML-first | `confirmed` |
| `/photos/...` | Authorized shipment-photo retrieval | Binary response through app | `confirmed` |

### 4.3 Role-Scoped Boundaries

- `confirmed` Central admin routes cover:
  - central stock
  - central intake
  - shipment creation and tracking
  - category management
  - headquarters management
  - admin-account management
- `confirmed` Regional admin routes cover:
  - regional stock for the assigned headquarters only
  - shipment reception
  - distribution
  - threshold management for the administered headquarters
  - replenishment request
- `confirmed` Regional admins must never be able to select or act on another
  headquarters through route parameters, hidden fields, or query strings.
- `confirmed` Shipment photo upload belongs to the central shipment flow only.
- `confirmed` Shipment photo viewing is an explicitly authorized read path and
  is not part of public asset serving.

### 4.4 Endpoint Grouping Baseline

These route families are fixed for MVP planning purposes. Exact handler names
and final concrete paths may be refined, but implementation chats must stay
within these boundaries.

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
- `POST /integrations/vk/callback`
- `GET /regional/stock`
- `GET /regional/shipments`
- `GET/POST /regional/shipments/{shipmentID}/receive`
- `GET/POST /regional/distributions/new`
- `GET/POST /regional/thresholds`
- `GET/POST /regional/replenishment`
- `GET /photos/{photoID}`

### 4.5 Error and Validation Conventions

- `confirmed` Validation errors re-render the same HTML form with field-level
  feedback and a `400`-class response.
- `confirmed` Business-rule conflicts such as insufficient stock, repeated
  reception finalization, or impossible distribution re-render the relevant page
  with a `409`-class response.
- `confirmed` Auth failures use redirect-to-login for anonymous access and
  `403` for authenticated but forbidden route families.
- `confirmed` Resource access outside the allowed headquarters scope should be
  treated as `404` to avoid leaking cross-headquarters resource existence.
- `confirmed` Replenishment send failure is blocking for the user action and is
  surfaced as a non-successful response with retry guidance.
- `confirmed` Non-blocking VK failures tied to already committed inventory truth
  are logged and surfaced operationally if feasible, but must not roll back the
  already accepted stock event.

### 4.6 List and Filter Conventions

- `confirmed` Lists and filters use `GET` query parameters only.
- `confirmed` Filtering is server-rendered; there is no separate filter API.
- `confirmed` Query parameters may be used for simple status, category, and
  date-range filtering where the screen needs it.
- `deferred decision` Pagination format is not fixed yet; MVP may use
  unpaginated lists if working set size remains small.

## 5. High-Level Data Model Baseline

### 5.1 Source of Truth Rule

- `confirmed` Stock is derived from persisted movement-ledger entries.
- `confirmed` Intake, shipment, reception, and distribution are business
  documents that generate movement entries.
- `confirmed` Current stock balance per headquarters and category is a derived
  view, not a user-editable source of truth.
- `confirmed` Implementation chats must not introduce editable stock counters as
  the primary truth model.

### 5.2 Persisted Objects

| Object | Purpose | Status |
|---|---|---|
| `user_account` | Local credentials, role, headquarters assignment, `is_active` soft-disable state, and optional `vk_peer_id` recipient binding | `confirmed` |
| `headquarters` | Central and regional headquarters reference data | `confirmed` |
| `category` | Tracked aid category and unit of measure | `confirmed` |
| `low_stock_threshold` | Threshold per category within a headquarters | `confirmed` |
| `intake` and `intake_line` | Central intake registration | `confirmed` |
| `shipment` and `shipment_line` | Outbound shipment document | `confirmed` |
| `shipment_photo` | Photo metadata and file reference for one shipment | `confirmed` |
| `shipment_reception` and reception detail lines | Final reception outcome, including discrepancy data | `confirmed` |
| `distribution` and `distribution_line` | Regional issue of aid | `confirmed` |
| `movement_entry` | Append-only stock-affecting ledger entry | `confirmed` |

### 5.3 Relationships

- `confirmed` One `headquarters` has many thresholds, users, movements, and
  operational documents within its scope.
- `confirmed` One `category` may appear across intake lines, shipment lines,
  reception outcomes, distribution lines, thresholds, and movement entries.
- `confirmed` One `shipment` has many shipment lines and zero or more
  `shipment_photo` records.
- `confirmed` One `shipment` has at most one finalized `shipment_reception` in
  MVP because partial reception is excluded.
- `confirmed` One `user_account` may carry an optional `vk_peer_id` binding for
  outbound VK routing; runtime recipient resolution does not depend on
  nicknames or screen names.
- `confirmed` Inactive `user_account` rows remain part of history and
  recipient-binding persistence, but they must not authenticate and must not be
  selected as outbound VK recipients.
- `confirmed` Each finalized intake, shipment, reception, and distribution
  yields one or more `movement_entry` records.
- `confirmed` `movement_entry` rows link to the exact source line that caused
  the stock change through explicit foreign keys, not through a polymorphic
  `reference_type/reference_id` pair.
- `confirmed` Duplicate same-category lines inside one business document are
  allowed and must remain traceable line by line in the ledger.

### 5.4 Derived and Transient Data

| Object | Type | Meaning | Status |
|---|---|---|---|
| Current stock per headquarters/category | Derived | Calculated from movement entries | `confirmed` |
| Pending shipment list | Derived from shipment status | Operational list of shipments awaiting reception | `confirmed` |
| Low-stock state | Derived | Result of comparing current stock to threshold | `confirmed` |
| Replenishment request payload | Transient | Sent to VK but not persisted as domain record | `confirmed` |
| File upload stream | Transient | Temporary upload processing state | `confirmed` |
| Session state | Transient | Authenticated browser session state | `confirmed` |

### 5.5 History-Preserving Expression

- `confirmed` Finalized stock-affecting records are append-only from a domain
  point of view.
- `confirmed` The MVP does not support edit-in-place or delete-as-correction for
  inventory-affecting operations.
- `confirmed` All stock-affecting writes must atomically persist both the
  business document outcome and the corresponding movement entries.
- `confirmed` Append-only ledger behavior is enforced at the database level; the
  application must not rely on UI or handler discipline alone to protect stock
  history.
- `deferred decision` Future correction workflows may introduce compensating
  records, but that is outside MVP.

### 5.6 Persistence Exclusions

- `confirmed` Donor data is excluded.
- `confirmed` Recipient data is excluded.
- `confirmed` Expiration date data is excluded.
- `confirmed` Replenishment request is not persisted as an inventory document.
- `confirmed` Photo previews or derived image assets are not persisted in MVP.
- `confirmed` Fractional quantities are excluded; inventory quantities are
  integer-only in MVP.

### 5.7 Slice-to-Object Baseline

| Slice | Minimum objects it relies on | Status |
|---|---|---|
| `S0` | `user_account`, `headquarters` | `confirmed` |
| `S1` | `category`, `intake`, `intake_line`, `movement_entry` | `confirmed` |
| `S1*` | hardened `user_account`, `category`, `intake`, `intake_line`, `movement_entry` constraints and append-only enforcement | `confirmed` |
| `S2` | `shipment`, `shipment_line`, `shipment_photo`, `movement_entry` | `confirmed` |
| `S3` | `shipment_reception`, reception detail lines, `movement_entry` | `confirmed` |
| `S4` | `distribution`, `distribution_line`, `low_stock_threshold`, `movement_entry` | `confirmed` |
| `S5` | existing stock/category data plus transient replenishment payload | `confirmed` |
| `S6` | `headquarters`, `category` | `confirmed` |
| `S7` | `user_account`, `headquarters` | `confirmed` |
| `S8` | `user_account`, `vk_peer_binding_token` | `confirmed` |

## 6. Project-Wide Conventions

### 6.1 IDs

- `confirmed` Persisted database entities use integer primary keys mapped to Go
  `int64`.
- `confirmed` Uploaded file names use opaque generated file names and MUST NOT
  rely on original client file names for uniqueness.
- `deferred decision` Exact file-name generation format is not fixed yet as
  long as it is collision-resistant and opaque.

### 6.2 Time and Time Zone

- `confirmed` All persisted timestamps are stored in UTC.
- `confirmed` UI rendering of timestamps uses the configured application
  timezone.
- `confirmed` The application exposes a configurable business timezone via
  environment configuration.
- `assumption` Default business timezone for MVP is `Europe/Moscow` unless
  overridden in deployment configuration.

### 6.3 Naming and Code Organization

- `confirmed` Go package names are short, lower-case, and business-oriented.
- `confirmed` Route paths use lower-case segments and noun-based groupings.
- `confirmed` Database objects use `snake_case`.
- `confirmed` Environment variables use the `AAS_` prefix.
- `confirmed` Files should stay small and focused; split files when interfaces,
  DTOs, orchestration, SQL helpers, and validation start mixing in one place.
- `confirmed` Overengineering is forbidden: do not introduce extra layers,
  patterns, or abstractions unless they simplify dependencies, testing, or
  readability in this repository.
- `confirmed` Manual DI through an explicit composition root is the approved
  default over framework-driven containers.

### 6.4 Environment and Config

- `confirmed` Runtime configuration is environment-driven.
- `confirmed` `.env.example` is the canonical example configuration file.
- `confirmed` Secrets are supplied via environment variables, not committed to
  the repository.
- `confirmed` The minimum expected configuration set includes:
  - app port
  - database connection string
  - session secret
  - storage root path
  - application timezone
  - VK enablement flag and API token
  - VK callback verification secret and confirmation token when `S8` is delivered
- `confirmed` Recipient routing for VK messages is resolved from persisted
  `user_account.vk_peer_id` bindings, not from a global environment variable.

### 6.5 Logging Minimum

- `confirmed` Logs are written to stdout/stderr in structured form.
- `confirmed` Every request log should include request ID, method, path, status
  code, and duration.
- `confirmed` Inventory-affecting operations should log actor ID, role, and
  headquarters context.
- `confirmed` VK delivery failures and unauthorized photo-access attempts must
  be logged.
- `confirmed` VK auto-bind attempts that are expired, replayed, invalidated,
  non-private, or conflicting must be logged without exposing the plaintext
  token.

### 6.6 Validation and Error Handling

- `confirmed` Input validation happens both at the form/handler boundary and at
  the domain-rule boundary.
- `confirmed` Stock-affecting operations must fail as a whole if validation or
  business rules fail.
- `confirmed` No slice may apply a stock change without the corresponding
  movement-entry write in the same transaction boundary.
- `confirmed` Inventory-changing actions require explicit confirmation before
  finalization in the UI.
- `confirmed` One intake operation may contain one or more intake lines; slice
  implementations must not collapse the approved intake document model into a
  permanently single-line form flow.
- `confirmed` User-facing labels, buttons, headings, success/error messages,
  navigation items, empty states, and confirmation text must be written in
  Russian.
- `confirmed` User-facing slices must also follow
  `docs/ui-ux-baseline.md` for navigation clarity, form behavior, user-facing
  states, table/list readability, and manual verification expectations.
- `confirmed` Database constraints and triggers must enforce role/headquarters
  ownership invariants for persisted stock-affecting records.
- `confirmed` Database constraints and triggers must enforce immutable category
  units and append-only ledger rows.

### 6.7 Documentation and Verification Rules

- `confirmed` If a slice changes route groups, data objects, environment
  variables, or operator behavior, the relevant docs must be updated in the same
  work cycle.
- `confirmed` Work is not complete without evidence: tests, build output, smoke
  checks, or an explicit manual verification note.
- `confirmed` Stock-rule and role-boundary work should be approached test-first.
- `confirmed` Integration-dependent slices require explicit integration checks,
  not only unit tests.
- `confirmed` Slice completion must also leave behind an interactive manual-check
  package when the functionality is user-facing.

### 6.8 Quality Gates and Canonical Commands

- `confirmed` Every completed task, slice, or major logical part of a slice must
  pass the required quality gates before it is presented as complete.
- `confirmed` Always-required checks after implementation are:
  - formatting
  - package-level tests for touched areas
  - `make lint`
  - `go vet ./...`
  - `go build ./cmd/server`
  - relevant smoke test or a documented manual smoke check
  - final `go test ./...`
- `confirmed` Conditional checks are mandatory when relevant:
  - config/bootstrap/migration changes require startup plus `GET /healthz`
    verification
  - VK-related changes require explicit integration checks for success/failure
    behavior
  - photo/storage changes require explicit authorized-access checks and
    confirmation that files are not served as public static assets
- `confirmed` Canonical project command entrypoints are:
  - `make fmt`
  - `make fmt-check`
  - `make lint`
  - `make vet`
  - `make build`
  - `make test`
  - `make test-smoke`
  - `make verify`
  - `make verify-slice PACKAGES="..." [SMOKE="..."]`
- `confirmed` `golangci-lint` is the primary lint tool and must run through the
  committed `.golangci.yml` configuration.
- `confirmed` Separate `staticcheck` and `govet` binaries are not required
  because their checks are enforced through `golangci-lint` plus `go vet`.
- `deferred decision` `gofumpt` and `goimports` are intentionally not required
  yet; `gofmt` remains the canonical formatter until stricter formatting
  tooling is explicitly adopted.

### 6.9 Self-Review and Completion Flow

- `confirmed` Completion order is mandatory:
  implementation -> verification -> self-review -> fixes -> rerun checks -> docs sync
- `confirmed` Self-review is a required quality gate, not a best-effort step.
- `confirmed` Every implementation chat must review:
  - architecture and technical-baseline compliance
  - alignment with approved requirements and current task scope
  - absence of unrelated edits
  - naming, readability, and maintainability
  - validation, error handling, and regression risk
  - required docs, diagrams, testing, and acceptance updates
  - whether a real interactive manual verification path exists
- `confirmed` Final completion reporting must state:
  - what was implemented
  - what was verified
  - what self-review found
  - what was fixed after self-review
  - which artifacts were updated
  - what limitations or risks remain

### 6.10 Local Demo Workflow and Manual Verification Package

- `confirmed` The canonical operator entrypoint for local interactive checks is
  `Makefile`, not ad hoc command sequences.
- `confirmed` Each delivered user-facing slice should provide or update:
  - one short local demo command such as `make demo-s1`
  - a hard-reset local demo data path for known-good state
  - a Go-based demo seed command behind `make`
  - documented demo accounts and minimum slice fixtures
  - a short manual verification note under `tests/smoke/`
- `confirmed` `README.md` keeps the global local-demo workflow and available
  `make demo-*` entrypoints.
- `confirmed` `tests/smoke/*.md` keeps slice-specific manual steps, demo
  accounts, and expected visible results.
- `confirmed` The canonical demo flow for this project is:
  database up -> local hard reset -> migrations -> slice seed -> app run -> manual check
- `confirmed` The destructive demo reset must stay local-only and must not be
  allowed against non-local DSNs.
- `confirmed` A slice is not operationally ready for handoff if the new feature
  cannot be demonstrated from a clean local environment in a few minutes.

### 6.11 Escalation Back to Planning

Implementation chats must stop and return to spec/plan approval if they need to:

- change the architecture style
- introduce a separate frontend application or JSON-first client API
- replace PostgreSQL as the primary store
- replace the movement ledger as stock source of truth
- change role boundaries or headquarters visibility rules
- persist replenishment requests as domain records
- replace protected local photo storage with a different storage model

## 7. Slice Handoff Baseline

### Slice S0 - Access Shell and Role Boundaries

- Technical context:
  - local accounts in PostgreSQL
  - cookie-backed authenticated sessions
  - route families already fixed as `/central/...` and `/regional/...`
- Depends on:
  - `user_account`
  - `headquarters`
  - session middleware
- Already fixed:
  - exactly two roles
  - each regional admin belongs to one regional headquarters
  - central and regional routes are separate working areas
- Must not be reconsidered locally:
  - external auth providers
  - JWT-first browser auth
  - multi-headquarters regional users

### Slice S1 - Central Intake and Central Stock

- Technical context:
  - stock truth comes from movement entries
  - central admin sees central stock only
- Depends on:
  - `category`
  - `intake`
  - `movement_entry`
- Already fixed:
  - intake is a stock-increasing event for central headquarters
  - unit of measure belongs to category
- Must not be reconsidered locally:
  - editable stock counters as primary truth
  - donor fields
  - expiration tracking

### Slice S1* - Schema Hardening and Stock-Truth Enforcement

- Technical context:
  - the accepted `S1` behavior must be preserved while weak schema contracts are
    upgraded to DB-enforced invariants
  - later slices must inherit line-level ledger traceability
- Depends on:
  - `user_account`
  - `category`
  - `intake`
  - `intake_line`
  - `movement_entry`
- Already fixed:
  - ledger rows link to exact source lines through explicit foreign keys
  - category `unit_of_measure` is immutable reference truth
  - duplicate same-category lines within one document are allowed
  - quantities are integer-only
- Must not be reconsidered locally:
  - polymorphic `reference_type/reference_id`
  - mutable ledger rows
  - editable stock counters
  - fractional quantities

### Slice S2 - Shipment Creation and Shipment Photos

- Technical context:
  - start only after the pre-S2 Batch 1 reconciliation hardening is green
  - shipment creation decreases central stock
  - photos are optional and attached only to shipments
  - photo binary access is authorized and on-demand only
- Depends on:
  - `shipment`
  - `shipment_line`
  - `shipment_photo`
  - `movement_entry`
- Already fixed:
  - shipment may have multiple photos
  - photos are not shown by default
  - upload uses multipart forms within HTML flow
- Must not be reconsidered locally:
  - public photo URLs
  - object storage adoption
  - preview gallery as baseline behavior

### Slice S3 - Regional Reception and Discrepancy Handling

- Technical context:
  - reception is one final action
  - regional stock increases by actual received quantity
  - missing quantity returns to no stock
  - `actual_quantity` is an integer in the range `0..shipped_quantity`
- Depends on:
  - pending shipment
  - `shipment_reception`
  - `movement_entry`
  - VK discrepancy send path
- Already fixed:
  - discrepancy notification is part of the approved `S3` flow
  - partial reception is excluded from MVP
  - discrepancy notification targets all `central_admin` users of the origin headquarters
  - recipients are resolved through `user_account.vk_peer_id` bindings
  - regional shipment-photo access is outside `S3`
  - committed reception is not rolled back by a later VK delivery failure
- Must not be reconsidered locally:
  - shipment reservation vs later stock subtraction
  - shortage returning to central stock
  - reconciliation workflow
  - over-receipt acceptance
  - regional shipment-photo viewer
  - nickname-based or screen-name-based VK recipient resolution

### Slice H1 - Architecture and Test-Style Hardening

- Technical context:
  - the hardening phase changes code structure and execution artifacts, not
    product scope
  - composition root and shared infrastructure wiring become explicit
  - unit-test conventions are standardized around table-driven tests and
    `mockery`
  - existing `S0-S3` behavior and scenarios must remain intact
- Depends on:
  - delivered `S0-S3`
  - existing `internal/platform/`, `internal/logistics/`, and `internal/web/`
    assembly points
  - approved architecture-style and testing-style artifacts
- Already fixed:
  - HTML-first monolith remains the approved deployment and UI model
  - ledger remains the stock source of truth
  - external integrations stay behind infrastructure adapters
- Must not be reconsidered locally:
  - a full clean-architecture rewrite
  - mass repository or package reorganization
  - replacing stable existing tests only for aesthetic uniformity
  - lowering coverage or dropping already implemented scenarios during refactor

### Slice S4 - Regional Distribution and Low-Stock Alert

- Technical context:
  - regional stock visibility must be exposed through the approved
    `/regional/stock` route family before or together with the distribution
    flow
  - distribution is a regional stock-affecting business document expressed as
    `distribution` plus one or more `distribution_line` rows
  - distribution decreases regional stock
  - low-stock state is derived from stock vs threshold
  - threshold is per category per administered headquarters
  - low-stock alert is a side effect of threshold breach and is not a separate
    stock source of truth
- Depends on:
  - H1 hardening gate
  - `distribution`
  - `distribution_line`
  - `low_stock_threshold`
  - `movement_entry`
  - regional route family: `/regional/stock`, `/regional/distributions/new`,
    and `/regional/thresholds`
- Already fixed:
  - alerts go to the admin responsible for that headquarters through configured `vk_peer_id` bindings
  - threshold management is local to the administered headquarters
  - post-`H1` implementation must keep handlers thin and push workflow logic
    into focused services with consumer-owned interfaces
- Must not be reconsidered locally:
  - central visibility into all regional stock
  - direct editable stock counters or alert state as stock truth
  - central-admin threshold UI as part of `S4`
  - rolling back a committed stock change because low-stock alert delivery
    could not be completed
  - separate analytics subsystem
  - global alert center

### Slice S5 - Replenishment Request and VK Failure Handling

- Technical context:
  - request is transient and sent synchronously through VK
  - the route family is `GET/POST /regional/replenishment`
  - one request may contain one or more category-and-quantity lines selected
    from the approved category catalog
  - central recipients are resolved from active `central_admin` accounts of
    the central headquarters through persisted `vk_peer_id` bindings
  - failure must be visible and retryable, and the request remains non-success
    if no reachable target exists or delivery cannot be completed
- Depends on:
  - regional role scope
  - category selection
  - VK adapter
  - post-`H1` thin-handler and consumer-owned-interface style
- Already fixed:
  - request is not persisted as a domain entity
  - failure is blocking for successful completion
  - missing target `vk_peer_id` bindings are treated as visible send failure
- Must not be reconsidered locally:
  - outbox or queue as default MVP behavior
  - pending replenishment table/entity
  - stock mutation or reservation as part of request submission
  - hidden retry worker or delivery journal

### Slice S6 - Reference Data Management Screens

- Technical context:
  - categories and headquarters are existing reference entities
  - this slice is a late administrative slice after core logistics
  - category `unit_of_measure` remains immutable after creation
  - headquarters kind remains immutable after creation
  - the single-central-headquarters invariant remains fixed
- Depends on:
  - central admin route family
  - `headquarters`
  - `category`
- Already fixed:
  - central admin manages categories and headquarters
  - threshold configuration remains with the admin of the relevant headquarters
- Must not be reconsidered locally:
  - moving this slice ahead of core logistics if deadline pressure exists
  - delegating category/headquarters maintenance to regional admins
  - category delete or unit mutation as MVP behavior
  - headquarters-kind mutation or second-central-headquarters creation flow

### Slice S7 - Admin Account Management

- Technical context:
  - the first bootstrap `central_admin` remains manual-in-DB and outside UI scope
  - ongoing account management happens only in the central-admin route family
  - `is_active` is the approved soft-disable mechanism; hard delete is excluded
  - `vk_peer_id` remains optional on create/edit and may be cleared manually as fallback
  - existing role and headquarters assignment are immutable for an existing account
- Depends on:
  - delivered `user_account` auth baseline
  - central-admin route family
  - `headquarters`
  - delivered `S6` headquarters reference-data UX
- Already fixed:
  - `central_admin` belongs to the central headquarters
  - `regional_admin` belongs to exactly one regional headquarters
  - outbound VK routing is resolved from persisted `user_account.vk_peer_id`
    bindings
- Must not be reconsidered locally:
  - hard delete as the normal account lifecycle
  - self-service password recovery
  - role mutation for an existing account
  - headquarters reassignment for an existing account
  - disabling the last active `central_admin`

### Slice S8 - VK Peer Auto-Binding

- Technical context:
  - auto-binding is a follow-up on the delivered `S7` account-management surface
  - one-time bind commands are generated only by central admins for accounts
    whose `vk_peer_id` is currently empty
  - the runtime stores only a token hash, expiry, use timestamp, and
    invalidation timestamp for pending bind commands
  - inbound VK handling is limited to one thin callback path outside the
    central/regional UI route families
- Depends on:
  - delivered `S7` account-management UX
  - delivered `user_account` auth baseline
  - VK adapter/config baseline
- Already fixed:
  - the account lifecycle remains admin-driven rather than self-service
  - `user_account.vk_peer_id` stays the only source of truth for outbound
    recipient routing
  - manual `vk_peer_id` set/replace/clear remains the fallback path
- Must not be reconsidered locally:
  - invite-link registration flow
  - public self-service account registration
  - self-service password reset
  - silent overwrite of configured `vk_peer_id`
  - background worker or generalized callback-command framework for MVP

## 8. Open Questions and Deferred Decisions

### Open Questions

- `none` No current open question blocks technical handoff to phase tasks.

### Deferred Decisions

- exact VK endpoint details and retry telemetry
- exact production callback hosting and deployment exposure details for the VK bind endpoint
- self-service password recovery model beyond central-admin replacement of passwords
- operational automation for first-account bootstrap beyond manual DB setup
- exact photo size and file-type limits
- exact pagination strategy if working data volume grows
- future correction and compensating-entry workflow
- future partial shipment reception model

## 9. Artifact Traceability

- Requirements source: [docs/requirements.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/requirements.md)
- Architecture source: [docs/architecture.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/architecture.md)
- Architecture-style source: [docs/architecture-style.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/architecture-style.md)
- Testing-style source: [docs/testing-style.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-style.md)
- Delivery plan source: [specs/001-aid-logistics-mvp/plan.md](/Users/dalependin/GolandProjects/aid-accounting-system/specs/001-aid-logistics-mvp/plan.md)
- ADR source: [docs/adr](/Users/dalependin/GolandProjects/aid-accounting-system/docs/adr)
- Diagram source: [docs/diagrams.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/diagrams.md)
- Thesis source notes: [docs/thesis-notes.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/thesis-notes.md)
