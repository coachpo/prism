# Application wiring

- Align route registration and search schemas; mount `ReportingCurrencyProvider` and the page shell only after the [auth gate](../../docs/dashboard.md#sign-in-and-session-bootstrap).
- Use route gates and the global access layer for auth recovery; preserve the protected query and hash.
- On the legacy events redirect preserve routing-health filters, not dashboard chart parameters.
- Remount model detail on `modelId` changes so drafts cannot move between models.
- Keep feature modules lazy-loaded at this boundary. Resource queries and form state belong to their feature/domain owners.
- Preserve zero query stale time and disabled automatic query and mutation retries in `providers/queryClient.ts`.
