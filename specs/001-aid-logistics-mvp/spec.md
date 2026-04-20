# Feature Specification: Aid Logistics MVP

**Feature Branch**: `001-aid-logistics-mvp`  
**Created**: 2026-04-18  
**Status**: Approved  
**Input**: User description: "MVP system for humanitarian aid logistics between central and regional headquarters with per-headquarters inventory, shipments, receptions, distributions, VK notifications, optional shipment photos, and managed reference data under a strict Spec Kit workflow."

## Clarifications

### Session 2026-04-18

- Q: Если при приемке поставки обнаружено расхождение, по какому количеству должен обновляться остаток регионального штаба в MVP? → A: Остаток регионального штаба увеличивается по фактически принятому количеству.
- Q: Если региональный админ отправляет запрос пополнения, а VK в этот момент недоступен, что должен делать MVP? → A: Показать ошибку отправки, не считать запрос отправленным, предложить повторить попытку.
- Q: Кому должен уходить low-stock alert для конкретного штаба в MVP? → A: Алерт уходит админу этого штаба: для центрального штаба — центральному админу, для регионального — региональному админу.
- Q: Какие остатки должен видеть центральный админ в MVP? → A: Центральный админ видит только остатки центрального штаба.
- Q: Если при приемке фактически получено меньше, чем было отправлено, как система должна трактовать недостающее количество в MVP? → A: Недостающее количество считается потерянным или неполученным и не возвращается ни на один остаток; в системе остается только факт расхождения.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Register Intake And Dispatch Shipments (Priority: P1)

As a central admin, I need to register incoming aid at the central headquarters,
see central-headquarters stock, and create outbound shipments to regional
headquarters so that the organization can control what enters the system and
what is sent to each region.

**Why this priority**: Without this flow, the system cannot establish trusted
inventory at the central headquarters or move aid to regions.

**Independent Test**: Can be fully tested by creating required reference data,
registering a central intake with one or more lines, verifying central stock
changes, creating a shipment to a regional headquarters, and verifying that the
outbound shipment is visible for reception.

**Acceptance Scenarios**:

1. **Given** a central admin has available categories and a target regional
   headquarters, **When** the admin registers an intake to the central
   headquarters with one or more category lines, **Then** the central stock
   increases for the selected categories.
2. **Given** the central headquarters has sufficient stock, **When** the central
   admin creates a shipment containing one or more category lines for a regional
   headquarters, **Then** the shipment is recorded as pending reception and
   the central headquarters stock decreases by the shipped quantities.
3. **Given** a shipment is being prepared, **When** the central admin attaches
   zero, one, or multiple photos to the shipment, **Then** the shipment remains
   valid because shipment photos are optional.

---

### User Story 2 - Receive Shipments And Record Regional Distribution (Priority: P2)

As a regional admin, I need to receive inbound shipments in one final action and
record distributions from my own headquarters so that the system reflects what
was actually received and issued in the region.

**Why this priority**: This completes the core logistics chain from central
intake to regional distribution and ensures stock remains meaningful outside the
central headquarters.

**Independent Test**: Can be fully tested by receiving an existing shipment for
one regional headquarters, confirming or reporting mismatches in a single final
step, then recording a distribution and verifying regional stock decreases.

**Acceptance Scenarios**:

1. **Given** a pending shipment exists for the regional admin's headquarters,
   **When** the regional admin accepts the shipment with the expected contents,
   **Then** the shipment is marked as received and the regional headquarters
   stock increases accordingly.
2. **Given** a pending shipment exists for the regional admin's headquarters,
   **When** the regional admin records a mismatch during the final reception
   action, **Then** the reception is recorded, the regional headquarters stock
   increases by the actual received quantities, the missing quantity does not
   return to any stock balance, and all `central_admin` users of the origin
   central headquarters are notified through VK about the discrepancy.
3. **Given** a regional headquarters has available stock, **When** the regional
   admin records a distribution, **Then** the stock of that headquarters
   decreases for the selected categories without storing recipient identity.

---

### User Story 3 - Monitor Stock And Request Replenishment (Priority: P3)

As an admin, I need low-stock visibility and a fast way to request
replenishment so that shortages are surfaced early and coordination happens
without separate tracking tools.

**Why this priority**: Once stock is being tracked, shortage awareness and
replenishment communication are the next highest-value operational capabilities.

