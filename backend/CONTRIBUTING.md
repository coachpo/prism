# Contributing to the Backend

Read the [shared rules](../CONTRIBUTING.md) and [backend architecture](ARCHITECTURE.md) first.

## Local Run

Use the Go version in [go.mod](go.mod). For a standalone run, start disposable PostgreSQL first and, from `backend/`, run `go run ./cmd/prism-backend` with an absolute `PRISM_CONFIG_PATH`. A fresh standalone seed uses PostgreSQL on `5432` unless `DATABASE_URL` is set; the root launcher owns its separate `15432` database. A valid existing file is authoritative. Follow [retained-data policy](../CONTRIBUTING.md#retained-data-and-compatibility-policy) rather than resetting it to resolve a mismatch.

## Tests and Build

Run the affected subset from `backend/`. The integration harness provisions disposable PostgreSQL through Docker by default; `PRISM_TEST_POSTGRES_PORT` selects an already provisioned disposable cluster. Dump checks additionally require the container identified by `PRISM_TEST_POSTGRES_CONTAINER`.

```bash
go test ./internal/... ./cmd/...
go test -timeout 30m ./internal/platform/lifecycle ./tests/contract ./tests/integration ./tests/runtime ./tests/priority/...
go build ./cmd/prism-backend
```

[Backend test ownership](tests/AGENTS.md) determines the regression layer. Use the [manual ingress-chain benchmark](docs/ingress-chain-performance.md) for affected reads, not as a CI substitute.

## Contract Changes

- Runtime operations are allowlisted by the [operation registry](internal/httpapi/runtime/operations.go). Unsupported operations and wrong methods reject before provider transport or durable runtime side effects. Changes to upstream request and response behavior require both package-local coverage and operation-shaped HTTP runtime checks, on stream and non-stream boundaries where applicable.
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

| Trigger | Authority | Invariant IDs | Validation entry |
| --- | --- | --- | --- |
| `backend`: Changing Go entrypoints, configuration, toolchain, dependencies, generated inputs, tests, or release artifacts | [ARCHITECTURE.md](../ARCHITECTURE.md#inv-go-229d2b017a9b) | [INV-GO-229D2B017A9B](../ARCHITECTURE.md#inv-go-229d2b017a9b) | go build ./cmd/prism-backend && go test ./internal/... ./cmd/... |
| `backend`: Changing Context chains, goroutines, connections, commands, servers, workers, admission, or shutdown | [ARCHITECTURE.md](../ARCHITECTURE.md#inv-go-2d7d34ee6112) | [INV-GO-2D7D34EE6112](../ARCHITECTURE.md#inv-go-2d7d34ee6112) | go test -timeout 30m ./internal/platform/lifecycle ./tests/contract ./tests/integration ./tests/runtime ./tests/priority/... |
| `backend`: Changing transactions, migrations, messages, caches, remote calls, retries, or cross-resource writes | [ARCHITECTURE.md](../ARCHITECTURE.md#inv-go-2e9f9d48ab43) | [INV-GO-2E9F9D48AB43](../ARCHITECTURE.md#inv-go-2e9f9d48ab43) | go test -timeout 30m ./tests/contract ./tests/integration |
| `backend`: Changing package dependencies, synchronous calls, authoritative facts, shared state, or goroutine ownership | [ARCHITECTURE.md](../ARCHITECTURE.md#inv-go-a392eb849715) | [INV-GO-A392EB849715](../ARCHITECTURE.md#inv-go-a392eb849715) | go vet ./internal/... && go test ./internal/... |
| `backend`: Changing HTTP, CLI, file, identity, secret, diagnostic, limit, or public-error boundaries | [ARCHITECTURE.md](../ARCHITECTURE.md#inv-go-fd5b268343ae) | [INV-GO-FD5B268343AE](../ARCHITECTURE.md#inv-go-fd5b268343ae) | go test -timeout 30m ./tests/runtime |

## Real OpenCode Export Acceptance

The export has a separate real-client boundary in `backend/tests/runtime/opencode_*_test.go`. With OpenCode **1.18.27** installed and the ordinary backend disposable PostgreSQL harness available, run from `backend/`:

```bash
PRISM_OPENCODE_BINARY=/absolute/path/to/opencode \
PRISM_OPENCODE_EVIDENCE_DIR=/absolute/path/to/evidence \
go test -timeout 10m ./tests/runtime -run '^TestOpenCodeProviderRoundTrip$' -count=1 -v
```

`PRISM_OPENCODE_BINARY` is required for this check. Ordinary Go test discovery skips it when the external binary is unspecified; that skip proves no client compatibility. The runner invokes the actual binary with isolated temporary configuration, environment and data directories, uses a production local Prism handler and controlled loopback SSE upstreams, and requires successful registration and text/tool/result continuation for Chat Completions, Responses, dual-native Responses, Anthropic and Gemini with both credential modes. Existing `rg` must be available to the client. It creates no product dependency and sends no real vendor requests.

Evidence includes the actual client version, generated configurations with synthetic credentials, loaded model registry, CLI events and observed HTTP exchanges. Generated gateway URLs use temporary ports and are examples rather than reusable running endpoints. Configuration parsing, model registration and completed requests are distinct assertions. The frontend mock journey and domain golden files do not replace this check.

## Real Pi Export Acceptance

The independent Pi boundary uses the actual **0.84.3** package, CLI model listing and `ModelRuntime` registration. Install that exact `@earendil-works/pi-coding-agent` version in an isolated tool directory, then run from `backend/`:

```bash
PRISM_PI_PACKAGE_DIR=/absolute/path/to/node_modules/@earendil-works/pi-coding-agent \
PRISM_PI_EVIDENCE_DIR=/absolute/path/to/evidence \
go test -timeout 10m ./tests/runtime -run '^TestPiClientRegistration$' -count=1 -v
```

Node.js must be on `PATH`. This check loads Prism-rendered files with omitted and synthetic manually entered credentials, checks all five native model shapes, and blocks network access in the client. It proves actual loading and registration; it does not claim a Pi vendor round trip. Missing package configuration skips the ordinary suite and is not acceptance evidence. Keep fixed clients and artifacts outside product dependencies. The OpenCode check above separately owns streamed text/tool continuation.
