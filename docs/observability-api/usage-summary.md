# Usage summary

Apply [context bounds](query-context.md) directly, including `all` beyond a custom-window limit. Read [scope](../statistics.md#three-scope-observability) before interpreting completion, latency and cost evidence.

Only ingress supplies amounts, in `cost_segments[].known_cost_micros` and each segment's `pricing_card_role_breakdown[].known_cost_micros`. Final execution and route attempts return an empty `cost_segments` array. The unknown-currency segment and its roles keep counts but return null amounts.
