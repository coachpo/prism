# Models

[Back to runtime api](../runtime-api.md)

```
GET /v1/models
```

Local OpenAI-shaped `{"object":"list","data":[...]}` list of enabled `api_family="openai"` models with `direct_request_enabled=true` for frozen Default profile id `1`. Enabled non-entry Model Target nodes are omitted even though direct parents may route to them. Query parameters, including the retired `client_version`, do not select an alternate response shape. Prism does not contact configured model providers for this local operation.
