# Header Blocklist Rules (System Global + User Profile-Scoped)

[Back to management api](../management-api.md)

## List Header Blocklist Rules

```
GET /api/config/header-blocklist-rules
```

Query parameters:

- `include_disabled` (boolean, default `true`): Whether to include disabled rules in the list.

Response `200`:

```json
[
  {
    "id": 1,
    "name": "Cloudflare Ray",
    "match_type": "exact",
    "pattern": "cf-ray",
    "enabled": true,
    "is_system": true,
    "profile_id": null,
    "created_at": "2025-01-01T00:00:00Z",
    "updated_at": "2025-01-01T00:00:00Z"
  }
]
```

## Get Header Blocklist Rule

```
GET /api/config/header-blocklist-rules/{id}
```

Response `200`: Single rule object.

## Create Header Blocklist Rule

```
POST /api/config/header-blocklist-rules
```

Request:

```json
{
  "name": "My Custom Header",
  "match_type": "prefix",
  "pattern": "x-custom-",
  "enabled": true
}
```

Response `201`: Created rule object. Returns `409` if a user rule with the same `match_type` and `pattern` already exists in the effective profile. Prefix patterns must end with `-`.

## Update Header Blocklist Rule

```
PATCH /api/config/header-blocklist-rules/{id}
```

Request (all fields optional):

```json
{
  "name": "Updated Name",
  "enabled": false
}
```

Response `200`: Updated rule object.
Note: For system rules (`is_system: true`), only the `enabled` field can be modified. Attempting to change other fields returns `400`.

## Delete Header Blocklist Rule

```
DELETE /api/config/header-blocklist-rules/{id}
```

Response `200`: `{ "deleted": true }`.
Note: Delete is only available for effective-profile user rules. Attempting to delete a system rule through this route returns `404` because system rows are not in the profile-owned delete scope.

---
