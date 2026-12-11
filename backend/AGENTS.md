# Backend Guide

- Apply schema changes through the checked-in migration runner, never by rewriting shipped history or using a rebuild error as reset authority.
- For upstream request or response changes, run package-level coverage and operation-shaped HTTP runtime checks, on stream and non-stream boundaries where applicable. Select checks in the [backend engineering router](CONTRIBUTING.md#engineering-router).
- Before moving behavior between platform, domain, HTTP and provider packages, use the [backend package boundaries](ARCHITECTURE.md). Keep configuration file-backed settings separate from PostgreSQL product settings.
