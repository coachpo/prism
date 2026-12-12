# Shared HTTP Reference

Use the [management](management-api.md), [observability](observability-api.md) and [runtime](runtime-api.md) contracts for operation-specific behavior, and [Operations](operations.md) for listeners and deployments.

## Profile Context Semantics

The [management route contract](../backend/internal/platform/http/management_route_contract.json) distinguishes global requests without a profile header from Default-profile requests. The latter accept `X-Profile-Id` for compatibility but ignore its value. Out-of-scope resources appear missing. Runtime uses the frozen Default snapshot, never a caller-selected profile.

Use [global job qualifiers](observability-api/jobs.md) for retention. Do not infer queue scope from profile headers or the ability of [legacy ID lookups](../backend/internal/httpapi/management/audit/job_routes.go) to find a job.

## Request Boundary

CORS preflight can finish before route middleware. The [management write guard](../backend/internal/platform/http/management_csrf.go) applies even without operator auth. Use same-origin or allowed origins and JSON bodies. A missing Origin does not bypass fetch-site checks. Distinguish blocked origins (403) from unsupported body media (415).

For management POST, PUT and PATCH the [body guard](../backend/internal/platform/http/management_body_limits.go) selects a smaller [limit](../backend/internal/platform/bodylimits/body_limits.go) under `/api/auth/`. It detects oversize on read; admission or auth may reject first.

With auth enabled, use the configured access cookie outside the [public routes](../backend/internal/httpapi/management/auth/management_auth_middleware.go). Session lookup is protected. A fail-closed transition blocks ordinary management with a typed 503. Check public status and the [auth control path](management-api/settings.md#update-auth-settings); an exemption from the transition blocker is not a general authentication exemption.

## Health Check

[Health](../backend/internal/platform/http/management_branch.go) reports process readiness, startup and release. It does not probe PostgreSQL or providers. Check [deployment health](operations.md#deployment-inspection) separately.

## Error Responses

There is no universal envelope. Some management failures provide only detail. For field validation, inspect the top-level field and locator alongside detail instead of matching message text.

Match [auth problems](../backend/internal/httpapi/management/auth/problems.go) by route and code. On protected session rejection refresh once; correct invalid login credentials rather than refreshing. Respect the server lockout time and matching Retry-After. Recheck public status on transition blockers or disabled login/logout instead of retrying the mutation. Do not expose credentials, session identity, throttle counts or account existence.

[Flat problems](../backend/internal/httpapi/management/responseutil/problem_envelope.go) include typed details that may be null. Preserve codes and request correlation on audit, statistics and route errors. A request ID can be generated when the server middleware has not supplied one.

[Runtime errors](../backend/internal/httpapi/runtime/response_errors.go) include detail and an optional machine code. A transport exhaustion label describes the normalized last failure, never an upstream address.

The request-size guard is a separate envelope with `error`, `message`, and `limit_bytes`, as documented for [management requests](#request-boundary) and [runtime operations](runtime-api.md#unsupported-routes-and-methods).
