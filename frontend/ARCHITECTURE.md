# Frontend Architecture

The dashboard is the operator client for the [management and observability APIs](../ARCHITECTURE.md#api-contracts). It renders retained evidence and submits authored configuration; routing, pricing, aggregation and operation validation stay with the backend.

| Owner | Boundary |
| --- | --- |
| [Router](src/app/router/appRouter.tsx) and [auth context](src/context/auth) | Canonical URLs, redirects and session gates. An auth epoch invalidates prior query and shared reference snapshots. |
| [Pages](src/pages) and [features](src/features) | View state, scoped reads and mutations. Keep route state and API calls out of shared presentation. |
| [Typed client](src/lib/api.ts) and [reference data](src/lib/referenceData.ts) | Management wire contracts and common lookups; Default id `1` is fixed. Runtime self-tests use their distinct client. |
| [Design system](docs/design.md) and [localization](src/i18n) | Accessible presentation and zh-CN labels and formatting. Browser-only preferences are separate from server configuration. |

## Contracts

- [Dashboard](docs/dashboard.md): shell, session, preferences, configuration and investigation entry points.
- [Requests](docs/requests.md): URL state, retained evidence, capture inspection and comparison.
- [Requests acceptance](docs/requests-e2e.md): isolated browser journeys and remaining checks.
- [Contributing](CONTRIBUTING.md): unit-specific setup and check selection.