**Independent Test**: Can be fully tested by configuring a low-stock threshold
for one headquarters, reducing stock to the threshold, verifying VK alert
delivery, and sending a replenishment request that is delivered as a VK message
without creating a stored request record.

**Acceptance Scenarios**:

1. **Given** a low-stock threshold is defined for a category in a specific
   headquarters, **When** the stock reaches or falls below that threshold,
   **Then** the system sends a VK low-stock alert to the admin recipients
   responsible for that headquarters that have configured `vk_peer_id`
   bindings.
2. **Given** a regional admin needs more aid, **When** the admin submits a
   replenishment request from the interface, **Then** active `central_admin`
   recipients of the central headquarters that have configured `vk_peer_id`
   bindings receive the request as a VK message and no replenishment-request
   record is stored as an inventory document.

---

### User Story 4 - Maintain Reference Data For MVP Operations (Priority: P4)

As a central admin, I need to maintain headquarters and category reference data
through the interface so that core logistics can continue without manual
preloading or back-office workarounds.

**Why this priority**: This improves operational self-sufficiency, but the core
MVP logistics chain can still function before these administrative screens are
fully delivered.

**Independent Test**: Can be fully tested by creating or updating categories and
headquarters through the interface and verifying that later logistics
operations use the updated reference data.

**Acceptance Scenarios**:

1. **Given** the central admin needs a new tracked aid type, **When** the admin
   creates a category with its unit of measure, **Then** that category becomes
   available for future intake, shipment, and distribution operations.
2. **Given** the central admin needs another regional operating unit, **When**
   the admin creates or updates a regional headquarters record, **Then** later
   shipment and stock workflows can use that headquarters without direct
   database edits.

---

### User Story 5 - Manage Admin Accounts For MVP Operations (Priority: P5)

As a central admin, I need to create and maintain admin accounts after the
initial bootstrap so that operational onboarding, disablement, and VK routing
do not require direct database edits.

**Why this priority**: The first central admin may still be provisioned
manually, but ongoing project operation is not self-sufficient if every new
regional admin, additional central admin, password change, or `vk_peer_id`
change still requires database access.

**Independent Test**: Can be fully tested by creating new central and regional
admin accounts through the interface, updating password and `vk_peer_id`,
disabling one account, and verifying that authentication and routing rules
continue to respect role, headquarters, and `is_active`.

**Acceptance Scenarios**:

1. **Given** the central admin needs a new regional operator, **When** the
   admin creates a `regional_admin` account with login, password, and one
   regional headquarters assignment, **Then** that account can authenticate
   into the regional workspace for that headquarters only.
2. **Given** the central admin needs an additional central operator, **When**
   the admin creates a `central_admin` account with an optional `vk_peer_id`,
   **Then** that account belongs to the central headquarters and can
   participate in central-only flows and routed notifications.
3. **Given** an existing admin account must be updated or disabled, **When**
   the central admin changes the password or `vk_peer_id`, or toggles
   `is_active`, **Then** the account keeps its existing role and headquarters,
   inactive accounts can no longer authenticate or receive routed
   notifications, and the UI rejects attempts to disable the last active
   `central_admin`.

### User Story 6 - Auto-Bind `vk_peer_id` Through VK Bot Message (Priority: P6)

As a central admin, I need to generate a one-time VK bind command for an
account without `vk_peer_id` so that the target user can safely bind the
correct private VK dialog without manual `peer_id` lookup.

**Why this priority**: Manual `peer_id` lookup is an operational gap after
account-management UI exists. A narrow one-time bind flow improves onboarding
without adding invite-link registration, public self-service registration, or
self-service password reset.

**Independent Test**: Can be fully tested by generating a bind command for an
account with empty `vk_peer_id`, simulating a private VK callback that uses the
command successfully, verifying the UI shows the bound state, and proving that
expired/replayed/conflicting callbacks do not overwrite an already configured
binding.

**Acceptance Scenarios**:

1. **Given** a central admin has created or opened an account with empty
   `vk_peer_id`, **When** the admin generates a VK bind command, **Then** the
   UI shows a one-time `/bind <token>` command, explains that it must be sent
   to the bot in a private dialog within 72 hours, and marks the account as
   waiting for auto-binding.
2. **Given** the target user sends the valid bind command to the bot in a
   private dialog before expiry, **When** the inbound VK event is accepted,
   **Then** the system binds that dialog `peer_id` to the target account,
   marks the token as used, and the account-management UI shows that the
   account is now bound.
