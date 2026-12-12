# Messages

Supply the model in the native Anthropic Messages body. Preserve `message_start` usage and take cumulative output from `message_delta`, without summing repeated counts. Accept later input and cache totals only when they increase previously reported values. See the [runtime contract](../runtime-api.md).
