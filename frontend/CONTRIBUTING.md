# Contributing to the Dashboard

Use the [shared rules](../CONTRIBUTING.md), [frontend architecture](ARCHITECTURE.md), and [design system](DESIGN.md).

## Local Run

Use the Node.js and pnpm versions in [package.json](package.json). From `frontend/`, run `pnpm install --frozen-lockfile` and `pnpm run dev`. Standalone Vite has no backend proxy unless configured: set the development `VITE_API_BASE` as in [.env.example](.env.example) and configure backend CORS. Its local `/health` otherwise proves Vite health only. The root launcher's full mode provides the same-origin proxy.

## Dashboard Boundaries

- Use the existing shadcn registry in [components.json](components.json). Use [shared design-system components](src/shared/design-system) before composing raw primitives in [components/ui](src/components/ui); do not introduce app routes or services into those components.
- Keep wire types on [the exported API](src/lib/api.ts) and [type barrel](src/lib/types.ts). Respect the backend's null versus omission, typed auth recovery and generated route contracts; do not invent browser aliases or edit the backend artifact by hand.
- Reuse the shared reference cache, locale messages and timezone helpers. Update route definitions, shell navigation and relevant route tests together; do not expose a profile selector or mix proxy auth with operator recovery.
- Keep login outside protected-shell providers and queries. Keep Observe's current-state read separate from the event-window query; runtime self-tests only offer enabled direct-entry models.
- Preserve backend pricing, usage, output-rate and latency evidence. Never recompute aggregates or turn unavailable samples into zero.

## Tests, Checks, and Build

Choose the owning layer using [frontend test rules](tests/AGENTS.md). CI runs the same tool entry points from `frontend/`:

```bash
pnpm exec vitest run
pnpm run test:lib
pnpm run lint
pnpm run build
pnpm exec playwright install chromium --with-deps
pnpm run test:e2e
```

To type-check without bundling, run `pnpm exec tsc -b`; the root TypeScript config only contains project references, so `tsc --noEmit -p tsconfig.json` does not check the app. A Node seam is not a type check. The separate [closed-loop Playwright harness](tests/e2e/AGENTS.md) uses local fixtures and a pinned local image. It does not replace live client export checks.
