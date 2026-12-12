# Prism Glossary

- **API family**: native wire protocol supported at ingress and by a matching upstream. Catalog labels do not establish compatibility.
- **Ban Policy**: routing policy applied to a Terminal Target after qualifying failures. Inside its retry window the target is not excluded; it is tried only after every candidate that is not waiting. Reaching the ban threshold excludes it until a `temporary` ban expires or an `until_reset` ban is reset. See [load balancing](load-balancing.md) and [routing failures](runtime-api.md#routing-failures).
- **Default profile**: the fixed management namespace and independently frozen runtime namespace (id `1`), not a security tenant or caller-selected route.
- **Direct entry**: a model clients may address by Prism model ID. A non-entry model can still be reached through a Model Target. Availability also depends on enablement and the requested operation.
- **Endpoint**: reusable provider URL and credentials. It does not itself establish a model's route or upstream model identity.
- **Final execution**: observability scope for the selected final target, distinct from the caller's ingress identity and any individual routing attempt.
- **Ingress**: one client request, including any attempts that execute on its behalf. The ingress ID correlates retained rows; its response header alone does not establish retention.
- **Model Target**: an ordered route to another same-family Prism model. It is not a provider binding.
- **Route attempt**: one actual provider launch under an ingress, not a skipped candidate or a second charge attribution.
- **Terminal Target**: model-owned binding to a reusable Endpoint and an explicit upstream model identity. Its storage/API compatibility name is connection.
- **Upstream model ID**: the identity sent to the provider by a Terminal Target; it is not inferred from the requested ingress name or rewritten when a Prism model is renamed.

See [model configuration](model-configuration.md) for authoring and [statistics](statistics.md#three-scope-observability) for observation scope.
