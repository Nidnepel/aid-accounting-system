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

## TDD And Verification

- Use `test-first` for backend business logic and bug fixes.
- For each task: define the test, write the failing test, implement the minimum
  code, verify green, then refactor locally if needed.
- Do not mark work complete without evidence such as tests, build output, smoke
  checks, or an explicit manual verification note.
- If behavior, public contract, or run instructions change, update the relevant
  documentation in the same work cycle.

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

<!-- SPECKIT END -->
