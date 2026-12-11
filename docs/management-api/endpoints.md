# Endpoints (Profile-Scoped Credentials)

[Back to management api](../management-api.md)

Wire field definitions and route names are owned by [the backend source](../../backend/internal/httpapi/management/endpoints/types.go).

## List Endpoints

```
GET /api/endpoints
```

Response `200`: Array of endpoint objects in the effective profile scope, ordered by `lower(name) ASC, name ASC, id ASC`.

## List All Connections (Dropdown)

```
GET /api/endpoints/connections
```

Response `200`: `{ "items": [...] }` containing connection summary rows for dropdown consumers.

## Create Endpoint

```
POST /api/endpoints
```

Request:

```json
{
  "name": "Primary OpenAI",
  "base_url": "https://api.openai.com",
  "api_key": "sk-abc123..."
}
```

Response `201`: Created endpoint object.

## Duplicate Endpoint

```
POST /api/endpoints/{id}/duplicate
```

Response `201`: Created endpoint copy with a generated duplicate-safe name.

## Update Endpoint

```
PUT /api/endpoints/{id}
```

Request:

```json
{
  "name": "Updated OpenAI",
  "base_url": "https://api.openai.com",
  "api_key": "sk-new-key..."
}
```

Optional `expected_updated_at` is an RFC3339 optimistic-concurrency guard mirroring the pricing-template contract: when supplied and different from the stored row `updated_at`, the backend returns `409` with a structured `detail` containing `code="endpoint_stale"`, a message, and the current endpoint state for immediate refresh. When omitted, behavior is unchanged (last write wins).
Response `200`: Updated endpoint object.

## Delete Endpoint

```
DELETE /api/endpoints/{id}
```

Response `200`: `{ "deleted": true }`.
Returns `409` if any connections still reference this endpoint.
