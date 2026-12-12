# User-Agent Client Rules (System Global + User Profile-Scoped)

[List and read](../../backend/internal/httpapi/management/configrules/user_agent_client_store.go) include system and effective-profile rules, including disabled ones by default. Even with `include_disabled=false`, disabled system rows can be present. Check the enabled flag before using a rule.

[Patterns](../../backend/internal/httpapi/management/configrules/user_agent_client_validation.go) must compile as Go regular expressions. Client attribution matches the caller's User-Agent, not the upstream client's.

For [display classification](../../backend/internal/domain/stats/user_agent_rules.go) try enabled profile rules before system rules, then by ID, case-insensitively. User patterns may repeat; system patterns are unique. List order is not classification precedence.

For [system rows](../../backend/internal/httpapi/management/configrules/user_agent_client_routes.go), submit only `enabled` on update. Sending the name or pattern returns 400. Deletion is profile-owned; a visible system rule returns 404 on delete.
