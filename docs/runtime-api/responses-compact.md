# Responses Compact

[Back to runtime api](../runtime-api.md)

```
POST /v1/responses/compact
```

Request uses the OpenAI Responses compaction format, including body-bound `model` and `input`.
Response: Proxied directly from the upstream OpenAI-compatible endpoint. Canonical operation name: `openai.responses.compact`.