3. **Given** a bind command is expired, regenerated, replayed, sent from a
   non-private chat, or reaches an account that already has `vk_peer_id`,
   **When** the inbound VK event is processed, **Then** the system returns a
   generic non-successful bind outcome, logs the event operationally, and MUST
   NOT overwrite the already configured binding.

### Edge Cases

- Attempting to create a shipment with quantities that exceed available central
  stock for one or more category lines.
- Attempting to receive a shipment from a headquarters other than the regional
  admin's assigned headquarters.
- Recording a shipment reception with mismatched actual quantities.
- Recording a shipment reception with actual quantities lower than shipped
  quantities; the missing quantity remains only as a discrepancy record.
- Recording a distribution that would reduce regional stock below zero.
- Submitting a replenishment request while VK delivery is temporarily
  unavailable; the request must not be treated as sent.
- Reaching the low-stock threshold exactly rather than falling below it.
- Creating a shipment without photos.
- Attaching multiple photos to a single shipment.
- Operating the MVP without the late-stage reference-data UI and relying on
  preloaded data.
- Attempting to create a regional admin without assigning exactly one regional
  headquarters.
- Attempting to create or edit a central admin so that it points outside the
  central headquarters.
- Attempting to disable the last active `central_admin`.
- Attempting to change an existing account's role or headquarters assignment
  through the MVP UI.
- Sending a VK bind command after the 72-hour lifetime has expired.
- Re-sending a VK bind command after it was already used or invalidated by
  regeneration.
- Sending a VK bind command to the bot from a group chat rather than a private
  dialog.
- Receiving a late VK bind callback after the central admin manually set or
  replaced `vk_peer_id` for that account.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The system MUST support exactly two MVP roles: central admin and
  regional admin.
- **FR-002**: The system MUST restrict each regional admin to exactly one
  regional headquarters.
- **FR-003**: The system MUST allow the central admin to register aid intake to
  the central headquarters by category and quantity.
- **FR-004**: The system MUST maintain stock balances separately for each
  headquarters.
- **FR-005**: The system MUST define the unit of measure at the category level.
- **FR-006**: The system MUST allow the central admin to create outbound
  shipments from the central headquarters to a selected regional headquarters.
- **FR-007**: A shipment MUST support one or more category lines with quantities.
- **FR-008**: A shipment MUST allow zero, one, or multiple photos in MVP.
- **FR-009**: The system MUST allow a regional admin to receive a shipment in
  one final action only.
- **FR-010**: The system MUST allow a regional admin to record whether received
  shipment contents match expected contents.
- **FR-011**: When shipment reception includes a discrepancy, the regional
  headquarters stock MUST increase by the actual received quantities recorded
  during reception.
- **FR-012**: When shipment reception includes a shortage versus shipped
  quantities, the missing quantity MUST NOT be returned to any headquarters
  stock balance in MVP and MUST remain represented only through the discrepancy
  outcome.
- **FR-013**: The system MUST send a VK discrepancy notification when a
  shipment reception includes a discrepancy.
- **FR-032**: When shipment reception includes a discrepancy, the system MUST
  send the VK notification to all `central_admin` users assigned to the origin
  central headquarters of that shipment that have configured `vk_peer_id`
  bindings.
- **FR-033**: During shipment reception, each recorded `actual_quantity` MUST
  be an integer in the range from `0` to the shipped quantity for that line.
- **FR-014**: The system MUST allow a regional admin to register aid
  distribution from the regional headquarters by category and quantity.
- **FR-015**: The system MUST NOT store donor data in MVP.
- **FR-016**: The system MUST NOT store recipient data in MVP.
- **FR-017**: The system MUST exclude expiration-date handling from all MVP
  workflows.
- **FR-018**: The system MUST preserve movement history for intake, shipment,
  shipment reception, and distribution operations.
- **FR-019**: The system MUST allow headquarters-specific low-stock thresholds
  to be configured per category.
- **FR-020**: The system MUST send a VK low-stock alert to the admin
  responsible for the affected headquarters when stock reaches or falls below
  the configured threshold for a category in that headquarters, resolving the
  recipients from configured `vk_peer_id` bindings.
- **FR-021**: The system MUST allow a regional admin to create a replenishment
  request from the interface by selecting categories and quantities.
- **FR-022**: The system MUST deliver each replenishment request to the active
  `central_admin` recipients assigned to the central headquarters and resolved
  from configured `vk_peer_id` bindings as a VK message.
