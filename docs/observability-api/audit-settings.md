# API-Family Audit Settings

[Back to observability api](../observability-api.md)

`GET /api/settings/audit` returns the revision, update time, fixed capture limits and policies in OpenAI, Anthropic, Gemini order. Missing stored policies start disabled. `PUT` submits an operation id, the expected revision and a complete replacement with exactly one policy per supported family. The modes are `disabled`, `metadata_only` and `body_capture`. Invalid or duplicate families and incomplete replacements reject; an exact replay returns the original recorded result with `replayed: true`, without repeating the write. Read again for current settings. See [settings DTOs](../../backend/internal/httpapi/management/settings/settings_contracts.go) and [audit policy validation](../../backend/internal/httpapi/management/settings/audit_service.go).

Settings use policy modes; retained request evidence stores the effective booleans at request time. Later policy edits do not change previously captured evidence.
