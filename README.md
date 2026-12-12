# Prism

> For a single operator on a trusted LAN. Check [product scope](CONTRIBUTING.md#product-scope), [deployed instances](docs/operations.md#deployed-instances) and the [retained-data policy](CONTRIBUTING.md#retained-data-and-compatibility-policy) before upgrading.

Prism routes native OpenAI, Anthropic and Gemini requests through one self-hosted gateway. The dashboard manages models and credentials and lets the operator investigate failed attempts, usage and known costs by request or currency segment.

## Client configuration export

Generate Pi or OpenCode configuration from **模型与服务 → 模型 → 导出客户端配置**. Pi discovery can fail even with HTTP 200; an existing compatible binding can still render. See [client setup and recovery](docs/operations.md#client-configuration-export-quick-guide).

## Quick start

### Docker Compose (recommended)

Use Docker with the Compose plugin. Run from the repository root after cloning.

```bash
git clone https://github.com/coachpo/prism.git
cd prism
docker compose up -d --build
```

Open <http://localhost:8080>. Compose builds the app image, runs PostgreSQL 16 next to it, and keeps both the database and the config file in named volumes. `docker compose down` preserves your data; `docker compose down -v` deletes it.

See [Compose](docker-compose.yml) for port overrides. Replace the development database password before non-local use.

### Single image

The [Dockerfile](Dockerfile) packages the Go backend, dashboard and Nginx. For first startup, export `DATABASE_URL` for a PostgreSQL service reachable from the container before running:

```bash
docker build -t prism .
docker run -p 8080:8080 \
  -v prism_config:/app/config \
  -e PRISM_CONFIG_PATH=/app/config/config.json \
  -e DATABASE_URL \
  prism
```

The [release workflow](.github/workflows/docker-images.yml) targets `ghcr.io/coachpo/prism` on `linux/arm64`. Keep `/app/config` persistent and writable by UID/GID `1000:1000`.

### Local development

Use Docker Compose, `lsof` or `fuser`, and the Go version in [go.mod](backend/go.mod). Full mode also requires [Node.js and the pinned pnpm version](frontend/package.json); without a `pnpm` command, the launcher uses `corepack pnpm` in `frontend/`. The launcher can stop its Compose project; choose a [disposable project](docs/operations.md#local-tooling-and-build-workflow) first.

```bash
./start.sh full      # backend + frontend dev server + PostgreSQL
./start.sh headless  # backend + PostgreSQL only
```

Run from the repository root. Full mode serves the dashboard on port `5173` with a same-origin Vite proxy. PostgreSQL defaults to `15432` and the backend to `8000`; an existing bootstrap can select another backend port.

## Configuration

Prism seeds a plaintext bootstrap file on first start, then takes startup settings from that file. Keep it with the database backup and restart Prism after editing it. Models, targets, pricing, proxy keys and other product settings live in PostgreSQL and are managed through the dashboard. See [startup configuration](docs/operations.md#startup-config-file) and [recovery](docs/operations.md#back-up-upgrade-and-recover).

## Source Units

- [Backend](backend/ARCHITECTURE.md)
- [Frontend](frontend/ARCHITECTURE.md)

## Documentation

- [Architecture](ARCHITECTURE.md) covers module boundaries, data flow, and the API and persistence references.
- [Contributing](CONTRIBUTING.md) covers development setup, validation, release commands, and product scope.
- [Changelog](CHANGELOG.md) records tagged versions and user-visible changes.
- [Operations](docs/operations.md) covers configuration, inspection, backup, upgrades, and recovery.
- [Catalog and client export](docs/catalog-and-export.md) distinguishes metadata bindings, pricing imports and client configuration.
- [Architecture decisions](docs/adr) record decisions with repository evidence.

## Security

Prism targets trusted local or LAN deployments. When auth is enabled it requires operator sessions for protected management requests and proxy keys for runtime requests. Target admission is not general abuse protection. Do not expose Prism directly to the public internet; use an authenticated reverse proxy for remote access.
