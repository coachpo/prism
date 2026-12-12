# Frontend test ownership

- Put React lifecycle, last-good and pager tests under [Vitest discovery](../vitest.config.ts) in `src/`.
- Keep profile-header and typed-client contracts in [Node seams](lib/AGENTS.md) and shared loaders in `helpers/`.
- Reserve [mocked browser journeys](e2e/AGENTS.md) for navigation and mutations, not parser duplicates or a real backend.
- Use [CI-discovered runners](../CONTRIBUTING.md#tests-checks-and-build), not local-only test roots.
