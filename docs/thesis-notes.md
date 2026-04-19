# Thesis Notes

## Purpose

Working source material for the diploma, defense, and technical narrative. This
is intentionally a rough, reusable note file rather than polished final text.

## Problem Framing

- Humanitarian-aid logistics between central and regional headquarters is more
  than simple warehouse accounting.
- The chosen MVP focuses on traceable movement history, role boundaries, and
  operational messaging rather than broad feature completeness.

## Important for Thesis

- Why the system was limited to an MVP and a 3-day delivery strategy.
- Why expiration dates, donor data, and recipient data were excluded.
- Why replenishment request is modeled as a transient message instead of a
  stored inventory document.
- Why discrepancy handling updates regional stock by actual received quantity.
- Why missing quantity is represented only as discrepancy outcome.
- Why server-rendered UI was preferred over React for this project context.
- Why the standard Go web stack was fixed around `net/http` and
  `html/template` instead of a larger web framework.
- Why PostgreSQL access was fixed as SQL-first rather than ORM-first.
- Why the movement ledger was chosen as the stock source of truth.
- Why one-server deployment and protected local file storage were chosen.

## Important for Defense

- Clear justification of architectural simplicity.
- Explicit tradeoff between extensibility and predictable delivery.
- Separation between domain truth and external integrations such as VK.
- Why current stock is a derived view over movement history rather than a
  directly edited field.
- Traceability from baseline -> requirements -> architecture -> plan ->
  technical baseline -> tasks.

## Important for TЗ

- Per-headquarters stock model.
- Role boundaries for central and regional admins.
- Supported user flows and excluded functionality.
- Notification behavior and failure handling assumptions.

## Important for PMI

- Inventory-affecting verification points:
  intake, shipment, reception, discrepancy, distribution, low-stock alert,
  replenishment request failure handling.
- Verification evidence strategy: test-first on stock and role rules, then
  slice-level smoke checks, then docs update.
- Post-Batch1 delivery discipline:
  every user-facing slice should also leave behind a local demo command,
  seeded demo data, and a short manual verification path.
- Risk-based scenarios around role boundaries and VK availability.

## Important for Diagrams

- System context with admins, Go app, PostgreSQL, VK, photo storage.
- Container-level view of monolith, database, storage, and integration.
- Domain model of headquarters, category, intake, shipment, reception,
  distribution, threshold, user account, movement ledger, and replenishment
  request message.
- Shipment and inventory movement sequences.

## Batch 1 Narrative Notes

- `S1*` is important not only as a schema refactor, but as a thesis-grade
  example of moving stock integrity from application assumptions into
  DB-enforced constraints and triggers.
- The local demo workflow matters for the diploma too: it shows that each
  delivered slice is not only tested automatically, but can be demonstrated
  interactively from a known clean state.
