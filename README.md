# aid-accounting-system

This repository is set up for a strict `Spec-Driven Development` workflow in
`Codex`, with `Spec Kit` as the planning backbone and `superpowers` practices
applied during implementation.

## Working Model

- Use one chat for `requirements + SDD + architecture`.
- Use one chat for `backend` implementation.
- Use one chat for `frontend` implementation.
- Use one chat for `documentation / release hardening` when needed.

`Spec Kit` is the source of truth for approved requirements and tasks.
`superpowers` is used explicitly for `TDD`, `systematic debugging`, and
`verification before completion`.

## Spec Kit Flow

Run the planning flow in the requirements chat:

```text
constitution -> specify -> clarify -> plan -> tasks
```

Do not start implementation until that flow produces approved project artifacts.

## Quick Start

1. Open a new chat for requirements and architecture.
2. Paste the project brief or draft requirements.
3. Ask Codex to extract goals, actors, user flows, business rules, NFRs,
   corner cases, and unknowns.
4. Ask Codex to drive the `Spec Kit` flow and draft `AGENTS.md` rules.
5. Once spec, plan, and tasks are approved, open separate execution chats.

## Prompt Templates

See [docs/codex-workflow.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/codex-workflow.md)
for ready-to-paste prompts and execution rules.

## Baseline

The current merged project baseline from the draft technical specification and
overview article is captured in
[docs/consolidated-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/consolidated-baseline.md).
Use it as the starting point for the next `requirements + SDD + architecture`
chat.

## Implementation Status

Current implemented Batch 1 scope on the active implementation branch:

- `S0`: login/logout, session-backed role boundaries, central/regional landing shells
- `S1`: central intake registration, movement-ledger write path, derived central stock page, intake confirmation flow
- `S1*`: schema hardening for DB-enforced role/headquarters invariants, explicit ledger line linkage, immutable category units, and append-only movement history

Current verification evidence:

- `go test ./internal/access ./internal/logistics ./internal/inventory ./internal/web ./internal/platform`
- `go test ./tests/smoke -run TestS0RoleRoutingSmoke -v`
- `go test ./tests/smoke -run TestS1CentralIntakeSmoke -v`
- `go test ./tests/smoke`
- `go test ./...`

Current Batch 2 gate:

- `S2` must start from the hardened `S1*` schema, not from the original weak `reference_type/reference_id` ledger shape

## Trying The Current Interface

You can already try the current Batch 1 UI shell locally, but there is one important caveat:
the app does not yet include automatic demo seeding, so the database must contain at least
one central headquarters, one regional headquarters, a central admin user, a regional admin
user, and one category before login and central intake become meaningful.

Current manually testable UI scope:

- `/login`
- central-admin and regional-admin role routing
- `/central/stock`
- `/central/intake`
- intake confirmation flow

Recommended local flow:

1. Copy `.env.example` to `.env`.
2. If you plan to run the Go app on the host machine with `go run`, change `AAS_DATABASE_DSN`
   from `db:5432` to `localhost:5432`.
3. Start PostgreSQL with `docker compose up db`.
4. Apply migrations by starting the app.
5. Insert minimal bootstrap data into the database.
6. Open `http://localhost:8080/login`.

What must exist in the database before the UI is useful:

- one `headquarters` row with `kind='central'`
- one `headquarters` row with `kind='regional'`
- one `user_account` for `central_admin`
- one `user_account` for `regional_admin`
- at least one `category`

Important current schema rules:

- `central_admin` must belong to the central headquarters, and `regional_admin` must belong to a regional headquarters
- category `unit_of_measure` is immutable; changing units requires creating a new category
- movement-ledger rows are append-only and linked to exact source lines in the database

At the moment, bootstrap data is still manual. The implemented UI and runtime are ready, but
the repository does not yet provide a built-in demo seed command.
