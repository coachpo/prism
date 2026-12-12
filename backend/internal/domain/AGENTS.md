# Domain Ownership

Keep the [domain](../../ARCHITECTURE.md) HTTP-neutral; inject query and partition access without taking ownership of infrastructure, authentication or profile selection.

- Keep recursive models in diagnostics and witness traversal; apply direct-entry gating only to roots and representative witnesses.
- Reuse the `terminaltarget` identity validator and [shallow-overlay parser](../../../docs/runtime-routing.md#custom-request-parameter-overlay), including canonicalization, protected keys and limits.
- Use immutable value receivers and `DecideAt` on shared schedule slices; do not confuse unrestricted routing with the frozen clock and revision ownership of pricing windows.
- Keep [Pi and OpenCode renderers](../../../docs/management-api/client-export.md) deterministic, with independent clock-free digests.
- Render from saved bindings, supplied Prism destination and credential and current price facts; never use endpoint secrets, upstream URLs or live discovery as inputs.
- Apply the pinned Pi schema per API; sort dropped paths, reject invalid overrides and preserve thinking keys and null versus omission.
- Require lossless pricing across every reachable target, omitting the complete cost on conflicts or missing components; preserve explicit zero.
- Keep [OpenCode](../../../docs/management-api/client-export.md#opencode-11827-source-and-render) on safe saved models.dev facts, per-model SDK URLs and standard prices only; preserve explicit false and input zero.
