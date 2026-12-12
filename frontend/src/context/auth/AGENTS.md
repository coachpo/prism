# Auth session coordination

- Subscribe to the [session coordinator](../../../docs/dashboard.md#sign-in-and-session-bootstrap) instead of introducing a second phase machine.
- Share one protected-401 refresh and at most one same-subject replay; reject stale epochs.
- The auth-disabled 401 probe is the fixed ordinary `GET /api/models` read, single-flight and generation-bound; an exhausted incident must not restart a refresh/redirect loop.
- Keep proactive and visibility policy in `refresh.ts`; defer passive refresh during login or logout.
- Broadcast only generation and auth-state signals for re-bootstrap; keep session secrets out of broadcasts and browser storage.
- Route blocked phases through the global access layer, never stale pages or page-level 401 toasts.
