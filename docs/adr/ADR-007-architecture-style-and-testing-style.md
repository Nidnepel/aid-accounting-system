# ADR-007: Architecture Style and Testing Style Hardening Before S4

## Status

Approved

## Context

After `S0-S3`, the repository already has working vertical slices, but the
remaining work would benefit from a clearer code-architecture style and a more
consistent unit-test style.

The project still has strict MVP constraints:

- one modular monolith
- HTML-first server-rendered UI
- no speculative architecture expansion
- no overengineering for its own sake

At the same time, the project needs a more explicit technical narrative and
cleaner dependency boundaries for future slices and thesis-quality technical
documentation.

## Decision

The repository adopts these approved defaults:

1. Manual DI through an explicit composition root in `internal/platform/`
2. Consumer-owned interfaces declared near the consumer, preferably in
   `deps.go`
3. Small, focused files instead of large mixed-responsibility files
4. Selective ports/adapters only where they reduce accidental complexity
5. Anti-overengineering as an explicit project rule
6. `mockery` as the approved generator for new/refactored interaction-based
   mocks
7. Coverage non-regression as a mandatory rule for hardening/refactor phases

## Rejected Alternatives

### Full clean-architecture migration now

Rejected because it would create too much churn and delay remaining slices.

### Keep the current style and refactor only at the very end

Rejected because later slices would deepen the current structural debt and make
the eventual refactor more expensive and riskier.

### Pattern-by-pattern prescription

Rejected because it encourages pattern cargo culting instead of problem-driven
design.

## Consequences

### Positive

- Future slices get a clearer composition/wiring model
- External integrations stay better isolated
- Tests become more uniform
- Thesis-level architecture explanation becomes easier and more credible

### Negative

- An extra hardening phase is required before `S4`
- Some existing files will be split or rewired even without adding product
  functionality
- Coverage comparison and regression checks become mandatory during the
  hardening phase

## Related Artifacts

- [docs/architecture-style.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/architecture-style.md)
- [docs/testing-style.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-style.md)
- [docs/technical-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/technical-baseline.md)
- [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md)
