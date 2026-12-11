# Responses Input Tokens

[Back to runtime api](../runtime-api.md)

```
POST /v1/responses/input_tokens
```

Request uses the OpenAI Responses input-token counting format, including body-bound `model` and `input`.
Response: Proxied directly from the upstream OpenAI-compatible endpoint. Canonical operation name: `openai.responses.input_tokens`.