- **FR-023**: If VK is unavailable during replenishment-request submission, the
  system MUST show a sending error, MUST NOT treat the request as sent, and
  MUST allow the user to retry.
- **FR-024**: The system MUST NOT store replenishment requests as persisted
  inventory records in MVP.
- **FR-025**: The system MUST allow the central admin to create and maintain
  categories used in logistics operations.
- **FR-026**: The system MUST allow the central admin to create and maintain
  headquarters reference data.
- **FR-027**: The system MUST allow an admin to configure low-stock thresholds
  for the headquarters they administer.
- **FR-028**: The system MUST prevent logistics operations from being silently
  corrected after registration in MVP; accidental-operation correction is out of
  scope.
- **FR-029**: The system MUST present a deliberate confirmation step before
  finalizing inventory-affecting actions in MVP to reduce accidental
  registrations.
- **FR-030**: The system MUST support core logistics workflows even if
  reference-data management screens are delivered later than the initial core
  flows, provided the required reference data exists.
- **FR-031**: One central-intake operation MUST support one or more intake
  lines, each with a category and quantity, within the same confirmed action.
- **FR-034**: The system MUST support an optional `vk_peer_id` binding on admin
  accounts for outbound operational messaging.
- **FR-035**: Discrepancy notifications and low-stock alerts MUST resolve
  recipients only from in-scope admin accounts with configured `vk_peer_id`
  bindings; missing bindings MUST be logged or surfaced operationally and MUST
  NOT roll back already committed stock-affecting operations.
- **FR-036**: If replenishment-request submission has no reachable target
  `vk_peer_id` binding or VK delivery fails, the system MUST show a sending
  error, MUST NOT treat the request as sent, and MUST allow the user to retry.
- **FR-037**: The system MUST reject any distribution attempt whose requested
  quantities would reduce the derived stock of the acting regional
  headquarters below zero.
- **FR-038**: One replenishment-request submission MUST support one or more
  category-and-quantity lines within the same transient send attempt.
- **FR-039**: The system MUST allow the central admin to create and maintain
  admin accounts used in MVP operations after the initial central-admin
  bootstrap.
- **FR-040**: The first `central_admin` account MAY remain provisioned manually
  outside the web UI, but subsequent operational account management MUST be
  available through the central-admin interface.
- **FR-041**: Admin-account management MUST allow creating new
  `central_admin` and `regional_admin` accounts with login, initial password,
  and optional `vk_peer_id`, while enforcing that `central_admin` binds to the
  central headquarters and `regional_admin` binds to exactly one regional
  headquarters.
- **FR-042**: Admin-account management MUST allow editing login, replacing
  password, setting/replacing/clearing optional `vk_peer_id`, and toggling
  `is_active` for an existing account.
- **FR-043**: Existing account role and headquarters assignment MUST remain
  immutable in the MVP UI; if an admin needs a different role or headquarters,
  the system uses a new account plus optional deactivation of the old one.
- **FR-044**: Inactive admin accounts MUST NOT authenticate and MUST NOT be
  selected as outbound VK recipients.
- **FR-045**: The system MUST NOT hard-delete admin accounts through the MVP UI
  and MUST reject any attempt to disable the last active `central_admin`.
- **FR-046**: Admin-account management MUST allow a central admin to generate a
  one-time VK bind command for an existing account whose `vk_peer_id` is empty.
- **FR-047**: The system MUST accept VK auto-binding only from a private dialog
  with the bot, and on valid one-time command use MUST bind that dialog
  `peer_id` to the target account only if `user_account.vk_peer_id` is still
  empty at consume time.
- **FR-048**: VK bind commands MUST use opaque high-entropy tokens, store only
  a token hash at rest, expire after 72 hours, and become unusable after
  successful use or after regeneration.
- **FR-049**: The system MUST reject expired, replayed, regenerated,
  non-private, or otherwise invalid VK bind attempts with a generic safe
  outcome, MUST log the attempt operationally, and MUST NOT overwrite an
  already configured `vk_peer_id`.
- **FR-050**: Any unfinished VK bind command for an account MUST be invalidated
  when the central admin regenerates the command, manually changes or clears
  `vk_peer_id`, or deactivates the account.

### Interface-Facing Requirements

- **UIR-001**: The interface MUST present different working areas for central
  admins and regional admins based on their role.
- **UIR-002**: The central admin interface MUST provide access to central stock
  visibility for the central headquarters only, intake registration, shipment
  creation, shipment tracking, and later-stage reference-data management.
