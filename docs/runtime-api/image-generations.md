# Image Generations

Supply the model in the native JSON body. Expect a JSON result unless streaming was requested. In a stream, `image_generation.partial_image` is not terminal usage; use `image_generation.completed`. [Audit redaction](../../backend/internal/httpapi/runtime/operation_image_audit.go) applies to both forms. See the [runtime contract](../runtime-api.md).
