# Backend-aligned types

- Preserve server names, optionality and nullability; leave form schemas and derived labels with consumers.
- Type models.dev, Pi and OpenCode revisions, identities and concurrency tokens separately, not as one permissive union.
- Require entry, incoming-count, warning and graph-summary evidence where declared; omit OpenAI-only fields on other families.
- Keep request IDs decimal strings and separate nullable attempt and winner upstream names from logical identities.
- Keep pricing selection, card role and schedule evidence independently nullable.
- Preserve all three [model metric scope blocks](../../../../docs/statistics.md#three-scope-observability) with sample counts and separate coverage windows, and migrate complete role-keyed price cards by template kind.
