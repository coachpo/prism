# Auth API

[Back to management api](../management-api.md)

Wire field definitions and route names are owned by [the backend source](../../backend/internal/httpapi/management/auth).

Auth APIs are global and do not require `X-Profile-Id`. Session enforcement is cookie-based: a valid access-token cookie passes the management pre-handler; `POST /api/auth/refresh` rotates the refresh-token family. The runtime proxy-key 401 on `/v1` and `/v1beta` is a separate credential surface and never triggers management session expiry.

## Auth Status

```
GET /api/auth/status
```

Returns the tagged `PublicAuthStatus` union. The only legal shapes are `enabled` (with optional `disabling_enforced`), `disabled`, and `transition_fail_closed` (with `enabling_fail_closed` or `rollback_required`). Every branch carries the canonical positive decimal `effective_generation`; `transition_fail_closed` adds `retry_after_seconds`.

```json
{
  "state": "enabled",
  "transition_state": null,
  "login_available": true,
  "effective_generation": "7",
  "retry_after_seconds": null
}
```

## Public Bootstrap

```
GET /api/auth/public-bootstrap
```

Initializes session and returns basic auth state for the login page. A persisted fail-closed/rollback transition is a typed `503` (see [Error Responses](../api-reference.md#error-responses)), never reported as disabled or unauthenticated. Response `200` uses the strict session shape:

```json
{
  "authenticated": false,
  "auth_enabled": true,
  "username": null
}
```

Authenticated responses add the server-authored `subject_key` (e.g. `auth:subject:1`); it never appears in public status or anonymous/disabled payloads.

## Login

```
POST /api/auth/login
```

Request:

```json
{
  "username": "admin",
  "password": "password123",
  "session_duration": "7_days"
}
```

Response `200` returns the authenticated session shape and sets the configured access-token and refresh-token cookies. Errors use the registered flat envelope: `401 auth_invalid_credentials` (generalized, never distinguishes unknown user from wrong password) and `429 auth_login_locked` with `details.retry_at` / `details.retry_after_seconds` plus a same-source `Retry-After` header; no failure counts or subject existence are exposed. A persisted fail-closed transition is the registered typed `503`.

## Logout

```
POST /api/auth/logout
```

Idempotent strict `204`: valid, missing, expired and revoked cookies all revoke nothing new, always send the canonical clear-cookie headers, and never go through the management pre-handler. Auth-disabled race is a registered typed `400 auth_not_enabled` so the client re-bootstraps to the open-access explainer. A persisted fail-closed transition blocks logout with the typed `503`.

## Refresh Session

```
POST /api/auth/refresh
```

Uses the `refresh_token` cookie to issue a new session. Implements token family rotation. Response `200` uses the same authenticated session shape as login; auth-disabled is a live `200 {auth_enabled:false, authenticated:false}` (never a stale `true,false`); a persisted fail-closed transition is the typed `503`; an invalid/revoked refresh token is a `200 {authenticated:false, auth_enabled:true}` with cleared cookies.

## Get Session

```
GET /api/auth/session
```

Protected route. Returns the current authenticated session state with the strict authenticated shape (including `subject_key`) or `401 auth_not_authenticated`.

## Transition Operation Status

```
GET /api/auth/operations/{operation_id}/status
```

Public auth-operation status used by the coordinator to settle transition waits. The operation id is a lookup selector, not authorization; the fixed bounded projection carries no username, mode, operation id, secret or settings.

## Auth Settings

```
GET /api/settings/auth
PUT /api/settings/auth
```

Read/write the operator authentication settings through the v2 desired/effective pointer contract. The auth-control settings surface stays reachable during fail-closed transitions as the repair path. PUT stages an immutable config version, binds the Proxy-owner readiness generation/count at one server-clock instant, and flips the effective pointer only after a fresh conditional publish proof; exact operation replay returns the durable result. Passwords are only slow-hashed at rest and are never included in a response or operation projection. A failed publish proof persists a durable `rollback_required` transition with the initiating operation id.

## Proxy API Keys

```
GET    /api/settings/auth/proxy-keys
POST   /api/settings/auth/proxy-keys
PATCH  /api/settings/auth/proxy-keys/{key_id}
POST   /api/settings/auth/proxy-keys/{key_id}/rotate
DELETE /api/settings/auth/proxy-keys/{key_id}
```

Proxy keys are global rather than profile-scoped. `GET ...?include=setup_readiness&expected_route_witness_generation=<generation>` returns the setup-readiness projection for the sixth setup fact (key-policy configuration and scope application on a specified witness generation). Create/rotate responses carry the one-time raw key with `private, no-store` headers.

---
