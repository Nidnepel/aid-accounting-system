# Aid Accounting System MVP UI/UX Baseline

## Purpose

This document is the canonical UX/UI baseline for the MVP web interface. It
exists so future implementation chats do not invent navigation, states, copy,
or user interaction patterns locally.

It complements:

- [docs/requirements.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/requirements.md)
- [specs/001-aid-logistics-mvp/spec.md](/Users/dalependin/GolandProjects/aid-accounting-system/specs/001-aid-logistics-mvp/spec.md)
- [docs/technical-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/technical-baseline.md)
- [docs/tasks.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/tasks.md)
- [docs/testing-strategy.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/testing-strategy.md)
- [docs/acceptance-checklist.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/acceptance-checklist.md)

**Source of truth status**: canonical UX/UI baseline for user-facing MVP slices

## Scope

- `confirmed` Applies to all server-rendered user-facing screens in the MVP.
- `confirmed` Covers navigation, forms, tables/lists, user-facing states,
  Russian UI copy, and manual verification expectations.
- `confirmed` Does not introduce new product features or a separate design
  system.
- `confirmed` Does not reopen the approved HTML-first architecture.

## 1. Navigation Baseline

- `confirmed` Every authenticated page must make it clear where the user is.
- `confirmed` Every authenticated operational page must provide a clear path
  back to the relevant headquarters workspace.
- `confirmed` The primary available action on a page must be easy to find
  without scanning the whole screen.
- `confirmed` The logout action must be visible and understandable.
- `confirmed` Workspace-home navigation and logout must stay in a consistent,
  visually coherent shell across authenticated screens.
- `confirmed` The shared authenticated shell must not duplicate the page's main
  heading with an additional decorative global title.
- `confirmed` Navigation must not rely on browser back behavior as the only
  way to recover orientation.

What this means in practice:

- page heading should identify the current section in Russian
- a shared shell may expose the stable system entry label, but the content area
  should keep only one primary page heading
- workspace-level navigation should tell the user which role/headquarters
  context they are in
- operational screens such as stock, intake, shipment, reception, and
  distribution should expose a visible return path to the workspace or parent
  section
- primary action and escape/back action should not visually compete with
  unrelated links

## 2. Form Baseline

- `confirmed` The UI must not artificially collapse a domain flow into a
  single-line form if the approved domain model expects multiple lines.
- `confirmed` Required fields must be understandable from the page itself.
- `confirmed` Validation errors must be shown in Russian and mapped to the
  user's action, not to internal terminology.
- `confirmed` Validation failures must preserve enough entered data that the
  user can correct the form instead of starting over.
- `confirmed` Inventory-affecting actions must present an explicit confirmation
  step that shows what will actually be recorded.
- `confirmed` Confirmation pages must make the pending action and its scope
  obvious before the user commits.
- `confirmed` If the user fills a multi-row entity in table form, the same
  entity should stay table-shaped on confirmation and later read views unless a
  smaller summary view is clearly easier to read.

What this means in practice:

- multi-line flows should expose add/remove/review behavior when the domain
  expects multiple lines
- confirmation screen should show categories, quantities, and affected context
- do not switch a multi-attribute entity from a table on one step to stacked
  label-value blocks on the next step without a strong reason
- submit labels should describe the actual action in Russian

## 3. User-Facing State Baseline

- `confirmed` User-facing slices must define and render success state,
  validation error state, system error state, and empty state where relevant.
- `confirmed` Success feedback must confirm that the action completed and show
  the most useful next screen.
- `confirmed` Validation error feedback must explain what is wrong in user
  terms and allow quick recovery.
- `confirmed` System error feedback must avoid implying success when the action
  did not complete.
- `confirmed` Empty states must explain what is missing and what the user can
  do next.
- `confirmed` Supporting explanatory text must be omitted when it only repeats
  the navigation choices or page heading without adding a concrete next step.
- `confirmed` Waiting/loading behavior may stay simple in MVP, but the user
  must still understand that the form submission is being processed.

What this means in practice:

- after successful mutation, redirect to the most useful page and show a
  Russian success message
- on validation failure, stay in the flow and keep enough state for correction
- on system/integration failure, explain that the action was not completed
- empty states should not be blank tables with no explanation
- do not keep introductory paragraphs on workspace or operational screens if
  the same meaning is already obvious from the heading and visible actions

