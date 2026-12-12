# Playwright journeys

- Run `pnpm run test:e2e` from `frontend/`; preserve the [single worker](../../playwright.config.ts) for route mocks and auth propagation.
- Select an available browser through the existing Playwright configuration, not changed assertions.
- Use the [closed-loop runner](../../scripts/run-playwright-closed-loop.mjs) only with its exact dependency and local image pins, read-only sources, no pulls, isolated processes and verified shutdown; keep evidence scripts separate from CI journeys.
- Reuse matching fixtures, mock management, runtime and health explicitly and fail unexpected calls.
- Seed only necessary session state, reserve old routes for redirect checks and synchronize with `expect.poll`, not sleeps.
- A new spec must own a distinct required journey at the route-flow level.
- Mock catalog routes without browser access to external catalogs; cover explicit selection, binding reread, deterministic export and distinct upstream and entry identities.
- Keep ordinary [Requests journeys](../../docs/requests-e2e.md) free of implicit audit-body reads.
