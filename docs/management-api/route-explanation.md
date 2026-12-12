# Sampled Route Explanation

Choose a matching model-bound [native operation](../../backend/internal/httpapi/runtime/operations.go). This [private, non-cacheable observation](../../backend/internal/httpapi/management/models/route_explanation.go) samples the published process snapshot without refreshing it. Its generation is neither a database commit nor a route-witness generation.

Read [planner order, exclusions and constraints](../../backend/internal/httpapi/runtime/route_explanation.go) with the sampling interval and completeness. Missing state is not zero occupancy or known availability. Bounded observations can fail or be partial; they are neither atomic nor a promise of the next route.

Explanation sends no upstream request and creates no audit or request record. It must not reserve capacity, register live state, advance rotation or change bans.
