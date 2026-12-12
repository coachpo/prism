# Contributing to the Backend

Read the [shared rules](../CONTRIBUTING.md) and [backend architecture](ARCHITECTURE.md) first.

## Local Run

Use the Go version in [go.mod](go.mod). For a standalone run, start disposable PostgreSQL first and, from `backend/`, run `go run ./cmd/prism-backend` with an absolute `PRISM_CONFIG_PATH`. A fresh standalone seed uses PostgreSQL on `5432` unless `DATABASE_URL` is set; the root launcher owns its separate `15432` database. A valid existing file is authoritative. Follow [retained-data policy](../CONTRIBUTING.md#retained-data-and-compatibility-policy) rather than resetting it to resolve a mismatch.

## Tests and Build

Run the affected subset from `backend/`. The integration harness provisions disposable PostgreSQL through Docker by default; `PRISM_TEST_POSTGRES_PORT` selects an already provisioned disposable cluster. Dump checks additionally require the container identified by `PRISM_TEST_POSTGRES_CONTAINER`.

[Backend test ownership](tests/AGENTS.md) determines the regression layer. Use the [manual ingress-chain benchmark](docs/ingress-chain-performance.md) for affected reads, not as a CI substitute. Check [real-client acceptance](docs/client-export-e2e.md) before claiming Pi or OpenCode compatibility.

## Contract Changes

- Runtime operations are allowlisted by the [operation registry](internal/httpapi/runtime/operations.go). Unsupported operations and wrong methods reject before provider transport or durable runtime side effects.
- Schema changes go into [migrations](migrations) and run through the production migration runner. Do not mix PostgreSQL-backed product settings with startup configuration. Preserve migration history and guards even when the local database is disposable.
- Keep provider compatibility on the [native contract](../docs/runtime-api.md), not catalog metadata. Keep pi.dev bindings independent of models.dev metadata and pricing.
- Database lanes are protected from management/background pressure. Route work through the owning [durable or scheduled handoff](../docs/priority-enforcement.md); do not add inline provider, cache or materialization fallbacks.
- Retention coverage, cutoff and epoch are owned by [the backend retention source](internal/domain/stats/retention_source.go). Neither row minima nor requested policy days establish coverage. Statistics must declare their [scope](../docs/statistics.md#three-scope-observability); unknown or untrusted evidence is not zero.
- For changes to `managementRouteSpecs`, regenerate its [route artifact](internal/platform/http/management_route_contract.json) through the backend test, then verify the frontend profile matcher in the same change:

```bash
PRISM_UPDATE_MANAGEMENT_ROUTE_CONTRACT=1 go test ./internal/platform/http -run '^TestManagementRouteContractMatchesRouteSpecs$'
go test ./internal/platform/http -run '^TestManagementRouteContractMatchesRouteSpecs$'
```

## Engineering Router

Use the narrowest applicable path; these commands run from `backend/`.

| Trigger | Required outcome | Validation entry |
| --- | --- | --- |
| Go entrypoints, configuration, toolchain, dependencies, generated inputs, tests or release artifacts | Reproduce the result from a clean checkout with repository-owned commands. | `go build ./cmd/prism-backend && go test ./internal/... ./cmd/...` |
| Contexts, goroutines, connections, commands, servers, workers, admission or shutdown | Propagate cancellation and deadlines; assign admission, panic handling, wait, drain and shutdown owners. | `go test -timeout 30m ./internal/platform/lifecycle ./tests/contract ./tests/integration ./tests/runtime ./tests/priority/...` |
| Transactions, migrations, messages, caches, remote calls, retries or cross-resource writes | Preserve consistency through duplicate delivery, timeout, cancellation and partial failure. | `go test -timeout 30m ./tests/contract ./tests/integration` |
| Package dependencies, synchronous calls, authoritative facts, shared state or goroutines | Keep imports acyclic and calls terminating; give every fact, shared value and background task an owner or conflict protocol. | `go vet ./internal/... && go test ./internal/...` |
| HTTP, CLI, messages, files, paths, identity, secrets, diagnostics, limits or public errors | Define least-privilege boundaries and exercise reachable failure cases with negative tests. | `go test -timeout 30m ./tests/runtime` |
