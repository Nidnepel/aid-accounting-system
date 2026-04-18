# Aid Accounting System MVP Acceptance Checklist

## Purpose

This document tracks slice-level acceptance targets and evidence expectations
for the MVP.

**Source of truth status**: approved acceptance baseline, updated as slices are delivered

## Batch 1 Acceptance Gates

### S0 - Access shell and role boundaries

- [ ] Central admin can authenticate and reach the central workspace
- [ ] Regional admin can authenticate and reach only the assigned regional workspace
- [ ] Anonymous user is redirected away from protected routes
- [ ] Authenticated regional admin cannot access central routes
- [ ] Authenticated regional admin cannot access another headquarters context
- [ ] Verification evidence is recorded in tests and smoke scenario notes

### S1 - Central intake and central stock

- [ ] Central admin can register intake by category and quantity
- [ ] Intake creates movement-ledger entries
- [ ] Central stock is derived correctly after intake
- [ ] Central admin sees only central stock
- [ ] Confirmation and validation behavior is present for intake flow
- [ ] Verification evidence is recorded in tests and smoke scenario notes

## Later Slice Acceptance Targets

### S2 - Shipment creation and shipment photos

- [ ] Shipment creation decreases central stock correctly
- [ ] Pending shipment is visible for later reception
- [ ] Shipment can have zero, one, or multiple photos
- [ ] Photos are accessible only through authorized on-demand access

### S3 - Regional reception and discrepancy handling

- [ ] Regional admin receives shipment in one final action
- [ ] Regional stock increases by actual received quantity
- [ ] Missing quantity is not returned to any stock balance
- [ ] Discrepancy triggers VK notification to central admin

### S4 - Regional distribution and low-stock alert

- [ ] Distribution decreases regional stock correctly
- [ ] Threshold is configurable for the administered headquarters only
- [ ] Low-stock breach becomes visible in the UI
- [ ] Low-stock alert reaches the responsible headquarters admin only

### S5 - Replenishment request and VK failure handling

- [ ] Replenishment request is sent through VK
- [ ] Replenishment request is not persisted as an inventory record
- [ ] VK failure is visible to the user
- [ ] Failed request is retryable and not treated as success

### S6 - Reference-data management screens

- [ ] Central admin can manage categories through UI
- [ ] Central admin can manage headquarters through UI
- [ ] Downstream operational flows can use created reference data
