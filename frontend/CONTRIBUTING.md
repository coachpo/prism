# Contributing to the Dashboard

Use the [shared rules](../CONTRIBUTING.md), [frontend architecture](ARCHITECTURE.md), and [design system](docs/design.md).

## Local Run

Use the Node.js and pnpm versions in [package.json](package.json). From `frontend/`, run `pnpm install --frozen-lockfile` and `pnpm run dev`. Standalone Vite has no backend proxy unless configured: set the development `VITE_API_BASE` as in [.env.example](.env.example) and configure backend CORS. Its local `/health` otherwise proves Vite health only. The root launcher's full mode provides the same-origin proxy.

## Dashboard Boundaries

- Use the existing shadcn registry in [components.json](components.json). Use [shared design-system components](src/shared/design-system) before composing raw primitives in [components/ui](src/components/ui); do not introduce app routes or services into those components.
- Keep wire types on [the exported API](src/lib/api.ts) and [type barrel](src/lib/types.ts). Respect the backend's null versus omission, typed auth recovery and generated route contracts; do not invent browser aliases or edit the backend artifact by hand.
- Reuse the shared reference cache, locale messages and timezone helpers. Update route definitions, shell navigation and relevant route tests together; do not expose a profile selector or mix proxy auth with operator recovery.
- Keep login outside protected-shell providers and queries. Keep Observe's current-state read separate from the event-window query; runtime self-tests only offer enabled direct-entry models.
- Preserve backend pricing, usage, output-rate and latency evidence. Never recompute aggregates or turn unavailable samples into zero.

## Tests, Checks, and Build

Choose the owning layer using [frontend test rules](tests/AGENTS.md). For [Requests acceptance](docs/requests-e2e.md), keep the browser on local fixtures. CI runs the same tool entry points from `frontend/`:

```bash
pnpm exec vitest run
pnpm run test:lib
pnpm run lint
pnpm run build
pnpm exec playwright install chromium --with-deps
pnpm run test:e2e
```

For a type check without bundling run `pnpm exec tsc -b`; a root-only `tsc --noEmit` does not follow all project references. Node seams do not replace type checks. Run `pnpm run test:lib` after changing documented color pairs or their CSS/TypeScript definitions. The separate [closed-loop runner](scripts/run-playwright-closed-loop.mjs) rejects the locked Vite version; use the standard local Playwright command above, not a bypass of the runner’s version or image checks.
