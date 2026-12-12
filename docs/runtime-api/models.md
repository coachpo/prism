# Models

The [local list](../../backend/internal/httpapi/runtime/openai_models.go) contains enabled, direct OpenAI entries only. An enabled Model Target may still be reachable through a parent without being listed. Query parameters do not select a different shape. No configured provider is contacted. See the [runtime contract](../runtime-api.md).
