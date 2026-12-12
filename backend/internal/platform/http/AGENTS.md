# HTTP Assembly

Business behavior belongs in `../../httpapi/`.

- Update route tier, scope and cache effects in `management_route_specs.go` and [regenerate and check](../../../CONTRIBUTING.md#contract-changes) the artifact; never edit it by hand.
- Preserve one witness bump per affected management mutation and registry-driven cache invalidation.
- Keep body limits, admission and transition guards in platform middleware, not resource handlers.
- Route every new management write through the [browser guard](../../../../docs/api-reference.md#request-boundary), including origin, fetch-site and media checks.
