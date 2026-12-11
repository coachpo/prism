# Sampled Route Explanation

[Back to management api](../management-api.md)

`GET /api/models/{model_config_id}/route-explanation?operation={native-operation-name}` is a Default-profile `M1`, `private, no-store` observation. The operation must be a model-bound entry in the runtime operation registry and match the requested model. The handler uses the already-published runtime snapshot without triggering a refresh. `generation` and `published_at` identify that process-local snapshot, not the latest database commit or route-witness generation.

The response carries `observed_at`, `sample_completed_at`, `model_config_id`, `operation`, `completeness` (`sampled` or `partial`), `boundary`, optional `planner_error`, `candidates` and `exclusions`. Candidates include `path`, owner `strategy`/`model_config_id`/`model_id`, `terminal_target_id`, nullable `planner_position`, `schedule`, `runtime_observed`, `reason`, and `capacity`. Exclusions retain the path, model identity, target type and reason. Missing hot-state observations do not become zero occupancy or known availability.

The runtime owner copies existing state under read locks and samples cursor values into an independent store. The actual recursive planner runs on that private copy; its normal cursor operations never touch the live store. Schedule and admission-rejection rules evaluate the sampled input, with no capacity reservation. Work is bounded to 256 expanded graph edges, depth 32 and 4,096 existing state rows/cursors; unavailable or over-budget reads fail visibly. Independent state fragments are not an atomic live snapshot, and no next-request target is guaranteed. No upstream request, live registration, round-robin advance, ban change or audit/request record is created by explanation.

---
