# Backend Test Boundaries

Use shared `TestMain` discovery and disposable builders under [test ownership](../../CONTRIBUTING.md#test-ownership).

| Owner | Scope |
| --- | --- |
| `contract/` | Exercise one management HTTP/persistence boundary via authenticated harnesses; keep artifact checks with platform HTTP. |
| `integration/` | Test bootstrap, migration guards and fixtures, launcher/image permissions and cross-service lifecycles against disposable data, never local schema substitutes. |
| `runtime/` | Exercise HTTP operations and rejection isolation, hook residency, persisted operation and independent pricing evidence with coordinated upstream and request-log harnesses. |
| `priority/` | Verify database and admission isolation, cache invalidation, scheduling, durable outboxes and after-commit behavior. |

For direct-entry changes cover presence, recursive versus direct routing, witnesses, selectors, cache transitions and retained history in [their owning layers](../CONTRIBUTING.md#engineering-router); reject unsupported methods, operations and non-entries without transport or durable side effects.
