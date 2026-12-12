# Bootstrap Configuration

- Apply defaults only to new seeds; load external edits on restart, never via file watchers or management writes.
- Require `runtime.sideEffects.attemptTimeout`, preserve `runtime.secretEncryptionKey` and expose only secret metadata, not values or hashes.
- Retain the [migration error](../../../../docs/operations.md#startup-config-file) for removed `runtime.transport` settings.
- Reject retired encrypted bootstrap formats via `bootstrap_legacy_format.go`.
- Keep seed defaults shared and check schema changes with `config_test.go` plus startup and launcher integration coverage.
