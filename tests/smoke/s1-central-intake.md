# S1 Smoke Scenario: Central Intake To Stock Refresh

## Purpose

Record the expected end-to-end smoke path for the first stock-affecting MVP
slice after S0 access boundaries are already verified.

## Scenario

1. Sign in as a central admin.
2. Open `/central/stock` and observe the current central stock state.
3. Open `/central/intake`.
4. Select a category and enter a positive quantity.
5. Submit the form and review the confirmation screen.
6. Confirm the intake.
7. Return to `/central/stock`.

## Expected Result

- Intake requires a confirmation step before finalization.
- A successful confirmation redirects back to `/central/stock`.
- The stock page shows a success notice.
- The selected category appears in central stock with the new ledger-derived quantity.
- Only central stock is shown; no regional stock context is exposed.
