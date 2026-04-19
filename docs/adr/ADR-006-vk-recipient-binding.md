# ADR-006: Resolve VK Recipients Through Per-User `vk_peer_id` Bindings

## Status

Accepted

## Context

The approved MVP already depends on VK for discrepancy notifications,
low-stock alerts, and replenishment-request delivery. The earlier baseline left
recipient routing underspecified and still implied one global
`AAS_VK_PEER_ID`, which is not sufficient once notifications must reach
different admins depending on headquarters and role scope.

A related existing project, `SendingBot`, demonstrates the practical VK
delivery model we want to reuse:

- the bot sends messages through `github.com/SevereCloud/vksdk/v2`
- each destination is addressed by a stored numeric `peer_id`
- runtime delivery does not depend on nicknames or screen-name lookup

That technology matches this project's needs better than a single global
recipient or nickname-based routing.

## Decision

- Use `github.com/SevereCloud/vksdk/v2` as the canonical VK transport adapter.
- Store an optional `vk_peer_id` binding on `user_account`.
- Resolve recipients for outbound VK messages from scoped admin accounts with a
  configured `vk_peer_id`.
- Do not resolve recipients at runtime through nicknames, screen names, or one
  global peer-id environment variable.
- Discrepancy notifications and low-stock alerts are best-effort operational
  messages: missing bindings or VK send failures do not roll back already
  committed stock-affecting operations.
- Replenishment-request delivery is considered unsuccessful if no target
  central-admin `vk_peer_id` binding exists or if VK send fails; the user must
  see that failure and be able to retry.

## Consequences

- The runtime environment keeps VK enablement and API credentials, but
  recipient routing data now lives in PostgreSQL.
- Future implementation slices must add persistence and repository support for
  `user_account.vk_peer_id`.
- Seed/bootstrap data may provide VK bindings before any dedicated admin UI for
  managing them exists.
- `AAS_VK_PEER_ID` is no longer part of the canonical runtime contract.
