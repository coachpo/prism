# Configuration Rule Guidance

Keep validation and storage separate from HTTP handlers for both rule families.

- Allow only enablement changes on global system rules, never a rename, new match or deletion.
- Validate creates and merged updates alike; normalize before duplicate checks and require [header prefixes](../../../../../docs/management-api/header-blocklist.md) to end in `-`.
- Match caller attribution through [User-Agent rules](../../../../../docs/management-api/client-rules.md), independent of header blocking and startup settings.
