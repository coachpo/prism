# Backend Test Boundaries

Test an observable contract at one layer. Use runner discovery, shared package `TestMain` and the existing disposable database/server builders; do not build binaries or create containers inside individual tests.

| Owner | Scope |
| --- | --- |
| `contract/` | One management HTTP/persistence boundary; reuse authenticated harness helpers. Do not duplicate the route artifact test in this suite. |
| `integration/` | Bootstrap, migrations, launcher/container, retention and cross-service lifecycles. Use the checked-in migration runner and normalized schema fixture, not test-local schema rewrites. Keep restart-only and parse-only settings, single-image UID/GID and bootstrap path guards. The direct-entry SQL test verifies only disposable fixtures. |
| `runtime/` | HTTP operation matrix, rejection isolation, hook residency, persisted operation names, execution and telemetry. Package-local tests own pure provider, planner, pricing and clock logic; runtime tests verify persisted card role and selection state independently. Use the existing upstream coordination and request-log harnesses. |
| `priority/` | Include for changes to database/admission isolation, cache invalidation, scheduler, durable outboxes and after-commit behavior. |

Direct-entry changes cover omission/null/boolean rules, recursive reachability versus ingress rejection, witness/setup roots, model list/export/self-test selectors, cache transitions and retained-row preservation at their owning boundaries. Keep wrong-method, unsupported and non-entry rejection free of transport and durable side effects. Run the narrowest [affected backend check](../CONTRIBUTING.md#engineering-router).
