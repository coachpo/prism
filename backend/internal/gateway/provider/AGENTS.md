# Provider Adapters

- Reject unsupported shapes explicitly instead of falling back to `DefaultAdapter` in production.
- Leave matching, transport, stream orchestration and evidence to runtime and attempt order to routing; own only [native provider behavior](../../../../docs/runtime-api.md).
- Use `UpstreamModelID` from the selected target, never a requested or resolved logical identity.
- Update `adapter_conformance_test.go` when changing shared interfaces or declared hook behavior, plus the affected provider's native tests and runtime boundary coverage.
