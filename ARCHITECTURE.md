# Prism Architecture

Prism is a self-hosted gateway for native OpenAI, Anthropic, and Gemini requests. The Go backend serves the management and runtime HTTP planes, PostgreSQL owns persistent configuration and history, and the React dashboard uses the management APIs. The container combines Nginx, the dashboard, and the backend in one app image. PostgreSQL runs separately.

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
- The runtime matches an exact operation and model binding, resolves the direct-entry model, walks ordered Model Targets and Terminal Targets, and dispatches native calls. Container routing and client-visible backend URLs are described in [Operations](docs/operations.md). The [runtime routing contract](docs/runtime-routing.md) covers attempt order, ingress checks, provider selection, streaming, overlays, and Ban Policy.
- PostgreSQL and its durable generation counters own published configuration. Runtime cache reads validate the required generation vector. Per-process admission, retry windows, latency signals, and round-robin cursors belong to the active process and reset when it restarts.
- Accepted upstream results pass through runtime telemetry handoffs before history materialization. The statistics, capture, and retention contracts distinguish ingress, final execution, and route attempts. See [request statistics](docs/statistics.md), [audit](docs/audit.md), [log retention](docs/log-retention.md), and the [data model](docs/data-model.md).
- Browser routes use the typed management client. Server reads and browser-only preferences have different owners; see [frontend architecture](frontend/ARCHITECTURE.md).

## Dependency Direction

HTTP handlers resolve the request boundary before delegating to domain or gateway logic. Domain and gateway code use explicitly owned state and persistence boundaries. The platform owns shared connections, worker admission, and application lifecycles. PostgreSQL migrations and recoverability policy live in the [data model](docs/data-model.md#startup-migrations-and-retained-state) and the [retained-data policy](CONTRIBUTING.md#retained-data-and-compatibility-policy).

## Process Lifecycle

The backend validates the bootstrap file and completes migration and startup gates before serving. Shutdown stops ingress first, then drains accepted side effects before their scheduler and database resources close. See [backend lifecycle ownership](backend/ARCHITECTURE.md#process-lifecycle).

## Trust Boundaries

- Optional operator login protects management; optional proxy keys protect runtime. A runtime `401` never invalidates the operator session. [The HTTP contract](docs/api-reference.md) defines browser-write checks and the public error boundary.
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
- [Operations](docs/operations.md) covers operating the app and its dependencies, including the [direct-entry runbook](docs/operations.md#direct-request-entry-reclassification).
- [Contributing guide](CONTRIBUTING.md), [project engineering rules](CONTRIBUTING.md#project-engineering-rules), and [source responsibility rules](CONTRIBUTING.md#source-code-size-and-responsibility-rules) govern repository changes. [Product scope](CONTRIBUTING.md#product-scope) covers users, requirements, and exclusions.
- [Architecture decision records](docs/adr) document evidenced design decisions.

## Go Engineering Invariants

The following stable IDs bind the Go profile to the `backend` scope. The [engineering router](backend/CONTRIBUTING.md#engineering-router) links each outcome to the applicable validation entry.

<a id="inv-go-229d2b017a9b"></a>

### Reproducible Entrypoints and Artifacts

Go entrypoints, configuration, toolchain, dependencies, generated inputs, tests, and release artifacts must remain determinable and reproducible from a clean checkout through repository-owned commands.

<a id="inv-go-2d7d34ee6112"></a>

### Bounded Runtime Lifecycles

Context chains, goroutines, connections, commands, servers, and workers must propagate cancellation and deadlines and retain explicit admission, panic handling, waiting, drain, and shutdown ownership.

<a id="inv-go-2e9f9d48ab43"></a>

### Consistent Failure Semantics

Transactions, migrations, messages, caches, remote calls, retries, and cross-resource writes must preserve required consistency under duplicate delivery, timeout, cancellation, and partial failure.

<a id="inv-go-a392eb849715"></a>

### Acyclic Dependencies and Explicit Ownership

Package imports must remain acyclic, synchronous calls must terminate safely, and every authoritative fact, shared state value, and background goroutine must have one explicit owner or conflict protocol.

<a id="inv-go-fd5b268343ae"></a>

### Explicit Trust Boundaries

Adopted HTTP, CLI, message, file, path, identity, secret, diagnostic, limit, and public-error boundaries must be explicit, least-privilege, and covered by negative tests appropriate to their reachable risk.
