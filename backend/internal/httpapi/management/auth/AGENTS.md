# Auth Guidance

Use `runtime_cache.go` for published runtime decisions rather than querying management state from runtime handlers.

- Preserve tagged public status and return `subject_key` only with authenticated sessions.
- Keep [fail-closed repair paths](../../../../../docs/management-api/auth.md) reachable while blocking ordinary work; enforce the old gate during disablement.
- Keep affected-writer admission, readiness fence, replay, immutable staging, session changes, operation record and pointer flip in one transaction; publish cache and cookies only after commit.
- Acquire the shared readiness fence before the auth singleton; evaluate the [activation horizon](../../../../../docs/management-api/settings.md#update-auth-settings) at one server instant.
- Rotate keys in place, serialize capacity checks and preserve expiry omission versus null clear.
- Record enforcement separately from attribution: optional lookup failure permits unknown identity, required lookup failure rejects.
- Return only metadata except for new one-time secrets on private, uncached creation and rotation.
