# Requests Investigation

- Read the [Requests contract](../../../docs/requests.md) before changing browser URL, cohort, payload or deep-link behavior. Ingress chains are server-owned; production CSV uses the full server-filtered cohort, never visible rows.
- Render upstream, gateway and legacy status according to `row_kind`; never coalesce across scopes. Preserve distinct entry, attempt, final and upstream identities and use trusted winner cost once.
- Keep overview reads and audit payload reads separate. Disabled capture makes no linked-audit call; metadata-only is not missing-body capture. Use the dedicated audit page for explicit inspection.
- Keep sheet copy within its focus scope with the shared clipboard container seam; a copy failure does not authorize a download.
