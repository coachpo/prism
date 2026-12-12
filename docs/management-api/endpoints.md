# Endpoints (Profile-Scoped Credentials)

Use [endpoint types](../../backend/internal/httpapi/management/endpoints/types.go) for fields and the [management index](../management-api.md) for registered routes.

List order is case-folded name, exact name, then ID. It does not determine routing order.

Duplication assigns a collision-safe name but copies the credential identity. Read responses expose key metadata, never the secret.

Supply the last RFC3339 `updated_at` as `expected_updated_at` to prevent overwrites. On `409 endpoint_stale`, refresh from the returned endpoint before retrying. Omitting the guard allows last-writer-wins.

## Base URL validation

[Endpoint validation](../../backend/internal/endpointdomain/endpoint_validation.go) trims whitespace and trailing slashes. Use HTTP(S) with a host and no user information, query or fragment. Prefix paths are allowed, but [runtime joining](../runtime-routing.md#url-path-joining) does not remove duplicate version segments.

## Changes and verification

An omitted, null or blank update key does not clear a credential. Only normalized URL and key-identity changes advance the configuration revision. A rename changes the edit timestamp, not key identity.

[Verification](../../backend/internal/httpapi/management/endpoints/verify.go) sends a family-specific metadata probe, not a generation request. A stale expected revision prevents the probe. Check the outcome and whether it is still current, not just HTTP success. A failed check is not a failed save.

For a Gemini probe use `api_family: "gemini"` and select the [credential scheme](../runtime-routing.md#api-family-routing) with `auth_type`. This choice applies to the probe only. To change runtime credentials, set the scheme on the Terminal Target, not the Endpoint. On conflict, review the returned revision before probing again.

[Direct references](../../backend/internal/httpapi/management/endpoints/references_store.go) block deletion with 409 even if disabled or ownerless. Refresh the blockers; orphan cleanup is a separate operation.
