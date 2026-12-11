# Static Routing Diagnostics

[Back to management api](../management-api.md)

```
GET /api/models/{model_config_id}/routing-diagnostics
```

A read-only static analysis of the authored routing graph for one model. It is
pure: it never reads Ban Policy state, retry windows, QPS or in-flight counters,
current-state or round-robin cursors, and it never contacts an upstream. What it
answers is "could this configuration route this operation at all", not "is this
upstream healthy right now".

The analyzer applies the model's strategy to the same single mixed peer sequence
the runtime uses — Model Target and Terminal Target rows share
`model_access_targets.position` and are numbered once across that list. A `single`
strategy therefore truncates that one list, not each target type, and a row the
strategy does not reach reports `truncated_by_single` regardless of which kind of
target it is. The models list embeds a compact `routing_summary` from the same
analyzer, whose `single_truncated_access_target_ids` names the rows the strategy
drops.

Per-target dispositions distinguish why a row cannot serve an operation:
`candidate`, `disabled`, `inactive`, `incompatible`, `no_eligible_leaf`,
`truncated_by_single`, `structural_error`, and — for a Model Target chain that
the analyzer refuses to walk — `cycle` and `depth_exceeded`. The Model Target
walk is bounded and never revisits a model on the current path, because the
analyzer runs on whatever the database holds rather than only on graphs that
passed write-time validation.

Coverage is a separate axis and exists only for Terminal Target rows: a Model
Target declares no capability of its own, so its `coverage` is empty and its
effective capability is whatever its subtree resolves to. Non-OpenAI families
carry no capability matrix and report `not_applicable`.

The field set is fixed by `backend/tests/contract/routing_diagnostics_contract_test.go`
under CI; this section describes intent rather than restating the payload.

Setup/readiness route witnesses use the model-bound projection of the runtime
operation registry as their sole operation catalog. OpenAI, Anthropic, and
Gemini therefore share one family-aware graph traversal without copying route
names into the domain. The graph retains every enabled model node so recursive
Model Targets remain diagnosable, but profile/setup roots, the representative
witness, and selected witness resolution are filtered to
`direct_request_enabled=true`. A witness carries the Terminal Target id, its
actual Endpoint id, lowercase `full|partial|none` coverage, and the optional
routing-schedule qualifier. Non-positive identities and cross-family chains
fail closed. The frontend preserves this projection and the list's
authoritative `routing_summary`; model or target mutations refresh both
diagnostics and the server-computed list/count projection.
