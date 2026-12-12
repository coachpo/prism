# Client export acceptance

Select the affected client for changes to its format, credential handling, client version or protocol mapping. Run both for shared source, model identity or gateway URL changes. A browser mock or golden file cannot establish client compatibility.

Run from `backend/` with the [disposable PostgreSQL harness](../CONTRIBUTING.md#tests-and-build), the selected client installed outside product dependencies, and synthetic credentials only. An unset client path skips its check; require an explicit pass. Set `PRISM_OPENCODE_EVIDENCE_DIR` or `PRISM_PI_EVIDENCE_DIR` to a private, separate directory to retain captures. Generated gateway ports are temporary; never reuse those files for a real deployment.

Both checks cover Chat Completions, Responses, dual-native Responses, Anthropic and Gemini.

## Real OpenCode Export Acceptance

Use [OpenCode 1.18.27](../tests/runtime/opencode_roundtrip_test.go), `rg` on `PATH` and a physical, writable temporary directory. Verify provider registration, then streamed text, tool use and result continuation through the local Prism handler against controlled loopback upstreams, with both environment and manual keys. Keep the network guard enabled: an external connection attempt fails the check. Compare the rendered configurations, loaded models, CLI events and HTTP exchanges separately.

Last passed: `d5048e06ddd7300d846d8c1a8a2fd96c4bd25550`, macOS arm64, Go 1.26.12, disposable PostgreSQL 16, OpenCode 1.18.27. `TestOpenCodeProviderRoundTrip` passed (five model shapes × two credential modes; combined command below, exit 0).

## Real Pi Export Acceptance

Use [Pi registration](../tests/runtime/pi_client_registration_test.go) with Node.js on `PATH` and `@earendil-works/pi-coding-agent` **0.84.3**. Require successful CLI listing and `ModelRuntime` registration with credentials omitted and manually supplied. This check blocks network access in Pi and does not establish vendor round trips.

Last passed: `d5048e06ddd7300d846d8c1a8a2fd96c4bd25550`, macOS arm64, Go 1.26.12, disposable PostgreSQL 16, Node.js 24.21.0, Pi 0.84.3. `TestPiClientRegistration` passed (five model shapes × two credential modes; combined command, 2/2 tests passed, exit 0).

For the combined run, export `PRISM_OPENCODE_BINARY` (absolute binary path), `PRISM_PI_PACKAGE_DIR` (absolute package directory) and a canonical `TMPDIR`. To isolate one failure, restrict `-run` to that test.

```bash
go test -timeout 10m ./tests/runtime -run '^(TestPiClientRegistration|TestOpenCodeProviderRoundTrip)$' -count=1 -json
```

Both scenarios assessed through `4dc564dc3f459b2664cbf7d9a7997f689980a88b`. The client versions, export renderers and gateway operation mapping were unchanged. Real client checks were not rerun.
