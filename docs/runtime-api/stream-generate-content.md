# Stream Generate Content

[Back to runtime api](../runtime-api.md)

```
POST /v1beta/models/{model}:streamGenerateContent
```

Request uses the upstream Gemini native generate-content body with the model bound from the path.
Response: Proxied directly from the upstream Gemini-compatible endpoint. Canonical operation name: `gemini.stream_generate_content`.
The `{model}` binding must be one non-empty path segment and cannot contain `/` or `:`.
