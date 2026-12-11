# User-Agent Client Rules (System Global + User Profile-Scoped)

[Back to management api](../management-api.md)

## List User-Agent Client Rules

```
GET /api/config/user-agent-client-rules
```

Query parameters:

- `include_disabled` (boolean, default `true`): Whether to include disabled rules in the list.

Response `200`:

```json
[
  {
    "id": 1,
    "name": "Codex",
    "pattern": "codex",
    "enabled": true,
    "is_system": true,
    "profile_id": null,
    "created_at": "2025-01-01T00:00:00Z",
    "updated_at": "2025-01-01T00:00:00Z"
  }
]
```

The list returns system rules plus any user rules in the effective profile.

## Get User-Agent Client Rule

```
GET /api/config/user-agent-client-rules/{rule_id}
```

Response `200`: Single rule object.

## Create User-Agent Client Rule

```
POST /api/config/user-agent-client-rules
```

Request:

```json
{
  "name": "My SDK",
  "pattern": "my-sdk",
  "enabled": true
}
```

Response `201`: Created rule object. `pattern` must be a valid regular expression.

## Update User-Agent Client Rule

```
PATCH /api/config/user-agent-client-rules/{rule_id}
```

Request (all fields optional):

```json
{
  "enabled": false
}
```

Response `200`: Updated rule object.
Note: For system rules (`is_system: true`), only `enabled` is mutable. Attempting to change `name` or `pattern` returns `400`.

## Delete User-Agent Client Rule

```
DELETE /api/config/user-agent-client-rules/{rule_id}
```

Response `200`: `{ "deleted": true }`.
Note: Delete is only available for effective-profile user rules. Attempting to delete a system rule through this route returns `404` because system rows are not in the profile-owned delete scope.

---