- **UIR-003**: The regional admin interface MUST provide access to stock
  visibility for the assigned headquarters, shipment reception, distribution
  registration, replenishment request submission, and threshold configuration.
- **UIR-004**: A regional admin MUST NOT be shown or allowed to act on
  headquarters outside the admin's assigned headquarters.
- **UIR-005**: The interface MUST show current stock by headquarters and
  category in a way that supports day-to-day operational decisions without
  requiring external tracking tools.
- **UIR-006**: The shipment-creation flow MUST allow the central admin to add
  multiple category lines and optionally attach multiple photos before the
  shipment is finalized.
- **UIR-007**: The shipment-reception flow MUST present the expected shipment
  contents, allow the regional admin to record the actual outcome, and complete
  reception in one final action only.
- **UIR-008**: The distribution flow MUST allow a regional admin to select
  categories and quantities for issue from regional stock without collecting
  recipient identity data.
- **UIR-009**: The replenishment-request flow MUST allow a regional admin to
  compose a request by category and quantity and understand that the result is
  a VK message rather than a stored inventory document.
- **UIR-010**: If replenishment-request delivery to VK fails, the interface
  MUST show a clear sending error and let the user retry without implying that
  the request was accepted.
- **UIR-011**: The threshold-management flow MUST allow an admin to define or
  update low-stock thresholds only for the headquarters they administer.
- **UIR-012**: The interface MUST require an explicit confirmation step before
  finalizing inventory-affecting actions such as shipment creation, shipment
  reception, and distribution registration.
- **UIR-013**: The interface MUST provide clear validation feedback when a user
  attempts an invalid operation, including insufficient stock, inaccessible
  headquarters, or incomplete required fields.
- **UIR-014**: The interface MUST provide clear empty states for situations
  such as no pending shipments, no configured categories, or no stock yet
  recorded for a headquarters.
- **UIR-015**: The interface MUST make low-stock conditions visible to the
  admin responsible for the affected headquarters in addition to sending VK
  notifications.
- **UIR-016**: Reference-data management screens for headquarters and categories
  remain part of MVP scope, but they MAY be delivered after the first core
  logistics screens if baseline data can be prepared beforehand.
- **UIR-017**: Authenticated workspaces MUST expose a visible logout action and
  MUST NOT rely on a hidden route alone for normal user sign-out.
- **UIR-018**: The central-intake flow MUST allow the central admin to compose
  one intake with one or more category-and-quantity lines before confirmation.
- **UIR-019**: All user-facing web UI copy in MVP MUST be written in Russian,
  including labels, buttons, headings, navigation, validation messages,
  confirmation text, empty states, and manual verification expectations tied to
  the delivered UI.
- **UIR-020**: Authenticated operational screens MUST provide a clear path back
  to the corresponding headquarters workspace and MUST NOT trap users on stock,
  intake, shipment, or other working pages.
- **UIR-021**: Authenticated user-facing screens MUST place the workspace-home
  action and logout control in a consistent, visually coherent navigation shell
  so the user does not need to guess where those controls moved.
- **UIR-022**: User-facing operational screens MUST make the current section
  and the next primary action understandable without relying on hidden
  conventions or browser-back behavior.
- **UIR-023**: User-facing mutation flows MUST show clear success feedback
  after a completed action and MUST preserve a recovery path after validation
  failure.
- **UIR-024**: When a user-facing operation fails for a system or integration
  reason, the interface MUST show an understandable non-success state and MUST
  NOT leave completion ambiguous.
- **UIR-025**: User-facing tables and lists MUST present operational data in a
  user-readable order, keep quantity and unit easy to read together, and show a
  meaningful empty state when there is nothing to display.
- **UIR-026**: The regional shipment-reception flow MUST distinguish exact
  receipt from receipt with discrepancy in its observable result state and MUST
  NOT expose shipment-photo viewing as part of MVP reception.
- **UIR-027**: The regional distribution flow MUST show the current stock
  context for the administered headquarters, collect only the distribution
  composition data required by MVP, and present a clear confirmation step
  before the stock-decreasing action is committed.
- **UIR-028**: The threshold-management flow used in `S4` MUST show the
  administered headquarters context, the current per-category threshold values,
  and understandable empty, validation, success, and error states in Russian.
- **UIR-029**: The low-stock condition for `S4` MUST be observable in the
  regional stock context even when no reachable `vk_peer_id` binding exists or
  VK delivery fails, and the UI MUST NOT imply that alert delivery is the same
  thing as stock truth.
