# Model Metrics (Batch)

Each [model result](../../backend/internal/domain/stats/model_metrics.go) separates ingress, final execution and route attempts. The [batch request](../../backend/internal/httpapi/management/stats/usage_aggregate_handlers.go) uses `summary_window_hours` (default 24) for request counts, rates and latency. Missing rate or latency measurements stay null. Read `coverage.quality` for the relevant usage and log coverage.

`spending_preset` selects the independent usage-event window for `samples.cost_sample_count` and `samples.cost_missing_count`: `today` or `24h`, `last_7_days` or `7d`, `last_30_days` or `30d` (default), or `all` for retained history. There are no custom bounds. See `coverage.spending.usage_request_events` for effective bounds. A trusted zero counts as a sample; route attempts have `cost_basis=none` and both cost counts are zero.
