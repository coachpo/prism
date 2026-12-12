# Endpoint lifecycles

- Keep list state separate from save, delete, orphan cleanup, duplication and attachment lifecycles.
- Fence batch summaries and lazy detail together; replace the service summary atomically on detail success.
- On stale evidence disable reference filters and ordering, visibly restore `all` without clearing search, and restart mismatched cursors at page one.
- Require fresh zero references before deletion; replace stale eligibility with [server blockers](../../../../docs/management-api/endpoints.md) on conflict.
- Save before verifying the returned revision; report a failed or stale probe separately from save success.
- Start key fields empty and use returned key timestamps and fingerprint, not edit time, for rotation evidence.
- Separate the table shell, rows and reference disclosure from the retained dialogs under `../../pages/endpoints/`.
