# Aid Accounting System Domain Glossary

## Purpose

Canonical terminology for development, documentation, diagrams, and thesis
materials.

## Terms

- **Central headquarters**: The main operational headquarters where aid intake
  is registered and from which shipments are dispatched.
- **Regional headquarters**: A receiving headquarters that keeps its own stock,
  receives shipments, and issues aid.
- **Administered headquarters**: The headquarters whose thresholds and
  operational data a given admin is allowed to manage.
- **Category**: A tracked aid type with a name and unit of measure.
- **Intake**: A stock-increasing operation recorded at the central
  headquarters.
- **Shipment**: A transfer from central headquarters to a regional
  headquarters.
- **Shipment reception**: The final regional confirmation of what was actually
  received for a shipment.
- **Discrepancy**: A mismatch between shipped and actually received quantities.
- **Missing quantity**: The part of a shipment not actually received; in MVP it
  does not return to any stock balance.
- **Distribution**: A stock-decreasing regional issue operation without
  recipient identity storage.
- **Low-stock threshold**: A per-headquarters, per-category trigger level for
  shortage alerts.
- **Low-stock alert**: A VK notification and UI signal sent to the admin
  responsible for the affected headquarters.
- **Replenishment request**: A transient user-initiated request for more stock
  that is sent through VK and is not stored as an inventory entity.
- **Movement history**: The traceable record of intake, shipment, reception,
  and distribution operations.
- **Shipment photo**: Optional photo evidence attached to a shipment and opened
  only on explicit request.
