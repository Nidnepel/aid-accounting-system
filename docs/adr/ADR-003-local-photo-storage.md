# ADR-003: Use Protected Local File Storage for Shipment Photos

## Status

Accepted

## Context

Shipment photos are optional, opened only on explicit request, and limited to
the MVP shipment flow. The chosen deployment shape is one application on one
server.

## Decision

Store shipment photos in protected local file storage on the same server and
serve them only through the application after authorization checks.

## Consequences

- No additional media infrastructure is needed
- Simpler implementation and operations for the MVP
- Good fit for on-demand photo access
- Future migration to object storage remains possible if volume or deployment
  complexity grows
