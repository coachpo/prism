# Statistics Handler Guidance

- Resolve attempts, chains and CSV over one owner-backed range, preserving empty evidence and the earliest retained bound for `all`.
- Preserve legacy unknowns and dirty coverage gaps; append-only coverage changes must not revoke a sealed context.
- Bind [query contexts](../../../../../docs/observability-api/query-context.md) to their scope and frozen domains without fragment overrides.
- Reject malformed selectors instead of silently defaulting; distinguish unsigned triage from signed Observe filters on list and export.
- Return scope, coverage, samples and gaps with measured output rates, never rates inferred from TTFT.
- Reuse dashboard snapshots only for matching windows, with bounded recent activity separate and invalidation via management side effects.

Keep parsers local and predicates in the domain; verify [scope](../../../../tests/contract/three_scope_stats_contract_test.go), [context](../../../../tests/contract/observe_query_context_test.go) and [CSV](../../../../tests/contract/request_logs_export_contract_test.go) through contract tests, [fences and append handoff](../../../../tests/integration/management_audit_stats_phase7_test.go) through integration.
