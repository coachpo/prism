# Runtime HTTP Guidance

Share one executor and put protocol differences in operation hooks and provider adapters; expose a read-only route-witness projection to management.

- Reject registry misses and wrong methods before body reads, Terminal Target admission, transport or durable handoff; keep model discovery local.
- Use published direct entries for exact client lookup and all enabled models for recursion.
- Order the [mixed sequence](../../../../docs/load-balancing.md#unified-model-access-routing) once, keeping child attempts contiguous and rotation identity sensitive to enabled set and order.
- Check native text operation and exact mode separately from image support; never translate Chat and Responses.
- Select the Gemini route once before reading the body. Use the ingress time for planning, scheduling and pricing; use live time for admission and ban rechecks.
- Apply `DecideAt` after ban filtering; reserve [schedule-only errors](../../../../docs/runtime-api.md#routing-failures) for deduplicated exclusive evidence.
- Exclude orphans and reject blank upstream identity on active owner-backed targets; retain the last good snapshot and rewrite only provider-facing identity.
- For configured [overlays](../../../../docs/runtime-routing.md#custom-request-parameter-overlay), require replayable bodies and validate after native rewrite; derive evidence per final body.
- Preserve separate image and count hooks, redact image bodies before persistence and use bounded `safediag` failure evidence.
- Persist one measured-delivery verdict on the final attempt and usage event without estimating missing samples.
- Preserve price-card and frozen schedule evidence; missing prices and unresolved schedules are gaps, not poison.
- Preserve idempotent outbox metadata/artifact identity and joint acknowledgement across [handoffs](../../../../docs/priority-enforcement.md#runtime-handoffs); coordinate partition ownership with platform retention.
