# Backend Guide

- Apply schema changes through the checked-in migration runner, never by rewriting shipped history or using a rebuild error as reset authority.
- For upstream changes, use [package and runtime checks](CONTRIBUTING.md#engineering-router) for each affected operation, including both streaming and non-streaming where supported.
- Respect [backend package boundaries](ARCHITECTURE.md) and separate file-backed startup configuration from PostgreSQL product settings.
