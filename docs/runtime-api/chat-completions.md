# Chat Completions

Send the model and messages in the native Chat Completions body. A Responses-only route cannot serve it. For streaming, use the final usage chunk before `[DONE]`; the marker itself is not usage. See the [runtime contract](../runtime-api.md).
