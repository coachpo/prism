# Messages

[Back to runtime api](../runtime-api.md)

```
POST /v1/messages
```

Request (standard Anthropic format):

```json
{
  "model": "claude-sonnet-4-20250514",
  "max_tokens": 1024,
  "messages": [
    {"role": "user", "content": "Hello!"}
  ]
}
```

Response: Proxied directly from the upstream Anthropic-compatible endpoint. Canonical operation name: `anthropic.messages`.
