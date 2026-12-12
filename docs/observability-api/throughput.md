# Get Throughput Report

Use [scope-specific filters](../../backend/internal/httpapi/management/stats/usage_aggregate_handlers.go) for the requested, final or attempted model. A route-attempt window counts upstream launches, not incoming requests. Read coverage and samples with the rate.

[Minute buckets](../../backend/internal/domain/stats/throughput.go) include observed minutes. Average RPM uses the window duration. Current RPM refers to the latest populated bucket, not necessarily the current wall-clock minute.
