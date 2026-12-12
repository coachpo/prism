# Operating Prism

> **读取时机**：更改启动引导、打包、实例配置、数据恢复或运维 SQL 之前。
>
> **适用路径**：`start.sh`、`release.sh`、`Dockerfile`、`docker-compose.yml`、`docker/**`、`scripts/operations/**`

Use the [README quick start](../README.md#quick-start) for first startup. [Deployed instances](#deployed-instances) contains dated deployment observations. The [data policy](../CONTRIBUTING.md#retained-data-and-compatibility-policy) governs retained PostgreSQL and bootstrap state.

## Local Tooling and Build Workflow

Use [the root launcher](../start.sh) for development. Shell variables override the root `.env`. A relative `PRISM_CONFIG_PATH` starts at the repository root; a leading `~/` starts at the current user's home directory. The launcher validates the selected bootstrap file before reclaiming ports and follows its backend port.

The local PostgreSQL port check and bootstrap seed use the same settings as Compose: `PRISM_DATABASE_PORT` (default `15432`), `POSTGRES_USER`, `POSTGRES_PASSWORD`, and `POSTGRES_DB` (each defaults to `prism`). Pick a database port distinct from the backend port and, in full mode, Vite's port. Supply literal values; the launcher encodes UTF-8 bytes in the localhost URI and uses the `dbname` query parameter for a database name starting with `/`. It captures startup diagnostics privately rather than printing the database URL.

The launcher does not rewrite an existing database URL or change the credentials in an initialized PostgreSQL volume. If they differ, restore the matching settings or choose a separate local Compose project (`PRISM_DATABASE_COMPOSE_PROJECT`) and bootstrap path.

Full mode uses `pnpm` when available, otherwise `corepack pnpm` from the directory containing the [package manager pin](../frontend/package.json). It installs missing dependencies with the frozen lockfile and routes browser calls, including health, through the same-origin Vite proxy on `5173`. Headless mode needs neither command.

The [Dockerfile](../Dockerfile) packages one app image; [Compose](../docker-compose.yml) runs PostgreSQL separately. Keep the bootstrap directory writable by UID/GID `1000:1000` and private. If you change the bootstrap `server.port`, set Nginx's `PRISM_BACKEND_UPSTREAM_PORT` to match before starting the container; Nginx does not read the bootstrap file. Nginx passes the browser's `Host` header, port included, to the backend so dashboard writes pass the management same-origin check; a reverse proxy in front of the container must forward the original `Host` unchanged, or the dashboard origin must be added to `http.corsAllowedOrigins`. Nginx allows up to 24 hours between upstream reads on `/v1` and `/v1beta`, so long provider calls are not cut off; other proxied routes keep a 360-second read timeout. Stopping the container stops Nginx gracefully, so requests already in flight are not dropped at once and can finish while the backend drains them during its bounded shutdown. [Release conventions](../CONTRIBUTING.md#releases) cover the image name and tag behavior. Untagged image cleanup relies on the current single-platform manifest without provenance or SBOM manifests.

## Startup Config File

The plaintext file selected by `PRISM_CONFIG_PATH` is the authoritative startup configuration after seeding. `DATABASE_URL` supplies the initial seed only. See the [v1 document](../backend/internal/platform/config/bootstrap_document.go), [seed defaults](../backend/internal/platform/config/bootstrap_seed.go), and [legacy validation](../backend/internal/platform/config/bootstrap_legacy_format.go) for the shape. Management never edits the bootstrap file; external edits require an explicit process restart.

Unknown fields and retired encrypted bootstrap shapes fail startup; `runtime.transport` receives a specific migration error. Startup only auto-reseeds a stale file rejected because of the retired `docsEnabled` field; this is **a file replacement**, not an in-place field deletion. For retained installations, inspect and correct stale configuration before starting and keep the verified original with the matching database backup. Legacy mail, exporter telemetry, state transfer and other accepted legacy options are parse-only; they do not reactivate retired services. The v1 encryption key is preserve-only, and safe bootstrap snapshots never return secret values.

## Configuration Persistence

PostgreSQL owns models, endpoints, policies, operator settings and retained history. Checked-in migrations run at startup. The independent bootstrap file owns process settings and must accompany the database backup.

## Deployment Inspection

Run `docker compose ps` from the directory and Compose project used to start the instance. Check both `prism` and `postgres`, then request `/health` through the actual published app port (default `8080`). The app response reports liveness and completed startup. Check PostgreSQL separately through its Compose health check. The app health response does not exercise a provider or run a new database query. Check startup logs with `docker compose logs --tail 100 prism` when the service is unhealthy or a schema or config gate fails.

Record the actual app image identity and the latest applied entry in `prism_schema_migrations` when comparing a target instance with its expected version. Keep credentials and plaintext bootstrap files out of diagnostic output. Start with the [priority and routing diagnosis](#diagnose-routing-and-observability) for routing availability, management overload, scheduler lag, or gaps in retained history.

## Deployed Instances

Historical observations carried forward from the prior deployment record; the live state is not verified by this repository. Both instances were reported deployed and verified on 2026-09-25 at 00:57 UTC through the `capy` SSH adapter, selected Docker/Compose fields, PostgreSQL metadata, and the health, Requests, `/v1/models`, and loadbalance strategy list and preview APIs:

| Instance | Dashboard | App / PostgreSQL health | App version | Latest migration |
| --- | --- | --- | --- | --- |
| `prism-a` | [Observe A](http://192.168.1.222:8087/observe?tab=overview&metric=requests&scope=ingress&group_by=none&interval=auto) | healthy / healthy | 1.1.21 | `000035_request_scoped_reroute` |
| `prism-b` | [Observe B](http://192.168.1.222:8088/observe?tab=overview&metric=requests&scope=ingress&group_by=none&interval=auto) | healthy / healthy | 1.1.21 | `000035_request_scoped_reroute` |

Both run PostgreSQL 16.15 and the same app image, `ghcr.io/coachpo/prism:v1.1.21@sha256:5a33dc570a0aad6b5b8711b5bf83fdd29de15159c3f2762c9be01a0114c7c6c8`, pinned in each instance's Compose env file, with independent databases and bind-mounted plaintext bootstrap files. Only the app containers were recreated; PostgreSQL kept running. Both app restart counters were zero at observation. Quiesced PostgreSQL and matching bootstrap backups were verified before each update; schema history, entity counts, and config hashes were preserved. Each instance passed a 300-second observation with 30 samples. No real-provider smoke was performed. Migration `000035_request_scoped_reroute` was applied by v1.1.18, deployed earlier that day and superseded by v1.1.20 and then v1.1.21; each upgrade kept the preceding schema history as a prefix. Tags `v1.1.16` and `v1.1.19` have no published image and were never deployed.

The repository supports the root Compose app-plus-PostgreSQL bundle, the single app image with an external PostgreSQL, and the local `start.sh` launcher. The [README](../README.md#quick-start) owns ordinary startup; [Local Tooling and Build Workflow](#local-tooling-and-build-workflow) owns the packaging model.

## Back Up, Upgrade, and Recover

Back up the database with `pg_dump` and copy the matching plaintext `config.json` from the selected `PRISM_CONFIG_PATH`. For retained instances, quiesce Prism while leaving PostgreSQL available so the pair represents the same state. Keep the config and dump private. Verify the backup by restoring the database to a disposable PostgreSQL instance and checking it with the matching bootstrap configuration, using an isolated database URL for the rehearsal. Keep the original config copy with the dump.

Use the [release and image convention](../CONTRIBUTING.md#releases) to identify the versioned image. The [changelog](../CHANGELOG.md) records tags, including versions known to have no app image. For an existing instance, record the exact current image before replacing it, retain its volumes, and compare the expected migration sequence against the instance's state and the [startup migration boundaries](data-model.md#startup-migrations-and-retained-state). Check app and database health, migration history, and the affected behavior after replacement. The `000023_pricing_template_kind_cards` migration refuses retained legacy pricing or currency-migration rows. See the [retained-data policy](../CONTRIBUTING.md#retained-data-and-compatibility-policy) before any rebuild.

An older image may reject a newer database schema. For recovery across an incompatible upgrade, rehearse the previous image against the verified backup pair before switching the instance back. The repository's current Compose and release helpers do not provide an automated backup, restore, or rollout command.

## Direct-Request Entry Reclassification

This tracked operator bundle is the one-off Default-profile data change that
follows the generic `000032_model_direct_request_enabled.sql` migration. It is
shipped for explicit operator use but is never invoked by startup. The release
migration intentionally keeps every retained model directly requestable; this
runbook applies the operator-approved 12/4 classification without turning the
instance IDs into a generic migration rule.

The executable companion is
`scripts/operations/direct-request-entry-reclassification.sql`. It defaults to a
read-only, serializable preview. Apply mode is impossible unless the operator
supplies the exact apply, verified-backup, quiesce, and database-name tokens.
The runbook does not establish whether either mode has been executed on an instance; use retained execution evidence for that fact.

The runbook is bound to the reviewed SQL payload:

```text
SQL SHA-256: d4afecb631dc70fa974d96cf0a877958ee3187c64675092260c6729b0fd396d0
```

The canonical disposable acceptance test is
`backend/tests/integration/direct_request_entry_reclassification_plan_test.go`.
It requires this runbook, the SQL, and the Go test to be visible to
`git ls-files`, verifies the SQL hash above, and requires `CONTRIBUTING.md` to
describe the bundle as shipped rather than ignored or unshipped.

### Accepted identity set

Direct entries (exact and case-sensitive):

```text
codex/codex-auto-review
codex/gpt-5.6-terra
deepseek-v4-flash
deepseek-v4-pro
glm-5.3-flash
codex/gpt-image-2
codex/gpt-5.4-mini
codex/gpt-5.5
codex/gpt-5.6-luna
gpt-5.6-luna
muse-spark-1.2-contributor
qwen3.8-flash
```

The approved spelling map is recorded as non-entry identity → direct entry
identity:

```text
DeepSeek-V4-Flash              → deepseek-v4-flash
deepseek/deepseek-v4-flash-0731 → deepseek-v4-flash
deepseek/deepseek-v4-pro        → deepseek-v4-pro
z-ai/glm-5.3-flash              → glm-5.3-flash
```

Model Target edges use the entry/parent as `source_model_config_id` and the
non-entry spelling as `target_model_config_id`:

```text
deepseek-v4-flash --Model Target--> DeepSeek-V4-Flash
deepseek-v4-flash --Model Target--> deepseek/deepseek-v4-flash-0731
deepseek-v4-pro --Model Target--> deepseek/deepseek-v4-pro
glm-5.3-flash --Model Target--> z-ai/glm-5.3-flash
```

The four right-hand IDs become `direct_request_enabled=false`. Existing edges
are retained byte-for-byte, including ID, position, and enabled state. A
missing edge is appended enabled at the end of its parent’s mixed target list,
with the two Flash children using the order shown above. No model or connection
`is_enabled`, Terminal Target, connection ownership, upstream identity, log,
usage event, pricing row, or directory binding is changed.

### Reclassification safety boundary

Apply requires all of the following:

1. Deploy the schema/code upgrade and confirm migration 000032 succeeded.
2. Create and validate a current Prism PostgreSQL plus plaintext-config backup.
3. Stop the Prism application while leaving PostgreSQL available. Keep it
   stopped for the whole transaction; do not permit concurrent management
   writes.
4. Resolve the exact target database name and use an operator connection with
   access only to that database.
5. Save preview output and compare it with the approved 16 IDs and four edges.

The SQL takes stable row locks in apply mode and validates every condition
before its first persistent write: the exact 16-row set, Default profile,
000032 schema and migration-history stamp, parent/child family and both OpenAI
dimensions, edge uniqueness and enabled state, dense affected-parent positions,
prospective acyclicity, and the three enabled Flash logical/upstream identities.
Any mismatch aborts the serializable transaction with zero persistent writes.

The application’s HTTP middleware is normally the sole generation writer.
Because this is a quiesced offline batch, the SQL performs the equivalent four
planning-generation bumps and one route-witness-generation bump in the same
transaction, but only when at least one model bit or edge actually changes.
Restarting Prism after commit discards every old in-memory snapshot. A true
second run changes neither business rows nor generations.

### Reclassification preview

With Prism still running, preview is read-only and requires no confirmation
tokens:

```bash
psql "$DATABASE_URL" \
  -v ON_ERROR_STOP=1 \
  -f scripts/operations/direct-request-entry-reclassification.sql
```

The preview rolls back. It prints all 16 current/desired entry bits, all four
correct parent-to-child edges with existing ID/position/state or `will_append`,
and the exact Flash Terminal Target identities. Stop on any SQL exception or
unexpected row.

### Reclassification apply

After the backup is verified and Prism is stopped, substitute the exact
database name shown by `SELECT current_database()`:

```bash
psql "$DATABASE_URL" \
  -v ON_ERROR_STOP=1 \
  -v apply_token=APPLY_DIRECT_ENTRY_RECLASSIFICATION_V1 \
  -v backup_token=BACKUP_VERIFIED \
  -v quiesce_token=PRISM_STOPPED \
  -v expected_database=prism \
  -f scripts/operations/direct-request-entry-reclassification.sql
```

The transaction updates only mismatched qualification bits and inserts only
missing approved edges. It then proves `is_enabled` and every pre-existing
target row stayed unchanged, proves the exact qualification/edge postcondition,
bumps generations if and only if business rows changed, and commits. The final
summary is instance-dependent: it reports one `model_qualification` row for
each bit that actually changes and one `model_target_append` row for each
missing edge. Use the preview for the target instance to establish which of the four edges already exist.

### Reclassification post-commit verification

1. Run the preview again before restart. Every `will_update` and `will_append`
   value must be false; apply mode would report no change rows and would not
   advance generations.
2. Restart Prism only after that no-op preview passes.
3. Read `/api/models`: the direct set must be exactly the 12 IDs above and the
   other four rows false; compare all model `is_enabled` values with the saved
   preview.
4. Read `/v1/models` and Pi export source: neither may include the four
   non-entry IDs.
5. Read model/setup readiness: only direct roots count, while the parent model
   diagnostics still traverse each non-entry child.
6. Confirm `deepseek-v4-flash` retains its own Terminal Target plus the two
   Model Targets and that the three exact upstream identities remain
   `deepseek-v4-flash`, `DeepSeek-V4-Flash`, and
   `deepseek/deepseek-v4-flash-0731`.
7. Do not send a real provider request merely to validate this migration.

Save preview/apply/no-op output and before/after inventory checks under
the task's `.agent-work/<task-slug>/evidence/` directory. If any postcondition fails, leave Prism stopped and use
the verified backup/restore procedure; do not improvise another SQL repair.

### Disposable acceptance runner

The canonical Go test executes these exact SQL bytes through `psql` against the
integration suite's shared disposable PostgreSQL and real migrated template. It
uses `psql` inside the harness container by default, falling back to the host
client only for an explicitly external harness without a container name. It
never reads the home-LAN database or opens port 8088. Its 19 table-driven
scenarios verify source binding plus preview, existing-edge and missing-edge
success, a true second-apply no-op, and every precondition, inventory,
compatibility, edge-state, position, cycle, and DeepSeek-identity failure with
byte-equivalent business and generation snapshots:

```bash
cd backend
go test -timeout 30m ./tests/integration \
  -run '^TestDirectRequestEntryReclassificationPlan$' -count=1
```

Retain acceptance output under the task's `.agent-work/<task-slug>/evidence/` directory when an execution record is needed. This Go test is acceptance support, not a production migration command.

## Client Configuration Export Quick Guide

Open **模型与服务 → 模型 → 导出客户端配置**. Pi remains the default; choose **OpenCode** for OpenCode **1.18.27**. Enter the Prism gateway origin and a provider key (`prism`, or `prism-` followed by a lowercase letter or digit and then lowercase letters, digits, `_` or `-`). Select the eligible text entries and inspect **查看资料与来源** before generating `opencode-prism.json`.

OpenCode requires valid positive context and output limits. Missing or invalid limits block that model; open **补全此模型的资料** in that row to bind or correct its saved values, then return to export after the source refreshes. Enter only limits supported by reliable model facts. Export never fetches a catalog or borrows Pi metadata. Prices are included only when every reachable target has the same complete standard USD price per million tokens and the reasoning rate equals the output rate. Tiered, peak/valley, missing or conflicting prices omit the whole cost group; OpenCode's possible zero estimate does not mean the model is free.

**不嵌入密钥** writes `env: ["PRISM_API_KEY"]` and omits `apiKey`. With OpenCode **1.18.27** on `PATH`, run from the project directory whose OpenCode configuration you want to load. Replace the key placeholder when Prism requires a proxy key, and use the absolute path to the downloaded file.

```bash
export PRISM_API_KEY='replace-with-your-prism-proxy-key'
OPENCODE_CONFIG=/absolute/path/opencode-prism.json opencode
```

Alternatively, enter a final key in the export dialog; the downloaded file then carries it explicitly. In OpenCode select `prism/<complete Prism model ID>` (for example `prism/codex/gpt-x` when that exact entry exists). A custom provider key replaces only the initial `prism` segment. Chat Completions, Responses (including `dual_native`), Anthropic Messages and Gemini use model-specific SDKs and URLs inside the same provider.

To merge into an existing `opencode.json`, choose **复制 provider 合并片段** and paste the fragment into the singular `provider` object, preserving other provider keys. Pi's corresponding fragment belongs under plural `providers`. In Pi, repair an unready row's binding first, then explicitly select it once backend readiness is confirmed. `OPENCODE_CONFIG` participates in OpenCode's normal configuration merge; it does not isolate existing user/project settings. Use a distinct provider key and check that existing settings do not override its models, credentials or URLs. Prism never edits client files or sets a default model automatically.

The [OpenCode format example](../backend/internal/domain/modelexport/testdata/opencode_prism.golden.json) contains synthetic model metadata and no real key. Generate from your own Prism models for use. Gemini IDs that cannot survive its URL path grammar are explicitly unavailable for export; complete IDs containing `/` are retained for the body-based OpenAI and Anthropic protocols. Client inference defaults are not authored reasoning adaptations: custom variants, SDK options and interleaved reasoning are outside this export.

## Everyday Investigation and Maintenance

In model detail, open **检查当前可用连接 → 检查连接** to inspect current published paths and exclusion reasons. The sample does not send a request and does not promise the next target. In **请求记录**, choose ingress duration or cost ordering, open the complete chain, and select two requests for metadata and explicitly loaded capture comparison. Cost groups remain separate; absent usage or price is never treated as free.

The Models page offers bounded batch limit overrides, strategy assignment and target price-template assignment. Select objects, review every difference, explicitly confirm manual replacements, and apply. A conflict requires a new preview and leaves the whole batch unchanged.

Save client export combinations or request views by name and use their JSON file import/export to move to another browser. Reconcile stale or instance-specific references before restoring. These files exclude credentials and request bodies; if browser storage fails, download the file to retain the preference.

On a phone, start with the request summary and enter the full investigation. Observe's **近期活动** lists retained finalized ingress requests. Automatic refresh is off by default; choose 30 or 60 seconds when needed. Background tabs pause, outstanding reads prevent overlapping refreshes, and each fragment shows its own sampling time and stale state.

## Diagnose Routing and Observability

Open **连接状态** at `/observe/routing-health`. Its Current State shows the live process. The Events timeline uses its own retained time window and reports coverage gaps. Use [priority enforcement and failure modes](priority-enforcement.md) to interpret admission responses, lane pressure, worker lag, durable telemetry, best-effort feedback, and cache-generation failures. The [backend regression commands](../backend/CONTRIBUTING.md#tests-and-build) include the priority suites for local validation.

## Retained History Maintenance

Prism drops wholly expired UTC partitions. Only the cutoff-overlapping child receives bounded row deletes and follow-up vacuum. The following inspection is read-only. For retained instances, authorization and a verified backup are required before manual destructive maintenance; preview the applicable retention operation first.

Operators can inspect managed root, child, and TOAST relation sizes with a read-only catalog query. Partitioned roots normally have `reltoastrelid = 0`; physical child partitions can own TOAST relations through `pg_class.reltoastrelid`.

```sql
WITH managed_roots(root_name) AS (
  VALUES
    ('request_logs'),
    ('audit_logs'),
    ('usage_request_events'),
    ('loadbalance_events')
)
SELECT
  parent.relname AS root_relation,
  parent.reltoastrelid::int8 AS root_reltoastrelid,
  pg_total_relation_size(parent.oid) AS root_total_bytes,
  pg_relation_size(parent.oid) AS root_main_bytes,
  child.relname AS child_partition,
  pg_get_expr(child.relpartbound, child.oid) AS child_partition_bound,
  child.reltoastrelid::int8 AS child_reltoastrelid,
  pg_total_relation_size(child.oid) AS child_total_bytes,
  pg_relation_size(child.oid) AS child_main_bytes,
  toast_ns.nspname AS toast_schema,
  toast.relname AS toast_relation,
  COALESCE(pg_total_relation_size(toast.oid), 0) AS toast_total_bytes,
  COALESCE(pg_relation_size(toast.oid), 0) AS toast_main_bytes
FROM managed_roots
JOIN pg_class parent ON parent.relname = managed_roots.root_name
JOIN pg_namespace parent_ns ON parent_ns.oid = parent.relnamespace
JOIN pg_inherits inheritance ON inheritance.inhparent = parent.oid
JOIN pg_class child ON child.oid = inheritance.inhrelid
JOIN pg_namespace child_ns ON child_ns.oid = child.relnamespace
LEFT JOIN pg_class toast ON toast.oid = child.reltoastrelid
LEFT JOIN pg_namespace toast_ns ON toast_ns.oid = toast.relnamespace
WHERE parent_ns.nspname = 'public'
  AND child_ns.nspname = 'public'
ORDER BY parent.relname, child.relname;
```

If an operator performs manual bounded deletes against the cutoff-overlapping boundary child, the standard follow-up is the same child-only vacuum Prism uses automatically. Replace the child name with the actual boundary partition and do not run this against the partitioned root or already expired children.

```sql
VACUUM (ANALYZE, PROCESS_TOAST TRUE) public.request_logs_pYYYYMMDD;
```

Routine retention does not run parent-root bulk deletes. Operator-only shrink tools such as `VACUUM FULL`, `CLUSTER`, and `pg_repack` are manual or emergency database actions. They are not automatic retention steps, and `pg_repack` is not installed in the default local `postgres:16-alpine` image.
