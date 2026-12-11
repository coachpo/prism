# Image Generations

[Back to runtime api](../runtime-api.md)

```
POST /v1/images/generations
```

Request uses the upstream OpenAI-compatible image generation body, including body-bound `model`. `stream: true` opts into a server-sent event stream of `image_generation.partial_image` events terminated by `image_generation.completed`; the non-stream response is the ordinary `ImagesResponse` JSON body. Canonical operation name: `openai.images.generations`.
