# Settings API

[Back to management api](../management-api.md)

Wire field definitions and route names are owned by [the backend source](../../backend/internal/httpapi/management/settings/settings_contracts.go).

## Get Auth Settings

```
GET /api/settings/auth
```

Response `200` is the v2 control-plane projection: `revision`, `auth_mode` (`desired`, `effective`, `access_state`, and monotonic generations), effective/desired operator-account state, `transition`, `proxy_key_readiness` (server-clock `counted_at`, active/expired/disabled counts, and a 30-second `safe_active` guard), attribution mode, and `updated_at`. Passwords and one-time proxy-key secrets are never returned.

## Update Auth Settings

```
PUT /api/settings/auth
```

Request fields:

- `operation_id` (RFC 4122 UUIDv4 intent; replay identity, never a secret)
- `expected_revision`
- `desired_auth_enabled`
- `account_change` (`preserve` or `update`; update carries `username` and optional `new_password`)
- `expected_proxy_key_readiness_generation` when enabling
- `acknowledgements` for zero safe keys, permissive disable, and operator-session invalidation

Lifecycle contract:

- Disabling auth clears the current browser cookies in the response and invalidates stale management sessions immediately.
- Changing the operator username or password invalidates stale management sessions immediately, even when auth remains enabled.
- After invalidation, `GET /api/auth/session` returns `401`, while `GET /api/auth/status` continues to report the live global auth mode.
- The write stages an immutable config version and returns an operation status URL; the effective pointer is flipped only after the final conditional proof. Exact operation replay returns the durable result. Persisted fail-closed transitions (`enabling_fail_closed`, `rollback_required`) block ordinary management with the registered typed `503` and are settled through the operation status endpoint; `disabling_enforced` keeps the old enabled gate until the runtime snapshot adopts the change. Auth staging and proxy-key mutation share the Proxy readiness fence and the affected Requests/Audit writer admission.

## Proxy API Keys

```
GET /api/settings/auth/proxy-keys
POST /api/settings/auth/proxy-keys
PATCH /api/settings/auth/proxy-keys/{id}
POST /api/settings/auth/proxy-keys/{id}/rotate
DELETE /api/settings/auth/proxy-keys/{id}
```

Proxy-key lifecycle contract:

- List responses are arrays of proxy-key items with `id`, `name`, `key_prefix`, `key_preview`, `is_active`, `expires_at`, `last_used_at`, `last_used_ip`, `notes`, `rotated_at`, `rotation_count`, `created_at`, and `updated_at`.
- Create accepts `name`, optional `notes`, and optional RFC3339 `expires_at`. Response `201` is `{ "key": "<one-time-secret>", "item": { ... } }`.
- Update requires a non-empty `name` and accepts optional `notes`, `is_active`, and RFC3339 `expires_at`. Response `200` is the updated item. Omitted or JSON `null` `expires_at` preserves the current expiry; update does not expose a clear-expiry operation.
- Rotate is in-place secret replacement, not lineage creation: the same row keeps its `id`, `name`, `notes`, creator, active state, expiry, and `created_at`, only the secret and its derived `key_prefix`/`key_preview` change, `rotation_count` increments, `rotated_at` records the instant, `last_used_at`/`last_used_ip` are cleared because they described the retired secret, and response `200` is `{ "key": "<one-time-secret>", "item": { ... } }`.
- Delete returns `{ "deleted": true }`.

`GET ...?include=setup_readiness&expected_route_witness_generation=<generation>` uses the same Proxy-owner counted readiness snapshot and 30-second safe-active horizon as auth enablement, then joins it with the route-witness owner snapshot. It is a read-only handoff and returns a typed conflict when the requested witness generation is stale.

## Get Costing Settings

```
GET /api/settings/costing
```

Response `200`:

See the [costing settings response types](../../backend/internal/httpapi/management/settings/types.go). Epoch and generation are decimal strings, so clients can retain them without numeric coercion.

`/api/settings/auth*` routes are global management endpoints. `/api/settings/costing` (including timezone preference) and `/api/settings/audit` are pinned to Default profile id `1`; `X-Profile-Id` is accepted for compatibility and ignored. There is no standalone `/api/settings/timezone` route.

## Update Costing Settings

```
PUT /api/settings/costing
```

Request:

```json
{
  "report_currency_symbol": "€",
  "timezone_preference": "Europe/Helsinki",
  "expected_updated_at": "2026-08-09T12:00:00Z"
}
```

Response `200`: Updated settings object. A report-currency change with an existing epoch is rejected unless it uses the currency migration preview/commit workflow. `endpoint_fx_mappings` is retired and rejected; historical FX is read-only evidence.

Timezone is not a standalone route. It is saved in the costing CAS and changes only timestamp display and `Custom` input interpretation; stored UTC instants, retention cutoffs, and scheduled UTC-day semantics do not change.

## Currency Migration Owner Handoff

The Settings currency dialog consumes bounded Pricing template pages or an immutable migration inventory. Drafts are created and filled through `/api/settings/costing/currency-migration-drafts` with signed cursors, sealed before preview, and committed through the atomic `/api/settings/costing/currency-migrations/preview` and `/commit` routes. `archive_unused_fx` uses the same preview/commit routes but only archives proven-unused FX evidence; it does not change the active epoch, template prices, or source FX authoring. All profile-scoped routes are pinned to Default profile id `1`.

There is no standalone `/api/settings/monitoring` route, `/api/monitoring/*` family, or Terminal Target probe route in the current live API contract. Current operator-facing observability and routing-health surfaces are provided through `/api/stats/*`, `/api/audit/*`, and `/api/loadbalance/*`.

---
