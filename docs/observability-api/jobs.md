# Management Job Status and Cancel

[Back to observability api](../observability-api.md)

```
GET /api/management/jobs
GET /api/management/jobs/{job_id}
POST /api/management/jobs/{job_id}/cancel
```

`GET /api/management/jobs?scope=global&type=log_retention` is the canonical durable job-center list for instance-wide v2 retention work. It resolves only `profile_id = 0` log-retention jobs and returns bounded keyset pages; the Settings UI does not infer job truth from browser state or a `status_url`. The general management-job routes may still resolve profile-owned audit-delete history, but they do not broaden the global retention list:

```json
{
  "items": [
    {
      "id": "job_0123456789abcdef01234567",
      "type": "log_retention",
      "contract_version": 2,
      "job_scope": "global",
      "origin": "automatic",
      "dataset": "request_logs",
      "state": "queued",
      "requested_at": "2026-04-19T12:00:00Z",
      "started_at": null,
      "finished_at": null,
      "cutoff": "2025-01-01T00:00:00Z",
      "purge_to_time": null,
      "progress": {
        "stage": "waiting_for_protection",
        "visibility_state": "scheduled_cutoff_active",
        "purge_state": "not_started",
        "boundary_rows_deleted": "0",
        "boundary_batches_completed": "0"
      },
      "attempt_count": 0,
      "last_heartbeat_at": null,
      "error": null
    }
  ],
  "has_more": false,
  "next_cursor": null
}
```

`GET /api/management/jobs/{job_id}` and `POST /api/management/jobs/{job_id}/cancel` accept the same global scope/type witness for v2 retention jobs. Queued manual jobs can be cancelled; running manual purges return `409 purge_not_cancellable`; automatic jobs accept `cancel_requested`. A worker-side preflight mismatch terminalizes the job with `preflight_stale_before_execution` before acquiring the purge fence, so a new server preflight is required. Unknown or out-of-scope jobs return `404`.
