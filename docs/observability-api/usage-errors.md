# Usage errors

Use the [signed scope](query-context.md) and [outcome classifier](../../backend/internal/domain/stats/classifier.go). Distinguish HTTP, stream, transport and disconnect evidence. Attempt analysis uses actual upstream rows. Rankings and Other use the full denominator.

An HTTP 200 followed by expiry of Prism's stream deadline is a stream failure with `gateway_timeout` and `gateway_stream_deadline_exceeded`, not a client disconnect or an upstream HTTP error. If there is no trusted terminal usage, the interruption does not establish a zero cost.

Reopen [Requests](request-logs.md) in attempts view with the returned request context and filter conjunction, including upstream row type for attempt links. Do not construct an Other cohort from the visible subset.

For signed ingress replay, `proxy_api_key_id` selects the usage event's key snapshot. Both the list and CSV return the matching ingress's retained attempts without replacing their own key evidence. Ordinary attempt browsing filters the key stored on each request row.

Attempts and [CSV](request-export.md) use the signed request window for retained rows and the separate usage window for final selectors. In final-execution scope, both named and Other filters require a resolved model and a final attempt on the usage event; earlier attempts of a qualifying ingress remain visible. A signed `all` window can be empty or exceed the custom browse limit. The export range cap still applies.

The [timeline](../../backend/internal/domain/stats/observe_errors.go) uses the reported interval from the window start, widening buckets rather than discarding recent data.
