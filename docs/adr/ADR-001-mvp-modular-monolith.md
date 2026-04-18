# ADR-001: Use a Go Modular Monolith for the MVP

## Status

Accepted

## Context

The project has a 3-day MVP deadline, two admin roles, one primary business
domain, and no requirement for independent service scaling.

## Decision

Use a single Go application as a modular monolith for business logic and admin
web delivery.

## Consequences

- Lower delivery risk and simpler debugging
- Easier vertical slicing and end-to-end verification
- Less infrastructure and integration overhead
- Reduced future flexibility compared with split services, which is acceptable
  for the MVP
