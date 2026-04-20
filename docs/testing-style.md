# Aid Accounting System Testing Style

## Purpose

This document fixes the approved unit-test and mock-generation style for the
repository. It complements
[docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md),
which defines verification expectations by slice.

**Source of truth status**: approved testing-style baseline

## Core Position

The repository uses:

- table-driven tests as the default style for service/use-case behavior
- `require` for assertions
- generated interaction mocks through `mockery`
- regression and coverage non-regression checks for hardening/refactor phases

## Canonical Unit-Test Shape

Default test structure for service or use-case behavior:

- define local reusable input values near the top of the test
- declare a local `deps struct` that groups mocks used by the SUT
- use a table of named scenarios
- each scenario provides:
  - inputs
  - `mock func(d *deps)` for expectations
  - `check` or `checkErr` for assertions
- create the SUT inside each `t.Run`

This style is the approved default because it keeps:

- dependency setup explicit
- scenario coverage easy to scan
- mocking localized to the test case

## Assertions

- prefer `require` for main assertions and error checks
- keep assertions close to the behavior being verified
- avoid vague assertions that do not prove the intended business outcome

## Mock Generation Policy

Approved mock generator:

- `mockery`

Approved local default binary:

- `/Users/dalependin/go/bin/mockery`

Repository-level default:

- `MOCKERY ?= $(HOME)/go/bin/mockery`

Generated interaction mocks must:

- use `EXPECT()`-style expectations
- be generated with expecter support enabled
- live next to the consumer package in a sibling `mocks/` directory

Examples:

- `internal/messaging/mocks/`
- `internal/web/central/mocks/`
- `internal/web/regional/mocks/`

## When To Generate Mocks

Use generated mocks for interaction-heavy dependencies where expectation-based
tests improve readability and maintenance.

Do **not** rewrite stable existing tests only to replace simple handwritten
fakes.

Approved rule:

- new or newly refactored interaction-based tests should use `mockery`
- untouched stable tests may keep their current fake/stub style

## Hardening and Refactor Phases

For hardening/refactor work:

- existing test scenarios must be preserved
- test coverage must not regress on the touched areas
- before/after coverage comparison must be recorded

The implementation chat should:

1. record baseline coverage before refactor
2. apply the hardening changes
3. rerun coverage
4. compare results and confirm no loss for touched packages

## Applying The Style To S4 And Later Flows

For future operational slices such as `S4` and `S5`:

- prefer table-driven service tests for distribution rules and threshold
  evaluation logic
- use simple local stubs/fakes in focused handler tests when they keep the test
  easier to read than generated mocks
- use `mockery` for interaction-heavy orchestration where the test needs to
  assert calls to recipient lookup, notification sending, or other outbound
  collaborators
- do not generate mocks for every repository or helper by default; only do it
  when expectation-based interaction checks make the test clearer
- for `S5`, use table-driven tests for transient request validation and
  send-result mapping, and reserve `mockery` for central-recipient lookup plus
  VK transport interactions where failure semantics must be explicit
- for `S6`, keep reference-data validation and update tests table-driven and
  use simple local stubs in focused handler tests unless expectation-heavy
  interactions appear
- for `S7`, use table-driven tests for account creation, password replacement,
  soft-disable behavior, and last-active-central-admin protection, and reserve
  `mockery` for narrow auth/session or recipient-resolution interactions when
  expectation-based checks make those rules clearer

## Makefile Expectations

The repository should provide:

- `make mocks`
- `make test-cover`

`make mocks` is the canonical entrypoint for mock generation.  
`make test-cover` is the canonical entrypoint for full-suite coverage evidence.

## Related Artifacts

- [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md)
- [docs/architecture-style.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/architecture-style.md)
- [AGENTS.md](/Users/dalependin/GolandProjects/aid-accounting-system/AGENTS.md)
