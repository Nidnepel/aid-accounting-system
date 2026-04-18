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

Current verification evidence:

- `go test ./tests/smoke -run TestS0RoleRoutingSmoke -v`
- `go test ./tests/smoke -run TestS1CentralIntakeSmoke -v`
- `go test ./tests/smoke`
- `go test ./...`
