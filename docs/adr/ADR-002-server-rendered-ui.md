# ADR-002: Use a Server-Rendered Desktop-First Web UI

## Status

Accepted

## Context

Frontend complexity is a major delivery risk for this project. The MVP is an
admin-oriented system, desktop-first is acceptable, and rich browser-side state
is not a core requirement.

## Decision

Use a server-rendered web UI inside the Go application instead of a separate
React SPA.

## Consequences

- One stack and one deployable
- Easier implementation and verification for the MVP
- Lower frontend specialization requirement
- Less flexibility for highly interactive future UI, which is acceptable for
  current scope
