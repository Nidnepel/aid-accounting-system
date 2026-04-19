# ADR-005: Enforce Ledger Traceability With Line-Level Foreign Keys

## Status

Accepted

## Context

ADR-004 fixed the movement ledger as the stock source of truth, but the first
implementation expressed ledger traceability through a weak polymorphic
`reference_type/reference_id` pair. That shape is too fragile for later slices:
it cannot provide foreign-key-backed traceability to source records, it leaves
orphan risk in the ledger, and it makes duplicate same-category lines inside one
business document ambiguous.

The approved MVP also fixes additional persistence constraints:

- category unit of measure is immutable reference truth
- quantities are integer-only
- same-category duplicate lines inside one document are allowed
- stock-affecting history must be append-only from a database point of view

## Decision

Refine ADR-004 with the following persistence rules:

- `movement_entry` does not use a polymorphic `reference_type/reference_id` pair
- each ledger row references the exact source document line through explicit
  nullable foreign keys such as `intake_line_id`, `shipment_line_id`,
  `shipment_reception_line_id`, or `distribution_line_id`
- exactly one source-line foreign key must be non-null for each ledger row
- `movement_entry` is append-only at the database level: no `UPDATE`, no
  `DELETE`
- category `unit_of_measure` remains only in `category` and is immutable after
  creation

## Consequences

- Ledger traceability is enforced structurally rather than by convention
- Duplicate same-category lines remain valid because each ledger row can point
  to a concrete line
- Future shipment, reception, and distribution slices inherit one consistent
  traceability pattern
- Schema enforcement becomes more trigger-heavy, which is acceptable for the
  MVP because correctness is prioritized over convenience
