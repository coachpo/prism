# Startup Sequencing

- Keep [startup gates](../../../../docs/data-model.md#startup-migrations-and-retained-state) ahead of ordinary seeds and never bypass migration history with ad hoc tables.
- Preserve Default profile 1 and use the shared endpoint-domain primitives for secret metadata normalization.
- Drain v1 telemetry and scrub all three backfill domains offline and synchronously with durable batch checkpoints.
- Gate `000011` finalization on complete drain, backfills and null raw shadows; retain bounded scrubbing, accepted-stream tombstones and legacy header redaction.
- Finalize settings only after profile and auth seeds with full population checks; do nothing on prefixes without the transition table.
- Check ordering and preservation in `../../../tests/integration/startup_test.go` and launcher changes in the corresponding `launcher_startup_contract_test.go`.
