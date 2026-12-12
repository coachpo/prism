# Node seam tests

- From `frontend/`, focus a seam with `node --test tests/lib/<file>.test.mjs`.
- Load TypeScript and `@/` through `createTsModuleLoader()` in `../helpers/loadTsModule.mjs`; transpilation is not type checking.
- Assert exported behavior with `node:assert/strict` and server-shaped payloads preserving route, profile, snake case, null/omission and price roles.
- Use narrow mocks; keep React and browser tests in [their own runners](../AGENTS.md).
