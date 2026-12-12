# Safe Diagnostics

- Preserve the fixed matcher and its non-secret exception; the Header Blocklist can only add protected names.
- Scrub before storage, handoff, logging or diagnostics; accept only scrubbed allowlisted provider scalars, never raw errors.
- Truncate on UTF-8 code-point boundaries and retain the fixed byte/codepoint limits.
- Use `[REDACTED]` rather than secret-derived diagnostics; only [management header round trips](../../../../docs/management-api/targets.md#terminal-target-writes) use the separate preservation sentinel.
- Credential redaction does not promise PII-free content or general body DLP.
