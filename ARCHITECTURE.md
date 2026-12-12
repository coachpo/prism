# Prism Architecture

The [app image](Dockerfile) places the dashboard and the Go API behind Nginx. [Compose](docker-compose.yml) runs PostgreSQL separately. In local development the [launcher](start.sh) uses Vite instead of Nginx.

```mermaid
flowchart LR
    Operator[Operator browser] --> Web[Nginx or local Vite proxy]
    Client[LLM client] --> Web
    Client -->|Direct local backend| Runtime[Go runtime API]
    Web --> Management[Go management API]
    Web --> Runtime
    Management --> Config[(PostgreSQL configuration)]
    Config --> Runtime
    Runtime --> Provider[Native provider]
    Runtime --> Handoff[Telemetry handoff and workers]
    Handoff --> History[(PostgreSQL history)]
    History --> Management
```

## Module Boundaries

| Unit or shared surface | Responsibility |
| --- | --- |
| [Backend](backend/ARCHITECTURE.md) | Go management and runtime APIs, native provider adapters, PostgreSQL persistence, migrations and background work. |
| [Frontend](frontend/ARCHITECTURE.md) | React operator dashboard and typed management client. |
| [Root packaging and startup](docs/operations.md) | Local launcher, one app image, Compose, shared version and release wiring. |

## Request and State Ownership

- The management plane resolves profile-owned objects against Default profile id `1`. Runtime requests independently freeze that profile's model, route, provider, and attribution snapshot for the full execution. `X-Profile-Id` cannot switch proxy traffic.
- The runtime matches an exact operation and model binding, resolves the direct-entry model, walks ordered Model Targets and Terminal Targets, and dispatches native calls.
- PostgreSQL and its durable generation counters own published configuration. Runtime cache reads validate the required generation vector. Per-process admission, retry windows, latency signals, and round-robin cursors belong to the active process and reset when it restarts.

## Dependency Direction

HTTP handlers resolve the request boundary before delegating to domain or gateway logic. Domain and gateway code use explicitly owned state and persistence boundaries. The platform owns shared connections, worker admission, and application lifecycles. PostgreSQL migrations and recoverability policy live in the [data model](docs/data-model.md#startup-migrations-and-retained-state) and the [retained-data policy](CONTRIBUTING.md#retained-data-and-compatibility-policy).

## Trust Boundaries

- When auth is enabled, operator sessions protect management and proxy keys protect runtime. A runtime `401` never invalidates the operator session. See the [browser-write and error boundaries](docs/api-reference.md).
- The backend stores encrypted Endpoint credentials separately from the plaintext bootstrap file. [Audit](docs/audit.md) defines captured evidence, redaction and the sensitive raw-download boundary. Backend-derived diagnostics and aggregates are authoritative.
- The operator supplies network isolation and TLS termination. See [Operations](docs/operations.md) for inspection, exposure and retained-state recovery.

## API Contracts

- [Shared HTTP reference](docs/api-reference.md) covers profile context, health, the management request boundary, and error envelopes.
- [Runtime API](docs/runtime-api.md) covers the operation registry and native provider wire contracts.
- [Management API](docs/management-api.md) covers authored models, catalog and client export, endpoints, targets, pricing, settings, routing, and authentication.
- [Observability API](docs/observability-api.md) covers statistics, Requests, Audit, and retention jobs.

## Product, Data, and Operations Contracts

- [Runtime routing](docs/runtime-routing.md) covers request planning, provider attempts, streaming, and Ban Policy.
- [Data model](docs/data-model.md) covers PostgreSQL schemas, ownership, lifecycle, and migration boundaries.
- [Request statistics](docs/statistics.md) covers telemetry, scopes, coverage, and the Observe read lifecycle. [Audit](docs/audit.md) covers audit capture and redaction. [Log retention](docs/log-retention.md) covers retention jobs and batch deletion. [Priority enforcement](docs/priority-enforcement.md) covers lanes, admission, and operator-facing failure modes.
- [Model and Terminal Target configuration](docs/model-configuration.md) and [load balancing](docs/load-balancing.md) cover shipped configuration, routing, failover, and schedule behavior. [Catalog, pricing import, and client export](docs/catalog-and-export.md) covers models.dev and Pi/OpenCode behavior.
- [Glossary](docs/glossary.md) defines the identities shared by authoring, routing and observability.
- [Operations](docs/operations.md) covers inspection, recovery and the [direct-entry runbook](docs/operations.md#direct-request-entry-reclassification). [Deployment acceptance](docs/deployment-e2e.md) separates historical LAN checks from disposable validation.
- [Architecture decision records](docs/adr) document evidenced design decisions.
