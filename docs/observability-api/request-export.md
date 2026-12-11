# Full Filtered CSV Export

[Back to observability api](../observability-api.md)

```
GET /api/stats/requests/export
```

Server-side full filtered CSV export ([Requests requirements](../../frontend/docs/requests.md#data-and-api-requirements)). It reuses the non-pagination attempt/chain filter projection, including requested/attempt/final identities, API family, row kind, status/error, pricing, signed `query_context`, and final selectors. `view=attempts` exports the flat attempt cohort; `view=ingress_chains` exports all retained rows of the server-selected chain cohort, including finalized pricing/cost-segment and row-filter semantics. Signed final selectors retain their frozen request-domain bounds, while ordinary triage remains tokenless. The export:

The CSV places `upstream_model_id` immediately after
`attempt_target_model_id`; the cell is the immutable attempt snapshot or empty
for rows without evidence. It is subject to the same formula-injection
protection as every other exported text cell.

- Reads rows and counts in one `READ ONLY REPEATABLE READ` snapshot (with the exact-ingress range exemption); concurrent inserts cannot change the exported row count.
- Rejects more than 100,000 rows or a requested range wider than 31 days (unless exact ingress is supplied) with a typed error before any file bytes; exactly 31 days is reachable even though ordinary custom browsing remains capped at 30.
- Neutralizes formula injection by prefixing cells that start with `=`, `+`, `-`, or `@` with a single quote.
- Spools to a 0600 temp file (128 MiB cap), computes a SHA-256 digest, then streams with `Content-Type: text/csv`, `Cache-Control: private, no-store`, and `Digest: sha-256=...`. Any spool/digest failure returns a typed rejection, never a partial success file.
- Rejects every attempts/chain/row pagination key before opening the export snapshot.
