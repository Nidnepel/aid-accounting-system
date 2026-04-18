# S0 Smoke Scenario: Role Routing

## Purpose

Record the expected manual smoke path for access shell and role boundaries once
`T009-T011` are implemented.

## Scenario

1. Open `/login` as an anonymous user.
2. Sign in as a central admin account.
3. Confirm the response lands in the central workspace.
4. Sign out.
5. Sign in as a regional admin account assigned to headquarters `H1`.
6. Confirm the response lands in the regional workspace for `H1`.
7. Attempt to open a central route as the regional admin.
8. Attempt to open a regional route with a different `headquarters_id` query.

## Expected Result

- Anonymous access to protected routes redirects to `/login`.
- Central admin reaches only the central workspace.
- Regional admin reaches only the assigned regional workspace.
- Central route access for regional admin returns `403`.
- Cross-headquarters regional access returns `404`.