## 4. Table And List Baseline

- `confirmed` Tables and lists must present information in a user-readable
  order rather than a storage-driven order.
- `confirmed` Quantity and unit of measure must remain adjacent in meaning and
  easy to read together.
- `confirmed` Row labels and action labels must use domain terms that are
  already approved for the project.
- `confirmed` Lists with user actions must make those actions discoverable
  without hidden conventions.
- `confirmed` Empty tables/lists must render an explanatory empty state.
- `confirmed` Multi-row operational documents should default to table
  presentation on list and detail pages unless a smaller summary view is
  clearly easier to read.
- `confirmed` When a multi-attribute entity is shown across create, confirm,
  list, and detail screens, the presentation model should stay structurally
  consistent for the main composition block.

What this means in practice:

- do not separate quantity from its meaning in a confusing way
- keep category/entity name before operational values
- do not leave a user guessing where to create the first record
- when a document can contain several lines, use explicit columns rather than
  repeating label-value blocks for each line
- if composition is entered as rows and columns, keep those rows and columns
  visible on confirm/detail instead of reformatting the same data as cards or
  repeated definition lists
- list pages for operational documents should expose the primary drill-down
  action directly inside the table row
- empty states may live inside the table region, but the column structure
  should stay understandable even when there are no rows

## 5. Language And Copy Baseline

- `confirmed` All user-facing web UI copy must be written in Russian.
- `confirmed` The same domain entity should be called by the same Russian term
  across screens.
- `confirmed` Copy should follow the project glossary instead of inventing
  local synonyms in each slice.
- `confirmed` Technical identifiers, route names, file names, commands, and
  library names may remain English in code and tooling.

What this means in practice:

- headings, buttons, labels, navigation items, empty states, confirmation
  text, validation messages, and success/error messages stay in Russian
- once a user-facing Russian term is chosen for a delivered slice, avoid mixing
  local synonyms for the same entity across list, detail, confirmation, and
  workspace navigation
- if a term is ambiguous, define it in
  [docs/domain-glossary.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/domain-glossary.md)
  before spreading multiple variants through the UI

## 6. Manual Verification Baseline

- `confirmed` Every delivered user-facing slice must leave behind a clear
  manual path.
- `confirmed` Manual verification must be observable from the UI, not inferred
  only from code or tests.
- `confirmed` Smoke notes must describe:
  - how to sign in
  - which page to open
  - which visible action to use
  - what confirmation/error/success state to expect
  - how to tell that the result is correct

## 7. Future Slice UX Expectations

### S2 - Shipment Creation And Shipment Photos

- `required update` The shipment flow should expose a clearly discoverable way
  to start shipment creation from the central admin context.
- `required update` The shipment form should respect the approved multi-line
  shipment model and keep optional photo attachment understandable.
- `required update` After confirmation, the user should land on a useful
  pending-shipment view with clear success feedback.
- `required update` If there are no pending shipments, the screen should show a
  meaningful empty state.
- `required update` Photo behavior must remain on-demand and understandable
  without implying a public gallery or default preview wall.

### S3 - Shipment Reception And Discrepancy

- `required update` The reception screen should clearly distinguish expected
  shipment content from actual received outcome.
- `required update` The regional pending-shipment list should show a readable
  table, stay scoped to the assigned headquarters, and provide a meaningful
  empty state when nothing awaits reception.
- `required update` The final confirmation step must make discrepancy impact
  understandable before completion.
- `required update` The confirmation step should explicitly state that regional
  stock will increase by the entered actual quantities and that lower values
  produce a discrepancy outcome.
- `required update` After reception, the user should see a clear result state:
  received normally or received with discrepancy.
- `required update` The reception flow should reject impossible actual values,
  including over-receipt, with understandable Russian validation feedback.
- `required update` If no pending shipments exist, the regional admin should
  see a meaningful empty state rather than a dead-end list.
- `required update` The flow should keep a clear path back to the regional
  workspace and should not expose shipment-photo viewing inside `S3`.

### S4 - Distribution And Thresholds

- `required update` Distribution UI should make the primary action obvious and
  show what regional stock context the user is acting in.
- `required update` The regional stock page should provide a readable table of
  current stock for the assigned headquarters and expose a direct path to start
  a distribution.
- `required update` The distribution flow should omit recipient identity
  fields, present an explicit confirmation step, and return the user to a
  useful stock context with success or low-stock feedback after commit.
