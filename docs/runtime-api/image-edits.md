# Image Edits

[Back to runtime api](../runtime-api.md)

```
POST /v1/images/edits
```

Request uses the upstream OpenAI-compatible JSON image edit body, whose `images` array references inputs by URL, data URL, or uploaded file id. `stream: true` opts into `image_edit.partial_image` events terminated by `image_edit.completed`. Canonical operation name: `openai.images.edits`.

`multipart/form-data` image edits are **not** part of this runtime contract. Only the JSON channel is registered, and the ordinary `20 MiB` request body limit applies. Because the operation binds its model from the JSON body, a multipart edit body cannot be routed and is rejected with `400 Cannot determine model for routing. Operation 'openai.images.edits' binds models from the body.` before provider transport; it is never proxied unrouted.
