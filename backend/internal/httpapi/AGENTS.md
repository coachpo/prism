# HTTP Boundary

- Use the shared request context and proxy-key usage record for attribution; do not create endpoint-local alternatives. Management sessions and runtime proxy-key enforcement are separate.
- Keep HTTP parsing and response shaping here and mount routes through platform HTTP. Retained statistics and audit stay on management APIs; don't add bootstrap document CRUD.
