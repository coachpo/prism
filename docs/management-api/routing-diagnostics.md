# Static Routing Diagnostics

[Static analysis](../../backend/internal/domain/modelrouting/diagnostics.go) asks whether configuration could serve an operation. It neither probes upstreams nor consults live bans, retry, capacity or rotation state.

Model and Terminal Targets share one ordered list. A `single` strategy truncates that **whole** list, not each type separately. The model list summary and full analysis must agree.

Differentiate disabled or incompatible rows, strategy truncation and missing eligible leaves from structural errors. Reads must diagnose cycles and depth overflow even when writes normally prevent them.

Only Terminal Targets declare coverage. An empty Model Target matrix means follow its subtree, not zero coverage. The matrix is not applicable outside OpenAI.

See the [contract assertions](../../backend/tests/contract/routing_diagnostics_contract_test.go) for fields.

[Setup witnesses](../../backend/internal/domain/modelrouting/route_witness.go) use model-bound [runtime operations](../../backend/internal/httpapi/runtime/operations.go). Keep enabled non-entries available for traversal, never as setup roots. Preserve the actual endpoint, target, coverage and schedule qualifier. Reject non-positive identities and cross-family paths. Refresh both diagnostics and server-owned counts after mutations.
