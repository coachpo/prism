# Backend Architecture

The [repository architecture](../ARCHITECTURE.md) describes the runtime and management planes as consumed by clients. This page owns backend package boundaries.

| Owner | Boundary |
| --- | --- |
| [Entrypoint](cmd/prism-backend/main.go) and [platform](internal/platform) | Composition, bootstrap validation, migrations, admission, scheduler and shutdown. Feature or provider policy does not live here. |
| [Management HTTP](internal/httpapi/management) | Request/response conversion and profile resolution before resource-specific CRUD, jobs and read models. Mount protected routes with the management registry. |
| [Runtime HTTP](internal/httpapi/runtime) | Exact operation dispatch, frozen planning and request execution. The gateway must not depend on the HTTP operation registry. |
| [Gateway](internal/gateway) | Provider-neutral attempt and accounting contracts; adapters own provider-specific request, response and stream handling. Adapters are not passthrough routers. |
| [Domain](internal/domain) | HTTP-neutral routing, metadata, costing, audit and statistics policy. Package owners publish facts once; shared contracts and transaction helpers do not own use cases. |
| [Migrations](migrations) | Ordered schema history. The data migration policy and operator SQL are separate from bootstrap configuration. |

## Process Lifecycle

A startup failure prevents serving, but migrations and upgrade steps performed before a failed gate may have written data. The [startup coordinator](internal/platform/startup/service.go) owns sequence and finalizers. Runtime uses isolated database lanes and a fresh local routing-state store. During shutdown, close ingress, drain registered side effects, stop the scheduler, close services, and close pools in that order. See [retained-state boundaries](../docs/data-model.md#startup-migrations-and-retained-state).

## Development References

- [Backend contributor checks](CONTRIBUTING.md) select the regression surface and manage generated contracts.
- [Ingress-chain performance](docs/ingress-chain-performance.md) describes the disposable benchmark and how to interpret it.
