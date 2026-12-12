# Get Request Log Detail

Supply a positive decimal int64 string to [detail](../../backend/internal/httpapi/management/stats/request_log_handlers.go). Malformed IDs return 400; absent, out-of-scope or expired records return 404. A purge can make evidence temporarily unavailable (503).

Use [typed failure evidence](../../backend/internal/domain/stats/request_logs_detail.go), not message text, to classify a row. A normal success has no failure. Prefer the request error detail, falling back only when absent to the separate stream detail with its own redaction and truncation flags. Keep known source, stage and code even if legacy text is missing.

Use the current template only for comparison; a deleted or inaccessible template cannot replace historical evidence. Legacy untrusted raw values are diagnostic only. Canonical cost remains null.

Apply [disjoint token and cost semantics](../statistics.md#token-usage-and-cost) to the selected card's snapshots. Distinguish kind, selection state, card role and tier or schedule evidence. Explicit zero means free. A planned primary target need not be the actual attempt exit.

Keep requested and resolved model, ingress and upstream operation and path, and stored provider identity separate. Read historical translation evidence as recorded; current native attempts do not change the response model.

Treat [stream outcomes](../../backend/internal/domain/stats/classifier.go) separately from HTTP status. Stream diagnostics are scrubbed evidence, not captured provider content.

The [Requests overview](../../frontend/docs/requests.md) must not load linked audit bodies implicitly.