- `required update` Threshold screens should explain what the threshold applies
  to, for which headquarters, and what the current threshold values are.
- `required update` Threshold management should provide meaningful empty,
  validation, success, and system-error states in Russian.
- `required update` Low-stock state should be visible in the regional stock
  context and not only implied by VK delivery.
- `required update` UI copy must not imply that successful alert delivery is
  the same thing as the low-stock state itself.

### S5 - Replenishment Request

- `required update` The replenishment-request screen should make it explicit
  that the action sends a VK message rather than creating a stored document.
- `required update` Success and failure states must be unmistakable.
- `required update` Retry must be visible and understandable after failure.
- `required update` Failure states must explicitly distinguish VK transport
  failure from missing configured recipient bindings and must not imply that
  the request was accepted.
- `required update` The form should support one or more category-and-quantity
  lines in a readable table/composer layout.
- `required update` The screen should explain before send that stock does not
  change and no stored document is created.
- `required update` A separate confirmation page is not required for `S5`; the
  transient send semantics should be clear directly on the form to avoid
  overengineering.
- `required update` If the category catalog is empty, the page should show a
  clear Russian empty state instead of a broken submission flow.

### S6 - Reference Data Management

- `required update` Category and headquarters management should live on
  separate central-admin screens and should not be mixed with account
  management.
- `required update` Category list/create/edit screens should present category
  rows in a readable Russian table and keep `unit_of_measure` visible on edit
  while clearly showing that it is immutable.
- `required update` Headquarters list/create/edit screens should present name,
  code, and kind in a readable Russian table and keep kind visible on edit
  while clearly showing that it is immutable.
- `required update` If there are no categories or headquarters yet, the screen
  should show a clear Russian empty state with the next available create action.
- `required update` The UI should not imply delete support, threshold editing,
  or account-management behavior on reference-data pages.

### S7 - Admin Account Management

- `required update` The account list should show login, role, headquarters,
  optional `vk_peer_id`, and active state in a readable Russian table.
- `required update` Central-admin and regional-admin creation should use
  separate, understandable entry points rather than one overloaded role switch.
- `required update` The create flow should explain the headquarters rule:
  central admins belong to the central headquarters, regional admins require
  exactly one regional headquarters.
- `required update` The edit flow should keep role and headquarters visibly
  read-only while still allowing login change, password replacement,
  `vk_peer_id` update, and `is_active` toggle.
- `required update` Soft-disable semantics should be explicit in Russian so the
  user understands that the account is not deleted.
- `required update` The UI must not allow or imply disabling the last active
  `central_admin`.
- `required update` If no regional headquarters exist yet, the regional-admin
  create flow should show a clear Russian empty/blocked state instead of a
  broken selector.
- `required update` The account-management UI must not imply self-service
  password recovery or hard-delete behavior.
- `required update` The edit flow should make it obvious that manual
  `vk_peer_id` clear remains available as the fallback path for later
  auto-binding.

### S8 - VK Peer Auto-Binding

- `required update` VK auto-binding should be launched only from the approved
  account-management create success state or the account edit flow; it should
  not create a new standalone admin area.
- `required update` The UI should show readable Russian VK binding states,
  including no binding, pending until a visible expiry time, bound, expired
  command, and unavailable because `vk_peer_id` is already configured.
- `required update` Generated bind-command text should be ready to forward and
  must be accompanied by Russian instruction copy stating that the command must
  be sent to the bot only in a private dialog within 72 hours.
- `required update` The UI should make it explicit that auto-binding does not
  overwrite an already configured `vk_peer_id`.
- `required update` A visible action to regenerate a bind command is required
  when the account is still unbound.
- `required update` Manual `vk_peer_id` set/replace/clear must remain visible
  as the fallback path even when auto-binding is available.

## 8. Workflow Integration

- `confirmed` Any user-facing implementation chat must read this document
  before starting work.
- `confirmed` Future user-facing tasks must reference this baseline through
  their inputs, verification, or acceptance expectations.
- `confirmed` UX/UI acceptance is not satisfied by technically working handlers
  alone; it must be visible in the delivered flow and smoke notes.
- `confirmed` If a future slice cannot satisfy this baseline without changing
  approved product scope or architecture, the chat must escalate back to the
  planning/spec flow.
