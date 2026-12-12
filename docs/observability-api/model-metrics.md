# Model Metrics (Batch)

Use the [batch request](../../backend/internal/httpapi/management/stats/usage_aggregate_handlers.go) to choose quality and spending periods independently. Each [model result](../../backend/internal/domain/stats/model_metrics.go) separates ingress, final execution and route attempts. Check quality against usage and log coverage, spending against usage. A missing sample stays null. Do not add ingress and final cost or assign any cost to the attempt block.
