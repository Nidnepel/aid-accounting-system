# ADR-004: Use the Movement Ledger as the Stock Source of Truth

## Status

Accepted

## Context

The MVP must preserve traceable inventory history across intake, shipment,
reception, discrepancy, and distribution while avoiding silent correction and
cross-slice stock drift.

## Decision

Use append-only movement-ledger entries as the primary persisted source of truth
for stock. Current balances per headquarters and category are derived from that
ledger rather than treated as directly editable counters.

## Consequences

- Stock behavior remains traceable across all inventory-affecting flows
- The history-preserving MVP model is enforced structurally, not only by UI
- Future implementation chats must keep business documents and movement writes
  aligned atomically
- Querying current stock is slightly more involved, which is acceptable for the
  MVP
