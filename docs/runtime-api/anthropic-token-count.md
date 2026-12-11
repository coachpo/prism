# Token Count

[Back to runtime api](../runtime-api.md)

```
POST /v1/messages/count_tokens
```

Request uses the upstream Anthropic-compatible token-count body, including body-bound `model`.
Response: Proxied directly from the upstream Anthropic-compatible endpoint. Canonical operation name: `anthropic.count_tokens`.
