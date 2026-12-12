# Requests Investigation

- Use server-owned chains and the [full server-filtered cohort](../../../docs/requests.md#data-and-api-requirements) for CSV, never visible rows.
- Render upstream, gateway and legacy status according to `row_kind`; never coalesce across scopes. Preserve distinct entry, attempt, final and upstream identities and use trusted winner cost once.
- Keep audit bodies out of the overview and require explicit inspection or comparison; skip linked calls when disabled and distinguish metadata-only from missing bodies.
- Keep sheet copy within its focus scope with the shared clipboard container seam; a copy failure does not authorize a download.
