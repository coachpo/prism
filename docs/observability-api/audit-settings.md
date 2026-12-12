# API-Family Audit Settings

Read [policy fields and fixed limits](../../backend/internal/httpapi/management/settings/settings_contracts.go) before replacing all families. Missing policies default to disabled. Submit the operation ID and expected revision with exactly one valid mode per family. [Validation](../../backend/internal/httpapi/management/settings/audit_service.go) rejects duplicate, incomplete or unknown families.

A replay returns the original recorded result without writing again. Re-read for current state.

[Retained evidence](../audit.md) stores request-time flags. A later policy change is not retroactive.