- **UIR-030**: The replenishment-request flow MUST explain before send that it
  creates only a transient VK message, does not change stock, and does not
  create a stored inventory document; if delivery is not completed
  successfully, the UI MUST keep the outcome visibly non-successful and allow
  retry.
- **UIR-031**: The central-admin interface MUST provide separate management
  screens for categories, headquarters, and admin accounts inside the approved
  central route family.
- **UIR-032**: The admin-account-management flow MUST show login, role,
  headquarters, optional `vk_peer_id`, and account status in readable Russian
  list and form states.
- **UIR-033**: The edit-account flow MUST display role and headquarters
  assignment as immutable for existing accounts and MUST make deactivation a
  visible soft-disable action rather than a delete.
- **UIR-034**: The account-management flow MUST let a central admin set an
  initial password for a new account and replace the password of an existing
  account without implying self-service recovery.
- **UIR-035**: The account-management flow MUST allow a central admin to
  generate or regenerate a one-time VK bind command for an account whose
  `vk_peer_id` is not currently configured.
- **UIR-036**: The account-management UI MUST show readable Russian VK binding
  states, including at least no binding, waiting for auto-binding until a
  visible expiry time, bound, expired command, and auto-binding unavailable
  because `vk_peer_id` is already configured.
- **UIR-037**: When a VK bind command is generated, the UI MUST present a
  ready-to-forward command and Russian instruction text explaining that the
  command must be sent to the bot in a private dialog within 72 hours.
- **UIR-038**: The account-management UI MUST make it explicit that auto-bind
  does not overwrite an existing `vk_peer_id` and MUST keep manual
  `vk_peer_id` set/replace/clear as a visible fallback path.

### Key Entities *(include if feature involves data)*

- **User Account**: A local admin account with role, headquarters assignment,
  soft-disable state via `is_active`, and an optional `vk_peer_id` binding used
  for operational VK delivery.
- **Headquarters**: A central or regional operating unit that owns its own stock
  balances, threshold settings, and operational context.
- **Category**: A tracked aid type with a name and unit of measure that is used
  consistently across intake, shipment, reception, and distribution.
- **Receipt To Central**: A recorded intake event that increases stock at the
  central headquarters.
- **Shipment**: An outbound transfer from the central headquarters to a regional
  headquarters containing one or more category lines and optional photos.
- **Shipment Reception**: The final regional confirmation of what was actually
  received for a shipment, including possible discrepancies.
- **Distribution**: A regional issue event that decreases stock without storing
  recipient identity.
- **Low-Stock Threshold**: A headquarters-specific rule for when a category
  should trigger a shortage alert.
- **Replenishment Request Message**: A transient user-initiated request for more
  stock that is sent through VK without becoming a persisted inventory document.
- **VK Peer Binding Token**: A persisted one-time token record used only for
  pending VK auto-binding of `user_account.vk_peer_id`, with token hash,
  expiry, and consume/invalidation timestamps.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A central admin can complete the intake-to-shipment preparation
  flow for a regional headquarters in under 5 minutes for a typical operation
  involving up to 10 shipment lines, without relying on spreadsheets or other
  out-of-band tracking tools.
- **SC-002**: A regional admin can complete shipment reception and record a
  distribution for their headquarters in under 5 minutes for a typical
  day-to-day operation without leaving the system.
- **SC-003**: 100% of inventory-affecting MVP operations produce a traceable
  movement history that allows staff to reconstruct the chain from central
  intake to regional distribution.
- **SC-004**: At least 95% of low-stock alerts and replenishment requests reach
  their intended VK recipients within 5 minutes under normal operating
  conditions.
- **SC-005**: The MVP supports separate stock visibility for every headquarters
  included in the system without mixing balances across headquarters.
- **SC-006**: Staff can operate the MVP without entering donor or recipient
  personal data.

## Assumptions

- Access is limited to authenticated admins, but the exact authentication and
  session model will be chosen later during architecture.
- The central headquarters is unique in MVP, while multiple regional
  headquarters may exist.
- VK delivery is available for operational notifications during normal use.
- Photos are optional evidence for shipments and are not required to create or
  receive a shipment.
- Reference data management screens may be delivered after the first core
  logistics slices if baseline data can be prepared beforehand.
- Correction or compensation workflows for already registered operations are
  intentionally deferred beyond MVP.
