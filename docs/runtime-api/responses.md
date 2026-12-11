# Responses

[Back to runtime api](../runtime-api.md)

```
POST /v1/responses
```

Request (OpenAI Responses generation format):

```json
{
  "model": "gpt-4o",
  "input": "Hello!",
  "stream": false
}
```

Response: Native attempts are proxied from an upstream Responses-capable OpenAI endpoint. Canonical operation name: `openai.responses`.
