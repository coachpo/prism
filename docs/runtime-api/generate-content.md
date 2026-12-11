# Generate Content

[Back to runtime api](../runtime-api.md)

```
POST /v1beta/models/{model}:generateContent
```

Request (standard Gemini native format):

```json
{
  "contents": [
    {
      "role": "user",
      "parts": [{"text": "Hello!"}]
    }
  ]
}
```

Response: Proxied directly from the upstream Gemini-compatible endpoint. Canonical operation name: `gemini.generate_content`.
