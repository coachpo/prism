# Auth API

Management [sessions](../../backend/internal/httpapi/management/auth/session_routes.go) are global and cookie-based. A runtime [proxy-key](settings.md#proxy-api-keys) rejection is not management session expiry.

## Bootstrap and status

Use [public status](../../frontend/src/lib/types/auth.ts) for the mode and effective generation. Retry timing is nullable. Disabling in progress still enforces enabled access. A fail-closed or rollback state is not anonymous or disabled access.

Public bootstrap can rotate refresh credentials. Only authenticated session responses carry a server-issued subject identity. Login, bootstrap, refresh and logout can return a typed [transition blocker](../api-reference.md#error-responses).

## Session lifecycle

- Login sets configured access and refresh cookies. Do not distinguish a wrong password from an unknown user. Respect server lockout and retry timing.

- Logout revokes a presented refresh token when applicable. Success is an idempotent 204 clearing cookies. If auth is already disabled, re-bootstrap on `400 auth_not_enabled`.

- Refresh rotates the token family. An invalid or revoked credential can return 200 with cleared cookies, auth enabled and no authenticated subject. Distinguish this from a disabled, unauthenticated result.

- Session lookup requires authenticated identity; a 401 is not evidence that authentication is disabled.

## Transition Operation Status

The [public operation ID](../../backend/internal/httpapi/management/auth/operations.go) is a lookup selector, not authorization. Keep its bounded response free of username, credentials and settings.

Use [auth settings](settings.md#update-auth-settings) for recovery. Never return passwords or infer a persisted rollback state from a failed publish attempt alone.
