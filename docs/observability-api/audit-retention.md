# Audit Log Retention

Audit reads are profile-scoped. [Retention settings](retention-settings.md) and cleanup jobs are global. Job acceptance is not evidence that data has been deleted.

Audit rows retain weak request metadata in `request_log_id`, `request_log_created_at`, and `ingress_request_id`; retention does not clear those fields. `request_log_missing=true` requires both request-log link fields and reports that the `(profile_id, request_log_id, request_log_created_at)` tuple no longer resolves, so a request detail link can be unavailable after request-log retention expires before audit-log retention.
