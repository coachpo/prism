# Header Blocklist Rules (System Global + User Profile-Scoped)

[Lists](../../backend/internal/httpapi/management/configrules/header_blocklist_store.go) include global system and effective-profile rules. Disabled rules are included by default. Even with `include_disabled=false`, check the enabled flag: disabled system rows can still be returned.

[Validation](../../backend/internal/httpapi/management/configrules/header_blocklist_validation.go) trims and lowercases header patterns. Use exact names or a prefix ending in `-`. Create and merged updates reject a duplicate user match type and normalized pattern in the same profile with 409.

[System rules](../../backend/internal/httpapi/management/configrules/header_blocklist_routes.go) allow only `enabled` on update; other fields return 400. Only profile-owned rules can be deleted. Deleting a system rule returns 404.
