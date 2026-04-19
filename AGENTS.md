<!-- SPECKIT START -->
# Codex Working Rules

This repository uses `Spec Kit` as the source of truth for discovery, specification,
planning, and task breakdown. All implementation work must follow approved project
artifacts before code changes begin.

## Source Of Truth

- Treat the approved `spec`, `plan`, `tasks`, and `constitution` as authoritative.
- Do not implement requirements that are not captured in the current approved spec.
- If a task would force a contract or architecture change, stop and return to the
  planning flow instead of patching around the issue.

## Chat Topology

- Use one chat for `requirements + SDD + architecture`.
- Use one separate chat for `backend` implementation.
- Use one separate chat for `frontend` implementation.
- Use one separate chat for `documentation / release hardening` when needed.
- Do not mix product discovery with day-to-day implementation in the same chat once
  execution starts.

## Task Execution Rules

- Work on one approved task at a time.
- Keep tasks small, verifiable, and scoped to a clear user-facing outcome.
- Do not make unrelated edits or opportunistic refactors.
- Prefer a vertical slice that touches only the minimum required layers.
- Before editing, restate the target behavior, touched areas, and verification plan.
- Implementation chats inherit project policy from `AGENTS.md`,
  `docs/technical-baseline.md`, `docs/architecture-style.md`,
  `docs/ui-ux-baseline.md`, `docs/testing-style.md`,
  `docs/testing-strategy.md`,
  `docs/acceptance-checklist.md`, and `docs/tasks.md`; do not ask the user to
  restate those rules unless a blocker requires clarification.
- Any user-facing slice must follow the approved UX/UI baseline and must not
  invent local navigation, state, or copy conventions that conflict with it.
- Prefer consumer-owned interfaces declared near the usage site, ideally in a
  nearby `deps.go`, over shared global interface files.
- Prefer small, focused files. If one file starts mixing dependency
  interfaces, DTOs, orchestration, SQL helpers, and validation, split it.
- Overengineering is explicitly forbidden: do not add indirection, layers, or
  named patterns unless they simplify dependencies, testing, or readability in
  this repository.

## TDD And Verification

- Use `test-first` for backend business logic and bug fixes.
- For each task: define the test, write the failing test, implement the minimum
  code, verify green, then refactor locally if needed.
- Do not mark work complete without evidence such as tests, build output, smoke
  checks, or an explicit manual verification note.
- Unit tests should follow `docs/testing-style.md`: table-driven by default,
  local `deps` struct for collaborators, `require` assertions, and generated
  interaction mocks via `mockery` for new or refactored interaction-heavy
  tests.
- If behavior, public contract, or run instructions change, update the relevant
  documentation in the same work cycle.
- If the task is user-facing, verify navigation clarity, confirmation behavior,
  validation feedback, success/error/empty states, and Russian UI copy against
  `docs/ui-ux-baseline.md`.
- Hardening and refactor phases must preserve existing test scenarios and must
  not reduce coverage for the touched areas.

## Quality Gates

- After each completed task, slice, or major logical part of a slice, run the
  required quality gates before declaring completion.
- Always-required checks after implementation are:
  - formatting check
  - package-level tests for touched areas
  - `make lint`
  - `go vet ./...`
  - `go build ./cmd/server`
  - relevant smoke test or a documented manual smoke check
  - final `go test ./...`
- Conditional checks are mandatory when relevant:
  - after config/bootstrap/migration changes, run an additional startup and
    `GET /healthz` check
  - after VK-related changes, run an integration check for success/failure
    behavior
  - after photo/storage changes, run an authorized-access check and confirm
    files are not exposed as public static assets
- Canonical command entrypoints live in `Makefile`. Prefer:
  - `make fmt`
  - `make fmt-check`
  - `make lint`
  - `make vet`
  - `make build`
  - `make test`
  - `make test-cover`
  - `make test-smoke`
  - `make verify`
  - `make verify-slice PACKAGES="..." [SMOKE="..."]`
- `make lint`, `make verify`, and `make verify-slice` must use the repository
  bootstrap for the pinned `golangci-lint` binary; lint is not optional just
  because there is no system-wide installation

## Mandatory Self-Review

- Completion order is mandatory:
  implementation -> verification -> self-review -> fixes -> rerun checks -> docs sync
- Self-review is a required quality gate, not best effort.
- Every implementation chat must review:
  - architecture and technical-baseline compliance
  - alignment with approved requirements and current task scope
  - absence of unrelated edits
  - naming, readability, and maintainability
  - validation, error handling, and regression risk
  - required docs, diagrams, testing, and acceptance updates
  - whether an interactive manual verification path exists
- After self-review:
  - fix issues immediately when straightforward
  - or raise the tradeoff explicitly to the user if a decision is needed
- Final user-facing completion notes must include:
  - what was implemented
  - what was verified
  - what self-review found
  - what was corrected after self-review
  - which artifacts were updated
  - what risks or limitations remain

## Communication Policy

- All user-facing responses must be written in Russian.
- All user-facing web UI copy must also be written in Russian.
- English may be used only for:
  - file paths
  - commands
  - identifiers and code symbols
  - library or tool names
  - technical terms that would lose precision in translation
- When an English technical term is used, explain it briefly in Russian unless
  it is already defined in `docs/domain-glossary.md`.
- Implementation chats must not introduce English labels, buttons, headings,
  validation messages, confirmation text, empty states, or navigation text in
  the web UI unless an approved artifact explicitly allows an exception.
- Prefer Russian equivalents for planning and status language. For example:
  - "source of truth" -> "основной утвержденный источник"
  - "handoff" -> "передача контекста следующему чату"
  - "readiness gate" -> "проверка готовности"
  - "implementation-ready" -> "готово к реализации"

## Stop Rules

- After two failed fix attempts, stop and switch to root-cause analysis.
- If new work spills outside the approved task scope, stop and split the task or
  revise the plan.
- If an implementation requires changing public API, persistence model, or core
  architecture, stop and return to spec/plan approval.
- If unrelated tests begin to fail, do not continue layering fixes until the cause
  is understood.

## Superpowers Usage

- Use `superpowers` patterns explicitly during implementation, debugging, and
  verification.
- For implementation prompts, ask for:
  `test-driven development`, `verification before completion`, and
  `no unrelated refactoring`.
- For debugging prompts, ask for:
  `systematic debugging` with symptoms, hypotheses, reproduction, root cause,
  and minimal fix.

## Practical Commands

- Requirements chat should drive the `Spec Kit` flow:
  `constitution -> specify -> clarify -> plan -> tasks`.
- Implementation chats should reference the approved artifacts and should not
  reopen product or architecture decisions unless blocked.
- Implementation chats should start by reading:
  - `AGENTS.md`
  - `docs/technical-baseline.md`
  - `docs/architecture-style.md` for code-structure and dependency rules
  - `docs/ui-ux-baseline.md` for any user-facing or frontend-heavy slice
  - `docs/testing-style.md` for test and mock conventions
  - `docs/testing-strategy.md`
  - `docs/acceptance-checklist.md`
  - `docs/tasks.md`
  - `specs/001-aid-logistics-mvp/tasks.md`

<!-- SPECKIT END -->
